package bridge

import (
	"context"

	"ghost-silicon/internal/ipc/messages"
	"ghost-silicon/internal/telemetry/audit"
	"ghost-silicon/internal/telemetry/logging"
)

// ── session / network handlers ───────────────────────────────────────────────

func (b *Bridge) handleGetSessionInfo(_ context.Context) (any, error) {
	return &messages.SessionInfoResponse{
		SessionID: b.sessionID,
		ProfileID: b.Profile().ID,
	}, nil
}

func (b *Bridge) handleGetNetworkProfile(_ context.Context) (any, error) {
	n := &b.Profile().Network
	return &messages.NetworkProfileResponse{
		Timezone:   n.Timezone,
		ProxyURL:   n.ProxyURL,
		DNSServers: n.DNSServers,
	}, nil
}

// ── renderer event handler ───────────────────────────────────────────────────

func (b *Bridge) handleRendererEvent(_ context.Context, ev messages.RendererEvent) (any, error) {
	b.log.Info("renderer event",
		"event_type", string(ev.Type),
		logging.FieldSessionID, ev.SessionID,
		logging.FieldURL, ev.URL,
	)
	b.auditor.Log(audit.Event{
		Type:      audit.EventType(ev.Type),
		SessionID: b.sessionID,
		ProfileID: b.Profile().ID,
		Actor:     "renderer",
		Target:    ev.URL,
		Outcome:   "ok",
		Message:   ev.Message,
	})
	return map[string]bool{"ok": true}, nil
}
