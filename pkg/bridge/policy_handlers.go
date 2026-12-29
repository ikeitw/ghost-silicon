package bridge

import (
	"context"

	"ghost-silicon/internal/ipc/messages"
	"ghost-silicon/internal/telemetry/audit"
	"ghost-silicon/pkg/identity"
)

// ── storage handler ──────────────────────────────────────────────────────────

func (b *Bridge) handleGetStoragePolicy(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodStorageGetPolicy)
	sp := &profile.Storage
	return &messages.StoragePolicyResponse{
		EnableCookies:        sp.EnableCookies,
		EnableLocalStorage:   sp.EnableLocalStorage,
		EnableSessionStorage: sp.EnableSessionStorage,
		EnableIndexedDB:      sp.EnableIndexedDB,
		EnableCacheStorage:   sp.EnableCacheStorage,
		EnableServiceWorker:  sp.EnableServiceWorker,
		MaxCookieJarMB:       sp.MaxCookieJarMB,
		MaxStorageMB:         sp.MaxStorageMB,
	}, nil
}

// ── permissions handler ──────────────────────────────────────────────────────

func (b *Bridge) handleGetPermissionState(_ context.Context, req messages.PermissionQueryRequest) (any, error) {
	profile := b.requestProfile(messages.MethodPermissionsGetState)
	state := permissionState(profile, req.Permission)
	b.auditor.Log(audit.Event{
		Type:      audit.EventPermissionGrant,
		SessionID: b.sessionID,
		ProfileID: profile.ID,
		Actor:     "bridge",
		Target:    req.Permission,
		Outcome:   state,
	})
	return &messages.PermissionStateResponse{State: state}, nil
}

func permissionState(profile *identity.Profile, name string) string {
	p := &profile.Permissions
	switch name {
	case "geolocation":
		return string(p.Geolocation)
	case "notifications":
		return string(p.Notifications)
	case "microphone":
		return string(p.Microphone)
	case "camera":
		return string(p.Camera)
	case "clipboard":
		return string(p.Clipboard)
	case "full_screen":
		return string(p.FullScreen)
	case "payment_handler":
		return string(p.PaymentHandler)
	case "midi":
		return string(p.MIDI)
	case "usb":
		return string(p.USB)
	case "bluetooth":
		return string(p.Bluetooth)
	default:
		return string(identity.PermissionDeny) // deny unknown permissions
	}
}
