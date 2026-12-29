package browser

import (
	"path/filepath"
	"testing"
)

func TestBookmarkSnapshots(t *testing.T) {
	for _, path := range []string{"", filepath.Join(t.TempDir(), "nested", "bookmarks.json")} {
		s, err := NewBookmarkStore(path)
		if err != nil {
			t.Fatal(err)
		}
		item, err := s.Add("https://example.test", "before")
		if err != nil {
			t.Fatal(err)
		}
		snap := s.All()
		item.Title = "outside"
		s.ForURL(item.URL).Title = "outside"
		if s.All()[0].Title != "before" {
			t.Fatal("bookmark escaped store")
		}
		if err := s.UpdateTitle(item.ID, "after"); err != nil {
			t.Fatal(err)
		}
		if snap[0].Title != "before" {
			t.Fatal("snapshot changed")
		}
		if path != "" {
			s, err = NewBookmarkStore(path)
			if err != nil {
				t.Fatal(err)
			}
		}
		if s.All()[0].Title != "after" {
			t.Fatal("lost update")
		}
	}
}

func TestBookmarkRollbackOnFailure(t *testing.T) {
	s, _ := NewBookmarkStore("")
	b, _ := s.Add("https://example.test", "before")
	s.path = t.TempDir() // A directory cannot be replaced with a file.
	if _, err := s.Add("https://other.test", "other"); err == nil {
		t.Fatal("unexpected write success")
	}
	if s.UpdateTitle(b.ID, "after") == nil || s.Remove(b.ID) == nil {
		t.Fatal("expected write failure")
	}
	if items := s.All(); len(items) != 1 || items[0].Title != "before" {
		t.Fatal("failed writes changed the list")
	}
}
