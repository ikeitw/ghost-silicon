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

func TestDevToolsBinding(t *testing.T) {
	// Detect changes to the private fields used by openDevToolsWindow without
	// creating a window or calling COM on the test thread.
	wv, ok := reflect.TypeFor[edge.Chromium]().FieldByName("webview")
	if !ok || wv.Type != reflect.TypeFor[*edge.ICoreWebView2]() {
		t.Fatal("Chromium.webview has changed")
	}
	vtbl, ok := wv.Type.Elem().FieldByName("vtbl")
	if !ok || vtbl.Type.Kind() != reflect.Pointer {
		t.Fatal("ICoreWebView2.vtbl has changed")
	}
	fn, ok := vtbl.Type.Elem().FieldByName("OpenDevToolsWindow")
	if !ok || fn.Type.Kind() != reflect.Uintptr {
		t.Fatal("OpenDevToolsWindow binding has changed")
	}
}
