package browser

import (
	"encoding/json"
	"time"
)

func (p *WebViewPanel) scheduleSave() {
	if p.userDataDir == "" {
		return
	}
	if p.saver != nil {
		p.saver.Stop()
	}
	p.saver = time.AfterFunc(150*time.Millisecond, func() {
		p.mainWindow.Synchronize(func() {
			if !p.shuttingDown {
				p.flushTabs()
			}
		})
	})
}

func (p *WebViewPanel) flushTabs() {
	if p.userDataDir == "" {
		return
	}
	data, err := json.Marshal(p.tabs)
	if err == nil {
		err = saveTabs(p.userDataDir, data)
	}
	if err != nil {
		p.log.Warn("save tabs", "error", err.Error())
	}
}

func (p *WebViewPanel) shutdownTabs() {
	p.shuttingDown = true
	if p.rotationTimer != nil {
		p.rotationTimer.Stop()
	}
	if p.saver != nil {
		p.saver.Stop()
	}
	p.flushTabs()
	for _, page := range p.pages {
		page.Destroy()
	}
}
