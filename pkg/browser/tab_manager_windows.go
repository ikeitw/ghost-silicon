package browser

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lxn/win"
)

//go:embed ui/toolbar.html
var toolbarHTML string

//go:embed ui/newtab.html
var newTabHTML string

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
	p.renderTabs(focusAddress)
	p.scheduleSave()
}

func (p *WebViewPanel) activateTab(id int) error {
	i := p.tabs.index(id)
	if i < 0 {
		return nil
	}
	page := p.pages[id]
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
	if p.wv != nil && p.wv != page {
		if p.hasTools(p.wv) {
			win.ShowWindow(p.wv.devTools, win.SW_HIDE)
		}
		p.backgroundPage(p.wv)
	}
	p.wv = page
	if page.idle != nil {
		page.idle.Stop()
		page.idle = nil
		page.setLowMemory(false)
	}
	p.layout()
	win.ShowWindow(page.child, win.SW_SHOWNA)
	_ = page.engine.Show()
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
		p.renderTabs(false)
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
	title := p.tabs.Tabs[p.tabs.index(p.tabs.Current)].Title
	p.toolbarWv.SetTitle(title + " — Ghost-Silicon")
	if p.OnTitleChange != nil {
		p.OnTitleChange(title)
	}
}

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
	if p.saver != nil {
		p.saver.Stop()
	}
	p.flushTabs()
	for _, page := range p.pages {
		page.Destroy()
	}
}

func (p *WebViewPanel) toolbarHeight() int {
	dpi := win.GetDpiForWindow(p.wvHWND)
	if dpi == 0 {
		dpi = 96
	}
	return int((82*dpi + 48) / 96)
}

func (p *WebViewPanel) layout() {
	var r win.RECT
	if !win.GetClientRect(p.wvHWND, &r) || r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	// The WebView2 wrapper's internal rectangle type has these fields.
	bounds := struct{ Left, Top, Right, Bottom int32 }{Right: r.Right, Bottom: int32(p.toolbarHeight())}
	_ = p.toolbarWv.engine.GetController().PutBounds(bounds)
	if p.hasTools(p.wv) && p.wv.toolsOpen {
		p.adjustDevToolsSplit(int(r.Right), int(r.Bottom))
	} else {
		p.placePage(int(r.Right), int(r.Bottom))
	}
}

func (p *WebViewPanel) placePage(width, height int) {
	if p.wv == nil {
		return
	}
	top := p.toolbarHeight()
	win.MoveWindow(p.wv.child, 0, int32(top), int32(max(1, width)), int32(max(1, height-top)), true)
	p.wv.engine.Resize()
}

func (p *WebViewPanel) installShortcuts(v *browserView) {
	v.engine.AcceleratorKeyCallback = func(key uint) bool {
		if v.closed || (v != p.toolbarWv && v != p.wv) {
			return false
		}
		action, id := tabShortcut(key, win.GetKeyState(win.VK_CONTROL) < 0,
			win.GetKeyState(win.VK_SHIFT) < 0, win.GetKeyState(win.VK_MENU) < 0)
		if action == "" {
			return false
		}
		p.queueCommand(action, id, "")
		return true
	}
}

// Handle shortcuts in both controllers so reload and history always target
// the active page, even when the address bar has keyboard focus.
func tabShortcut(key uint, ctrl, shift, alt bool) (string, int) {
	if alt {
		if !ctrl && !shift {
			switch key {
			case win.VK_LEFT:
				return "back", 0
			case win.VK_RIGHT:
				return "forward", 0
			}
		}
		return "", 0
	}
	if key == win.VK_F12 || (ctrl && shift && key == 'I') {
		return "devtools", 0
	}
	if key == win.VK_F5 {
		return "reload", 0
	}
	if !ctrl {
		return "", 0
	}
	switch key {
	case 'T':
		return "new", 0
	case 'W':
		return "close", 0
	case 'L':
		return "address", 0
	case 'D':
		return "bookmark", 0
	case 'R':
		return "reload", 0
	case win.VK_TAB:
		if shift {
			return "previous", 0
		}
		return "next", 0
	case win.VK_PRIOR:
		return "previous", 0
	case win.VK_NEXT:
		return "next", 0
	}
	if key >= '1' && key <= '9' {
		return "number", int(key - '0')
	}
	return "", 0
}
