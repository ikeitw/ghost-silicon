package browser

import (
	"path/filepath"
	"testing"
)

func TestLatestTabSnapshotWinsOnShutdown(t *testing.T) {
	p := &WebViewPanel{userDataDir: t.TempDir(), tabs: restoreTabs(nil)}
	for i := 0; i < 100; i++ {
		p.tabs.open("https://example.test")
		p.enqueueTabs()
		p.tabs.Tabs[0].Title = "changed"
	}
	p.tabs.Current = 1
	p.tabs.Tabs[0].Title = "final"
	p.shutdownTabs()
	p.shutdownTabs()
	var saved tabState
	if err := readJSON(filepath.Join(p.userDataDir, "tabs.json"), &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Tabs) != 101 || saved.Current != 1 || saved.Tabs[0].Title != "final" {
		t.Fatalf("stale snapshot with %d entries and selection %d", len(saved.Tabs), saved.Current)
	}
}
