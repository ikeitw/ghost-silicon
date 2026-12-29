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

func TestTabBindingDispatch(t *testing.T) {
	var calls int
	view := &browserView{handlers: map[string]reflect.Value{
		"select": reflect.ValueOf(func(id int) {
			calls++
			if id != 3 {
				t.Errorf("selected tab %d", id)
			}
		}),
	}}
	for _, invalid := range []string{
		"{", `{"name":"unregistered"}`, `{"name":"select"}`,
		`{"name":"select","args":["bad"]}`, `{"name":"select","args":[3,4]}`,
	} {
		view.receive(invalid)
	}
	const message = `{"name":"select","args":[3]}`
	view.receive(message)
	view.closed = true
	view.receive(message)
	if calls != 1 {
		t.Fatalf("dispatched %d times, want one valid message before close", calls)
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
	for _, name := range []string{"OpenDevToolsWindow", "GetBrowserProcessID", "GoBack", "GoForward", "Reload", "Stop"} {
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

func TestInternalBindingRequiresViewKey(t *testing.T) {
	v := &browserView{internalKey: "own-key", handlers: map[string]reflect.Value{}}
	calls := 0
	v.bindInternal("__ghostClearHistory", func() { calls++ })
	for _, name := range []string{"__ghostClearHistory", "other-key__ghostClearHistory", "own-key__ghostClearHistory"} {
		v.receive(`{"name":"` + name + `","args":[]}`)
	}
	if calls != 1 {
		t.Fatalf("internal handler called %d times", calls)
	}
}
