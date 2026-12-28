//go:build windows

// The content and toolbar run in separate WebView2 instances. Go owns tab
// state and positions the content below the toolbar on resize.
package browser

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
	"github.com/lxn/walk"
	"github.com/lxn/win"

	"ghost-silicon/internal/telemetry/logging"
	"ghost-silicon/pkg/bridge"
	"ghost-silicon/pkg/identity"
)

// The pinned go-webview2 version keeps its Chromium instance private.
// Check the field type before accessing it so layout changes are harmless.
func extractChromium(wv webview2.WebView) *edge.Chromium {
	if page, ok := wv.(*browserView); ok && page != nil {
		return page.engine
	}
	v := reflect.ValueOf(wv)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil
	}
	browser := v.Elem().FieldByName("browser")
	if browser.Kind() != reflect.Interface || browser.IsNil() {
		return nil
	}
	c := browser.Elem()
	if c.Type() != reflect.TypeFor[*edge.Chromium]() {
		return nil
	}
	return (*edge.Chromium)(c.UnsafePointer())
}

func openDevToolsWindow(c *edge.Chromium) {
	callWebViewMethod(c, "OpenDevToolsWindow")
}

// The pinned wrapper omits these no-argument methods. Use native navigation
// even on internal data URLs and pages that block JS navigation. Only pass
// method names with the matching signature from the UI thread.
func callWebViewMethod(c *edge.Chromium, method string) {
	if c == nil {
		return
	}
	wv := reflect.ValueOf(c).Elem().FieldByName("webview")
	if !wv.IsValid() || wv.Type() != reflect.TypeFor[*edge.ICoreWebView2]() || wv.IsNil() {
		return
	}
	vtbl := wv.Elem().FieldByName("vtbl")
	if vtbl.Kind() != reflect.Pointer || vtbl.IsNil() || vtbl.Elem().Kind() != reflect.Struct {
		return
	}
	fn := vtbl.Elem().FieldByName(method)
	if fn.Kind() == reflect.Uintptr && fn.Uint() != 0 {
		syscall.SyscallN(uintptr(fn.Uint()), uintptr(wv.UnsafePointer()))
	}
}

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

type privacyData struct {
	ProfileName         string  `json:"profileName"`
	BlockedCount        int64   `json:"blockedCount"`
	UserAgent           string  `json:"userAgent"`
	Platform            string  `json:"platform"`
	Language            string  `json:"language"`
	Timezone            string  `json:"timezone"`
	HardwareConcurrency int     `json:"hardwareConcurrency"`
	DeviceMemory        float64 `json:"deviceMemory"`
	GPUVendor           string  `json:"gpuVendor"`
	GPURenderer         string  `json:"gpuRenderer"`
	CanvasSeed          int64   `json:"canvasSeed"`
	AudioSeed           int64   `json:"audioSeed"`
	WebGLSeed           int64   `json:"webglSeed"`
}

type profileDataFull struct {
	ProfileName         string   `json:"profileName"`
	UserAgent           string   `json:"userAgent"`
	Platform            string   `json:"platform"`
	Language            string   `json:"language"`
	Languages           []string `json:"languages"`
	Timezone            string   `json:"timezone"`
	HardwareConcurrency int      `json:"hardwareConcurrency"`
	DeviceMemory        float64  `json:"deviceMemory"`
	GPUVendor           string   `json:"gpuVendor"`
	GPURenderer         string   `json:"gpuRenderer"`
	CanvasSeed          int64    `json:"canvasSeed"`
	AudioSeed           int64    `json:"audioSeed"`
	WebGLSeed           int64    `json:"webglSeed"`
	FontSeed            int64    `json:"fontSeed"`
}

type profileListItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OS      string `json:"os"`
	Browser string `json:"browser"`
	Active  bool   `json:"active"`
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
	win.SetWindowPos(wvHWND, 0, 0, 0, 0, 0,
		win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
	p.subclassFrameless(wvHWND)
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

// The browser chrome (toolbar, tabs, address bar) now lives in a dedicated
// toolbar WebView2.  This overlay only provides: context menu, window.open /
// target=_blank intercepts, download shelf, and the find bar.

func (p *WebViewPanel) injectChromeOverlayOn(wv webview2.WebView) {
	script := fmt.Sprintf(`(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
var _searchURL=%q;

var _dlShelf=document.createElement('div');_dlShelf.id='_gs_dl_shelf';
_dlShelf.style.cssText=
  'position:fixed;bottom:0;left:0;right:0;z-index:2147483646;'+
  'background:rgba(18,18,44,.97);border-top:1px solid rgba(255,255,255,.1);'+
  'transform:translateY(100%%);transition:transform .22s cubic-bezier(0.4,0,0.2,1);'+
  'padding:10px 16px 14px;display:flex;flex-direction:column;gap:6px;'+
  'max-height:220px;overflow-y:auto;font-family:Segoe UI,system-ui,sans-serif;'+
  'font-size:12px;color:#E8E8F4;box-sizing:border-box';
_dlShelf.innerHTML=
  '<div id="_gs_dl_hdr_row" style="display:flex;justify-content:space-between;align-items:center;padding-bottom:6px;border-bottom:1px solid rgba(255,255,255,.08);margin-bottom:4px">'+
  '<span style="font-size:12px;font-weight:600;color:rgba(255,255,255,.7)">Downloads</span>'+
  '<button id="_gs_dl_x" style="background:transparent;border:none;color:rgba(255,255,255,.4);font-size:13px;cursor:pointer;padding:0 4px;border-radius:3px">&#10005;</button></div>';
function _dlMountShelf(){
  if(!document.getElementById('_gs_dl_shelf')){
    try{document.documentElement.appendChild(_dlShelf);}catch(_){return;}
    var x=document.getElementById('_gs_dl_x');
    if(x)x.addEventListener('click',function(){_dlClose();});
  }
}
function _dlOpen(){_dlMountShelf();_dlShelf.style.transform='translateY(0)';}
function _dlClose(){_dlShelf.style.transform='translateY(100%%)';}
window._gsDlClose=_dlClose;
window._gsDlToggle=function(){
  _dlMountShelf();
  if(_dlShelf.style.transform==='translateY(0)'){_dlClose();}
  else{try{__ghostGetDownloads().then(function(j){_dlPush(JSON.parse(j));});}catch(_){_dlOpen();}}
};
window._dlPush=function _dlPush(items){
  _dlMountShelf();
  if(!items||!items.length){setTimeout(_dlClose,1500);return;}
  var hdr=document.getElementById('_gs_dl_hdr_row');
  while(_dlShelf.lastChild&&_dlShelf.lastChild!==hdr)_dlShelf.removeChild(_dlShelf.lastChild);
  var hasActive=false;
  items.forEach(function(it){
    if(it.State===0)hasActive=true;
    var row=document.createElement('div');
    row.style.cssText='display:flex;flex-direction:column;gap:2px;padding:2px 0;border-bottom:1px solid rgba(255,255,255,.05)';
    var pct=it.TotalBytes>0?Math.round(it.RecvBytes/it.TotalBytes*100):0;
    var fname=it.Filename||(it.URL||'').split('/').pop()||'download';
    var st=it.State===0?(pct+'%%'):it.State===1?'Done':it.State===2?'Failed':'Cancelled';
    row.innerHTML=
      '<div style="display:flex;align-items:center;gap:6px">'+
      '<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1">'+fname+'</span>'+
      '<span style="font-size:11px;color:rgba(255,255,255,.45);flex-shrink:0">'+st+'</span></div>'+
      (it.State===0?
        '<div style="height:3px;background:rgba(255,255,255,.1);border-radius:2px;overflow:hidden;margin-top:3px">'+
        '<div style="height:100%%;background:linear-gradient(90deg,#7B61FF,#B89CFF);width:'+pct+'%%"></div></div>':
        '');
    _dlShelf.appendChild(row);
  });
  _dlOpen();
  if(!hasActive){setTimeout(_dlClose,4000);}
};

var _fb=null;
function _ensureFb(){
  if(_fb&&document.getElementById('_gs_find'))return;
  _fb=document.createElement('div');_fb.id='_gs_find';
  _fb.style.cssText=
    'position:fixed;bottom:0;right:0;z-index:2147483646;'+
    'background:rgba(20,20,50,.95);border:1px solid rgba(255,255,255,.15);'+
    'border-radius:8px 8px 0 0;padding:8px 10px;gap:6px;align-items:center;'+
    'box-shadow:0 -2px 12px rgba(0,0,0,.5);font-family:Segoe UI,system-ui,sans-serif';
  _fb.style.display='none';
  var btnCss='background:transparent;border:1px solid rgba(255,255,255,.2);color:rgba(255,255,255,.8);font-size:12px;padding:4px 8px;border-radius:4px;cursor:pointer';
  _fb.innerHTML=
    '<input id="_gs_fi" autocomplete="off" placeholder="Find…" '+
    'style="border:1px solid rgba(255,255,255,.2);border-radius:6px;background:rgba(255,255,255,.08);color:#fff;font-size:13px;padding:4px 10px;outline:none;width:200px">'+
    '<button id="_gs_fp" title="Previous" style="'+btnCss+'">&#8593;</button>'+
    '<button id="_gs_fn" title="Next" style="'+btnCss+'">&#8595;</button>'+
    '<button id="_gs_fx" title="Close" style="'+btnCss+'">&#10005;</button>';
  try{document.documentElement.appendChild(_fb);}catch(_){_fb=null;return;}
  var _fi=document.getElementById('_gs_fi');
  _fi.addEventListener('input',function(){if(_fi.value)window.find(_fi.value,false,false,true,false,false,false);});
  _fi.addEventListener('keydown',function(e){
    if(e.key==='Enter'){e.preventDefault();window.find(_fi.value,false,e.shiftKey,true,false,false,false);}
    if(e.key==='Escape'){_fb.style.display='none';}
  });
  document.getElementById('_gs_fp').addEventListener('click',function(){var fi=document.getElementById('_gs_fi');if(fi)window.find(fi.value,false,true,true,false,false,false);});
  document.getElementById('_gs_fn').addEventListener('click',function(){var fi=document.getElementById('_gs_fi');if(fi)window.find(fi.value,false,false,true,false,false,false);});
  document.getElementById('_gs_fx').addEventListener('click',function(){_fb.style.display='none';});
}
window._gsOpenFind=function(){_ensureFb();if(!_fb)return;_fb.style.display='flex';setTimeout(function(){var fi=document.getElementById('_gs_fi');if(fi){fi.focus();fi.select();}},50);};
document.addEventListener('keydown',function(e){if(e.key==='Escape'){if(_fb)_fb.style.display='none';}},true);

var _cm=null;
function _ensureCm(){
  if(_cm&&document.getElementById('_gs_ctx'))return;
  _cm=document.createElement('div');_cm.id='_gs_ctx';
  _cm.style.cssText=
    'position:fixed;z-index:2147483646;background:rgba(20,20,50,.97);'+
    'border:1px solid rgba(255,255,255,.12);border-radius:8px;padding:4px;min-width:160px;'+
    'box-shadow:0 4px 20px rgba(0,0,0,.6);font-family:Segoe UI,system-ui,sans-serif';
  _cm.style.display='none';
  try{document.documentElement.appendChild(_cm);}catch(_){_cm=null;}
}
function _ctxItem(label,fn){
  var d=document.createElement('div');
  d.style.cssText='padding:7px 14px;font-size:13px;color:#E8E8F4;cursor:pointer;border-radius:4px';
  d.textContent=label;
  d.addEventListener('mouseenter',function(){d.style.background='rgba(255,255,255,.1)';});
  d.addEventListener('mouseleave',function(){d.style.background='';});
  d.addEventListener('click',function(){if(_cm)_cm.style.display='none';fn();});
  return d;
}
function _ctxSep(){
  var d=document.createElement('div');d.style.cssText='height:1px;background:rgba(255,255,255,.1);margin:3px 6px';return d;
}
function _showCtx(e){
  _ensureCm();if(!_cm)return;_cm.innerHTML='';
  var link=e.target.closest('a[href]');var img=e.target.closest('img');
  var sel=window.getSelection?window.getSelection().toString().trim():'';
  _cm.appendChild(_ctxItem('Back',function(){history.back();}));
  _cm.appendChild(_ctxItem('Forward',function(){history.forward();}));
  _cm.appendChild(_ctxItem('Reload',function(){location.reload();}));
  if(link||img||sel)_cm.appendChild(_ctxSep());
  if(link){
    (function(href){
      _cm.appendChild(_ctxItem('Open in new tab',function(){try{__ghostOpenInNewTab(href);}catch(_){}}));
      _cm.appendChild(_ctxItem('Copy link',function(){try{navigator.clipboard.writeText(href);}catch(_){}}));
    })(link.href);
  }
  if(img){
    (function(src){
      _cm.appendChild(_ctxItem('Open image in new tab',function(){try{__ghostOpenInNewTab(src);}catch(_){}}));
      _cm.appendChild(_ctxItem('Copy image URL',function(){try{navigator.clipboard.writeText(src);}catch(_){}}));
    })(img.src);
  }
  if(sel){
    var short=sel.length>30?sel.slice(0,30)+'…':sel;
    (function(q){_cm.appendChild(_ctxItem('Search "'+short+'"',function(){location.href=_searchURL+encodeURIComponent(q);}));})(sel);
  }
  _cm.appendChild(_ctxSep());
  _cm.appendChild(_ctxItem('Developer Tools',function(){try{__ghostOpenDevTools();}catch(_){}}));
  var x=e.clientX,y=e.clientY;
  _cm.style.left=x+'px';_cm.style.top=y+'px';_cm.style.display='block';
  var rect=_cm.getBoundingClientRect();
  if(rect.right>window.innerWidth)_cm.style.left=(x-rect.width)+'px';
  if(rect.bottom>window.innerHeight)_cm.style.top=(y-rect.height)+'px';
}
document.addEventListener('contextmenu',function(e){e.preventDefault();_showCtx(e);},true);
document.addEventListener('click',function(e){if(_cm&&!_cm.contains(e.target))_cm.style.display='none';},true);

const originalOpen=window.open;
window.open=function(url,target,features){
  const name=String(target||'_blank').toLowerCase();
  if(url && !['_self','_parent','_top'].includes(name)){
    let dest;
    try{dest=new URL(url,document.baseURI);}catch(_){}
    if(dest && /^https?:$/.test(dest.protocol)){
      __ghostOpenInNewTab(dest.href);
      return null;
    }
  }
  return originalOpen.apply(this,arguments);
};
function openLink(e){
  if(e.defaultPrevented || e.altKey || e.button>1)return;
  const a=e.target.closest('a[href]:not([download])');
  if(!a || !/^https?:$/.test(a.protocol))return;
  const modified=e.button===1||e.ctrlKey||e.metaKey;
  if(!modified && !['_blank','_new','blank'].includes(a.target.toLowerCase()))return;
  e.preventDefault();
  e.stopPropagation();
  if(modified&&!e.shiftKey)__ghostOpenBackground(a.href);
  else __ghostOpenInNewTab(a.href);
}
document.addEventListener('click',openLink,true);
document.addEventListener('auxclick',openLink,true);

document.addEventListener('click',function(e){
  var a=e.target.closest('a[download]');
  if(!a||!a.href)return;
  var fname=a.download||a.href.split('/').pop()||'download';
  try{__ghostDownloadStarted(a.href,fname,0);}catch(_){}
},true);

window.addEventListener('load',function(){
  try{
    var u=window.location.href;
    if(u&&!u.startsWith('data:')&&!u.startsWith('about:'))__ghostRecordHistory(u,document.title||'');
  }catch(_){}
});
})();`, p.searchEngineURL)

	wv.Init(script)
}

// injectResizeEdgesOn injects a JS listener that detects cursor proximity to
// viewport edges and calls __ghostStartResize.
func (p *WebViewPanel) injectResizeEdgesOn(wv webview2.WebView) {
	wv.Init(`(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
var HT={l:10,r:11,b:15,bl:16,br:17};
var E=8;
var CS={10:'w-resize',11:'e-resize',15:'s-resize',16:'sw-resize',17:'se-resize'};
function getHT(e){
  var x=e.clientX,y=e.clientY,w=window.innerWidth,h=window.innerHeight;
  var L=x<E,R=x>=w-E,B=y>=h-E;
  if(L&&B)return HT.bl;if(R&&B)return HT.br;
  if(B)return HT.b;
  if(L)return HT.l;if(R)return HT.r;
  return 0;
}
document.addEventListener('mousemove',function(e){
  document.documentElement.style.cursor=CS[getHT(e)]||'';
},true);
document.addEventListener('mousedown',function(e){
  if(e.button!==0)return;
  var h=getHT(e);
  if(h){e.preventDefault();e.stopPropagation();try{__ghostStartResize(h);}catch(_){}}
},true);
})();`)
}

func (p *WebViewPanel) injectKeyboardShortcutsOn(wv webview2.WebView) {
	wv.Init(`(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
window.addEventListener('keydown',function(e){
  if(!e.ctrlKey)return;
  switch(e.key){
    case 'f':case 'F':
      e.preventDefault();if(typeof window._gsOpenFind==='function')window._gsOpenFind();break;
  }
});
})();`)
}

// ghostPageHTML returns fully self-contained HTML for ghost:// internal URLs.
func (p *WebViewPanel) ghostPageHTML(url string) string {
	page := strings.TrimPrefix(url, "ghost://")

	switch page {
	case "bookmarks":
		return p.ghostBookmarksPage()
	case "history":
		return p.ghostHistoryPage()
	case "downloads":
		return p.ghostDownloadsPage()
	case "privacy":
		return p.ghostPrivacyPage()
	case "profiles":
		return p.ghostProfilesPage()
	case "settings":
		return p.ghostSettingsPage()
	case "network":
		return p.ghostNetworkPage()
	case "audit":
		return p.ghostAuditPage()
	}

	var body string
	switch page {
	case "newtab", "":
		body = "<h2>Ghost-Silicon</h2><p style=\"margin-top:10px;opacity:.7\">Type an address above and press Enter.</p>"
	default:
		body = "<h2>" + page + "</h2><p>Page not found.</p>"
	}

	const tmpl = `<!DOCTYPE html><html><head>
<meta charset="utf-8"><title>ghost://GSPAGE</title>
<script>window.__ghostPageURL='ghost://GSPAGE';</script>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:'Segoe UI',system-ui,sans-serif;
  background:linear-gradient(160deg,#1a0a0a 0%,#0d0d30 50%,#050a28 100%);
  color:#E8E8F4;height:100vh;overflow:hidden}
#content{min-height:100vh;display:flex;align-items:center;
  justify-content:center;text-align:center;padding:20px}
#content h2{font-size:2rem;font-weight:700;
  background:linear-gradient(90deg,#F4A460,#A080FF);
  -webkit-background-clip:text;-webkit-text-fill-color:transparent}
</style></head><body>
<div id="content">GSBODY</div>
</body></html>`

	html := strings.ReplaceAll(tmpl, "GSPAGE", page)
	html = strings.ReplaceAll(html, "GSBODY", body)
	return html
}

// InitialURL is the validated address of the selected tab.
func (p *WebViewPanel) InitialURL() string { return p.tabs.Tabs[p.tabs.index(p.tabs.Current)].URL }

func ghostPageBase(page, extraCSS, bodyContent string) string {
	return `<!DOCTYPE html><html><head>
<meta charset="utf-8"><title>ghost://` + page + `</title>
<script>window.__ghostPageURL='ghost://` + page + `';</script>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:'Segoe UI',system-ui,sans-serif;background:linear-gradient(160deg,#1a0a0a 0%,#0d0d30 50%,#050a28 100%);color:#E8E8F4;min-height:100vh}
.page{max-width:800px;margin:0 auto;padding:24px}
h1{font-size:1.8rem;font-weight:700;background:linear-gradient(90deg,#F4A460,#A080FF);-webkit-background-clip:text;-webkit-text-fill-color:transparent;margin-bottom:20px}
` + extraCSS + `
</style></head><body>
<div class="page">
` + bodyContent + `
</div>
</body></html>`
}

func (p *WebViewPanel) ghostBookmarksPage() string {
	css := `.toolbar{display:flex;gap:10px;margin-bottom:16px}
#q{flex:1;padding:10px 16px;border:1px solid rgba(255,255,255,.2);border-radius:8px;background:rgba(255,255,255,.08);color:#fff;font-size:14px;outline:none}
#q:focus{border-color:rgba(130,150,255,.7)}
.bm{display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;background:rgba(255,255,255,.05);margin-bottom:6px}
.bm:hover{background:rgba(255,255,255,.09)}
.bm-info{flex:1;min-width:0;cursor:pointer}
.bm-title{font-size:14px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.bm-url{font-size:11px;color:rgba(255,255,255,.4);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;margin-top:2px}
.bm-del{background:transparent;border:none;color:rgba(255,255,255,.3);font-size:14px;cursor:pointer;padding:4px 6px;border-radius:4px}
.bm-del:hover{background:rgba(220,30,30,.3);color:#fff}
.empty{text-align:center;opacity:.4;padding:40px;font-size:14px}`
	body := `<h1>Bookmarks</h1>
<div class="toolbar"><input id="q" placeholder="Search bookmarks&#8230;" autocomplete="off"/></div>
<div id="list"></div>
<script>
var _all=[];
function esc(s){var d=document.createElement('div');d.textContent=s;return d.innerHTML;}
function render(){
  var q=document.getElementById('q').value.toLowerCase();
  var items=q?_all.filter(function(b){return(b.title||'').toLowerCase().includes(q)||(b.url||'').toLowerCase().includes(q);}):_all;
  var l=document.getElementById('list');
  if(!items.length){l.innerHTML='<div class="empty">'+(q?'No results.':'No bookmarks yet.')+'</div>';return;}
  l.innerHTML='';
  items.forEach(function(b){
    var d=document.createElement('div');d.className='bm';
    var info=document.createElement('div');info.className='bm-info';
    info.innerHTML='<div class="bm-title">'+esc(b.title||b.url)+'</div><div class="bm-url">'+esc(b.url)+'</div>';
    info.onclick=function(){location.href=b.url;};
    var del=document.createElement('button');del.className='bm-del';del.textContent='✕';del.title='Remove';
    del.onclick=function(){__ghostRemoveBookmark(b.url).then(refresh);};
    d.appendChild(info);d.appendChild(del);l.appendChild(d);
  });
}
function refresh(){__ghostGetBookmarks().then(function(j){try{_all=JSON.parse(j)||[];}catch(_){_all=[];}render();});}
document.getElementById('q').addEventListener('input',render);
refresh();
</script>`
	return ghostPageBase("bookmarks", css, body)
}

func (p *WebViewPanel) ghostHistoryPage() string {
	css := `.toolbar{display:flex;gap:10px;margin-bottom:16px;align-items:center}
#q{flex:1;padding:10px 16px;border:1px solid rgba(255,255,255,.2);border-radius:8px;background:rgba(255,255,255,.08);color:#fff;font-size:14px;outline:none}
#q:focus{border-color:rgba(130,150,255,.7)}
.btn{padding:8px 16px;border:1px solid rgba(255,255,255,.2);border-radius:8px;background:rgba(255,255,255,.08);color:#ccc;font-size:13px;cursor:pointer;white-space:nowrap}
.btn:hover{background:rgba(255,255,255,.15);color:#fff}
.date-grp{font-size:11px;text-transform:uppercase;letter-spacing:.06em;color:rgba(255,255,255,.4);margin:16px 0 6px}
.he{display:flex;align-items:center;gap:8px;padding:7px 10px;border-radius:6px}
.he:hover{background:rgba(255,255,255,.07)}
.he-time{font-size:11px;color:rgba(255,255,255,.3);flex-shrink:0;width:50px;text-align:right}
.he-info{flex:1;min-width:0;cursor:pointer}
.he-title{font-size:13px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.he-url{font-size:11px;color:rgba(255,255,255,.4);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.he-del{background:transparent;border:none;color:rgba(255,255,255,.25);font-size:11px;cursor:pointer;padding:4px 6px;border-radius:4px;flex-shrink:0;line-height:1}
.he-del:hover{background:rgba(220,30,30,.35);color:#fff}
.empty{text-align:center;opacity:.4;padding:40px;font-size:14px}`
	body := `<h1>History</h1>
<div class="toolbar">
<input id="q" placeholder="Search history&#8230;" autocomplete="off"/>
<button class="btn" id="clr">Clear All</button>
</div>
<div id="list"></div>
<script>
var _all=[];
function esc(s){var d=document.createElement('div');d.textContent=s;return d.innerHTML;}
function fmt(t){var d=new Date(t);return d.toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'});}
function fmtDate(t){return new Date(t).toLocaleDateString([],{weekday:'long',month:'long',day:'numeric'});}
function render(){
  var q=document.getElementById('q').value.toLowerCase();
  var items=q?_all.filter(function(e){return(e.title||'').toLowerCase().includes(q)||(e.url||'').toLowerCase().includes(q);}):_all;
  var l=document.getElementById('list');
  if(!items.length){l.innerHTML='<div class="empty">'+(q?'No results.':'No history yet.')+'</div>';return;}
  l.innerHTML='';var lastDay='';
  items.forEach(function(e){
    var day=new Date(e.visited_at).toDateString();
    if(day!==lastDay){lastDay=day;var g=document.createElement('div');g.className='date-grp';g.textContent=fmtDate(e.visited_at);l.appendChild(g);}
    var d=document.createElement('div');d.className='he';
    var info=document.createElement('div');info.className='he-info';
    info.innerHTML='<div class="he-title">'+esc(e.title||e.url)+'</div><div class="he-url">'+esc(e.url)+'</div>';
    var del=document.createElement('button');del.className='he-del';del.textContent='✕';del.title='Remove';
    d.innerHTML='<span class="he-time">'+esc(fmt(e.visited_at))+'</span>';
    d.appendChild(info);d.appendChild(del);
    (function(entry,row,btn){
      info.onclick=function(){location.href=entry.url;};
      btn.onclick=function(ev){ev.stopPropagation();row.remove();try{__ghostDeleteHistoryEntry(entry.url);}catch(_){}};
    })(e,d,del);
    l.appendChild(d);
  });
}
document.getElementById('q').addEventListener('input',render);
document.getElementById('clr').onclick=function(){
  if(!confirm('Clear all history?'))return;
  __ghostClearHistory().then(refresh);
};
function refresh(){__ghostGetHistory().then(function(j){try{_all=JSON.parse(j)||[];}catch(_){_all=[];}render();});}
refresh();
</script>`
	return ghostPageBase("history", css, body)
}

func (p *WebViewPanel) ghostDownloadsPage() string {
	css := `.dl{background:rgba(255,255,255,.05);border-radius:8px;padding:14px 16px;margin-bottom:8px}
.dl-name{font-size:14px;font-weight:600;margin-bottom:4px}
.dl-url{font-size:11px;color:rgba(255,255,255,.4);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;margin-bottom:8px}
.dl-bar{height:4px;background:rgba(255,255,255,.1);border-radius:2px;overflow:hidden;margin-bottom:6px}
.dl-fill{height:100%;background:linear-gradient(90deg,#A080FF,#F4A460);border-radius:2px;transition:.3s}
.dl-foot{font-size:12px;color:rgba(255,255,255,.5);display:flex;justify-content:space-between;align-items:center}
.open-btn{background:transparent;border:1px solid rgba(255,255,255,.2);color:#ccc;font-size:11px;padding:3px 8px;border-radius:4px;cursor:pointer}
.open-btn:hover{background:rgba(255,255,255,.1);color:#fff}
.empty{text-align:center;opacity:.4;padding:40px;font-size:14px}`
	body := `<h1>Downloads</h1>
<div id="list"></div>
<script>
var states={0:'Downloading…',1:'Complete',2:'Failed',3:'Cancelled'};
function esc(s){var d=document.createElement('div');d.textContent=s;return d.innerHTML;}
function render(items){
  var l=document.getElementById('list');
  if(!items||!items.length){l.innerHTML='<div class="empty">No downloads yet.</div>';return;}
  l.innerHTML='';
  items.forEach(function(it){
    var pct=it.TotalBytes>0?Math.round(it.RecvBytes/it.TotalBytes*100):0;
    var name=it.Filename||(it.URL?it.URL.split('/').pop():'')||'download';
    var d=document.createElement('div');d.className='dl';
    d.innerHTML='<div class="dl-name">'+esc(name)+'</div>'+
      '<div class="dl-url">'+esc(it.URL||'')+'</div>'+
      '<div class="dl-bar"><div class="dl-fill" style="width:'+pct+'%"></div></div>'+
      '<div class="dl-foot"><span>'+esc(states[it.State]||'Unknown')+
      '</span>'+
      (it.State===1&&it.Destination?'<button class="open-btn" data-path="'+esc(it.Destination)+'">Open folder</button>':'')+
      '</div>';
    l.appendChild(d);
  });
  l.querySelectorAll('.open-btn').forEach(function(btn){
    btn.onclick=function(){__ghostOpenFolder(btn.dataset.path);};
  });
}
function refresh(){__ghostGetDownloads().then(function(j){try{render(JSON.parse(j));}catch(_){render([]); }});}
refresh();setInterval(refresh,1500);
</script>`
	return ghostPageBase("downloads", css, body)
}

func (p *WebViewPanel) ghostPrivacyPage() string {
	css := `.subtitle{font-size:13px;color:rgba(255,255,255,.45);margin-top:-14px;margin-bottom:24px}
.card{background:rgba(255,255,255,.05);border-radius:10px;padding:16px 20px;margin-bottom:16px}
.card h2{font-size:13px;font-weight:600;color:#A080FF;text-transform:uppercase;letter-spacing:.05em;margin-bottom:12px}
table{width:100%;border-collapse:collapse}
td{padding:5px 0;font-size:13px;vertical-align:top}
td:first-child{color:rgba(255,255,255,.5);width:180px;flex-shrink:0}
td:last-child{font-family:monospace;font-size:12px;word-break:break-all;color:#E8E8F4}
.big-n{font-size:2.5rem;font-weight:700;color:#A080FF;margin:4px 0}
.big-lbl{font-size:12px;color:rgba(255,255,255,.4)}`
	body := `<h1>Privacy Dashboard</h1>
<p class="subtitle" id="pname">Loading&#8230;</p>
<div class="card"><h2>Blocked Trackers</h2>
<div class="big-n" id="bcount">0</div>
<div class="big-lbl">requests blocked this session</div></div>
<div class="card"><h2>Spoofed Identity</h2><table id="id-tbl"></table></div>
<div class="card"><h2>Hardware Fingerprint</h2><table id="hw-tbl"></table></div>
<div class="card"><h2>Noise Seeds</h2><table id="ns-tbl"></table></div>
<script>
function row(k,v){return '<tr><td>'+k+'</td><td>'+v+'</td></tr>';}
function hex16(n){return '0x'+(n>>>0).toString(16).padStart(8,'0');}
function refresh(){
  __ghostGetPrivacyData().then(function(j){
    var d=JSON.parse(j);
    document.getElementById('pname').textContent='Profile: '+d.profileName;
    document.getElementById('bcount').textContent=d.blockedCount||0;
    document.getElementById('id-tbl').innerHTML=
      row('User Agent',d.userAgent)+row('Platform',d.platform)+
      row('Language',d.language)+row('Timezone',d.timezone);
    document.getElementById('hw-tbl').innerHTML=
      row('CPU Cores',d.hardwareConcurrency)+row('Device Memory',d.deviceMemory+' GB')+
      row('GPU Vendor',d.gpuVendor)+row('GPU Renderer',d.gpuRenderer);
    document.getElementById('ns-tbl').innerHTML=
      row('Canvas Seed',hex16(d.canvasSeed))+
      row('Audio Seed',hex16(d.audioSeed))+
      row('WebGL Seed',hex16(d.webglSeed));
  });
}
refresh();setInterval(refresh,2000);
</script>`
	return ghostPageBase("privacy", css, body)
}

func (p *WebViewPanel) ghostProfilesPage() string {
	css := `.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:12px}
.pcard{background:rgba(255,255,255,.05);border:2px solid transparent;border-radius:10px;padding:20px;cursor:pointer;transition:.15s}
.pcard:hover{background:rgba(255,255,255,.09);border-color:rgba(160,128,255,.4)}
.pcard.active{border-color:#A080FF;background:rgba(160,128,255,.1)}
.pcard-name{font-size:15px;font-weight:600;margin-bottom:6px}
.pcard-badge{font-size:11px;color:rgba(255,255,255,.4);background:rgba(255,255,255,.07);padding:2px 8px;border-radius:10px;display:inline-block}
.active-tag{font-size:10px;color:#A080FF;font-weight:600;text-transform:uppercase;letter-spacing:.05em;margin-top:8px}`
	body := `<h1>Profiles</h1>
<div class="grid" id="grid"></div>
<script>
function refresh(){
  __ghostListProfiles().then(function(j){
    var profiles=JSON.parse(j);
    var g=document.getElementById('grid');g.innerHTML='';
    profiles.forEach(function(p){
      var d=document.createElement('div');
      d.className='pcard'+(p.active?' active':'');
      d.innerHTML='<div class="pcard-name">'+p.name+'</div>'+
        '<span class="pcard-badge">'+p.os+' / '+p.browser+'</span>'+
        (p.active?'<div class="active-tag">Active</div>':'');
      if(!p.active)d.onclick=function(){__ghostSwitchProfile(p.id).then(function(){location.reload();});};
      g.appendChild(d);
    });
  });
}
refresh();
</script>`
	return ghostPageBase("profiles", css, body)
}

func (p *WebViewPanel) ghostSettingsPage() string {
	css := `.prof-name{font-size:13px;color:rgba(255,255,255,.45);margin-top:-14px;margin-bottom:24px}
.section{background:rgba(255,255,255,.05);border-radius:10px;padding:16px 20px;margin-bottom:16px}
.section h2{font-size:13px;font-weight:600;color:#A080FF;text-transform:uppercase;letter-spacing:.05em;margin-bottom:14px}
.field{display:flex;align-items:center;margin-bottom:10px}
.field label{width:160px;font-size:13px;color:rgba(255,255,255,.6);flex-shrink:0}
.field input,.field select{flex:1;padding:7px 12px;border:1px solid rgba(255,255,255,.15);border-radius:6px;background:rgba(255,255,255,.07);color:#fff;font-size:13px;outline:none}
.field input:focus,.field select:focus{border-color:rgba(130,150,255,.7)}
.seed-val{font-family:monospace;font-size:12px;color:rgba(255,255,255,.5);flex:1}
.save-row{display:flex;justify-content:flex-end;margin-top:8px}
.save-btn{padding:10px 28px;background:linear-gradient(90deg,#6A40FF,#A080FF);border:none;color:#fff;font-size:14px;font-weight:600;border-radius:8px;cursor:pointer}
.save-btn:hover{opacity:.85}
#toast{position:fixed;bottom:24px;left:50%;transform:translateX(-50%%);background:rgba(160,128,255,.9);color:#fff;padding:10px 24px;border-radius:8px;font-size:13px;display:none;z-index:999}`
	body := `<h1>Settings</h1>
<p class="prof-name" id="prof-name"></p>
<div class="section"><h2>Identity</h2>
<div class="field"><label>User Agent</label><input id="f-ua" type="text"/></div>
<div class="field"><label>Platform</label><input id="f-plat" type="text"/></div>
<div class="field"><label>Language</label><input id="f-lang" type="text"/></div>
</div>
<div class="section"><h2>Hardware</h2>
<div class="field"><label>CPU Cores</label><input id="f-cpu" type="number" min="1" max="64"/></div>
<div class="field"><label>Device Memory</label>
<select id="f-ram"><option>0.25</option><option>0.5</option><option>1</option><option>2</option><option>4</option><option>8</option></select></div>
</div>
<div class="section"><h2>Network</h2>
<div class="field"><label>Timezone</label><input id="f-tz" type="text"/></div>
</div>
<div class="section"><h2>Noise Seeds (read-only)</h2>
<div class="field"><label>Canvas</label><span class="seed-val" id="s-canvas"></span></div>
<div class="field"><label>Audio</label><span class="seed-val" id="s-audio"></span></div>
<div class="field"><label>WebGL</label><span class="seed-val" id="s-webgl"></span></div>
</div>
<div class="save-row"><button class="save-btn" id="save-btn">Save Settings</button></div>
<div id="toast">Settings saved!</div>
<script>
var _p={};
function hex16(n){return '0x'+(n>>>0).toString(16).padStart(8,'0');}
function load(){
  __ghostGetProfile().then(function(j){
    _p=JSON.parse(j);
    document.getElementById('prof-name').textContent='Profile: '+(_p.profileName||'');
    document.getElementById('f-ua').value=_p.userAgent||'';
    document.getElementById('f-plat').value=_p.platform||'';
    document.getElementById('f-lang').value=_p.language||'';
    document.getElementById('f-cpu').value=_p.hardwareConcurrency||4;
    document.getElementById('f-ram').value=String(_p.deviceMemory||4);
    document.getElementById('f-tz').value=_p.timezone||'';
    document.getElementById('s-canvas').textContent=hex16(_p.canvasSeed||0);
    document.getElementById('s-audio').textContent=hex16(_p.audioSeed||0);
    document.getElementById('s-webgl').textContent=hex16(_p.webglSeed||0);
  });
}
document.getElementById('save-btn').onclick=function(){
  var updated=Object.assign({},_p,{
    userAgent:document.getElementById('f-ua').value,
    platform:document.getElementById('f-plat').value,
    language:document.getElementById('f-lang').value,
    hardwareConcurrency:parseInt(document.getElementById('f-cpu').value)||4,
    deviceMemory:parseFloat(document.getElementById('f-ram').value)||4,
    timezone:document.getElementById('f-tz').value,
  });
  __ghostSaveProfile(JSON.stringify(updated)).then(function(){
    var t=document.getElementById('toast');t.style.display='block';
    setTimeout(function(){t.style.display='none';},2500);
  });
};
load();
</script>`
	return ghostPageBase("settings", css, body)
}

func (p *WebViewPanel) ghostNetworkPage() string {
	css := `.subtitle{font-size:13px;color:rgba(255,255,255,.45);margin-top:-14px;margin-bottom:20px}
.toolbar{display:flex;align-items:center;gap:10px;margin-bottom:14px}
.btn{padding:6px 16px;border:1px solid rgba(255,255,255,.2);border-radius:6px;background:rgba(255,255,255,.07);color:#E8E8F4;font-size:12px;cursor:pointer}
.btn:hover{background:rgba(255,255,255,.13)}
table{width:100%;border-collapse:collapse;font-size:12px}
th{text-align:left;padding:6px 8px;color:rgba(255,255,255,.4);font-weight:500;border-bottom:1px solid rgba(255,255,255,.1)}
td{padding:5px 8px;vertical-align:top;border-bottom:1px solid rgba(255,255,255,.05);font-family:monospace;word-break:break-all}
tr.blocked td{color:#FF6B6B}
tr.allowed td{color:rgba(255,255,255,.75)}
.badge{display:inline-block;padding:1px 6px;border-radius:4px;font-size:10px;font-weight:600}
.b-block{background:rgba(255,80,80,.25);color:#FF8080}
.b-allow{background:rgba(80,200,120,.15);color:#80C880}
.stat{font-size:22px;font-weight:700;color:#A080FF;display:inline-block;margin-right:6px}`
	body := `<h1>Network Monitor</h1>
<p class="subtitle">Live request log — last ` + fmt.Sprintf("%d", netLogCap) + ` requests</p>
<div class="toolbar">
  <span id="stats"></span>
  <button class="btn" onclick="__ghostClearNetworkLog().then(refresh)">Clear</button>
</div>
<table>
  <thead><tr><th>Time</th><th>Host</th><th>Status</th><th>URL</th></tr></thead>
  <tbody id="tbody"></tbody>
</table>
<script>
function fmt(ts){var d=new Date(ts);return d.toLocaleTimeString();}
function trunc(s,n){return s.length>n?s.slice(0,n)+'…':s;}
function refresh(){
  __ghostGetNetworkLog().then(function(j){
    var rows=JSON.parse(j);
    var blocked=rows.filter(function(r){return r.blocked;}).length;
    document.getElementById('stats').innerHTML=
      '<span class="stat">'+rows.length+'</span>requests&nbsp;&nbsp;'+
      '<span class="stat" style="color:#FF8080">'+blocked+'</span>blocked';
    var tb=document.getElementById('tbody');
    tb.innerHTML=rows.map(function(r){
      var cls=r.blocked?'blocked':'allowed';
      var badge=r.blocked?'<span class="badge b-block">BLOCKED</span>':'<span class="badge b-allow">OK</span>';
      return '<tr class="'+cls+'"><td>'+fmt(r.ts)+'</td><td>'+r.host+'</td><td>'+badge+'</td><td>'+trunc(r.url,120)+'</td></tr>';
    }).join('');
  });
}
refresh();setInterval(refresh,1500);
</script>`
	return ghostPageBase("network", css, body)
}

func (p *WebViewPanel) ghostAuditPage() string {
	css := `.subtitle{font-size:13px;color:rgba(255,255,255,.45);margin-top:-14px;margin-bottom:20px}
table{width:100%;border-collapse:collapse;font-size:12px}
th{text-align:left;padding:6px 8px;color:rgba(255,255,255,.4);font-weight:500;border-bottom:1px solid rgba(255,255,255,.1)}
td{padding:5px 8px;vertical-align:top;border-bottom:1px solid rgba(255,255,255,.05)}
td:last-child{font-family:monospace;font-size:11px;word-break:break-all;color:rgba(255,255,255,.65)}
.tag{display:inline-block;padding:1px 7px;border-radius:4px;font-size:10px;font-weight:600}
.t-navigate{background:rgba(80,140,255,.2);color:#80AAFF}
.t-profile-switch{background:rgba(255,160,80,.2);color:#FFA050}
.t-settings-save{background:rgba(80,200,120,.2);color:#80C880}
.t-rotation{background:rgba(160,80,255,.2);color:#C080FF}
.t-blocked{background:rgba(255,80,80,.2);color:#FF8080}
.t-blocklist{background:rgba(80,200,200,.2);color:#80DDDD}
.t-start{background:rgba(200,200,80,.2);color:#D0D050}
.t-default{background:rgba(255,255,255,.1);color:rgba(255,255,255,.6)}`
	body := `<h1>Audit Log</h1>
<p class="subtitle">Browser events this session</p>
<table>
  <thead><tr><th>Time</th><th>Event</th><th>Detail</th></tr></thead>
  <tbody id="tbody"></tbody>
</table>
<script>
var colorMap={navigate:'t-navigate','profile-switch':'t-profile-switch','settings-save':'t-settings-save',
  rotation:'t-rotation',blocked:'t-blocked',blocklist:'t-blocklist',start:'t-start'};
function fmt(ts){var d=new Date(ts);return d.toLocaleTimeString();}
function refresh(){
  __ghostGetAuditLog().then(function(j){
    var rows=JSON.parse(j);
    var tb=document.getElementById('tbody');
    tb.innerHTML=rows.map(function(r){
      var cls=colorMap[r.type]||'t-default';
      return '<tr><td>'+fmt(r.ts)+'</td>'+
        '<td><span class="tag '+cls+'">'+r.type+'</span></td>'+
        '<td>'+r.detail+'</td></tr>';
    }).join('');
  });
}
refresh();setInterval(refresh,2000);
</script>`
	return ghostPageBase("audit", css, body)
}

// setupContentView runs exactly once for each materialized tab.
func (p *WebViewPanel) setupContentView(wv *browserView) {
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
			uri, err := req.GetUri()
			if err != nil {
				return
			}
			host := extractHost(uri)
			blocked := blocker.ShouldBlock(uri)
			nl.record(host, uri, blocked)
			if blocked {
				al.record("blocked", host)
				if env := c.Environment(); env != nil {
					if resp, e2 := env.CreateWebResourceResponse(nil, 200, "OK", ""); e2 == nil {
						_ = args.PutResponse(resp)
					}
				}
			}
			// on_request_count rotation: fire on the UI thread when threshold hit.
			if p.rotState != nil {
				if newProf, rotated := p.rotState.IncrementRequests(); rotated {
					mw := p.mainWindow
					mw.Synchronize(func() {
						p.br.UpdateProfile(newProf)
						_ = p.injectPolyfill()
						p.auditLog.record("rotation", "request-count rotation → "+newProf.Name)
					})
				}
			}
		}
		c.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
		p.log.Info("ad/tracker blocker wired to WebResourceRequested")
	}

	p.installShortcuts(wv)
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
	wv.Bind("__ghostGetBlockedCount", func() int64 { return p.blocker.BlockedCount() })
	wv.Bind("__ghostOpenDevTools", func() {
		p.mainWindow.Synchronize(func() {
			if p.wv == wv && !wv.closed {
				p.EmbedDevToolsToggle()
			}
		})
	})
	wv.Bind("__ghostGetPrivacyData", func() string {
		cfg := p.buildConfig()
		prof := p.br.Profile()
		d := privacyData{
			ProfileName: prof.Name, BlockedCount: p.blocker.BlockedCount(),
			UserAgent: cfg.UserAgent, Platform: cfg.Platform, Language: cfg.Language,
			Timezone: cfg.Timezone, HardwareConcurrency: cfg.HardwareConcurrency,
			DeviceMemory: cfg.DeviceMemory, GPUVendor: cfg.GPUVendor,
			GPURenderer: cfg.GPURenderer, CanvasSeed: cfg.CanvasSeed,
			AudioSeed: cfg.AudioSeed, WebGLSeed: cfg.WebGLSeed,
		}
		b, _ := json.Marshal(d)
		return string(b)
	})
	wv.Bind("__ghostGetProfile", func() string {
		cfg := p.buildConfig()
		prof := p.br.Profile()
		d := profileDataFull{
			ProfileName: prof.Name, UserAgent: cfg.UserAgent, Platform: cfg.Platform,
			Language: cfg.Language, Languages: cfg.Languages, Timezone: cfg.Timezone,
			HardwareConcurrency: cfg.HardwareConcurrency, DeviceMemory: cfg.DeviceMemory,
			GPUVendor: cfg.GPUVendor, GPURenderer: cfg.GPURenderer,
			CanvasSeed: cfg.CanvasSeed, AudioSeed: cfg.AudioSeed,
			WebGLSeed: cfg.WebGLSeed, FontSeed: cfg.FontSeed,
		}
		b, _ := json.Marshal(d)
		return string(b)
	})
	wv.Bind("__ghostSaveProfile", func(jsonStr string) {
		var cfg profileDataFull
		if err := json.Unmarshal([]byte(jsonStr), &cfg); err != nil {
			return
		}
		prof := *p.br.Profile()
		prof.Browser.UserAgent = cfg.UserAgent
		prof.Hardware.Platform = cfg.Platform
		prof.Network.Timezone = cfg.Timezone
		if cfg.HardwareConcurrency > 0 {
			prof.Hardware.CPUCores = cfg.HardwareConcurrency
		}
		if cfg.DeviceMemory > 0 {
			prof.Hardware.RAMMb = int(cfg.DeviceMemory * 1024)
		}
		if cfg.Language != "" {
			prof.Browser.Languages = []string{cfg.Language}
		}
		p.br.UpdateProfile(&prof)
		p.auditLog.record("settings-save", "profile settings updated for "+prof.Name)
		if err := p.injectPolyfill(); err != nil {
			p.log.Warn("polyfill re-injection after settings save failed", "error", err.Error())
		}
	})
	wv.Bind("__ghostListProfiles", func() string {
		activeID := p.br.Profile().ID
		var items []profileListItem
		if p.identityStore != nil {
			if metas, err := p.identityStore.List(); err == nil {
				for _, m := range metas {
					item := profileListItem{ID: m.ID, Name: m.Name, Active: m.ID == activeID}
					if full, err2 := p.identityStore.Load(m.ID); err2 == nil {
						item.OS = full.Hardware.Platform
						item.Browser = extractBrowserName(full.Browser.UserAgent)
					}
					items = append(items, item)
				}
			}
		}
		if len(items) == 0 {
			prof := p.br.Profile()
			items = []profileListItem{{
				ID: prof.ID, Name: prof.Name,
				OS: prof.Hardware.Platform, Browser: extractBrowserName(prof.Browser.UserAgent),
				Active: true,
			}}
		}
		b, _ := json.Marshal(items)
		return string(b)
	})
	wv.Bind("__ghostSwitchProfile", func(id string) {
		if p.identityStore == nil {
			return
		}
		newProf, err := p.identityStore.Load(id)
		if err != nil {
			p.log.Warn("switch profile: load failed", "id", id, "error", err.Error())
			return
		}
		p.br.UpdateProfile(newProf)
		if p.rotState != nil {
			if rs, e2 := identity.NewRotationState(newProf, p.rotPolicy); e2 == nil {
				p.rotState = rs
			}
		}
		if err2 := p.injectPolyfill(); err2 != nil {
			p.log.Warn("polyfill re-injection after profile switch failed", "error", err2.Error())
		}
		p.auditLog.record("profile-switch", "switched to "+newProf.Name)
		p.log.Info("profile switched", "id", id, "name", newProf.Name)
	})
	wv.Bind("__ghostNavigate", p.handleGhostScheme)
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
	// Inject persistent scripts.
	if err := p.injectPolyfillOn(wv); err != nil {
		p.log.Warn("polyfill injection failed for slot", "error", err.Error())
	}
	p.injectChromeOverlayOn(wv)
	p.injectResizeEdgesOn(wv)
	p.injectKeyboardShortcutsOn(wv)
	p.bindEventBridgeOn(wv)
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
	wv.Init(`(function(){
if(window!==window.top)return;
function pageURL(){return location.protocol==='data:'?window.__ghostPageURL:location.href;}
let lastURL,lastTitle;
function report(){
 const url=pageURL();
 if(!url||(url===lastURL&&document.title===lastTitle))return;
 lastURL=url;lastTitle=document.title;
 window.__ghostPageChanged(url,document.title);
}
document.addEventListener('DOMContentLoaded',()=>{
 report();
 if(document.head)new MutationObserver(report).observe(document.head,{childList:true,characterData:true,subtree:true});
});
window.addEventListener('pageshow',report);
window.addEventListener('load',()=>{report();window.__ghostOnNavDone(pageURL()||'');});
window.addEventListener('hashchange',report);
window.addEventListener('popstate',report);
if(window.navigation){
 navigation.addEventListener('navigate',e=>window.__ghostOnNavStart(e.destination.url));
 navigation.addEventListener('currententrychange',report);
}
})();`)
}

