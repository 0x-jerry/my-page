package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0x-jerry/my-page/internal/bookmarks"
)

const testToken = "secret-token"

func newTestServer(t *testing.T, token string) (*httptest.Server, *bookmarks.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	store, err := bookmarks.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	spa := fstest.MapFS{
		"index.html":   &fstest.MapFile{Data: []byte("<h1>my-page</h1>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
		"favicon.svg":  &fstest.MapFile{Data: []byte("<svg></svg>")},
	}
	s := New(store, token, spa)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts, store, path
}

func do(t *testing.T, ts *httptest.Server, method, path, token, body string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, ts.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, data
}

func decodeBody[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	return v
}

func TestPublicReadAndConfig(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)

	resp, body := do(t, ts, "GET", "/api/health", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, body = %s", resp.StatusCode, body)
	}
	if got := decodeBody[map[string]string](t, body)["status"]; got != "ok" {
		t.Fatalf("health = %s", body)
	}

	resp, body = do(t, ts, "GET", "/api/config", "", "")
	if resp.StatusCode != http.StatusOK || !decodeBody[map[string]bool](t, body)["editable"] {
		t.Fatalf("config status = %d, body = %s", resp.StatusCode, body)
	}

	resp, body = do(t, ts, "GET", "/api/bookmarks", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", resp.StatusCode, body)
	}
	list := decodeBody[struct {
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}](t, body)
	if list.Bookmarks == nil || len(list.Bookmarks) != 0 {
		t.Fatalf("bookmarks = %#v, want empty non-nil slice", list.Bookmarks)
	}

	readOnly, _, _ := newTestServer(t, "")
	resp, body = do(t, readOnly, "GET", "/api/config", "", "")
	if resp.StatusCode != http.StatusOK || decodeBody[map[string]bool](t, body)["editable"] {
		t.Fatalf("read-only config status = %d, body = %s", resp.StatusCode, body)
	}
}

func TestAuthMatrix(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)
	createBody := `{"title":"Example","url":"https://example.com"}`

	resp, body := do(t, ts, "POST", "/api/bookmarks", "", createBody)
	if resp.StatusCode != http.StatusUnauthorized || decodeBody[apiErrorBody](t, body).Code != codeUnauthorized {
		t.Fatalf("no token: status = %d, body = %s", resp.StatusCode, body)
	}
	resp, body = do(t, ts, "POST", "/api/bookmarks", "wrong", createBody)
	if resp.StatusCode != http.StatusUnauthorized || decodeBody[apiErrorBody](t, body).Code != codeUnauthorized {
		t.Fatalf("wrong token: status = %d, body = %s", resp.StatusCode, body)
	}
	resp, body = do(t, ts, "GET", "/api/auth/check", "", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("auth check no token: status = %d, body = %s", resp.StatusCode, body)
	}
	resp, _ = do(t, ts, "GET", "/api/auth/check", testToken, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("auth check valid: status = %d", resp.StatusCode)
	}
	resp, body = do(t, ts, "POST", "/api/bookmarks", testToken, createBody)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("valid token: status = %d, body = %s", resp.StatusCode, body)
	}

	readOnly, _, _ := newTestServer(t, "")
	resp, body = do(t, readOnly, "POST", "/api/bookmarks", testToken, createBody)
	if resp.StatusCode != http.StatusForbidden || decodeBody[apiErrorBody](t, body).Code != codeEditsDisabled {
		t.Fatalf("read-only: status = %d, body = %s", resp.StatusCode, body)
	}
	resp, _ = do(t, readOnly, "GET", "/api/auth/check", testToken, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("read-only auth check: status = %d", resp.StatusCode)
	}
}

