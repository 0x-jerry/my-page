package bookmarks

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const FileVersion = 1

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
	if file.Version != FileVersion {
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

	normalizeOrders(file.Bookmarks)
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
		Order:       len(s.bookmarks) + 1,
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
	for i := range next {
		next[i].Order = i + 1
	}
	if err := s.persist(next); err != nil {
		return err
	}
	s.bookmarks = next
	return nil
}

func (s *Store) Replace(items []Bookmark) error {
	if items == nil {
		return fmt.Errorf("%w: bookmarks is required", ErrInvalid)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	next := make([]Bookmark, len(items))
	seen := make(map[string]struct{}, len(items))
	for i, b := range items {
		if b.ID == "" {
			return fmt.Errorf("%w: bookmark %d has no id", ErrInvalid, i)
		}
		if _, ok := seen[b.ID]; ok {
			return fmt.Errorf("%w: duplicate id %q", ErrInvalid, b.ID)
		}
		seen[b.ID] = struct{}{}
		normalized, err := normalizeInput(BookmarkInput{
			Title:       b.Title,
			URL:         b.URL,
			Description: b.Description,
			Group:       b.Group,
		})
		if err != nil {
			return fmt.Errorf("%w: bookmark %q: %v", ErrInvalid, b.ID, err)
		}
		b.Title = normalized.Title
		b.URL = normalized.URL
		b.Description = normalized.Description
		b.Group = normalized.Group
		if b.CreatedAt == "" {
			b.CreatedAt = now
		}
		if b.UpdatedAt == "" {
			b.UpdatedAt = b.CreatedAt
		}
		next[i] = b
	}
	normalizeOrders(next)

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.persist(next); err != nil {
		return err
	}
	s.bookmarks = next
	return nil
}

func (s *Store) SwapOrder(firstID, secondID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	first, second := -1, -1
	for i := range s.bookmarks {
		if s.bookmarks[i].ID == firstID {
			first = i
		}
		if s.bookmarks[i].ID == secondID {
			second = i
		}
	}
	if first < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, firstID)
	}
	if second < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, secondID)
	}
	if first == second {
		return nil
	}

	next := make([]Bookmark, len(s.bookmarks))
	copy(next, s.bookmarks)
	next[first].Order, next[second].Order = next[second].Order, next[first].Order
	normalizeOrders(next)
	if err := s.persist(next); err != nil {
		return err
	}
	s.bookmarks = next
	return nil
}

func normalizeOrders(items []Bookmark) {
	seen := make(map[int]struct{}, len(items))
	valid := true
	for _, b := range items {
		if b.Order <= 0 {
			valid = false
			break
		}
		if _, ok := seen[b.Order]; ok {
			valid = false
			break
		}
		seen[b.Order] = struct{}{}
	}
	if valid {
		sort.SliceStable(items, func(i, j int) bool { return items[i].Order < items[j].Order })
	}
	for i := range items {
		items[i].Order = i + 1
	}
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

	data, err := json.MarshalIndent(fileData{Version: FileVersion, Bookmarks: items}, "", "  ")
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