func extractBrowserName(ua string) string {
	switch {
	case strings.Contains(ua, "Chrome"):
		return "Chrome"
	case strings.Contains(ua, "Firefox"):
		return "Firefox"
	case strings.Contains(ua, "Safari"):
		return "Safari"
	default:
		return "Browser"
	}
}

type profileConfig struct {
	UserAgent           string   `json:"userAgent"`
	AppVersion          string   `json:"appVersion"`
	Vendor              string   `json:"vendor"`
	VendorSub           string   `json:"vendorSub"`
	Product             string   `json:"product"`
	ProductSub          string   `json:"productSub"`
	Languages           []string `json:"languages"`
	Language            string   `json:"language"`
	DoNotTrack          string   `json:"doNotTrack"`
	CookieEnabled       bool     `json:"cookieEnabled"`
	HardwareConcurrency int      `json:"hardwareConcurrency"`
	DeviceMemory        float64  `json:"deviceMemory"`
	MaxTouchPoints      int      `json:"maxTouchPoints"`
	Platform            string   `json:"platform"`
	ScreenWidth         int      `json:"screenWidth"`
	ScreenHeight        int      `json:"screenHeight"`
	ScreenAvailWidth    int      `json:"screenAvailWidth"`
	ScreenAvailHeight   int      `json:"screenAvailHeight"`
	ColorDepth          int      `json:"colorDepth"`
	PixelDepth          int      `json:"pixelDepth"`
	DevicePixelRatio    float64  `json:"devicePixelRatio"`
	CanvasSeed          int64    `json:"canvasSeed"`
	AudioSeed           int64    `json:"audioSeed"`
	WebGLSeed           int64    `json:"webglSeed"`
	FontSeed            int64    `json:"fontSeed"`
	GPUVendor           string   `json:"gpuVendor"`
	GPURenderer         string   `json:"gpuRenderer"`
	Timezone            string   `json:"timezone"`
}

