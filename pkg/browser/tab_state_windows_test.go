package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTabIdentityAndLateUpdates(t *testing.T) {
	s := restoreTabs(nil)
	s.open("https://example.test/")
	s.open("https://example.test/")
	s.move(3, 0)
	if s.Current != 3 || s.Tabs[0].ID != 3 {
		t.Fatalf("move: %+v", s)
	}
	s.update(2, "https://example.test/other", "Background")
	if s.Tabs[0].URL != "https://example.test/" || s.Tabs[0].Title != "example.test" {
		t.Fatal("background event changed active tab")
	}
	s.remove(1)
	if s.Current != 3 {
		t.Fatal("closing background selected another tab")
	}
	s.remove(3)
	if s.Current != 2 {
		t.Fatal("expected adjacent tab")
	}
	s.open(defaultHomeURL)
	if s.Current == 3 || s.update(3, "https://example.test/", "Stale") {
		t.Fatal("reused closed tab")
	}
	s.remove(s.Current)
	s.remove(s.Current)
	if s.Current != 2 || len(s.Tabs) != 1 {
		t.Fatal("lost last tab")
	}
}

func TestRestoreTabs(t *testing.T) {
	for _, data := range []string{"", "{", "null", `{"tabs":[]}`} {
		s := restoreTabs([]byte(data))
		if s.Current != 1 || s.Tabs[0].URL != defaultHomeURL {
			t.Errorf("restore %s: %+v", data, s)
		}
	}
	s := restoreTabs([]byte(`{"tabs":[{"id":7,"url":"ghost://history"},{"id":7,"url":"ghost://settings"},{"id":4,"url":"data:text/plain,x"},{"id":2,"url":"javascript:alert()"}],"current":99}`))
	if len(s.Tabs) != 3 || s.Current != 7 || s.Tabs[0].Title != "History" || s.Tabs[1].URL != defaultHomeURL || s.Tabs[2].URL != defaultHomeURL {
		t.Fatalf("restore: %+v", s)
	}
	dir := t.TempDir()
	for _, raw := range []string{"https://example.test/one", "https://example.test/two"} {
		s.open(raw)
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if err := saveTabs(dir, b); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "tabs.json"))
	if err != nil {
		t.Fatal(err)
	}
	restored := restoreTabs(data)
	if restored.Current != 9 || restored.Tabs[restored.index(9)].URL != "https://example.test/two" {
		t.Fatalf("stale snapshot: %+v", restored)
	}
}
