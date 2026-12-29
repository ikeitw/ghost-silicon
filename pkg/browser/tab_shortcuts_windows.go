package browser

import (
	"github.com/lxn/win"
)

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
