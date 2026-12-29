package browser

import (
	"reflect"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// WebView2.h, ICoreWebView2_19. Query the versioned interface before
// accessing its final property. The pinned Go wrapper stops at version 3.
var webView19ID = windows.GUID{Data1: 0x6921f954, Data2: 0x79b0, Data3: 0x437f, Data4: [8]byte{0xa9, 0x97, 0xc8, 0x58, 0x11, 0x89, 0x7c, 0x68}}

type webView19 struct {
	table *struct {
		query, addRef, release           uintptr
		inherited                        [116]uintptr
		getMemoryTarget, putMemoryTarget uintptr
	}
}

func coreView(c *edge.Chromium) unsafe.Pointer {
	if c == nil {
		return nil
	}
	field := reflect.ValueOf(c).Elem().FieldByName("webview")
	if !field.IsValid() || field.Type() != reflect.TypeFor[*edge.ICoreWebView2]() {
		return nil
	}
	return field.UnsafePointer()
}

func (v *browserView) setLowMemory(low bool) {
	if v.closed || v.lowMemory == low {
		return
	}
	core := coreView(v.engine)
	if core == nil {
		return
	}
	var api *webView19
	query := (*webView19)(core).table.query
	hr, _, _ := syscall.SyscallN(query, uintptr(core), uintptr(unsafe.Pointer(&webView19ID)), uintptr(unsafe.Pointer(&api)))
	if hr != 0 || api == nil {
		return
	}
	defer syscall.SyscallN(api.table.release, uintptr(unsafe.Pointer(api)))
	var target uintptr
	if low {
		target = 1
	}
	hr, _, _ = syscall.SyscallN(api.table.putMemoryTarget, uintptr(unsafe.Pointer(api)), target)
	if hr == 0 {
		v.lowMemory = low
	}
}

// Large sessions otherwise retain a full five seconds of recently visited
// pages at the normal memory target. Keep a short grace period for quick
// reversals, without suspending scripts or discarding a controller.
func memoryGrace(live int, sinceNavigation time.Duration) time.Duration {
	// Trimming during the initial resource burst makes the page rebuild its
	// working set. Reserve the shorter interval for established documents.
	if live >= 24 && sinceNavigation >= 5*time.Second {
		return 1500 * time.Millisecond
	}
	return 5 * time.Second
}

// Give rapid switches a grace period. WebView2 can reclaim caches without
// destroying the document, pausing media or rebuilding session history.
func (p *WebViewPanel) backgroundPage(v *browserView) {
	_ = v.engine.Hide()
	win.ShowWindow(v.child, win.SW_HIDE)
	v.generation++
	generation := v.generation
	v.idle = time.AfterFunc(memoryGrace(len(p.pages), time.Since(v.navigatedAt)), func() {
		p.mainWindow.Synchronize(func() {
			if !p.shuttingDown && !v.closed && v != p.wv && v.generation == generation {
				v.setLowMemory(true)
			}
		})
	})
}
