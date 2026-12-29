package main

import (
	"testing"

	"ghost-silicon/pkg/storage"
)

func TestResolveProfile(t *testing.T) {
	store, err := storage.NewProfileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveProfile(store, "missing", false); err == nil {
		t.Fatal("empty store must require auto-generation")
	}
	created, err := resolveProfile(store, "", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{created.ID, "missing", ""} {
		got, err := resolveProfile(store, id, false)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != created.ID {
			t.Errorf("default %q selected %q, want %q", id, got.ID, created.ID)
		}
	}
}
