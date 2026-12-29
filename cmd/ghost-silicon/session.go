package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"ghost-silicon/internal/app/bootstrap"
	"ghost-silicon/internal/config/schema"
	"ghost-silicon/internal/platform/windows/filesystem"
	"ghost-silicon/pkg/browser"
	"ghost-silicon/pkg/identity"
	"ghost-silicon/pkg/storage"
)

// A session is one process run. The browser data directory may belong
// to a named account that lasts across many sessions.
type session struct {
	id              string
	layout          *filesystem.SessionLayout
	store           *storage.ProfileStore
	profile         *identity.Profile
	userDataDir     string
	searchEngineURL string
}

// A nil session and nil error means the user dismissed the wizard.
func prepareSession(app *bootstrap.App, headless bool) (*session, error) {
	cfg, log := app.Config, app.Log

	if err := storage.Migrate(cfg.App.DataDir); err != nil {
		return nil, fmt.Errorf("storage migration: %w", err)
	}

	profileStore, err := storage.NewProfileStore(cfg.Identity.ProfileDir)
	if err != nil {
		return nil, fmt.Errorf("profile store: %w", err)
	}

	activeProfile, err := resolveProfile(
		profileStore,
		cfg.Identity.DefaultProfile,
		cfg.Identity.AutoGenerate,
	)
	if err != nil {
		return nil, fmt.Errorf("resolve profile: %w", err)
	}
	log.Info("active profile",
		"profile_id", activeProfile.ID,
		"profile_name", activeProfile.Name,
	)

	sessionID := newSessionID()
	layout, err := filesystem.CreateSessionLayout(cfg.Storage.BaseDir, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session layout: %w", err)
	}

	// Named accounts that persist tabs, history, bookmarks, and WebView2
	// session data (cookies, localStorage) across restarts.
	bpStore, err := browser.NewBrowserProfileStore(
		filepath.Join(cfg.App.DataDir, "browser-profiles"),
	)
	if err != nil {
		return nil, fmt.Errorf("browser profile store: %w", err)
	}

	// Always shown on launch so the user picks an identity before browsing.
	// Headless mode skips it and uses the stored profile.
	var searchEngineURL string
	userDataDir := layout.Root // fallback for headless mode
	if !headless {
		wizardResult, wizardErr := browser.RunSetupWizard(layout.Root, bpStore)
		if wizardErr != nil {
			return nil, fmt.Errorf("setup wizard: %w", wizardErr)
		}
		if wizardResult == nil {
			return nil, nil // user closed the wizard without launching
		}
		activeProfile = wizardResult.Profile
		searchEngineURL = wizardResult.SearchEngineURL
		if wizardResult.BrowserProfileDir != "" {
			userDataDir = wizardResult.BrowserProfileDir
		}
		log.Info("setup wizard completed",
			"profile_name", activeProfile.Name,
			"os", activeProfile.Hardware.Platform,
			"search_engine", searchEngineURL,
			"profile_dir", userDataDir,
		)
	}

	return &session{
		id:              sessionID,
		layout:          layout,
		store:           profileStore,
		profile:         activeProfile,
		userDataDir:     userDataDir,
		searchEngineURL: searchEngineURL,
	}, nil
}

// resolveProfile loads the default profile, the first available profile,
// or auto-generates one when AutoGenerate is true.
func resolveProfile(
	store *storage.ProfileStore,
	defaultID string,
	autoGenerate bool,
) (*identity.Profile, error) {
	if defaultID != "" {
		if p, err := store.Load(defaultID); err == nil {
			return p, nil
		}
	}
	if metas, err := store.List(); err == nil && len(metas) > 0 {
		return store.Load(metas[0].ID)
	}
	if autoGenerate {
		p := identity.Windows11DesktopTemplate()
		if saveErr := store.Save(p); saveErr != nil {
			fmt.Fprintf(os.Stderr,
				"warning: could not save auto-generated profile: %v\n", saveErr)
		}
		return p, nil
	}
	return nil, fmt.Errorf("no profiles found and auto_generate is disabled")
}

// rotationPolicy converts the YAML schema config to an identity.RotationPolicy.
// Returns nil when the trigger is "never" or empty so that no rotation state
// is created and no background goroutines are started.
func rotationPolicy(rc schema.RotationConfig) *identity.RotationPolicy {
	trigger := identity.RotationTrigger(rc.Trigger)
	if trigger == "" || trigger == identity.RotationNever {
		return nil
	}
	return &identity.RotationPolicy{
		Trigger:        trigger,
		Interval:       rc.Interval,
		MaxRequests:    rc.MaxRequests,
		TemplateSource: identity.TemplateName(rc.TemplateSource),
	}
}

// newSessionID returns a cryptographically random 16-byte hex session ID.
func newSessionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "session-fallback-0000000000000000"
	}
	return hex.EncodeToString(b)
}
