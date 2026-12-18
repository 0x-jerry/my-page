package bookmarks

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const fileVersion = 1

type fileData struct {
	Version   int        `json:"version"`
	Bookmarks []Bookmark `json:"bookmarks"`
}

type Store struct {
	mu        sync.RWMutex
	path      string
	bookmarks []Bookmark
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, bookmarks: make([]Bookmark, 0)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var file fileData
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, path, err)
	}
	if file.Version != fileVersion {
		return nil, fmt.Errorf("%w: %s: unsupported version %d", ErrCorrupt, path, file.Version)
	}
	if file.Bookmarks == nil {
		file.Bookmarks = make([]Bookmark, 0)
	}

	seen := make(map[string]struct{}, len(file.Bookmarks))
	for i, b := range file.Bookmarks {
		if b.ID == "" {
			return nil, fmt.Errorf("%w: %s: bookmark %d has no id", ErrCorrupt, path, i)
		}
		if _, ok := seen[b.ID]; ok {
			return nil, fmt.Errorf("%w: %s: duplicate id %q", ErrCorrupt, path, b.ID)
		}
		seen[b.ID] = struct{}{}
		if _, err := normalizeInput(BookmarkInput{
			Title:       b.Title,
			URL:         b.URL,
			Description: b.Description,
			Group:       b.Group,
		}); err != nil {
			return nil, fmt.Errorf("%w: %s: bookmark %q: %v", ErrCorrupt, path, b.ID, err)
		}
	}

	s.bookmarks = file.Bookmarks
	return s, nil
}

func (s *Store) List() []Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Bookmark, len(s.bookmarks))
	copy(out, s.bookmarks)
	return out
}

func (s *Store) Create(input BookmarkInput) (Bookmark, error) {
	normalized, err := normalizeInput(input)
	if err != nil {
		return Bookmark{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := s.newUniqueID()
	if err != nil {
		return Bookmark{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	b := Bookmark{
		ID:          id,
		Title:       normalized.Title,
		URL:         normalized.URL,
		Description: normalized.Description,
		Group:       normalized.Group,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	next := make([]Bookmark, len(s.bookmarks)+1)
	copy(next, s.bookmarks)
	next[len(s.bookmarks)] = b
	if err := s.persist(next); err != nil {
		return Bookmark{}, err
	}
	s.bookmarks = next
	return b, nil
}

func (s *Store) Update(id string, input BookmarkInput) (Bookmark, error) {
	normalized, err := normalizeInput(input)
	if err != nil {
		return Bookmark{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	index := -1
	for i := range s.bookmarks {
		if s.bookmarks[i].ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return Bookmark{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}

	updated := s.bookmarks[index]
	updated.Title = normalized.Title
	updated.URL = normalized.URL
	updated.Description = normalized.Description
	updated.Group = normalized.Group
	updated.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)

	next := make([]Bookmark, len(s.bookmarks))
	copy(next, s.bookmarks)
	next[index] = updated
	if err := s.persist(next); err != nil {
		return Bookmark{}, err
	}
	s.bookmarks = next
	return updated, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := -1
	for i := range s.bookmarks {
		if s.bookmarks[i].ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}

	next := make([]Bookmark, 0, len(s.bookmarks)-1)
	next = append(next, s.bookmarks[:index]...)
	next = append(next, s.bookmarks[index+1:]...)
	if err := s.persist(next); err != nil {
		return err
	}
	s.bookmarks = next
	return nil
}

func (s *Store) newUniqueID() (string, error) {
	for {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", fmt.Errorf("generate id: %w", err)
		}
		id := hex.EncodeToString(raw[:])
		found := false
		for i := range s.bookmarks {
			if s.bookmarks[i].ID == id {
				found = true
				break
			}
		}
		if !found {
			return id, nil
		}
	}
}

func (s *Store) persist(items []Bookmark) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	data, err := json.MarshalIndent(fileData{Version: fileVersion, Bookmarks: items}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode bookmarks: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".bookmarks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	removeTemp := func() { _ = os.Remove(tmpName) }

	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		removeTemp()
		return fmt.Errorf("set temp file mode: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		removeTemp()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		removeTemp()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		removeTemp()
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		removeTemp()
		return fmt.Errorf("replace %s: %w", s.path, err)
	}
	return nil
}
