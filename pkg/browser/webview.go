//go:build windows

package browser

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/lxn/walk"
	"github.com/lxn/win"

	"ghost-silicon/internal/telemetry/logging"
	"ghost-silicon/pkg/bridge"
	"ghost-silicon/pkg/identity"
)

// WebViewPanel hosts the toolbar and a separate child window for each live tab.
type WebViewPanel struct {
	mainWindow *walk.MainWindow
	wv         *browserView

	br          *bridge.Bridge
	log         *logging.Logger
	userDataDir string

	wvHWND          win.HWND // top-level window created by go-webview2
	toolbarWv       *browserView
	tabs            tabState
	pages           map[int]*browserView
	pending         []func()
	busy            bool
	closePending    bool
	shuttingDown    bool
	saver           *time.Timer
	devToolsPending *browserView

	wndProcCb       uintptr // keeps subclassed WndProc callback alive (GC guard)
	searchEngineURL string  // URL prefix for address-bar text searches

	// Feature stores wired to JS bindings.
	bookmarks     *BookmarkStore
	browsingHist  *BrowsingHistoryStore
	dlMgr         *DownloadManager
	blocker       *Blocker
	netLog        *NetworkLog
	auditLog      *AuditLog
	identityStore identity.Store
	rotState      *identity.RotationState
	rotPolicy     identity.RotationPolicy

	// Callbacks set by Window after construction.
	OnTitleChange  func(title string)
	OnURLChange    func(url string)
	OnLoadStart    func(url string)
	OnLoadComplete func(url string)
	OnLoadError    func(url, errMsg string)
}