func TestCRUD(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)

	resp, body := do(t, ts, "POST", "/api/bookmarks", testToken,
		`{"title":" Example ","url":"https://example.com/","description":" A site ","group":" Reading "}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", resp.StatusCode, body)
	}
	created := decodeBody[bookmarks.Bookmark](t, body)
	if created.ID == "" || created.Title != "Example" || created.URL != "https://example.com/" ||
		created.Description != "A site" || created.Group != "Reading" {
		t.Fatalf("created = %+v", created)
	}

	resp, body = do(t, ts, "GET", "/api/bookmarks", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	list := decodeBody[struct {
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}](t, body)
	if len(list.Bookmarks) != 1 || list.Bookmarks[0].ID != created.ID {
		t.Fatalf("list = %+v", list.Bookmarks)
	}

	resp, body = do(t, ts, "PUT", "/api/bookmarks/"+created.ID, testToken,
		`{"title":"Updated","url":"http://example.org/path","description":"","group":"Tools"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", resp.StatusCode, body)
	}
	updated := decodeBody[bookmarks.Bookmark](t, body)
	if updated.ID != created.ID || updated.Title != "Updated" || updated.URL != "http://example.org/path" ||
		updated.Group != "Tools" || updated.CreatedAt != created.CreatedAt {
		t.Fatalf("updated = %+v, created = %+v", updated, created)
	}

	resp, body = do(t, ts, "PUT", "/api/bookmarks/missing", testToken,
		`{"title":"Missing","url":"https://example.com"}`)
	if resp.StatusCode != http.StatusNotFound || decodeBody[apiErrorBody](t, body).Code != codeNotFound {
		t.Fatalf("update missing: status = %d, body = %s", resp.StatusCode, body)
	}

	resp, body = do(t, ts, "DELETE", "/api/bookmarks/"+created.ID, testToken, "")
	if resp.StatusCode != http.StatusNoContent || len(body) != 0 {
		t.Fatalf("delete status = %d, body = %s", resp.StatusCode, body)
	}

	resp, body = do(t, ts, "DELETE", "/api/bookmarks/"+created.ID, testToken, "")
	if resp.StatusCode != http.StatusNotFound || decodeBody[apiErrorBody](t, body).Code != codeNotFound {
		t.Fatalf("delete missing: status = %d, body = %s", resp.StatusCode, body)
	}

	resp, body = do(t, ts, "GET", "/api/bookmarks", "", "")
	list = decodeBody[struct {
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}](t, body)
	if resp.StatusCode != http.StatusOK || len(list.Bookmarks) != 0 {
		t.Fatalf("final list status = %d, bookmarks = %+v", resp.StatusCode, list.Bookmarks)
	}
}

func TestSwapOrder(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)
	var ids []string
	for _, title := range []string{"A", "B", "C"} {
		resp, body := do(t, ts, "POST", "/api/bookmarks", testToken,
			`{"title":"`+title+`","url":"https://example.com/`+title+`"}`)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create status = %d, body = %s", resp.StatusCode, body)
		}
		ids = append(ids, decodeBody[bookmarks.Bookmark](t, body).ID)
	}

	body := `{"source_id":"` + ids[0] + `","target_id":"` + ids[2] + `"}`
	resp, data := do(t, ts, "PUT", "/api/bookmarks/order", testToken, body)
	if resp.StatusCode != http.StatusNoContent || len(data) != 0 {
		t.Fatalf("swap status = %d, body = %s", resp.StatusCode, data)
	}

	resp, data = do(t, ts, "GET", "/api/bookmarks", "", "")
	list := decodeBody[struct {
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}](t, data)
	if len(list.Bookmarks) != 3 || list.Bookmarks[0].ID != ids[2] || list.Bookmarks[1].ID != ids[1] || list.Bookmarks[2].ID != ids[0] {
		t.Fatalf("list = %+v", list.Bookmarks)
	}
	for i, b := range list.Bookmarks {
		if b.Order != i+1 {
			t.Fatalf("order = %d at index %d", b.Order, i)
		}
	}

	resp, data = do(t, ts, "PUT", "/api/bookmarks/order", "", body)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthorized swap status = %d, body = %s", resp.StatusCode, data)
	}
	resp, data = do(t, ts, "PUT", "/api/bookmarks/order", testToken, `{"source_id":"`+ids[0]+`"}`)
	if resp.StatusCode != http.StatusBadRequest || decodeBody[apiErrorBody](t, data).Code != codeValidationFailed {
		t.Fatalf("invalid swap status = %d, body = %s", resp.StatusCode, data)
	}
	resp, data = do(t, ts, "PUT", "/api/bookmarks/order", testToken,
		`{"source_id":"`+ids[0]+`","target_id":"missing"}`)
	if resp.StatusCode != http.StatusNotFound || decodeBody[apiErrorBody](t, data).Code != codeNotFound {
		t.Fatalf("missing swap status = %d, body = %s", resp.StatusCode, data)
	}
}

