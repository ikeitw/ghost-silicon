# Ghost-Silicon Architecture

[How Ghost-Silicon works](how-it-works.md) traces a complete session through the code.

## Overview

Ghost-Silicon uses Windows WebView2 for its toolbar and content. The setup
wizard selects the profile used for the current browser session. A script
injected at document creation changes selected JavaScript API values.

```
┌──────────────────────────────────────────────────────────────────┐
│  ghost-silicon.exe                                               │
│                                                                  │
│  ┌──────────────┐   first run    ┌───────────────────────────┐  │
│  │  Setup       │ ─────────────▶ │  Identity Profile         │  │
│  │  Wizard      │                │  (OS / GPU / UA / Search) │  │
│  └──────────────┘                └──────────┬────────────────┘  │
│                                             │                   │
│  ┌──────────────────────────────────────────▼───────────────┐   │
│  │  Browser Window  (Walk MainWindow + go-webview2)         │   │
│  │                                                          │   │
│  │  ┌────────────────────────────────────────────────────┐  │   │
│  │  │  WebView2 toolbar and content controllers         │  │   │
│  │  │                                                    │  │   │
│  │  │  ┌──────────────────────────────────────────────┐  │  │   │
│  │  │  │  Toolbar WebView2 (82 CSS pixels high)       │  │  │   │
│  │  │  │  — tab strip, address bar, nav buttons       │  │  │   │
│  │  │  │  — window controls (min / max / close)       │  │  │   │
│  │  │  └──────────────────────────────────────────────┘  │  │   │
│  │  │                                                    │  │   │
│  │  │  ┌──────────────────────────────────────────────┐  │  │   │
│  │  │  │  Identity Polyfill  (injected on doc create) │  │  │   │
│  │  │  │  — overrides navigator.*, screen.*, WebGL    │  │  │   │
│  │  │  │  — canvas / audio / font noise seeds         │  │  │   │
│  │  │  └──────────────────────────────────────────────┘  │  │   │
│  │  │                                                    │  │   │
│  │  │  Web content (any site / ghost:// pages)           │  │   │
│  │  └────────────────────────────────────────────────────┘  │   │
│  │                                                          │   │
│  │  Bookmarks │ History │ Downloads │ Content Blocker       │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  IPC bridge  (named pipe + JSON-RPC, for external adapters)     │
│  Lifecycle manager  (ordered start / stop hooks)                │
└──────────────────────────────────────────────────────────────────┘
```

## Startup Sequence

```
main()
  │
  ├─ CLI flags (--config, --headless, --version)
  ├─ Config discovery (exe dir → parent dir → %APPDATA%)
  ├─ bootstrap.Run()  — logging, config, audit trail
  ├─ storage.Migrate()
  ├─ profile store open
  ├─ session ID + filesystem layout created
  │
  ├─ [GUI mode] RunSetupWizard()
  │     └─ User picks OS, GPU, browser UA, timezone, search engine
  │        Returns *SetupResult{Profile, SearchEngineURL}
  │
  ├─ IPC bridge start  (named pipe listener + JSON-RPC server)
  │
  ├─ browser.NewWindow() + win.Open()
  │     ├─ Walk MainWindow (hidden, message-loop only)
  │     ├─ WebView2 host for the toolbar and child windows
  │     ├─ Restore the tab list and create the selected page
  │     ├─ Identity polyfill injected (AddScriptToExecuteOnDocumentCreated)
  │     ├─ Toolbar WebView2 loads its own HTML
  │     ├─ ghost:// bindings registered
  │     └─ Navigate to the restored URL or ghost://newtab
  │
  └─ mw.Run()  ← Walk message loop, blocks until window closed
```

## Core Components

### Setup Wizard (`pkg/browser/setup.go`)

A go-webview2 window shown on every launch. The user selects:
- **OS preset** — sets `navigator.platform`, screen dimensions, CPU cores, RAM
- **GPU** — sets WebGL `UNMASKED_VENDOR_WEBGL` / `UNMASKED_RENDERER_WEBGL`
- **Browser identity** — sets the complete User-Agent string (OS-appropriate variant)
- **Language / Timezone** — sets `navigator.languages` and `Intl.DateTimeFormat`
- **Search engine** — URL prefix used when typing text in the address bar

Returns a `*SetupResult{Profile *identity.Profile, SearchEngineURL string}`.

### Identity Profile (`pkg/identity`)

Every value exposed to the browser engine flows through a `Profile` struct.
The profile is created by the setup wizard and may change through profile switching or rotation.

Subsections:
- `Hardware` — platform, CPU cores, RAM, GPU vendor + renderer
- `Browser` — UserAgent, AppVersion, Vendor, ProductSub, Languages
- `Screen` — width, height, availHeight, colorDepth, devicePixelRatio, orientation
- `Network` — timezone
- `Noise` — canvas, audio, WebGL, font noise seeds
- `Storage` — API enablement flags
- `Permissions` — per-API permission states

