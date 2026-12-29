package browser

import (
	"encoding/json"
	"slices"
	"time"
)

func (p *WebViewPanel) scheduleSave() {
	if p.shuttingDown || p.userDataDir == "" {
		return
	}
	if p.saver != nil {
		p.saver.Stop()
	}
	// Ignore a callback already posted by a timer that lost the race with Stop.
	var timer *time.Timer
	timer = time.AfterFunc(150*time.Millisecond, func() {
		p.mainWindow.Synchronize(func() {
			if !p.shuttingDown && p.saver == timer {
				p.saver = nil
				p.enqueueTabs()
			}
		})
	})
	p.saver = timer
}

// The UI thread is the only sender. A slow disk can retain at most one
// pending snapshot in addition to the one already being written.
func (p *WebViewPanel) enqueueTabs() {
	if p.userDataDir == "" {
		return
	}
	if p.saveQueue == nil {
		p.saveQueue = make(chan tabState, 1)
		p.savesDone = make(chan struct{})
		go func() {
			defer close(p.savesDone)
			for state := range p.saveQueue {
				p.writeTabs(state)
			}
		}()
	}
	state := p.tabs
	state.Tabs = slices.Clone(state.Tabs)
	select {
	case <-p.saveQueue: // supersede an older pending snapshot
	default:
	}
	p.saveQueue <- state
}

func (p *WebViewPanel) writeTabs(state tabState) {
	data, err := json.Marshal(state)
	if err == nil {
		err = saveTabs(p.userDataDir, data)
	}
	if err != nil {
		p.log.Warn("save tabs", "error", err.Error())
	}
}

func (p *WebViewPanel) shutdownTabs() {
	if p.shuttingDown {
		return
	}
	p.shuttingDown = true
	if p.switchTimer != nil {
		p.switchTimer.Stop()
	}
	if p.rotationTimer != nil {
		p.rotationTimer.Stop()
	}
	if p.saver != nil {
		p.saver.Stop()
	}
	p.enqueueTabs()
	if p.saveQueue != nil {
		close(p.saveQueue)
		<-p.savesDone
	}
	for _, page := range p.pages {
		page.Destroy()
	}
}
