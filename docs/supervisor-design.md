# Browser Window & Startup Design

[How Ghost-Silicon works](how-it-works.md) traces a complete session through the code.

## Startup Sequence (`cmd/ghost-silicon/main.go`)

```
run()
  │
  ├─ 1. Parse CLI flags
  │       --config   path to ghost-silicon.yaml (auto-discovered if empty)
  │       --headless supervisor-only mode, no GUI
  │       --version  print and exit
  │
  ├─ 2. Config discovery  (exe dir → parent dir → %APPDATA%)
  │
  ├─ 3. bootstrap.Run()
  │       — structured logger
  │       — config load + validation
  │       — audit trail
  │
  ├─ 4. storage.Migrate()  (schema migrations)
  │
  ├─ 5. Profile store open
  │
  ├─ 6. resolveProfile()
  │       1. Load default_profile ID from store
  │       2. Load first profile in store
  │       3. Auto-generate from windows11-desktop template
  │       4. Error (startup aborts)
  │
  ├─ 7. newSessionID()  — crypto/rand 16-byte hex
  │
  ├─ 8. filesystem.CreateSessionLayout()
  │       %APPDATA%\ghost-silicon\sessions\<session-id>\
  │
  ├─ 9. [GUI] browser.RunSetupWizard()
  │       — go-webview2 window, blocks until Launch or close
  │       — returns *SetupResult{Profile, SearchEngineURL}
  │       — nil result = user cancelled, process exits cleanly
  │
  ├─ 10. IPC bridge  (named pipe + JSON-RPC)
  │
  ├─ 11. [if engine.executable set] Renderer adapter + runtime
  │
  ├─ 12. lc.Start(ctx)  — ordered hook start
  │
  ├─ 13. [headless] signal wait → lc.Stop() → return
  │
  └─ 14. [GUI] browser.NewWindow() → win.Open()  ← blocks (Walk message loop)
              → win closed → cancel() → lc.Stop()
```

## Setup Wizard (`pkg/browser/setup.go`)

Shown on every launch in GUI mode. Uses a standalone go-webview2 window
with `wv.Run()` as its own message loop (independent of Walk).

The wizard collects five choices and converts them into a `*SetupResult`:

| Choice | Profile field(s) set |
|---|---|
| OS preset | `Hardware.Platform`, `Hardware.CPUCores`, `Hardware.RAMMb`, `Screen.*` |
| GPU preset | `Hardware.GPUVendor`, `Hardware.GPURenderer` |
| Browser identity | `Browser.UserAgent`, `Browser.AppVersion`, `Browser.Vendor`, `Browser.ProductSub` |
| Language / Timezone | `Browser.Languages`, `Network.Timezone` |
| Search engine | `SetupResult.SearchEngineURL` (passed to `WindowOptions`) |

User-Agent strings are OS-aware: picking "macOS" with "Google Chrome 125"
produces a macOS UA; picking "Windows 11" with the same browser produces a
Windows UA. The `uaForPlatform` helper picks the right variant.

Bindings used:
- `__setupDone(jsonStr)` — called on Launch; unmarshals choice JSON, then `PostMessage(WM_CLOSE)`
- `__setupMinimize`, `__setupClose`, `__setupDrag` — window controls

## Browser Window (`pkg/browser/window.go`)

`Window` owns the Walk `MainWindow` (hidden, message-loop only) and the
`WebViewPanel` which holds the real go-webview2 window.

Construction (`NewWindow`) sets defaults; `Open()` does the real work:

1. Create Walk `MainWindow`, remove `WS_CAPTION`, restore DWM shadow
2. Hide the Walk HWND — only the WebView2 window is visible to the user
3. Build menu bar + `Actions`
4. Open `BookmarkStore` + `BrowsingHistoryStore` (JSON files in the browser profile)
5. Create `DownloadManager`
6. Create `WebViewPanel` with the search URL from `WindowOptions`
7. Restore the active tab or navigate to `ghost://newtab` during panel creation
8. Wire action callbacks (`wireActions`) and WebView event callbacks
9. `mw.Run()` — blocks until window closed

`Window.Close()` is safe to call from any goroutine (posts to UI thread via
`mw.Synchronize`).

## WebViewPanel (`pkg/browser/webview.go`)

Go sets the toolbar bounds on the top-level WebView2 controller and
positions the active tab's child window below it using the window DPI.

| Function | Role |
|---|---|
| `ui/toolbar.html` | Tab strip, navigation buttons, address bar and window controls |
| `injectPolyfillOn()` | Profile values for each page |
| `ui/scripts/overlay.js` | Context menu, download shelf and find bar |
| `ui/scripts/resize.js` | Resize gestures near the window border |

### Tab state and navigation

`tab_manager_windows.go` queues toolbar and keyboard commands on the UI
thread. Creating a WebView2 controller runs a nested Windows message loop,
so further commands wait until the current transition finishes. Each live
controller belongs to a stable tab ID. Go loads the selected tab on startup
and creates other restored controllers on first selection. It converts
internal `ghost://` pages to HTML data URLs for navigation.

### Search engine

The wizard passes the selected search URL through `WindowOptions`. The
toolbar reads `window.__tbSearchURL` for the address bar. The page context
menu receives the same prefix as `_searchURL`.

## Lifecycle Manager (`internal/app/lifecycle`)

Ordered start / stop hooks:

| Name | Registered when | Start | Stop |
|---|---|---|---|
| `ipc-bridge` | always | Open named pipe, begin serving conns | Close pipe listener |
| `renderer` | `engine.executable != ""` | Start the mock adapter | Terminate + Wait |

Stop hooks run LIFO (last registered = first stopped).

## Shutdown

### GUI mode
1. Walk message loop exits (window closed or `mw.Close()` called)
2. `cancel()` propagates to all goroutines
3. `lc.Stop(shutCtx)` — LIFO hook order

### Headless mode
1. `SIGINT` or `SIGTERM` received
2. `cancel()` propagates
3. `lc.Stop(shutCtx)` — LIFO hook order

Both paths respect `app.shutdown_timeout` (default 15 s). If the timeout
is exceeded the process returns an error.
