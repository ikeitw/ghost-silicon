package browser

import (
	"path/filepath"
	"testing"
)

func TestProfileDirectoryIdentity(t *testing.T) {
	store, err := NewBrowserProfileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p, err := store.Create("test", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", "nested/name", "bad"} {
		if store.Dir(id) != "" {
			t.Errorf("accepted invalid ID %q", id)
		}
	}
	if store.Delete("") == nil {
		t.Fatal("empty ID must not delete all profiles")
	}
	if err := store.Rename(p.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	store.Touch(p.ID, "engine")
	got, err := store.Load(p.ID)
	if err != nil || got.Name != "renamed" || got.SearchEngineURL != "engine" {
		t.Fatalf("profile update: %+v %v", got, err)
	}
	if err := writeJSON(filepath.Join(store.Dir(p.ID), "profile.json"), BrowserProfile{ID: "wrong"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(p.ID); err == nil {
		t.Fatal("accepted inconsistent metadata")
	}
	if list, err := store.List(); err != nil || len(list) != 0 {
		t.Fatal("invalid profile visible in wizard")
	}
}
