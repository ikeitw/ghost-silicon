package browser

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// tabState is owned by the UI thread. IDs never change when tabs are moved
// or get reused while a closed page can still have callbacks in flight.
type tabState struct {
	Tabs    []tabEntry `json:"tabs"`
	Current int        `json:"current"`
	lastID  int
}

type tabEntry struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

func tabURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	switch u.Scheme {
	case "http", "https":
		if u.Hostname() != "" {
			return u.String()
		}
	case "ghost":
		switch u.Host {
		case "newtab", "privacy", "bookmarks", "history", "downloads", "profiles", "settings", "network", "audit":
			return "ghost://" + u.Host
		}
	}
	return ""
}

func tabTitle(raw, title string) string {
	if raw == defaultHomeURL {
		return "New Tab"
	}
	if strings.HasPrefix(raw, "ghost://") {
		name := strings.TrimPrefix(raw, "ghost://")
		if name != "" {
			return strings.ToUpper(name[:1]) + name[1:]
		}
	}
	if title = strings.TrimSpace(title); title != "" {
		return title
	}
	if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return "New Tab"
}

func restoreTabs(data []byte) tabState {
	var saved, state tabState
	if json.Unmarshal(data, &saved) == nil {
		for _, t := range saved.Tabs {
			if t.ID <= 0 || t.ID > 1<<31 || state.index(t.ID) >= 0 {
				continue
			}
			t.URL = tabURL(t.URL)
			if t.URL == "" {
				t.URL = defaultHomeURL
			}
			t.Title = tabTitle(t.URL, t.Title)
			state.Tabs = append(state.Tabs, t)
			state.lastID = max(t.ID, state.lastID)
		}
	}
	if len(state.Tabs) == 0 {
		state.open(defaultHomeURL)
	} else if state.index(saved.Current) >= 0 {
		state.Current = saved.Current
	} else {
		state.Current = state.Tabs[0].ID
	}
	return state
}

func (s *tabState) index(id int) int {
	return slices.IndexFunc(s.Tabs, func(t tabEntry) bool { return t.ID == id })
}

func (s *tabState) open(raw string) {
	s.lastID++
	s.Current = s.lastID
	s.Tabs = append(s.Tabs, tabEntry{s.Current, raw, tabTitle(raw, "")})
}

func (s *tabState) update(id int, raw, title string) bool {
	i := s.index(id)
	if i < 0 || raw == "" {
		return false
	}
	t := tabEntry{id, raw, tabTitle(raw, title)}
	if s.Tabs[i] == t {
		return false
	}
	s.Tabs[i] = t
	return true
}

func (s *tabState) remove(id int) {
	i := s.index(id)
	if i < 0 || len(s.Tabs) <= 1 {
		return
	}
	s.Tabs = slices.Delete(s.Tabs, i, i+1)
	if id == s.Current {
		s.Current = s.Tabs[min(i, len(s.Tabs)-1)].ID
	}
}

func (s *tabState) move(id, to int) {
	i := s.index(id)
	if i < 0 || to < 0 || to >= len(s.Tabs) || i == to {
		return
	}
	t := s.Tabs[i]
	s.Tabs = slices.Delete(s.Tabs, i, i+1)
	s.Tabs = slices.Insert(s.Tabs, to, t)
}

// Save snapshots in order, replacing the previous file only after a full write.
func saveTabs(dir string, data []byte) error {
	path := filepath.Join(dir, "tabs.json")
	tmp, err := os.CreateTemp(dir, "tabs-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