func (p *WebViewPanel) buildConfig() *profileConfig {
	prof := p.br.Profile()
	hw := &prof.Hardware
	br := &prof.Browser
	sc := &prof.Screen
	no := &prof.Noise
	langs := br.Languages
	if len(langs) == 0 {
		langs = []string{"en-US", "en"}
	}
	return &profileConfig{
		UserAgent:           br.UserAgent,
		AppVersion:          br.AppVersion,
		Vendor:              br.Vendor,
		VendorSub:           br.VendorSub,
		Product:             br.Product,
		ProductSub:          br.ProductSub,
		Languages:           langs,
		Language:            br.PrimaryLanguage(),
		DoNotTrack:          br.DoNotTrack,
		CookieEnabled:       br.CookieEnabled,
		HardwareConcurrency: hw.CPUCores,
		DeviceMemory:        hw.DeviceMemoryGB(),
		MaxTouchPoints:      hw.MaxTouchPoints,
		Platform:            hw.Platform,
		ScreenWidth:         sc.Width,
		ScreenHeight:        sc.Height,
		ScreenAvailWidth:    sc.AvailWidth,
		ScreenAvailHeight:   sc.AvailHeight,
		ColorDepth:          sc.ColorDepth,
		PixelDepth:          sc.PixelDepth,
		DevicePixelRatio:    sc.DevicePixelRatio,
		CanvasSeed:          no.CanvasSeed,
		AudioSeed:           no.AudioSeed,
		WebGLSeed:           no.WebGLSeed,
		FontSeed:            no.FontSeed,
		GPUVendor:           hw.GPUVendor,
		GPURenderer:         hw.GPURenderer,
		Timezone:            prof.Network.Timezone,
	}
}

