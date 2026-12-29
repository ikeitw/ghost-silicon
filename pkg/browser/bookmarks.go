// pkg/browser/bookmarks.go
// BookmarkStore provides simple bookmark persistence backed by a JSON file.
// The UI (bookmark bar, manager dialog) lives in separate files; this package
// only owns the data model and I/O.
package browser

import (
	"crypto/rand"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"
)

// Bookmark is a single saved page.
type Bookmark struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Favicon   string    `json:"favicon,omitempty"` // base64-encoded ICO or data-URL
	CreatedAt time.Time `json:"created_at"`
	FolderID  string    `json:"folder_id,omitempty"` // reserved for folder support
}

// BookmarkStore manages a list of bookmarks backed by a JSON file.
// All exported methods are safe for concurrent use.
type BookmarkStore struct {
	mu   sync.RWMutex
	path string
	list []Bookmark
}

// NewBookmarkStore opens (or creates) the bookmark file at path.
func NewBookmarkStore(path string) (*BookmarkStore, error) {
	s := &BookmarkStore{path: path}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("bookmarks: load %q: %w", path, err)
	}
	return s, nil
}

// All returns a snapshot of every bookmark (ordered by insertion).
func (s *BookmarkStore) All() []*Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Bookmark, len(s.list))
	for i, entry := range s.list {
		out[i] = &entry
	}
	return out
}

// Add appends a new bookmark and persists.
func (s *BookmarkStore) Add(url, title string) (*Bookmark, error) {
	b := &Bookmark{
		ID:        bookmarkID(),
		URL:       url,
		Title:     title,
		CreatedAt: time.Now().UTC(),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.list = append(s.list, *b)
	if err := s.flushLocked(); err != nil {
		s.list = slices.Delete(s.list, len(s.list)-1, len(s.list))
		return b, fmt.Errorf("bookmarks: save after add: %w", err)
	}
	return b, nil
}

// Remove deletes the bookmark with the given ID and persists.
// A missing ID is silently ignored.
func (s *BookmarkStore) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.list {
		if b.ID == id {
			return s.removeAt(i)
		}
	}
	return nil
}

func (s *BookmarkStore) removeAt(i int) error {
	old := s.list[i]
	s.list = slices.Delete(s.list, i, i+1)
	if err := s.flushLocked(); err != nil {
		s.list = slices.Insert(s.list, i, old)
		return err
	}
	return nil
}

// UpdateTitle replaces the title on an existing bookmark.
func (s *BookmarkStore) UpdateTitle(id, title string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.list {
		if b.ID == id {
			s.list[i].Title = title
			if err := s.flushLocked(); err != nil {
				s.list[i] = b
				return err
			}
			return nil
		}
	}
	return nil
}

// RemoveByURL deletes the first bookmark matching url and persists.
func (s *BookmarkStore) RemoveByURL(url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.list {
		if b.URL == url {
			return s.removeAt(i)
		}
	}
	return nil
}

// Has reports whether url already has a bookmark.
func (s *BookmarkStore) Has(url string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, b := range s.list {
		if b.URL == url {
			return true
		}
	}
	return false
}

// ForURL returns the first bookmark for url, or nil if none.
func (s *BookmarkStore) ForURL(url string) *Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, b := range s.list {
		if b.URL == url {
			return &b
		}
	}
	return nil
}

// ── private ───────────────────────────────────────────────────────────────────

func (s *BookmarkStore) load() error {
	if s.path == "" {
		return nil
	}
	return readJSON(s.path, &s.list)
}

func (s *BookmarkStore) flushLocked() error {
	if s.path == "" {
		return nil
	}
	return writeJSON(s.path, s.list)
}

// bookmarkID returns a short random hex ID for a new bookmark.
func bookmarkID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}
