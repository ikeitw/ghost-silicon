package browser

import (
	"reflect"
	"testing"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
)

func TestExtractChromium(t *testing.T) {
	type host struct {
		webview2.WebView
		browser any
	}
	c := &edge.Chromium{}
	if got := extractChromium(&host{browser: c}); got != c {
		t.Fatal("expected the original Chromium instance")
	}
	for _, wv := range []webview2.WebView{nil, (*host)(nil), &host{}, &host{browser: new(int)}} {
		if extractChromium(wv) != nil {
			t.Fatal("expected no Chromium instance")
		}
	}
}

func TestWebViewBindings(t *testing.T) {
	// Detect changes to the private fields used by callWebViewMethod without
	// creating a window or calling COM on the test thread.
	wv, ok := reflect.TypeFor[edge.Chromium]().FieldByName("webview")
	if !ok || wv.Type != reflect.TypeFor[*edge.ICoreWebView2]() {
		t.Fatal("Chromium.webview has changed")
	}
	vtbl, ok := wv.Type.Elem().FieldByName("vtbl")
	if !ok || vtbl.Type.Kind() != reflect.Pointer {
		t.Fatal("ICoreWebView2.vtbl has changed")
	}
	for _, name := range []string{"OpenDevToolsWindow", "GoBack", "GoForward", "Reload", "Stop"} {
		fn, ok := vtbl.Type.Elem().FieldByName(name)
		if !ok || fn.Type.Kind() != reflect.Uintptr {
			t.Fatalf("%s binding has changed", name)
		}
	}
	controller, ok := reflect.TypeFor[edge.ICoreWebView2Controller]().FieldByName("vtbl")
	if !ok || controller.Type.Kind() != reflect.Pointer {
		t.Fatal("ICoreWebView2Controller.vtbl has changed")
	}
	closeFn, ok := controller.Type.Elem().FieldByName("Close")
	if !ok || closeFn.Type.Kind() != reflect.Uintptr {
		t.Fatal("controller Close binding has changed")
	}
}
