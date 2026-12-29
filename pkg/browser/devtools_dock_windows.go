package browser

import (
	"reflect"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/win"
)

func (p *WebViewPanel) hasTools(v *browserView) bool {
	return v != nil && v.devTools != 0 && win.GetParent(v.devTools) == p.wvHWND
}

// Only consider windows belonging to this WebView2 browser process.
func toolsWindows(pid uint32) map[win.HWND]bool {
	out := make(map[win.HWND]bool)
	seen := make(map[win.HWND]bool)
	for h := win.GetWindow(win.GetDesktopWindow(), win.GW_CHILD); h != 0 && !seen[h]; h = win.GetWindow(h, win.GW_HWNDNEXT) {
		seen[h] = true
		var owner uint32
		win.GetWindowThreadProcessId(h, &owner)
		if owner == pid {
			out[h] = true
		}
	}
	return out
}

func (p *WebViewPanel) EmbedDevToolsToggle() {
	v := p.wv
	if v == nil || v.closed {
		return
	}
	if !p.hasTools(v) {
		v.devTools = 0
	}
	v.toolsOpen = !v.toolsOpen
	if !v.toolsOpen {
		if v.devTools != 0 {
			win.ShowWindow(v.devTools, win.SW_HIDE)
			p.layout()
		}
		return
	}
	if v.devTools != 0 {
		p.layout()
		return
	}
	p.openRequestedTools()
}

// Serialize window discovery, but keep the desired visibility on each tab.
// Switching back to a queued tab must resume its request without toggling it.
func (p *WebViewPanel) openRequestedTools() {
	v := p.wv
	if p.shuttingDown || p.devToolsPending != nil || v == nil || v.closed || !v.toolsOpen || v.devTools != 0 {
		return
	}
	v.toolsOpen = false // Leave a failed request retryable.
	core := coreView(v.engine)
	if core == nil {
		return
	}
	var pid uint32
	table := reflect.ValueOf(v.engine).Elem().FieldByName("webview").Elem().FieldByName("vtbl").Elem()
	getPID := table.FieldByName("GetBrowserProcessID")
	if getPID.Kind() != reflect.Uintptr || getPID.Uint() == 0 {
		return
	}
	syscall.SyscallN(uintptr(getPID.Uint()), uintptr(core), uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return
	}
	before := toolsWindows(pid)
	v.toolsOpen = true
	p.devToolsPending = v
	openDevToolsWindow(v.engine)
	go p.awaitAndEmbedDevTools(before, pid, v)
}

func (p *WebViewPanel) awaitAndEmbedDevTools(before map[win.HWND]bool, pid uint32, owner *browserView) {
	getText := syscall.NewLazyDLL("user32.dll").NewProc("GetWindowTextW")
	var devHWND win.HWND
	deadline := time.Now().Add(10 * time.Second)
	for devHWND == 0 && time.Now().Before(deadline) {
		for h := range toolsWindows(pid) {
			if before[h] {
				continue
			}
			var buf [256]uint16
			getText.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), 256)
			if strings.Contains(syscall.UTF16ToString(buf[:]), "DevTools") {
				devHWND = h
				break
			}
		}
		if devHWND == 0 {
			time.Sleep(80 * time.Millisecond)
		}
	}
	p.mainWindow.Synchronize(func() {
		p.devToolsPending = nil
		defer p.openRequestedTools()
		if devHWND == 0 || p.shuttingDown || owner.closed {
			owner.toolsOpen = false
			return
		}
		owner.devTools = devHWND
		win.ShowWindow(devHWND, win.SW_HIDE)

		// Convert from top-level to child window: add WS_CHILD, strip
		// WS_POPUP/WS_CAPTION/WS_THICKFRAME/WS_SYSMENU so there is no title bar.
		style := uint32(win.GetWindowLong(devHWND, win.GWL_STYLE))
		style = (style &^ uint32(win.WS_POPUP) &^ uint32(win.WS_CAPTION) &
			^uint32(win.WS_THICKFRAME) &^ uint32(win.WS_SYSMENU)) | uint32(win.WS_CHILD)
		win.SetWindowLong(devHWND, win.GWL_STYLE, int32(style))

		// Remove WS_EX_APPWINDOW so it no longer appears in the taskbar.
		const wsExAppWindow = 0x00040000
		exStyle := win.GetWindowLong(devHWND, win.GWL_EXSTYLE)
		win.SetWindowLong(devHWND, win.GWL_EXSTYLE, exStyle&^int32(wsExAppWindow))

		win.SetParent(devHWND, p.wvHWND)
		win.SetWindowPos(devHWND, 0, 0, 0, 0, 0,
			win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE|
				win.SWP_NOZORDER|win.SWP_NOACTIVATE)

		if !p.hasTools(owner) {
			win.ShowWindow(devHWND, win.SW_SHOWNA)
			owner.devTools = 0
			owner.toolsOpen = false
			return
		}
		if p.wv == owner {
			p.layout()
		}
		p.watchTools(owner, devHWND)
	})
}

// The docked window belongs to another process. Its own close button can
// destroy it without sending a resize message to the browser.
func (p *WebViewPanel) watchTools(owner *browserView, hwnd win.HWND) {
	time.AfterFunc(500*time.Millisecond, func() {
		p.mainWindow.Synchronize(func() {
			if p.shuttingDown || owner.closed || owner.devTools != hwnd {
				return
			}
			if p.hasTools(owner) {
				p.watchTools(owner, hwnd)
				return
			}
			owner.devTools = 0
			owner.toolsOpen = false
			if p.wv == owner {
				p.layout()
			}
		})
	})
}

// adjustDevToolsSplit divides the browser window into a left content area
// (WebView2) and a right DevTools panel, then shows DevTools.
func (p *WebViewPanel) adjustDevToolsSplit(winW, winH int) {
	if p.wv.devTools == 0 {
		return
	}
	dtW := winW * 2 / 5 // ~40% for DevTools, like Chrome's default
	if dtW < 320 {
		dtW = 320
	}
	if dtW > winW-200 {
		dtW = winW - 200
	}
	wvW := winW - dtW
	toolbarH := p.toolbarHeight()
	contentH := winH - toolbarH
	p.placePage(wvW, winH)
	win.MoveWindow(p.wv.devTools, int32(wvW), int32(toolbarH), int32(dtW), int32(contentH), true)
	win.ShowWindow(p.wv.devTools, win.SW_SHOWNA)
	win.SetWindowPos(p.wv.devTools, win.HWND_TOP, 0, 0, 0, 0,
		win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOACTIVATE)
}