// NewWebViewPanel creates the toolbar host and the initially selected page.
func NewWebViewPanel(
	mw *walk.MainWindow,
	br *bridge.Bridge,
	userDataDir string,
	searchEngineURL string,
	log *logging.Logger,
	bookmarks *BookmarkStore,
	browsingHist *BrowsingHistoryStore,
	dlMgr *DownloadManager,
	identityStore identity.Store,
	rotPolicy *identity.RotationPolicy,
) (*WebViewPanel, error) {
	if searchEngineURL == "" {
		searchEngineURL = "https://duckduckgo.com/?q="
	}
	var rp identity.RotationPolicy
	if rotPolicy != nil {
		rp = *rotPolicy
	}
	p := &WebViewPanel{
		mainWindow:      mw,
		br:              br,
		log:             log.WithComponent("webview"),
		userDataDir:     userDataDir,
		searchEngineURL: searchEngineURL,
		bookmarks:       bookmarks,
		browsingHist:    browsingHist,
		dlMgr:           dlMgr,
		blocker:         NewBlocker(),
		netLog:          newNetworkLog(),
		auditLog:        newAuditLog(),
		identityStore:   identityStore,
		rotPolicy:       rp,
	}
	// Set up rotation state if a non-never policy was given.
	if rotPolicy != nil && rotPolicy.Trigger != identity.RotationNever {
		if rs, err := identity.NewRotationState(br.Profile(), *rotPolicy); err == nil {
			p.rotState = rs
			if rotPolicy.Trigger == identity.RotationOnSession {
				if newProf, rotated := rs.NotifyNewSession(); rotated {
					br.UpdateProfile(newProf)
					p.auditLog.record("rotation", "session rotation → "+newProf.Name)
				}
			} else if rotPolicy.Trigger == identity.RotationOnInterval {
				go func() {
					ticker := time.NewTicker(10 * time.Second)
					defer ticker.Stop()
					for range ticker.C {
						if newProf, rotated := rs.CheckInterval(); rotated {
							mw.Synchronize(func() {
								br.UpdateProfile(newProf)
								_ = p.injectPolyfill()
								p.auditLog.record("rotation", "interval rotation → "+newProf.Name)
							})
						}
					}
				}()
			}
		}
	}
	p.auditLog.record("start", "browser started with profile "+br.Profile().Name)

	host := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath: filepath.Join(userDataDir, ".toolbar"),
		WindowOptions: webview2.WindowOptions{
			Title: "Ghost-Silicon", Width: defaultWindowW, Height: defaultWindowH, Center: true,
		},
	})
	engine := extractChromium(host)
	if engine == nil {
		return nil, fmt.Errorf("cannot create WebView2 toolbar")
	}
	host.SetSize(420, 230, webview2.HintMin)
	p.toolbarWv = wrapView(host, engine, 0)
	wvHWND := win.HWND(uintptr(host.Window()))
	p.wvHWND = wvHWND
	wvStyle := win.GetWindowLong(wvHWND, win.GWL_STYLE)
	win.SetWindowLong(wvHWND, win.GWL_STYLE, wvStyle&^win.WS_CAPTION|win.WS_CLIPCHILDREN)
	p.subclassFrameless(wvHWND)
	win.SetWindowPos(wvHWND, 0, 0, 0, 0, 0,
		win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
	dwmapi := syscall.NewLazyDLL("dwmapi.dll")
	ncPolicy := uint32(2)
	dwmapi.NewProc("DwmSetWindowAttribute").Call(
		uintptr(wvHWND), 2, uintptr(unsafe.Pointer(&ncPolicy)), 4)
	cornerPref := uint32(2)
	dwmapi.NewProc("DwmSetWindowAttribute").Call(
		uintptr(wvHWND), 33, uintptr(unsafe.Pointer(&cornerPref)), 4)

	p.tabs = restoreTabs(nil)
	if userDataDir != "" {
		data, err := os.ReadFile(filepath.Join(userDataDir, "tabs.json"))
		if err == nil {
			p.tabs = restoreTabs(data)
		} else if !os.IsNotExist(err) {
			p.log.Warn("read tabs", "error", err.Error())
		}
	}
	p.pages = make(map[int]*browserView)
	p.bindToolbar()

	dlMgr.onChange = func() {
		data, _ := json.Marshal(dlMgr.All())
		mw.Synchronize(func() { p.Eval("window._dlPush?.(" + string(data) + ")") })
	}
	p.busy = true
	defer p.finishCommands()
	err := p.activateTab(p.tabs.Current)
	if err != nil {
		host.Destroy()
		return nil, err
	}
	p.layout()
	searchJSON, _ := json.Marshal(p.searchEngineURL)
	html := strings.Replace(toolbarHTML, "GS_SEARCH_URL", string(searchJSON), 1)
	p.toolbarWv.Navigate("data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html)))
	return p, nil
}

func (p *WebViewPanel) Navigate(raw string) {
	p.queueCommand("navigate", p.tabs.Current, raw)
}

func (p *WebViewPanel) Reload() {
	if p.wv != nil {
		callWebViewMethod(p.wv.engine, "Reload")
	}
}

func (p *WebViewPanel) Stop() {
	if p.wv != nil {
		callWebViewMethod(p.wv.engine, "Stop")
	}
}

func (p *WebViewPanel) GoBack() {
	if p.wv != nil {
		callWebViewMethod(p.wv.engine, "GoBack")
	}
}

func (p *WebViewPanel) GoForward() {
	if p.wv != nil {
		callWebViewMethod(p.wv.engine, "GoForward")
	}
}

func (p *WebViewPanel) SetZoom(factor float64) {
	if p.wv != nil {
		p.wv.Eval(fmt.Sprintf(`document.body.style.zoom=%f`, factor))
	}
}

func (p *WebViewPanel) Eval(js string) {
	if p.wv != nil {
		p.wv.Eval(js)
	}
}

func (p *WebViewPanel) WebView() webview2.WebView { return p.wv }

func (p *WebViewPanel) UpdateProfile() {
	if p.wv == nil {
		return
	}
	if err := p.injectPolyfill(); err != nil {
		p.log.Warn("polyfill re-injection failed", "error", err.Error())
	}
}

// InitialURL is the validated address of the selected tab.
func (p *WebViewPanel) InitialURL() string { return p.tabs.Tabs[p.tabs.index(p.tabs.Current)].URL }
