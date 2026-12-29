package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// BrowsingVisit is a single visited page in the global browsing history.
type BrowsingVisit struct {
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	VisitedAt time.Time `json:"visited_at"`
}

// BrowsingHistoryStore persists the global list of visited pages.
// All exported methods are safe for concurrent use.
type BrowsingHistoryStore struct {
	mu      sync.Mutex
	path    string
	entries []BrowsingVisit
}

// NewBrowsingHistoryStore opens (or creates) the history file at path.
// Pass an empty path for an in-memory-only store.
func NewBrowsingHistoryStore(path string) (*BrowsingHistoryStore, error) {
	s := &BrowsingHistoryStore{path: path}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

// Record appends a visit entry, capping at 10 000 entries, then flushes.
func (s *BrowsingHistoryStore) Record(url, title string) {
	if url == "" || strings.HasPrefix(url, "data:") || strings.HasPrefix(url, "about:") {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, BrowsingVisit{URL: url, Title: title, VisitedAt: time.Now().UTC()})
	if len(s.entries) > 10000 {
		s.entries = s.entries[len(s.entries)-10000:]
	}
	_ = s.flushLocked()
}

// All returns a snapshot of all visits, newest first.
func (s *BrowsingHistoryStore) All() []BrowsingVisit {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]BrowsingVisit, len(s.entries))
	for i, e := range s.entries {
		out[len(s.entries)-1-i] = e
	}
	return out
}

// DeleteByURL removes all entries matching url and flushes.
func (s *BrowsingHistoryStore) DeleteByURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	keep := s.entries[:0]
	for _, e := range s.entries {
		if e.URL != url {
			keep = append(keep, e)
		}
	}
	clear(s.entries[len(keep):])
	s.entries = keep
	_ = s.flushLocked()
}

// Clear removes all history and flushes.
func (s *BrowsingHistoryStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = nil
	_ = s.flushLocked()
}

func (s *BrowsingHistoryStore) load() error {
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.entries)
}

func (s *BrowsingHistoryStore) flushLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s.entries)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
