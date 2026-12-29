package browser

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lxn/win"
)

type tabCommand struct {
	action string
	id     int
	value  string
	step   int
}

// Only combine adjacent relative switches. A close, move, absolute selection
// or address command must observe the selection reached before it.
func (p *WebViewPanel) appendCommand(cmd tabCommand) {
	switch cmd.action {
	case "next":
		cmd.step = 1
	case "previous":
		cmd.step = -1
	}
	if cmd.step != 0 {
		cmd.action = "step"
		if n := len(p.pending); n > 0 && p.pending[n-1].action == "step" {
			p.pending[n-1].step += cmd.step
			return
		}
	}
	p.pending = append(p.pending, cmd)
}

// WebView2 pumps a nested message loop while creating a controller. Return
// from its event handler before opening a page, then drain commands in order.
func (p *WebViewPanel) queueCommand(action string, id int, value string) {
	p.mainWindow.Synchronize(func() {
		if p.shuttingDown || p.closePending {
			return
		}
		p.appendCommand(tabCommand{action: action, id: id, value: value})
		if p.busy {
			return
		}
		if action == "next" || action == "previous" {
			// A fixed window bounds latency even while the shortcut is held.
			if p.switchTimer == nil {
				var timer *time.Timer
				timer = time.AfterFunc(5*time.Millisecond, func() {
					p.mainWindow.Synchronize(func() {
						if p.switchTimer == timer {
							p.drainCommands()
						}
					})
				})
				p.switchTimer = timer
			}
			return
		}
		p.drainCommands()
	})
}

func (p *WebViewPanel) drainCommands() {
	if p.busy || p.shuttingDown || p.closePending {
		return
	}
	if p.switchTimer != nil {
		p.switchTimer.Stop()
		p.switchTimer = nil
	}
	p.busy = true
	defer p.finishCommands()
	for len(p.pending) > 0 && !p.shuttingDown && !p.closePending {
		cmd := p.pending[0]
		p.pending[0] = tabCommand{}
		p.pending = p.pending[1:]
		if cmd.action == "step" {
			n := len(p.tabs.Tabs)
			i := (p.tabs.index(p.tabs.Current) + cmd.step%n + n) % n
			p.command("select", p.tabs.Tabs[i].ID, "")
		} else {
			p.command(cmd.action, cmd.id, cmd.value)
		}
	}
}

func (p *WebViewPanel) finishCommands() {
	p.busy = false
	if p.closePending {
		win.PostMessage(p.wvHWND, win.WM_CLOSE, 0, 0)
	} else if len(p.pending) > 0 && !p.shuttingDown {
		p.mainWindow.Synchronize(p.drainCommands)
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
	case "number":
		if id == 9 {
			id = len(p.tabs.Tabs)
		}
		if id < 1 || id > len(p.tabs.Tabs) {
			return
		}
		err = p.activateTab(p.tabs.Tabs[id-1].ID, true)
	case "select":
		err = p.activateTab(id, true)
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
			err = p.activateTab(p.tabs.Tabs[next].ID, false)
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
	case "number", "select":
		if previousID == p.tabs.Current {
			return
		}
	case "navigate":
		p.renderTab(p.tabs.Tabs[p.tabs.index(id)])
	default:
		p.renderTabs(focusAddress)
	}
	p.scheduleSave()
}

func (p *WebViewPanel) activateTab(id int, publishSelection bool) error {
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
	// Queue toolbar work before synchronous native visibility and focus calls.
	// Startup and close send their own complete strip once ordering is final.
	if publishSelection {
		p.renderTab(p.tabs.Tabs[i])
	}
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
		raw = "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(page.internalHTML(p.ghostPageHTML(raw))))
	}
	page.navigatedAt = time.Now()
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
			page.navigatedAt = time.Now()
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
