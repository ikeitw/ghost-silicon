package envblock

import (
	"runtime"
	"slices"
	"testing"
)

func TestOverridesAndRemoval(t *testing.T) {
	t.Setenv("GS_TEST_ENV", "original")
	b := New().Set("GS_TEST_ENV", "first=second")
	first := b.Build()
	if !slices.Contains(first, "GS_TEST_ENV=first=second") || slices.Contains(first, "GS_TEST_ENV=original") {
		t.Fatal("override failed")
	}
	name := "GS_TEST_ENV"
	if runtime.GOOS == "windows" {
		name = "gs_test_env"
	}
	if slices.Contains(b.Remove(name).Build(), "GS_TEST_ENV=first=second") {
		t.Fatal("removal failed")
	}
	if !slices.Contains(b.Set(name, "again").Build(), name+"=again") {
		t.Fatal("re-add failed")
	}
	if !slices.Equal(New().SetProfileEnv("profile", "session", "pipe").Build(), New().SetSession("session", "profile", "pipe").Build()) {
		t.Fatal("inconsistent session metadata")
	}
}
