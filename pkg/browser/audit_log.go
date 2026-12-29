//go:build windows

package browser

import "time"

const auditLogCap = 500

// AuditEntry records a browser-level event.
type AuditEntry struct {
	TS     time.Time `json:"ts"`
	Type   string    `json:"type"`
	Detail string    `json:"detail"`
}

// AuditLog is a thread-safe fixed-capacity ring buffer of browser events.
type AuditLog struct{ *eventLog[AuditEntry] }

func newAuditLog() *AuditLog {
	return &AuditLog{newEventLog[AuditEntry](auditLogCap)}
}

func (l *AuditLog) record(eventType, detail string) {
	l.add(AuditEntry{TS: time.Now(), Type: eventType, Detail: detail})
}
