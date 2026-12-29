package browser

import (
	"encoding/json"
	"fmt"
	"reflect"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
	"github.com/lxn/win"
)

// The WebView2 convenience constructor always creates a top-level window
// and posts WM_QUIT when it is destroyed. Only the toolbar owns that window.
// Each page instead embeds a controller in a child HWND of the same host.
type browserView struct {
	webview2.WebView // top-level window operations
	engine           *edge.Chromium
	child            win.HWND
	handlers         map[string]reflect.Value
	closed           bool
	lowMemory        bool
	idle             *time.Timer
	generation       uint64
	devTools         win.HWND
	toolsOpen        bool
}

func wrapView(host webview2.WebView, c *edge.Chromium, child win.HWND) *browserView {
	v := &browserView{WebView: host, engine: c, child: child, handlers: make(map[string]reflect.Value)}
	c.MessageCallback = v.receive
	if child == 0 {
		// Browser zoom must never scale or clip the controls above the page.
		if settings, err := c.GetSettings(); err == nil && settings != nil {
			_ = settings.PutIsZoomControlEnabled(false)
			releaseCOM(unsafe.Pointer(settings))
		}
	}
	c.Init(bindingsScript)
	return v
}

func (p *WebViewPanel) newPage() (*browserView, error) {
	class, _ := syscall.UTF16PtrFromString("STATIC")
	// Background pages need a real viewport for their first layout, too.
	var r win.RECT
	win.GetClientRect(p.wvHWND, &r)
	top := int32(p.toolbarHeight())
	hwnd := win.CreateWindowEx(0, class, nil, win.WS_CHILD|win.WS_CLIPCHILDREN|win.WS_CLIPSIBLINGS,
		0, top, max(1, r.Right), max(1, r.Bottom-top), p.wvHWND, 0, 0, nil)
	if hwnd == 0 {
		return nil, fmt.Errorf("cannot create tab window")
	}
	c := edge.NewChromium()
	c.DataPath = p.userDataDir
	c.SetPermission(edge.CoreWebView2PermissionKindClipboardRead, edge.CoreWebView2PermissionStateAllow)
	if !c.Embed(uintptr(hwnd)) || c.GetController() == nil {
		win.DestroyWindow(hwnd)
		return nil, fmt.Errorf("cannot embed WebView2 in tab")
	}
	v := wrapView(p.toolbarWv.WebView, c, hwnd)
	c.Resize()
	if settings, err := c.GetSettings(); err == nil && settings != nil {
		_ = settings.PutAreDefaultContextMenusEnabled(false)
		_ = settings.PutAreDevToolsEnabled(false)
		releaseCOM(unsafe.Pointer(settings))
	}
	p.setupContentView(v)
	return v, nil
}

func (v *browserView) Navigate(raw string) {
	if !v.closed {
		v.engine.Navigate(raw)
	}
}
func (v *browserView) SetHtml(html string) {
	if !v.closed {
		v.engine.NavigateToString(html)
	}
}
func (v *browserView) Init(js string) {
	if !v.closed {
		v.engine.Init(js)
	}
}
func (v *browserView) Eval(js string) {
	if !v.closed {
		v.engine.Eval(js)
	}
}

// Walk owns the message loop, so WebView.Run never drains go-webview2's
// private dispatch queue. Resolve replies on the WebView2 callback thread
// and tag each one with the document that requested it.
func (v *browserView) Bind(name string, handler any) error {
	fn := reflect.ValueOf(handler)
	if fn.Kind() != reflect.Func || fn.Type().NumOut() > 1 {
		return fmt.Errorf("unsupported binding %q", name)
	}
	v.handlers[name] = fn
	v.Init(fmt.Sprintf("window.__gsBind && window.__gsBind(%q,%t)", name, fn.Type().NumOut() == 1))
	return nil
}

func (v *browserView) receive(raw string) {
	var msg struct {
		Name string
		Doc  string
		ID   int
		Args []json.RawMessage
	}
	if v.closed || json.Unmarshal([]byte(raw), &msg) != nil {
		return
	}
	fn, ok := v.handlers[msg.Name]
	if !ok || len(msg.Args) != fn.Type().NumIn() {
		return
	}
	args := make([]reflect.Value, len(msg.Args))
	for i, b := range msg.Args {
		arg := reflect.New(fn.Type().In(i))
		if json.Unmarshal(b, arg.Interface()) != nil {
			return
		}
		args[i] = arg.Elem()
	}
	if result := fn.Call(args); len(result) == 1 && msg.ID > 0 {
		data, err := json.Marshal([]any{msg.Doc, msg.ID, result[0].Interface()})
		if err == nil {
			v.Eval("window.__gsReply?.(..." + string(data) + ")")
		}
	}
}

func (v *browserView) Destroy() {
	if v.closed {
		return
	}
	v.closed = true
	if v.devTools != 0 && win.GetParent(v.devTools) == win.GetParent(v.child) && win.GetParent(v.child) != 0 {
		win.PostMessage(v.devTools, win.WM_CLOSE, 0, 0)
	}
	if v.idle != nil {
		v.idle.Stop()
	}
	v.handlers = nil
	v.engine.MessageCallback = nil
	v.engine.WebResourceRequestedCallback = nil
	v.engine.AcceleratorKeyCallback = nil
	if v.child == 0 {
		v.WebView.Destroy()
		return
	}
	_ = v.engine.Hide()
	// The pinned wrapper exposes the controller but not its Close method.
	ctrl := v.engine.GetController()
	table := reflect.ValueOf(ctrl).Elem().FieldByName("vtbl")
	if table.Kind() == reflect.Pointer && !table.IsNil() && table.Elem().Kind() == reflect.Struct {
		closeFn := table.Elem().FieldByName("Close")
		if closeFn.Kind() == reflect.Uintptr && closeFn.Uint() != 0 {
			core := coreView(v.engine)
			env := v.engine.Environment()
			hr, _, _ := syscall.SyscallN(uintptr(closeFn.Uint()), uintptr(unsafe.Pointer(ctrl)))
			if hr == 0 {
				// The pinned edge.Chromium takes one reference each in
				// EnvironmentCompleted and CreateCoreWebView2ControllerCompleted.
				// The latter also calls GetCoreWebView2 and AddRef on its result.
				// Close detaches handlers but does not release those references.
				releaseCOM(core)
				releaseCOM(core)
				releaseCOM(unsafe.Pointer(ctrl))
				releaseCOM(unsafe.Pointer(env))
			}
		}
	}
	win.DestroyWindow(v.child)
}

// All WebView2 interfaces begin with IUnknown. Call on the owning UI thread.
func releaseCOM(ptr unsafe.Pointer) {
	if ptr != nil {
		syscall.SyscallN((*win.IUnknown)(ptr).LpVtbl.Release, uintptr(ptr))
	}
}
