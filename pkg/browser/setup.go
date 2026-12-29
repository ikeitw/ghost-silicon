//go:build windows

package browser

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/lxn/win"

	"ghost-silicon/pkg/identity"
)

// SetupResult is returned by RunSetupWizard.
type SetupResult struct {
	Profile           *identity.Profile
	SearchEngineURL   string
	BrowserProfileID  string
	BrowserProfileDir string
}

// ── wizard window ─────────────────────────────────────────────────────────────

type wizardChoice struct {
	// Profile fields — one of ProfileID (resume) or ProfileName (new).
	ProfileID   string `json:"profileID"`
	ProfileName string `json:"profileName"`
	IsResume    bool   `json:"isResume"`
	// Identity fields — only used when IsResume is false.
	OSPreset        int    `json:"osPreset"`
	GPUPreset       int    `json:"gpuPreset"`
	BrowserPreset   int    `json:"browserPreset"`
	Language        string `json:"language"`
	Timezone        string `json:"timezone"`
	SearchEngineURL string `json:"searchEngineURL"`
}

type setupWin struct {
	wv       webview2.WebView
	hwnd     win.HWND
	choice   *wizardChoice
	cbPtr    uintptr
	profiles *BrowserProfileStore
}

// RunSetupWizard opens the identity-setup wizard and blocks until the user
// clicks Launch or closes the window. Returns nil if the user cancelled.
// profiles is used to list existing accounts and create/load them.
func RunSetupWizard(userDataDir string, profiles *BrowserProfileStore) (*SetupResult, error) {
	sw := &setupWin{profiles: profiles}
	return sw.run(userDataDir)
}

func (sw *setupWin) run(userDataDir string) (*SetupResult, error) {
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		Window:    nil,
		Debug:     false,
		DataPath:  userDataDir,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Ghost-Silicon — Setup",
			Width:  540,
			Height: 680,
			Center: true,
		},
	})
	if wv == nil {
		return nil, fmt.Errorf("setup wizard: failed to create WebView2 instance")
	}
	sw.wv = wv
	sw.hwnd = win.HWND(uintptr(wv.Window()))

	// ── Frameless chrome ──────────────────────────────────────────────────
	curStyle := win.GetWindowLong(sw.hwnd, win.GWL_STYLE)
	win.SetWindowLong(sw.hwnd, win.GWL_STYLE, curStyle&^win.WS_CAPTION|win.WS_CLIPCHILDREN)
	win.SetWindowPos(sw.hwnd, 0, 0, 0, 0, 0,
		win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)

	dwmapi := syscall.NewLazyDLL("dwmapi.dll")
	type dwmMargins struct{ L, R, T, B int32 }
	m := dwmMargins{0, 0, 1, 0}
	dwmapi.NewProc("DwmExtendFrameIntoClientArea").Call(
		uintptr(sw.hwnd), uintptr(unsafe.Pointer(&m)))
	cornerPref := uint32(2)
	dwmapi.NewProc("DwmSetWindowAttribute").Call(
		uintptr(sw.hwnd), 33, uintptr(unsafe.Pointer(&cornerPref)), 4)

	sw.subclassWndProc()

	// ── Window-control bindings ───────────────────────────────────────────
	wv.Bind("__setupMinimize", func() {
		win.PostMessage(sw.hwnd, win.WM_SYSCOMMAND, win.SC_MINIMIZE, 0)
	})
	wv.Bind("__setupClose", func() {
		win.PostMessage(sw.hwnd, win.WM_CLOSE, 0, 0)
	})
	wv.Bind("__setupDrag", func() {
		var pt win.POINT
		win.GetCursorPos(&pt)
		lp := uintptr(pt.Y)<<16 | uintptr(uint16(pt.X))
		win.ReleaseCapture()
		win.PostMessage(sw.hwnd, win.WM_NCLBUTTONDOWN, win.HTCAPTION, lp)
	})

	// ── Launch binding (new profile) ─────────────────────────────────────
	wv.Bind("__setupDone", func(jsonStr string) {
		var ch wizardChoice
		if err := json.Unmarshal([]byte(jsonStr), &ch); err == nil {
			sw.choice = &ch
		}
		win.PostMessage(sw.hwnd, win.WM_CLOSE, 0, 0)
	})

	// ── Resume binding (existing profile) ────────────────────────────────
	wv.Bind("__setupResume", func(id string) {
		sw.choice = &wizardChoice{ProfileID: id, IsResume: true}
		win.PostMessage(sw.hwnd, win.WM_CLOSE, 0, 0)
	})

	// ── Delete / Rename bindings ──────────────────────────────────────────
	wv.Bind("__setupDeleteProfile", func(id string) {
		if sw.profiles != nil {
			_ = sw.profiles.Delete(id)
		}
	})
	wv.Bind("__setupRenameProfile", func(id, name string) {
		if sw.profiles != nil {
			_ = sw.profiles.Rename(id, strings.TrimSpace(name))
		}
	})

	var existingProfiles []*BrowserProfile
	if sw.profiles != nil {
		existingProfiles, _ = sw.profiles.List()
	}
	html := setupPageHTML(existingProfiles)
	wv.Navigate("data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html)))
	wv.Run()
	wv.Destroy()

	if sw.choice == nil {
		return nil, nil
	}
	return sw.buildResult(sw.choice)
}

