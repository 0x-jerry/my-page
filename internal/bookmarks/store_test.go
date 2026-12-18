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