func (p *WebViewPanel) injectPolyfill() error {
	for _, page := range p.pages {
		if err := p.injectPolyfillOn(page); err != nil {
			return err
		}
	}
	return nil
}

func (p *WebViewPanel) injectPolyfillOn(wv webview2.WebView) error {
	cfg := p.buildConfig()
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal profile config: %w", err)
	}
	polyfill := fmt.Sprintf(`(function(){
'use strict';
const _ghost=Object.freeze(%s);
Object.defineProperty(window,'__ghost',{value:_ghost,writable:false});
function def(obj,prop,val){try{Object.defineProperty(obj,prop,{get:function(){return val;},configurable:false,enumerable:true});}catch(e){}}
var nav=window.navigator;
def(nav,'userAgent',_ghost.userAgent);def(nav,'appVersion',_ghost.appVersion);
def(nav,'vendor',_ghost.vendor);def(nav,'vendorSub',_ghost.vendorSub);
def(nav,'product',_ghost.product);def(nav,'productSub',_ghost.productSub);
def(nav,'languages',Object.freeze(_ghost.languages.slice()));
def(nav,'language',_ghost.language);def(nav,'doNotTrack',_ghost.doNotTrack||null);
def(nav,'cookieEnabled',_ghost.cookieEnabled);
def(nav,'hardwareConcurrency',_ghost.hardwareConcurrency);
def(nav,'deviceMemory',_ghost.deviceMemory);
def(nav,'maxTouchPoints',_ghost.maxTouchPoints);
def(nav,'platform',_ghost.platform);
var scr=window.screen;
def(scr,'width',_ghost.screenWidth);def(scr,'height',_ghost.screenHeight);
def(scr,'availWidth',_ghost.screenAvailWidth);def(scr,'availHeight',_ghost.screenAvailHeight);
def(scr,'colorDepth',_ghost.colorDepth);def(scr,'pixelDepth',_ghost.pixelDepth);
def(window,'devicePixelRatio',_ghost.devicePixelRatio);
if(_ghost.canvasSeed!==0){var oTDU=HTMLCanvasElement.prototype.toDataURL;var oGID=CanvasRenderingContext2D.prototype.getImageData;var _s=_ghost.canvasSeed;function lcg(s){return((s*1664525+1013904223)&0xFFFFFFFF)>>>0;}HTMLCanvasElement.prototype.toDataURL=function(type,quality){var ctx=this.getContext('2d');if(ctx){var id=oGID.call(ctx,0,0,this.width,this.height);var s=_s;for(var i=0;i<id.data.length;i+=4){s=lcg(s);id.data[i]^=(s&0x01);id.data[i+1]^=((s>>1)&0x01);id.data[i+2]^=((s>>2)&0x01);}ctx.putImageData(id,0,0);}return oTDU.call(this,type,quality);};}
var oGP=WebGLRenderingContext.prototype.getParameter;WebGLRenderingContext.prototype.getParameter=function(p){var e=this.getExtension('WEBGL_debug_renderer_info');if(e){if(p===e.UNMASKED_VENDOR_WEBGL)return _ghost.gpuVendor;if(p===e.UNMASKED_RENDERER_WEBGL)return _ghost.gpuRenderer;}return oGP.call(this,p);};
if(_ghost.timezone){var oRO=Intl.DateTimeFormat.prototype.resolvedOptions;Intl.DateTimeFormat.prototype.resolvedOptions=function(){var o=oRO.call(this);o.timeZone=_ghost.timezone;return o;};var _tzOff=(function(){try{var now=Date.now();var parts=new Intl.DateTimeFormat('en-US',{timeZone:_ghost.timezone,year:'numeric',month:'numeric',day:'numeric',hour:'numeric',minute:'numeric',second:'numeric',hour12:false}).formatToParts(new Date(now));var v={};parts.forEach(function(p){if(p.type!=='literal')v[p.type]=parseInt(p.value,10);});var tzMs=Date.UTC(v.year,v.month-1,v.day,v.hour%%24,v.minute,v.second);return Math.round((now-tzMs)/60000);}catch(e){return 0;}})();Date.prototype.getTimezoneOffset=function(){return _tzOff;};}
if(typeof navigator.getBattery==='function'){try{Object.defineProperty(navigator,'getBattery',{value:function(){return Promise.resolve({charging:true,chargingTime:0,dischargingTime:Infinity,level:1.0,addEventListener:function(){},removeEventListener:function(){},dispatchEvent:function(){return true;}});},configurable:false,writable:false,enumerable:true});}catch(e){}}
try{var _ep=Object.setPrototypeOf([],PluginArray.prototype);var _em=Object.setPrototypeOf([],MimeTypeArray.prototype);Object.defineProperty(navigator,'plugins',{get:function(){return _ep;},configurable:false,enumerable:true});Object.defineProperty(navigator,'mimeTypes',{get:function(){return _em;},configurable:false,enumerable:true});try{Object.defineProperty(navigator,'pdfViewerEnabled',{get:function(){return false;},configurable:false,enumerable:true});}catch(e){}}catch(e){}
(function(){var _mm=window.matchMedia;window.matchMedia=function(q){if(typeof q==='string'&&/prefers-color-scheme/.test(q)){var mql={matches:false,media:q,onchange:null};mql.addListener=mql.removeListener=mql.addEventListener=mql.removeEventListener=function(){};mql.dispatchEvent=function(){return false;};return mql;}return _mm.call(window,q);};})();
if(_ghost.fontSeed!==0){var _origMT=CanvasRenderingContext2D.prototype.measureText;var _fSeed=_ghost.fontSeed>>>0;CanvasRenderingContext2D.prototype.measureText=function(text){var r=_origMT.call(this,text);var h=_fSeed;for(var i=0;i<text.length;i++){h=(Math.imul(h^text.charCodeAt(i),0x9e3779b9))>>>0;}var noise=(h/0xFFFFFFFF)*0.02;var out={width:r.width+noise};['actualBoundingBoxLeft','actualBoundingBoxRight','fontBoundingBoxAscent','fontBoundingBoxDescent','actualBoundingBoxAscent','actualBoundingBoxDescent'].forEach(function(k){if(k in r)out[k]=r[k];});return out;};}
if(_ghost.canvasSeed!==0){var _oTB=HTMLCanvasElement.prototype.toBlob;HTMLCanvasElement.prototype.toBlob=function(cb,type,quality){var ctx=this.getContext('2d');if(ctx){var id=oGID.call(ctx,0,0,this.width,this.height);var s2=_s;for(var i=0;i<id.data.length;i+=4){s2=lcg(s2);id.data[i]^=(s2&0x01);id.data[i+1]^=((s2>>1)&0x01);id.data[i+2]^=((s2>>2)&0x01);}ctx.putImageData(id,0,0);}_oTB.call(this,cb,type,quality);};}
if(typeof WebGL2RenderingContext!=='undefined'){var _oGP2=WebGL2RenderingContext.prototype.getParameter;WebGL2RenderingContext.prototype.getParameter=function(p){var e=this.getExtension('WEBGL_debug_renderer_info');if(e){if(p===e.UNMASKED_VENDOR_WEBGL)return _ghost.gpuVendor;if(p===e.UNMASKED_RENDERER_WEBGL)return _ghost.gpuRenderer;}return _oGP2.call(this,p);};}
if(_ghost.audioSeed!==0&&typeof AudioBuffer!=='undefined'){var _aGCD=AudioBuffer.prototype.getChannelData;var _aSeed=_ghost.audioSeed;AudioBuffer.prototype.getChannelData=function(ch){var arr=_aGCD.call(this,ch);var s=(_aSeed^(ch*0x9e3779b9))>>>0;for(var i=0;i<arr.length;i+=100){s=(Math.imul(s,1664525)+1013904223)>>>0;arr[i]+=(s/0xFFFFFFFF-0.5)*1e-7;}return arr;};}
if(window.performance&&performance.now){var _oPNow=performance.now.bind(performance);performance.now=function(){return Math.floor(_oPNow()*10)/10;};}
try{if('connection' in navigator){Object.defineProperty(navigator,'connection',{get:function(){return undefined;},configurable:false,enumerable:true});}}catch(e){}
})();`, string(cfgJSON))
	wv.Init(polyfill)
	p.log.Info("polyfill injected", "profile_id", p.br.Profile().ID)
	return nil
}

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
	if p.hasTools(v) {
		v.toolsOpen = !v.toolsOpen
		if !v.toolsOpen {
			win.ShowWindow(v.devTools, win.SW_HIDE)
		}
		p.layout()
		return
	}
	if p.devToolsPending != nil {
		if p.devToolsPending != v {
			v.toolsOpen = !v.toolsOpen
		}
		return
	}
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
		defer func() {
			if !p.shuttingDown && p.wv != owner && p.wv.toolsOpen && p.wv.devTools == 0 {
				p.EmbedDevToolsToggle()
			}
		}()
		if devHWND == 0 || p.shuttingDown || owner.closed {
			return
		}
		owner.devTools = devHWND
		owner.toolsOpen = true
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
// Must be called after go-webview2's own WM_SIZE/Resize so our PutBounds
// overrides the auto-fill that Resize performs.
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

func (p *WebViewPanel) handleGhostScheme(url string) string {
	return fmt.Sprintf(`<p>ghost: %s</p>`, url)
}
