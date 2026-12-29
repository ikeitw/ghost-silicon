package browser

import (
	"encoding/json"
	"unsafe"

	"github.com/lxn/win"
)

func (p *WebViewPanel) bindToolbar() {
	wvHWND := p.wvHWND
	p.installShortcuts(p.toolbarWv)
	const swMaximize = 3
	p.toolbarWv.Bind("__tbMinimize", func() {
		win.PostMessage(wvHWND, win.WM_SYSCOMMAND, win.SC_MINIMIZE, 0)
	})
	p.toolbarWv.Bind("__tbMaximize", func() {
		var wp win.WINDOWPLACEMENT
		wp.Length = uint32(unsafe.Sizeof(wp))
		win.GetWindowPlacement(wvHWND, &wp)
		if wp.ShowCmd == swMaximize {
			win.PostMessage(wvHWND, win.WM_SYSCOMMAND, win.SC_RESTORE, 0)
		} else {
			win.PostMessage(wvHWND, win.WM_SYSCOMMAND, win.SC_MAXIMIZE, 0)
		}
	})
	p.toolbarWv.Bind("__tbClose", func() {
		win.PostMessage(wvHWND, win.WM_CLOSE, 0, 0)
	})
	p.toolbarWv.Bind("__tbStartDrag", func() {
		var pt win.POINT
		win.GetCursorPos(&pt)
		lp := uintptr(pt.Y)<<16 | uintptr(uint16(pt.X))
		win.ReleaseCapture()
		win.PostMessage(wvHWND, win.WM_NCLBUTTONDOWN, win.HTCAPTION, lp)
	})
	p.toolbarWv.Bind("__tbIsMaximized", func() bool {
		var wp win.WINDOWPLACEMENT
		wp.Length = uint32(unsafe.Sizeof(wp))
		win.GetWindowPlacement(wvHWND, &wp)
		return wp.ShowCmd == swMaximize
	})
	p.toolbarWv.Bind("__tbStartResize", func(ht int) {
		var pt win.POINT
		win.GetCursorPos(&pt)
		lp := uintptr(pt.Y)<<16 | uintptr(uint16(pt.X))
		win.ReleaseCapture()
		win.PostMessage(wvHWND, win.WM_NCLBUTTONDOWN, uintptr(ht), lp)
	})
	p.toolbarWv.Bind("__tbAddBookmark", func(url, title string) {
		_, _ = p.bookmarks.Add(url, title)
	})
	p.toolbarWv.Bind("__tbRemoveBookmark", func(url string) {
		_ = p.bookmarks.RemoveByURL(url)
	})
	p.toolbarWv.Bind("__tbGetBookmarks", func() string {
		data, _ := json.Marshal(p.bookmarks.All())
		return string(data)
	})
	p.toolbarWv.Bind("__tbIsBookmarked", func(url string) bool {
		return p.bookmarks.Has(url)
	})
	p.toolbarWv.Bind("__tbGetBlockedCount", func() int64 {
		return p.blocker.BlockedCount()
	})
	p.toolbarWv.Bind("__tbOpenDevTools", func() {
		p.mainWindow.Synchronize(func() { p.EmbedDevToolsToggle() })
	})
	p.toolbarWv.Bind("__tbToggleDownloads", func() {
		p.mainWindow.Synchronize(func() {
			p.wv.Eval("if(typeof _gsDlToggle==='function')_gsDlToggle();")
		})
	})
	p.toolbarWv.Bind("__tbOnLoad", func() { p.renderTabs(false) })
	p.toolbarWv.Bind("__tbCommand", func(action string, id int, value string) {
		p.queueCommand(action, id, value)
	})
	p.toolbarWv.Bind("__tbDebug", func(msg string) {
		p.log.Info("TB-DEBUG: " + msg)
	})
}