func TestImport(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)
	resp, body := do(t, ts, "POST", "/api/bookmarks", testToken,
		`{"title":"Old","url":"https://example.com/old"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", resp.StatusCode, body)
	}

	payload := `{"version":1,"bookmarks":[{"id":"b2","title":"B","url":"https://example.com/b","description":"","group":"Work","created_at":"","updated_at":""},{"id":"b1","title":"A","url":"https://example.com/a","description":"","group":"","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}]}`
	resp, body = do(t, ts, "POST", "/api/bookmarks/import", testToken, payload)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("import status = %d, body = %s", resp.StatusCode, body)
	}
	imported := decodeBody[struct {
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}](t, body)
	if len(imported.Bookmarks) != 2 || imported.Bookmarks[0].ID != "b2" || imported.Bookmarks[0].CreatedAt == "" {
		t.Fatalf("imported = %+v", imported.Bookmarks)
	}

	resp, body = do(t, ts, "POST", "/api/bookmarks/import", "", payload)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthorized import status = %d, body = %s", resp.StatusCode, body)
	}
	resp, body = do(t, ts, "POST", "/api/bookmarks/import", testToken, `{"version":2,"bookmarks":[]}`)
	if resp.StatusCode != http.StatusBadRequest || decodeBody[apiErrorBody](t, body).Code != codeValidationFailed {
		t.Fatalf("bad version status = %d, body = %s", resp.StatusCode, body)
	}
	resp, body = do(t, ts, "POST", "/api/bookmarks/import", testToken, `{"version":1}`)
	if resp.StatusCode != http.StatusBadRequest || decodeBody[apiErrorBody](t, body).Code != codeValidationFailed {
		t.Fatalf("missing bookmarks status = %d, body = %s", resp.StatusCode, body)
	}
	resp, body = do(t, ts, "POST", "/api/bookmarks/import", testToken,
		`{"version":1,"bookmarks":[{"id":"x","title":"A","url":"javascript:alert(1)"}]}`)
	if resp.StatusCode != http.StatusBadRequest || decodeBody[apiErrorBody](t, body).Code != codeValidationFailed {
		t.Fatalf("invalid bookmark status = %d, body = %s", resp.StatusCode, body)
	}
}

func TestValidation(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)

	cases := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"invalid json", `{`, http.StatusBadRequest, codeInvalidJSON},
		{"unknown field", `{"title":"A","url":"https://example.com","extra":1}`, http.StatusBadRequest, codeInvalidJSON},
		{"trailing json", `{"title":"A","url":"https://example.com"}{}`, http.StatusBadRequest, codeInvalidJSON},
		{"missing title", `{"url":"https://example.com"}`, http.StatusBadRequest, codeValidationFailed},
		{"bad scheme", `{"title":"A","url":"javascript:alert(1)"}`, http.StatusBadRequest, codeValidationFailed},
		{"too large", `{"title":"A","url":"https://example.com","description":"` + strings.Repeat("a", maxBodyBytes+1) + `"}`, http.StatusRequestEntityTooLarge, codeRequestTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := do(t, ts, "POST", "/api/bookmarks", testToken, tc.body)
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d, body = %s", resp.StatusCode, tc.status, body)
			}
			if got := decodeBody[apiErrorBody](t, body).Code; got != tc.code {
				t.Fatalf("code = %q, want %q", got, tc.code)
			}
		})
	}

	resp, body := do(t, ts, "POST", "/api/health", "", "")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("method not allowed status = %d, body = %s", resp.StatusCode, body)
	}
}

func TestStaticSPA(t *testing.T) {
	ts, _, _ := newTestServer(t, testToken)

	resp, body := do(t, ts, "GET", "/", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "my-page") {
		t.Fatalf("index status = %d, body = %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("index cache-control = %q", got)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("index nosniff = %q", got)
	}

	resp, body = do(t, ts, "GET", "/assets/app.js", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "console.log") {
		t.Fatalf("asset status = %d, body = %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset cache-control = %q", got)
	}

	resp, body = do(t, ts, "GET", "/some/client/route", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "my-page") {
		t.Fatalf("fallback status = %d, body = %s", resp.StatusCode, body)
	}

	resp, body = do(t, ts, "GET", "/admin", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "my-page") {
		t.Fatalf("admin fallback status = %d, body = %s", resp.StatusCode, body)
	}

	resp, _ = do(t, ts, "POST", "/", "", "")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("static POST status = %d", resp.StatusCode)
	}
}