### Identity Polyfill (`pkg/browser/identity_script_windows.go` → `injectPolyfill`)

Injected via `AddScriptToExecuteOnDocumentCreated`. It overrides:
- `navigator.userAgent`, `appVersion`, `vendor`, `platform`, `hardwareConcurrency`,
  `deviceMemory`, `languages`, `language`, `cookieEnabled`
- `screen.width/height/availWidth/availHeight/colorDepth/pixelDepth/orientation`
- `window.devicePixelRatio`
- `Intl.DateTimeFormat` prototype — timezone
- WebGL `getParameter(UNMASKED_VENDOR/RENDERER_WEBGL)`
- `HTMLCanvasElement.toDataURL/toBlob/getImageData` — deterministic noise
- `AudioContext.createAnalyser` / `getChannelData` — deterministic noise

### Toolbar and content (`pkg/browser/webview.go`)

The host WebView2 renders the embedded `ui/toolbar.html`. The toolbar sends
commands through `__tbCommand` and receives snapshots through `_tbRender`.
Go owns tab IDs, order and selection in `tab_state_windows.go` and saves
them with URLs and titles in the browser profile's `tabs.json`.

Each live tab has a WebView2 controller in a child window below the toolbar.
Switching tabs hides the old window and shows the selected one. Page events
update the owning tab even when multiple tabs have the same URL.
`ui/scripts/overlay.js` adds the context menu, find bar and download shelf.

`tab_memory_windows.go` requests a lower memory target through
`ICoreWebView2_19` after five seconds in the background. The timer checks
the tab's generation and visibility on the UI thread before changing its
target. The controller and document stay alive. Each page also owns its
docked DevTools handle and remembers whether the panel was open.

### Internal pages

The browser turns `ghost://` URLs into HTML data URLs. The built-in pages
include `newtab`, `bookmarks`, `history`, `downloads`, `privacy`, `profiles`,
`settings`, `network` and `audit`.

### Browser Features

| Feature | Implementation |
|---|---|
| Bookmarks | `BookmarkStore` (JSON file at `<browser-profile>/bookmarks.json`) |
| History | `BrowsingHistoryStore` (JSON file at `<browser-profile>/history.json`) |
| Downloads | `DownloadManager` (in-memory, wired to `__ghostDownloadStarted`) |
| Content blocking | `Blocker` (host blocklist from `pkg/browser/blocklist.txt`) |
| DevTools | `EmbedDevToolsToggle` (F12 via `ICoreWebView2.OpenDevToolsWindow`) |
| Zoom | `WebViewPanel.SetZoom()` → `document.body.style.zoom` |

### IPC Bridge (`pkg/bridge`, `internal/ipc`)

The supervisor starts a JSON-RPC server on a Windows named pipe for the
current user. The desktop browser obtains profile values directly from Go.
The [renderer mock](../tools/renderer-mock/) can exercise the pipe in GUI
or headless mode.

### Lifecycle Manager (`internal/app/lifecycle`)

Ordered start/stop hooks. Start hooks run in registration order; stop hooks
run LIFO. Current hooks:

| Name | Start | Stop |
|---|---|---|
| `ipc-bridge` | Open named pipe, begin serving | Close pipe listener |
| `renderer` | Start mock adapter | Terminate + Wait |

The `renderer` hook is registered only when `engine.executable` is non-empty.

## Package Map

```
cmd/ghost-silicon/           — entry point, startup sequence
pkg/
  browser/                   — browser window, WebView2, toolbar,
  │                            setup wizard, bookmarks, history, downloads
  bridge/                    — profile → IPC handler wiring
  identity/                  — Profile struct, templates, store, validation
  renderer/                  — StartOptions, Adapter interface
  storage/                   — migrations, profile store, session store
  version/                   — version string
internal/
  app/
    bootstrap/               — logging + config init
    lifecycle/               — ordered hook manager
    shutdown/                — signal handler
  config/                    — YAML loader + validation
  engine/
    adapter/                 — adapter registry + mock
    runtime/                 — crash-restart supervise loop
  ipc/
    jsonrpc/                 — JSON-RPC 2.0 codec + server
    namedpipe/               — Windows named pipe listener
  platform/windows/
    filesystem/              — per-session directory layout
    process/                 — process launch, job object, token restriction
  telemetry/
    logging/                 — structured logger (log/slog)
    audit/                   — NDJSON audit trail
```

## Thread Safety

| Component | Mechanism |
|---|---|
| `WebViewPanel` tab state | Single goroutine (UI thread via `mainWindow.Synchronize`) |
| `bridge.Bridge` profile | Atomic pointer swap (`UpdateProfile`) |
| `jsonrpc.Server` handlers | Stateless; called concurrently |
| `BookmarkStore` | `sync.RWMutex` |
| `BrowsingHistoryStore` | `sync.Mutex` |
| `DownloadManager` | `sync.Mutex` |
| `audit.Logger` | `sync.Mutex` |
