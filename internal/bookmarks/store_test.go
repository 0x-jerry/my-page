package bookmarks

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestOpenMissingFileStartsEmpty(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "nested", "bookmarks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := st.List(); got == nil || len(got) != 0 {
		t.Fatalf("list = %#v, want empty non-nil slice", got)
	}
}

func TestOpenRejectsCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bookmarks.json")
	cases := map[string]string{
		"invalid json":      `{`,
		"wrong version":     `{"version":2,"bookmarks":[]}`,
		"missing id":        `{"version":1,"bookmarks":[{"id":"","title":"A","url":"https://example.com"}]}`,
		"duplicate id":      `{"version":1,"bookmarks":[{"id":"x","title":"A","url":"https://example.com"},{"id":"x","title":"B","url":"https://example.com"}]}`,
		"invalid bookmark":  `{"version":1,"bookmarks":[{"id":"x","title":"","url":"https://example.com"}]}`,
		"invalid url scheme": `{"version":1,"bookmarks":[{"id":"x","title":"A","url":"javascript:alert(1)"}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Open(path)
			if !errors.Is(err, ErrCorrupt) {
				t.Fatalf("err = %v, want ErrCorrupt", err)
			}
		})
	}
}

func TestCRUDPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	created, err := st.Create(BookmarkInput{
		Title:       "  Example  ",
		URL:         " https://example.com/ ",
		Description: "  A site  ",
		Group:       "  Reading  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Title != "Example" || created.URL != "https://example.com/" ||
		created.Description != "A site" || created.Group != "Reading" {
		t.Fatalf("unexpected created bookmark: %+v", created)
	}
	if created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatalf("missing timestamps: %+v", created)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	list := reopened.List()
	if len(list) != 1 || list[0] != created {
		t.Fatalf("reopened list = %+v, want [%+v]", list, created)
	}

	updated, err := reopened.Update(created.ID, BookmarkInput{
		Title: "Updated",
		URL:   "http://example.org/path?q=1",
		Group: "Tools",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.CreatedAt != created.CreatedAt || updated.Title != "Updated" ||
		updated.URL != "http://example.org/path?q=1" || updated.Group != "Tools" || updated.Description != "" {
		t.Fatalf("unexpected updated bookmark: %+v", updated)
	}

	reopened, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.List(); len(got) != 1 || got[0] != updated {
		t.Fatalf("after update list = %+v, want [%+v]", got, updated)
	}

	if err := reopened.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	reopened, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.List(); len(got) != 0 {
		t.Fatalf("after delete list = %+v", got)
	}
}

func TestUpdateAndDeleteNotFound(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "bookmarks.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.Update("missing", BookmarkInput{Title: "A", URL: "https://example.com"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("update err = %v, want ErrNotFound", err)
	}
	if err := st.Delete("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete err = %v, want ErrNotFound", err)
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name  string
		input BookmarkInput
		field string
	}{
		{"missing title", BookmarkInput{URL: "https://example.com"}, "title"},
		{"blank title", BookmarkInput{Title: "   ", URL: "https://example.com"}, "title"},
		{"title too long", BookmarkInput{Title: strings.Repeat("a", 201), URL: "https://example.com"}, "title"},
		{"missing url", BookmarkInput{Title: "A"}, "url"},
		{"bad scheme", BookmarkInput{Title: "A", URL: "javascript:alert(1)"}, "url"},
		{"no scheme", BookmarkInput{Title: "A", URL: "example.com"}, "url"},
		{"no host", BookmarkInput{Title: "A", URL: "https:///path"}, "url"},
		{"space in url", BookmarkInput{Title: "A", URL: "https://example.com/a b"}, "url"},
		{"description too long", BookmarkInput{Title: "A", URL: "https://example.com", Description: strings.Repeat("a", 1001)}, "description"},
		{"group too long", BookmarkInput{Title: "A", URL: "https://example.com", Group: strings.Repeat("a", 101)}, "group"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeInput(tc.input)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("err = %v, want ErrInvalid", err)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != tc.field {
				t.Fatalf("err = %v, want field %q", err, tc.field)
			}
		})
	}
}

func TestListReturnsCopy(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "bookmarks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(BookmarkInput{Title: "A", URL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	list := st.List()
	list[0].Title = "changed"
	if got := st.List()[0].Title; got != "A" {
		t.Fatalf("title = %q, want A", got)
	}
}

func TestConcurrentCreatesKeepAllBookmarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const n = 25
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := st.Create(BookmarkInput{Title: "Bookmark", URL: "https://example.com/" + string(rune('a'+i%26))})
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	list := reopened.List()
	if len(list) != n {
		t.Fatalf("len = %d, want %d", len(list), n)
	}
	seen := make(map[string]bool, n)
	for _, b := range list {
		if seen[b.ID] {
			t.Fatalf("duplicate id %q", b.ID)
		}
		seen[b.ID] = true
	}
}

func TestFailedPersistLeavesMemoryUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(BookmarkInput{Title: "A", URL: "https://example.com"}); err == nil {
		t.Fatal("expected create to fail")
	}
	if got := st.List(); len(got) != 0 {
		t.Fatalf("list = %+v, want empty", got)
	}
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".bookmarks-*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("leftover temp files: %v", matches)
	}
}

func TestSwapOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, title := range []string{"A", "B", "C"} {
		b, err := st.Create(BookmarkInput{Title: title, URL: "https://example.com/" + title})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, b.ID)
	}
	if err := st.SwapOrder(ids[0], ids[2]); err != nil {
		t.Fatal(err)
	}
	got := st.List()
	if len(got) != 3 || got[0].ID != ids[2] || got[1].ID != ids[1] || got[2].ID != ids[0] {
		t.Fatalf("list = %+v", got)
	}
	for i, b := range got {
		if b.Order != i+1 {
			t.Fatalf("order = %d at index %d", b.Order, i)
		}
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if persisted := reopened.List(); len(persisted) != 3 || persisted[0].ID != ids[2] || persisted[2].ID != ids[0] {
		t.Fatalf("persisted = %+v", persisted)
	}
	if err := st.SwapOrder(ids[0], "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SwapOrder missing = %v, want ErrNotFound", err)
	}
}

func TestOpenAssignsOrders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	body := `{"version":1,"bookmarks":[{"id":"a","title":"A","url":"https://example.com/a"},{"id":"b","title":"B","url":"https://example.com/b"}]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got := st.List()
	if len(got) != 2 || got[0].Order != 1 || got[1].Order != 2 {
		t.Fatalf("list = %+v", got)
	}
}

func TestReplace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(BookmarkInput{Title: "Old", URL: "https://example.com/old"}); err != nil {
		t.Fatal(err)
	}
	items := []Bookmark{
		{ID: "b2", Title: " B ", URL: "https://example.com/b", Group: " Work "},
		{ID: "b1", Title: "A", URL: "https://example.com/a", CreatedAt: "2025-01-01T00:00:00Z", UpdatedAt: "2025-01-02T00:00:00Z"},
	}
	if err := st.Replace(items); err != nil {
		t.Fatal(err)
	}
	got := st.List()
	if len(got) != 2 || got[0].ID != "b2" || got[0].Title != "B" || got[0].Group != "Work" || got[0].CreatedAt == "" || got[0].UpdatedAt != got[0].CreatedAt {
		t.Fatalf("list = %+v", got)
	}
	if got[1].ID != "b1" || got[1].UpdatedAt != "2025-01-02T00:00:00Z" {
		t.Fatalf("list = %+v", got)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if persisted := reopened.List(); len(persisted) != 2 || persisted[0].ID != "b2" {
		t.Fatalf("persisted = %+v", persisted)
	}

	bad := [][]Bookmark{
		nil,
		{{ID: "", Title: "A", URL: "https://example.com"}},
		{{ID: "dup", Title: "A", URL: "https://example.com"}, {ID: "dup", Title: "B", URL: "https://example.com"}},
		{{ID: "bad", Title: "A", URL: "javascript:alert(1)"}},
	}
	for _, items := range bad {
		if err := st.Replace(items); !errors.Is(err, ErrInvalid) {
			t.Fatalf("Replace(%v) = %v, want ErrInvalid", items, err)
		}
	}
	if after := st.List(); len(after) != 2 || after[0].ID != "b2" {
		t.Fatalf("list changed after failed replaces: %+v", after)
	}
}

func TestFileFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(BookmarkInput{Title: "A", URL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file fileData
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != 1 || len(file.Bookmarks) != 1 {
		t.Fatalf("file = %+v", file)
	}
}
