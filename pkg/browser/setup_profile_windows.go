package browser

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"ghost-silicon/pkg/identity"
)

// ── result builder ────────────────────────────────────────────────────────────

// buildResult converts a wizard choice into a SetupResult, creating or loading
// the browser profile as needed.
func (sw *setupWin) buildResult(ch *wizardChoice) (*SetupResult, error) {
	store := sw.profiles

	if ch.IsResume && store != nil {
		// ── Resume existing profile ───────────────────────────────────────
		bp, err := store.Load(ch.ProfileID)
		if err != nil {
			return nil, fmt.Errorf("load browser profile: %w", err)
		}
		ident, err := store.LoadIdentity(ch.ProfileID)
		if err != nil {
			// Fall back to a template if no identity was saved yet.
			ident = identity.Windows11DesktopTemplate()
		}
		if err := store.EnsureDir(ch.ProfileID); err != nil {
			return nil, err
		}
		store.Touch(ch.ProfileID, "")
		return &SetupResult{
			Profile:           ident,
			SearchEngineURL:   bp.SearchEngineURL,
			BrowserProfileID:  bp.ID,
			BrowserProfileDir: store.Dir(bp.ID),
		}, nil
	}

	// ── New profile ───────────────────────────────────────────────────────
	result := buildIdentityResult(ch)

	if store != nil {
		name := strings.TrimSpace(ch.ProfileName)
		if name == "" {
			name = "My Profile"
		}
		bp, err := store.Create(name, result.SearchEngineURL)
		if err != nil {
			return nil, fmt.Errorf("create browser profile: %w", err)
		}
		_ = store.SaveIdentity(bp.ID, result.Profile)
		result.BrowserProfileID = bp.ID
		result.BrowserProfileDir = store.Dir(bp.ID)
	}
	return result, nil
}

// buildIdentityResult builds a SetupResult from the identity-wizard fields.
func buildIdentityResult(ch *wizardChoice) *SetupResult {
	now := time.Now().UTC()

	osIdx := clampIdx(ch.OSPreset, len(wizardOSPresets))
	os := wizardOSPresets[osIdx]

	brIdx := clampIdx(ch.BrowserPreset, len(wizardBrowserPresets))
	br := wizardBrowserPresets[brIdx]

	// Pick UA and AppVersion matching the chosen OS platform.
	ua, av := uaForPlatform(br, os.Platform)

	lang := ch.Language
	if lang == "" {
		lang = "en-US"
	}
	tz := ch.Timezone
	if tz == "" {
		tz = "America/New_York"
	}
	searchURL := ch.SearchEngineURL
	if searchURL == "" {
		searchURL = br.DefaultSearch
	}

	gpuIdx := clampIdx(ch.GPUPreset, len(wizardGPUPresets))
	gpu := wizardGPUPresets[gpuIdx]

	p := &identity.Profile{
		ID:            uuid.New().String(),
		Name:          "custom-session",
		SchemaVersion: identity.CurrentSchemaVersion,
		CreatedAt:     now,
		UpdatedAt:     now,

		Hardware: identity.HardwareProfile{
			Platform:    os.Platform,
			CPUCores:    os.CPUCores,
			RAMMb:       os.RAMMb,
			GPUVendor:   gpu.Vendor,
			GPURenderer: gpu.Renderer,
		},
		Browser: identity.BrowserProfile{
			UserAgent:     ua,
			AppVersion:    av,
			Vendor:        br.Vendor,
			Product:       "Gecko",
			ProductSub:    br.ProductSub,
			Languages:     languageList(lang),
			CookieEnabled: true,
		},
		Screen: identity.ScreenProfile{
			Width:            os.Width,
			Height:           os.Height,
			AvailWidth:       os.Width,
			AvailHeight:      os.Height - 40,
			ColorDepth:       24,
			PixelDepth:       24,
			DevicePixelRatio: 1.0,
			Orientation:      identity.OrientationLandscapePrimary,
		},
		Network: identity.NetworkProfile{Timezone: tz},
		Storage: identity.StoragePolicy{
			EnableCookies:        true,
			EnableLocalStorage:   true,
			EnableSessionStorage: true,
			EnableIndexedDB:      true,
			EnableCacheStorage:   true,
			EnableServiceWorker:  true,
		},
		Permissions: identity.PermissionsPolicy{
			Geolocation:    identity.PermissionDeny,
			Notifications:  identity.PermissionDeny,
			Microphone:     identity.PermissionDeny,
			Camera:         identity.PermissionDeny,
			Clipboard:      identity.PermissionPrompt,
			FullScreen:     identity.PermissionPrompt,
			PaymentHandler: identity.PermissionDeny,
			MIDI:           identity.PermissionDeny,
			USB:            identity.PermissionDeny,
			Bluetooth:      identity.PermissionDeny,
		},
	}

	return &SetupResult{Profile: p, SearchEngineURL: searchURL}
}

// uaForPlatform picks the OS-appropriate UA and AppVersion from a browser preset.
func uaForPlatform(br setupBrowserPreset, platform string) (ua, av string) {
	switch platform {
	case "MacIntel":
		return br.UAMac, br.AppVerMac
	case "Linux x86_64":
		return br.UALinux, br.AppVerLinux
	default:
		return br.UAWindows, br.AppVerWindows
	}
}

func clampIdx(v, n int) int {
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

func languageList(primary string) []string {
	base := strings.SplitN(primary, "-", 2)[0]
	if base == primary {
		return []string{primary}
	}
	return []string{primary, base}
}
