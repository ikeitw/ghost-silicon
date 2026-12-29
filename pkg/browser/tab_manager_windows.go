package browser

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/lxn/win"
)

// WebView2 pumps a nested message loop while creating a controller. Return
// from its event handler before opening a page, then drain commands in order.
func (p *WebViewPanel) queueCommand(action string, id int, value string) {
	p.mainWindow.Synchronize(func() {
		if p.shuttingDown || p.closePending {
			return
		}
		p.pending = append(p.pending, func() { p.command(action, id, value) })
		if p.busy {
			return
		}
		p.busy = true
		defer p.finishCommands()
		for len(p.pending) > 0 && !p.shuttingDown && !p.closePending {
			next := p.pending[0]
			p.pending[0] = nil
			p.pending = p.pending[1:]
			next()
		}
	})
}

func (p *WebViewPanel) finishCommands() {
	p.busy = false
	if p.closePending {
		win.PostMessage(p.wvHWND, win.WM_CLOSE, 0, 0)
	}
}

func (p *WebViewPanel) command(action string, id int, value string) {
	if id == 0 {
		id = p.tabs.Current
	}
	var err error
	focusAddress := false
	previousID := p.tabs.Current
	switch action {
	case "new", "open", "background":
		raw := defaultHomeURL
		if action != "new" {
			raw = tabURL(value)
			if raw == "" {
				return
			}
		}
		// The message loop can deliver updates from the current page inside
		// newPage. Only publish the new tab once its controller is ready.
		var page *browserView
		page, err = p.newPage()
		if err != nil {
			break
		}
		previous := p.tabs.Current
		p.tabs.open(raw)
		p.pages[p.tabs.Current] = page
		if action == "background" {
			p.tabs.Current = previous
			p.backgroundPage(page)
		}
		p.navigatePageOn(page, raw)
		if action != "background" {
			focusAddress = raw == defaultHomeURL
			p.showPage(page, focusAddress)
		}
	case "next", "previous", "number":
		n := len(p.tabs.Tabs)
		i := p.tabs.index(p.tabs.Current)
		switch action {
		case "next":
			i = (i + 1) % n
		case "previous":
			i = (i + n - 1) % n
		case "number":
			i = id - 1
			if id == 9 {
				i = n - 1
			}
			if i < 0 || i >= n {
				return
			}
		}
		err = p.activateTab(p.tabs.Tabs[i].ID)
	case "select":
		err = p.activateTab(id)
	case "close":
		i := p.tabs.index(id)
		if i < 0 {
			return
		}
		if len(p.tabs.Tabs) == 1 {
			p.closePending = true
			return
		}
		if p.tabs.Current == id {
			next := i + 1
			if next == len(p.tabs.Tabs) {
				next = i - 1
			}
			err = p.activateTab(p.tabs.Tabs[next].ID)
		}
		if err == nil {
			p.tabs.remove(id)
			if page := p.pages[id]; page != nil {
				delete(p.pages, id)
				page.Destroy()
			}
		}
	case "move":
		if to, e := strconv.Atoi(value); e == nil {
			p.tabs.move(id, to)
		}
	case "navigate":
		raw := tabURL(value)
		if raw == "" || p.tabs.Current != id {
			p.renderTabs(false)
			return
		}
		p.tabs.update(id, raw, "")
		p.navigatePageOn(p.wv, raw)
		p.wv.engine.Focus()
	case "back":
		p.GoBack()
		return
	case "forward":
		p.GoForward()
		return
	case "devtools":
		p.EmbedDevToolsToggle()
		return
	case "reload":
		p.Reload()
		return
	case "address":
		p.toolbarWv.engine.Focus()
		p.toolbarWv.Eval("window._tbFocus?.()")
		return
	case "bookmark":
		p.toolbarWv.Eval("window._bmToggle?.()")
		return
	default:
		return
	}
	if err != nil {
		p.log.Warn("tab command failed", "action", action, "error", err.Error())
		p.renderTabs(false)
		return
	}
	switch action {
	case "next", "previous", "number", "select":
		if previousID == p.tabs.Current {
			return
		}
		p.renderTab(p.tabs.Tabs[p.tabs.index(p.tabs.Current)])
	case "navigate":
		p.renderTab(p.tabs.Tabs[p.tabs.index(id)])
	default:
		p.renderTabs(focusAddress)
	}
	p.scheduleSave()
}

