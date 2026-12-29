package browser

import (
	"reflect"
	"syscall"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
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