// subclassWndProc replaces the window proc to strip the non-client area:
//   - WM_NCCALCSIZE → return 0 (no NC border — entire rect is client area)
//   - WM_NCHITTEST → return HTCLIENT (lets WebView2 receive all pointer events)
//
// This gives us a truly frameless window while the DWM attributes added above
// preserve shadow and rounded corners.
func (sw *setupWin) subclassWndProc() {
	const (
		gwlpWndProc  = ^uintptr(3)
		wmNcCalcSize = uintptr(0x0083)
		wmNcHitTest  = uintptr(0x0084)
		htClient     = uintptr(1)
	)
	user32 := syscall.NewLazyDLL("user32.dll")
	getPtr := user32.NewProc("GetWindowLongPtrW")
	setPtr := user32.NewProc("SetWindowLongPtrW")
	callProc := user32.NewProc("CallWindowProcW")

	orig, _, _ := getPtr.Call(uintptr(sw.hwnd), gwlpWndProc)
	cb := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		switch msg {
		case wmNcCalcSize:
			if wp != 0 {
				return 0
			}
		case wmNcHitTest:
			return htClient
		}
		r, _, _ := callProc.Call(orig, h, msg, wp, lp)
		return r
	})
	sw.cbPtr = cb
	setPtr.Call(uintptr(sw.hwnd), gwlpWndProc, cb)
}

// ── HTML ──────────────────────────────────────────────────────────────────────

func setupPageHTML(existing []*BrowserProfile) string {
	var osOpts, gpuOpts, brOpts strings.Builder
	for i, p := range wizardOSPresets {
		fmt.Fprintf(&osOpts, `<option value="%d">%s</option>`, i, p.Label)
	}
	for i, p := range wizardGPUPresets {
		fmt.Fprintf(&gpuOpts, `<option value="%d">%s</option>`, i, p.Label)
	}
	for i, p := range wizardBrowserPresets {
		fmt.Fprintf(&brOpts, `<option value="%d">%s</option>`, i, p.Label)
	}

	// Build per-browser default search engine map for JS auto-select.
	var seMap strings.Builder
	seMap.WriteString("{")
	for i, p := range wizardBrowserPresets {
		if i > 0 {
			seMap.WriteString(",")
		}
		fmt.Fprintf(&seMap, `"%d":"%s"`, i, p.DefaultSearch)
	}
	seMap.WriteString("}")

	// Serialize existing profiles as a JSON array for the profile picker.
	type profileItem struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		LastUsed string `json:"lastUsed"`
	}
	items := make([]profileItem, 0, len(existing))
	for _, p := range existing {
		items = append(items, profileItem{
			ID:       p.ID,
			Name:     p.Name,
			LastUsed: p.LastUsed.Format("Jan 2, 2006"),
		})
	}
	profilesJSON, _ := json.Marshal(items)

	page := strings.ReplaceAll(setupPageTemplate, "{{OS_OPTIONS}}", osOpts.String())
	page = strings.ReplaceAll(page, "{{GPU_OPTIONS}}", gpuOpts.String())
	page = strings.ReplaceAll(page, "{{BROWSER_OPTIONS}}", brOpts.String())
	page = strings.ReplaceAll(page, "{{SE_MAP}}", seMap.String())
	page = strings.ReplaceAll(page, "{{PROFILES_JSON}}", string(profilesJSON))
	return page
}

//go:embed ui/setup.html
var setupPageTemplate string