func (p *WebViewPanel) activateTab(id int) error {
	i := p.tabs.index(id)
	if i < 0 {
		return nil
	}
	page := p.pages[id]
	if page != nil && page == p.wv {
		page.engine.Focus()
		return nil
	}
	if page == nil {
		var err error
		page, err = p.newPage()
		if err != nil {
			return err
		}
		p.pages[id] = page
		p.navigatePageOn(page, p.tabs.Tabs[i].URL)
	}
	p.tabs.Current = id
	p.showPage(page, false)
	return nil
}

func (p *WebViewPanel) showPage(page *browserView, focusAddress bool) {
	previous := p.wv
	p.wv = page
	if page.idle != nil {
		page.idle.Stop()
		page.idle = nil
		page.setLowMemory(false)
	}
	// Size the incoming view while the outgoing page still covers the host.
	// Avoid a blank parent repaint between the two native child windows.
	p.layoutViews(false)
	_ = page.engine.Show()
	win.ShowWindow(page.child, win.SW_SHOWNA)
	if previous != nil && previous != page {
		if p.hasTools(previous) {
			win.ShowWindow(previous.devTools, win.SW_HIDE)
		}
		p.backgroundPage(previous)
	}
	p.openRequestedTools()
	if focusAddress {
		p.toolbarWv.engine.Focus()
	} else {
		page.engine.Focus()
	}
}

func (p *WebViewPanel) navigatePageOn(page *browserView, raw string) {
	if strings.HasPrefix(raw, "ghost://") {
		raw = "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(p.ghostPageHTML(raw)))
	}
	page.Navigate(raw)
}

func (p *WebViewPanel) pageChanged(page *browserView, raw, title string) {
	if page.closed || p.shuttingDown {
		return
	}
	raw = tabURL(raw)
	if raw == "" {
		return
	}
	for id, view := range p.pages {
		if view != page {
			continue
		}
		i := p.tabs.index(id)
		if i < 0 {
			return
		}
		previous := p.tabs.Tabs[i]
		if !p.tabs.update(id, raw, title) {
			return
		}
		if previous.URL != raw {
			p.auditLog.record("navigate", raw)
			if p.wv == page && p.OnURLChange != nil {
				p.OnURLChange(raw)
			}
		}
		p.renderTab(p.tabs.Tabs[i])
		p.scheduleSave()
		return
	}
}

func (p *WebViewPanel) renderTabs(focus bool) {
	data, err := json.Marshal(p.tabs)
	if err != nil || p.shuttingDown {
		return
	}
	p.toolbarWv.Eval(fmt.Sprintf("window._tbRender?.(%s,%t)", data, focus))
	p.setWindowTitle(p.tabs.Tabs[p.tabs.index(p.tabs.Current)].Title)
}

// Selection and navigation leave the strip order intact. Avoid encoding and
// reconciling every other tab when one document changes its title.
func (p *WebViewPanel) renderTab(tab tabEntry) {
	data, err := json.Marshal(tab)
	if err != nil || p.shuttingDown {
		return
	}
	active := tab.ID == p.tabs.Current
	p.toolbarWv.Eval(fmt.Sprintf("window._tbUpdate?.(%s,%t)", data, active))
	if active {
		p.setWindowTitle(tab.Title)
	}
}

func (p *WebViewPanel) setWindowTitle(title string) {
	p.toolbarWv.SetTitle(title + " — Ghost-Silicon")
	if p.OnTitleChange != nil {
		p.OnTitleChange(title)
	}
}
