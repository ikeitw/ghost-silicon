package browser

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/lxn/win"
)

func (p *WebViewPanel) bindPageActions(wv *browserView) {
	wv.Bind("__ghostStartResize", func(ht int) {
		if wv != p.wv {
			return
		}
		var pt win.POINT
		win.GetCursorPos(&pt)
		win.ReleaseCapture()
		win.PostMessage(p.wvHWND, win.WM_NCLBUTTONDOWN, uintptr(ht), uintptr(pt.Y)<<16|uintptr(uint16(pt.X)))
	})
	wv.Bind("__ghostOpenInNewTab", func(raw string) {
		if wv == p.wv {
			p.queueCommand("open", 0, raw)
		}
	})
	wv.Bind("__ghostOpenBackground", func(raw string) {
		if wv == p.wv {
			p.queueCommand("background", 0, raw)
		}
	})
	wv.Bind("__ghostOpenDevTools", func() {
		p.mainWindow.Synchronize(func() {
			if p.wv == wv && !wv.closed {
				p.EmbedDevToolsToggle()
			}
		})
	})
	wv.Bind("__ghostStart", func(text string) {
		if wv != p.wv || p.InitialURL() != defaultHomeURL {
			return
		}
		data, _ := json.Marshal(text)
		p.toolbarWv.Eval(fmt.Sprintf("window._tbSubmit?.(%s,%d)", data, p.tabs.Current))
	})
}

func (p *WebViewPanel) bindLibrary(wv *browserView) {
	wv.Bind("__ghostAddBookmark", func(url, title string) {
		_, _ = p.bookmarks.Add(url, title)
		p.mainWindow.Synchronize(func() {
			p.wv.Eval("if(typeof _bmBarUpdate==='function')_bmBarUpdate();")
		})
	})
	wv.Bind("__ghostRemoveBookmark", func(url string) {
		_ = p.bookmarks.RemoveByURL(url)
		p.mainWindow.Synchronize(func() {
			p.wv.Eval("if(typeof _bmBarUpdate==='function')_bmBarUpdate();")
		})
	})
	wv.Bind("__ghostGetBookmarks", func() string {
		data, _ := json.Marshal(p.bookmarks.All())
		return string(data)
	})
	wv.Bind("__ghostIsBookmarked", func(url string) bool { return p.bookmarks.Has(url) })
	wv.Bind("__ghostRecordHistory", func(url, title string) { p.browsingHist.Record(url, title) })
	wv.Bind("__ghostGetHistory", func() string {
		data, _ := json.Marshal(p.browsingHist.All())
		return string(data)
	})
	wv.Bind("__ghostDeleteHistoryEntry", func(url string) { p.browsingHist.DeleteByURL(url) })
	wv.Bind("__ghostClearHistory", func() { p.browsingHist.Clear() })
	wv.Bind("__ghostGetDownloads", func() string {
		data, _ := json.Marshal(p.dlMgr.All())
		return string(data)
	})
	wv.Bind("__ghostDownloadStarted", func(url, filename string, total int64) string {
		dir := filepath.Join(p.userDataDir, "Downloads")
		return p.dlMgr.Start(url, filename, filepath.Join(dir, filename), total)
	})
	wv.Bind("__ghostOpenFolder", func(path string) {
		if path != "" {
			_ = exec.Command("explorer", "/select,", path).Start()
		}
	})
}

func (p *WebViewPanel) bindDiagnostics(wv *browserView) {
	wv.Bind("__ghostGetBlockedCount", func() int64 { return p.blocker.BlockedCount() })
	wv.Bind("__ghostGetNetworkLog", func() string {
		b, _ := json.Marshal(p.netLog.snapshot())
		return string(b)
	})
	wv.Bind("__ghostClearNetworkLog", func() { p.netLog.clear() })
	wv.Bind("__ghostGetAuditLog", func() string {
		b, _ := json.Marshal(p.auditLog.snapshot())
		return string(b)
	})
	wv.Bind("__ghostFetchBlocklist", func(url string) string {
		if err := p.blocker.FetchAndReload(url); err != nil {
			return err.Error()
		}
		p.auditLog.record("blocklist", "reloaded from "+url)
		return ""
	})
}
