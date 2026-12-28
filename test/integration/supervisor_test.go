// test/integration/supervisor_test.go
package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"ghost-silicon/internal/app/bootstrap"
	"ghost-silicon/internal/app/supervisor"
	"ghost-silicon/internal/config/defaults"
	"ghost-silicon/internal/telemetry/audit"
	"ghost-silicon/pkg/storage"
)

func TestSupervisor_InitWithAutoGenerate(t *testing.T) {
	dir := t.TempDir()
	cfg := defaults.Config()
	cfg.App.DataDir = dir
	cfg.Identity.ProfileDir = dir + "/profiles"
	cfg.Storage.BaseDir = dir + "/sessions"
	cfg.Engine.Executable = "mock"
	cfg.Identity.AutoGenerate = true

	var trail bytes.Buffer
	app, err := bootstrap.Run(bootstrap.Options{OverrideConfig: cfg, Auditor: audit.New(&trail)})
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	profileStore, err := storage.NewProfileStore(cfg.Identity.ProfileDir)
	if err != nil {
		t.Fatalf("profile store: %v", err)
	}

	sup := supervisor.New(cfg, app.Log, app.Auditor, profileStore)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sup.Init(ctx); err != nil {
		t.Fatalf("supervisor Init: %v", err)
	}

	if sup.Profile() == nil {
		t.Fatal("expected a profile after Init")
	}
	if sup.SessionID() == "" {
		t.Fatal("expected a non-empty session ID after Init")
	}

	records := json.NewDecoder(&trail)
	for _, kind := range []audit.EventType{audit.EventProfileLoaded, audit.EventSessionStarted} {
		var event audit.Event
		if err := records.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if event.Type != kind || event.Attributes["profile_id"] != sup.Profile().ID {
			t.Errorf("expected %s with profile ID, got %+v", kind, event)
		}
		if kind == audit.EventSessionStarted && event.Attributes["session_id"] != sup.SessionID() {
			t.Errorf("wrong session ID in %+v", event)
		}
	}
}

func TestSupervisor_ProfilePersisted(t *testing.T) {
	dir := t.TempDir()
	cfg := defaults.Config()
	cfg.App.DataDir = dir
	cfg.Identity.ProfileDir = dir + "/profiles"
	cfg.Storage.BaseDir = dir + "/sessions"
	cfg.Engine.Executable = "mock"
	cfg.Identity.AutoGenerate = true

	app, err := bootstrap.Run(bootstrap.Options{OverrideConfig: cfg})
	if err != nil {
		t.Fatal(err)
	}
	profileStore, err := storage.NewProfileStore(cfg.Identity.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	sup := supervisor.New(cfg, app.Log, app.Auditor, profileStore)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sup.Init(ctx); err != nil {
		t.Fatal(err)
	}
	profileID := sup.Profile().ID

	// Re-open the store and verify the profile was saved.
	store2, err := storage.NewProfileStore(cfg.Identity.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	if !store2.Exists(profileID) {
		t.Errorf("auto-generated profile %q was not persisted to disk", profileID)
	}
}
