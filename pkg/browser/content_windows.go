package browser

import (
	"encoding/json"
	"strings"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
)

// setupContentView runs exactly once for each materialized tab.
func (p *WebViewPanel) setupContentView(wv *browserView) {
	p.watchRequests(wv)
	p.installShortcuts(wv)
	p.bindPageActions(wv)
	p.bindLibrary(wv)
	p.bindProfile(wv)
	p.bindDiagnostics(wv)
	// Inject persistent scripts.
	if err := p.injectPolyfillOn(wv); err != nil {
		p.log.Warn("polyfill injection failed for slot", "error", err.Error())
	}
	search, _ := json.Marshal(p.searchEngineURL)
	wv.Init(strings.Replace(overlayScript, "GS_SEARCH_URL", string(search), 1))
	wv.Init(resizeScript)
	wv.Init(findScript)
	p.bindEventBridgeOn(wv)
}

func (p *WebViewPanel) watchRequests(wv *browserView) {
	// Wire Blocker.ShouldBlock to WebResourceRequested so the badge counter
	// reflects real blocked requests and resources are suppressed.
	if c := wv.engine; c != nil {
		blocker := p.blocker
		nl := p.netLog
		al := p.auditLog
		c.WebResourceRequestedCallback = func(
			req *edge.ICoreWebView2WebResourceRequest,
			args *edge.ICoreWebView2WebResourceRequestedEventArgs,
		) {
			// edge.Chromium obtains the request with GetRequest and passes
			// its reference through without releasing it after this callback.
			defer releaseCOM(unsafe.Pointer(req))
			uri, err := req.GetUri()
			if err != nil {
				return
			}
			host := extractHost(uri)
			blocked := blocker.shouldBlock(host, uri)
			nl.record(host, uri, blocked)
			if blocked {
				al.record("blocked", host)
				if env := c.Environment(); env != nil {
					if resp, e2 := env.CreateWebResourceResponse(nil, 200, "OK", ""); e2 == nil {
						_ = args.PutResponse(resp)
						releaseCOM(unsafe.Pointer(resp))
					}
				}
			}
			// on_request_count rotation: fire on the UI thread when threshold hit.
			if state := p.rotState; state != nil {
				if prof, rotated := state.IncrementRequests(); rotated {
					p.mainWindow.Synchronize(func() { p.applyRotation(state, prof, "request-count") })
				}
			}
		}
		c.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
		p.log.Info("ad/tracker blocker wired to WebResourceRequested")
	}
}

func (p *WebViewPanel) bindEventBridgeOn(wv *browserView) {
	wv.Bind("__ghostPageChanged", func(raw, title string) {
		p.pageChanged(wv, raw, title)
	})
	wv.Bind("__ghostOnNavStart", func(raw string) {
		if p.wv == wv && p.OnLoadStart != nil {
			p.OnLoadStart(raw)
		}
	})
	wv.Bind("__ghostOnNavDone", func(raw string) {
		if p.wv == wv && p.OnLoadComplete != nil {
			p.OnLoadComplete(raw)
		}
	})
	wv.Init(navigationScript)
}
