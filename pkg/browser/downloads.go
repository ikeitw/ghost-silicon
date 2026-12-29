//go:build windows

package browser

import (
	"fmt"
	"sync"
	"time"
)

// DownloadState classifies a download's lifecycle.
type DownloadState int

const (
	DownloadInProgress DownloadState = iota
	DownloadComplete
	DownloadFailed
	DownloadCancelled
)

type DownloadItem struct {
	ID          string
	URL         string
	Filename    string
	Destination string // full local path
	TotalBytes  int64
	RecvBytes   int64
	State       DownloadState
	StartedAt   time.Time
	FinishedAt  time.Time
	Error       error
}

// DownloadManager tracks all downloads for the current session.
// All exported methods are safe for concurrent use.
type DownloadManager struct {
	mu    sync.RWMutex
	items []*DownloadItem
	seqID int

	// onChange is set by WebViewPanel to push updated JSON to the HTML shelf.
	onChange func()
}

func NewDownloadManager() *DownloadManager {
	return &DownloadManager{}
}

// Start registers a new in-progress download and returns its ID.
func (m *DownloadManager) Start(url, filename, dest string, total int64) string {
	m.mu.Lock()
	m.seqID++
	id := fmt.Sprintf("dl-%d", m.seqID)
	item := &DownloadItem{
		ID:          id,
		URL:         url,
		Filename:    filename,
		Destination: dest,
		TotalBytes:  total,
		State:       DownloadInProgress,
		StartedAt:   time.Now(),
	}
	m.items = append(m.items, item)
	m.mu.Unlock()
	m.notify()
	return id
}

// Update sets the received-bytes counter on an in-progress download.
func (m *DownloadManager) Update(id string, recv int64) {
	m.mu.Lock()
	for _, it := range m.items {
		if it.ID == id {
			it.RecvBytes = recv
			break
		}
	}
	m.mu.Unlock()
	m.notify()
}

// Finish marks a download as complete or failed.
func (m *DownloadManager) Finish(id string, err error) {
	m.mu.Lock()
	for _, it := range m.items {
		if it.ID == id {
			it.FinishedAt = time.Now()
			it.Error = err
			if err != nil {
				it.State = DownloadFailed
			} else {
				it.State = DownloadComplete
				it.RecvBytes = it.TotalBytes
			}
			break
		}
	}
	m.mu.Unlock()
	m.notify()
}

// Cancel marks a download as cancelled.
func (m *DownloadManager) Cancel(id string) {
	m.mu.Lock()
	for _, it := range m.items {
		if it.ID == id {
			it.State = DownloadCancelled
			break
		}
	}
	m.mu.Unlock()
	m.notify()
}

// All returns a snapshot of all download items, newest first.
func (m *DownloadManager) All() []*DownloadItem {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*DownloadItem, len(m.items))
	for i, it := range m.items {
		cp := *it
		out[len(m.items)-1-i] = &cp
	}
	return out
}

// ActiveCount returns the number of in-progress downloads.
func (m *DownloadManager) ActiveCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n := 0
	for _, it := range m.items {
		if it.State == DownloadInProgress {
			n++
		}
	}
	return n
}

func (m *DownloadManager) notify() {
	if m.onChange != nil {
		m.onChange()
	}
}
