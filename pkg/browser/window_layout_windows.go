package browser

import (
	"syscall"

	"github.com/lxn/win"
)

func (p *WebViewPanel) subclassFrameless(hwnd win.HWND) {
	const (
		gwlpWndProc   = ^uintptr(3)
		wmSize        = uintptr(0x0005)
		wmNcCalcSize  = uintptr(0x0083)
		wmNcHitTest   = uintptr(0x0084)
		htClient      = uintptr(1)
		htLeft        = uintptr(10)
		htRight       = uintptr(11)
		htTop         = uintptr(12)
		htTopLeft     = uintptr(13)
		htTopRight    = uintptr(14)
		htBottom      = uintptr(15)
		htBottomLeft  = uintptr(16)
		htBottomRight = uintptr(17)
		resizeBorder  = int32(8)
	)

	user32 := syscall.NewLazyDLL("user32.dll")
	getWndLongPtr := user32.NewProc("GetWindowLongPtrW")
	setWndLongPtr := user32.NewProc("SetWindowLongPtrW")
	callWndProc := user32.NewProc("CallWindowProcW")

	origProc, _, _ := getWndLongPtr.Call(uintptr(hwnd), gwlpWndProc)

	cb := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		switch msg {
		case win.WM_CLOSE:
			// Embed pumps messages until the new controller is ready. Destroying
			// its parent inside that loop leaves a half-created controller.
			if p.busy {
				p.closePending = true
				return 0
			}
		case wmNcCalcSize:
			if wp != 0 {
				return 0
			}
		case wmNcHitTest:
			var wr win.RECT
			win.GetWindowRect(win.HWND(h), &wr)
			x := int32(int16(lp & 0xFFFF))
			y := int32(int16((lp >> 16) & 0xFFFF))
			cx := x - wr.Left
			cy := y - wr.Top
			w := wr.Right - wr.Left
			ht := wr.Bottom - wr.Top
			rb := resizeBorder
			switch {
			case cx < rb && cy < rb:
				return htTopLeft
			case cx >= w-rb && cy < rb:
				return htTopRight
			case cx < rb && cy >= ht-rb:
				return htBottomLeft
			case cx >= w-rb && cy >= ht-rb:
				return htBottomRight
			case cy < rb:
				return htTop
			case cy >= ht-rb:
				return htBottom
			case cx < rb:
				return htLeft
			case cx >= w-rb:
				return htRight
			default:
				return htClient
			}
		case wmSize:
			p.layout()
			return 0
		}
		r, _, _ := callWndProc.Call(origProc, h, msg, wp, lp)
		return r
	})

	p.wndProcCb = cb
	setWndLongPtr.Call(uintptr(hwnd), gwlpWndProc, cb)
}

func (p *WebViewPanel) ForceResize() { p.layout() }

func (p *WebViewPanel) toolbarHeight() int {
	dpi := win.GetDpiForWindow(p.wvHWND)
	if dpi == 0 {
		dpi = 96
	}
	return int((82*dpi + 48) / 96)
}

func (p *WebViewPanel) layout() { p.layoutViews(true) }

func (p *WebViewPanel) layoutViews(includeToolbar bool) {
	var r win.RECT
	if !win.GetClientRect(p.wvHWND, &r) || r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	if includeToolbar {
		// The WebView2 wrapper's internal rectangle type has these fields.
		bounds := struct{ Left, Top, Right, Bottom int32 }{Right: r.Right, Bottom: int32(p.toolbarHeight())}
		_ = p.toolbarWv.engine.GetController().PutBounds(bounds)
	}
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
	top := int32(p.toolbarHeight())
	bounds := win.RECT{Top: top, Right: int32(max(1, width)), Bottom: max(top+1, int32(height))}
	// A tab retains its child window and viewport while hidden. Reapplying
	// identical bounds on every switch forces native repaint and COM work.
	if p.wv.lastBounds == bounds {
		return
	}
	if win.MoveWindow(p.wv.child, 0, top, bounds.Right, bounds.Bottom-top, true) {
		p.wv.engine.Resize()
		p.wv.lastBounds = bounds
	}
}
