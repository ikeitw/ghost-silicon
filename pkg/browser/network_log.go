//go:build windows

package browser

import "time"

const netLogCap = 300

// NetEntry records one HTTP request that passed through the blocker.
type NetEntry struct {
	TS      time.Time `json:"ts"`
	Host    string    `json:"host"`
	URL     string    `json:"url"`
	Blocked bool      `json:"blocked"`
}

// NetworkLog is a thread-safe fixed-capacity ring buffer of recent requests.
type NetworkLog struct{ *eventLog[NetEntry] }

func newNetworkLog() *NetworkLog {
	return &NetworkLog{newEventLog[NetEntry](netLogCap)}
}

func (l *NetworkLog) record(host, url string, blocked bool) {
	l.add(NetEntry{TS: time.Now(), Host: host, URL: url, Blocked: blocked})
}
