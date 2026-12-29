# How Ghost-Silicon works

Ghost-Silicon is a Windows application written in Go. Go owns the session, window, list of tabs and saved browser data. Microsoft Edge WebView2 runs the documents. The toolbar is itself a separate document, so replacing a website leaves the controls in place.

One example ties the parts together. A user resumes a named profile, opens a link in the background, switches to it, then closes the browser. The next launch restores the list of addresses. The difference between a **saved tab** and a **live page** explains why switching tabs keeps a half-written form while restarting the app can lose it.

## 1. The process decides what to start

[main.go](../cmd/ghost-silicon/main.go) contains the sequence. A version request exits before configuration or storage opens. Otherwise the command chooses a configuration file and calls [bootstrap.Run](../internal/app/bootstrap/bootstrap.go).

The [loader](../internal/config/loader/loader.go) starts with defaults, overlays YAML, then applies environment variables. An explicit configuration path takes priority. Discovery otherwise checks the executable's configs directory, its parent's configs directory and the application directory under AppData. Missing configuration falls back to defaults. Unknown YAML fields cause a load error.

Bootstrap resolves the data directory, validates the configuration, opens logging and audit outputs, and fills in missing storage paths. Its result is shared by the rest of the process. Resources it opened belong to it and close when the command returns.

## 2. A session gets an identity and somewhere to store data

[prepareSession](../cmd/ghost-silicon/session.go) runs storage migrations, opens the identity store and resolves an initial profile. It tries the configured ID, then the first listed profile. An empty store can receive a generated Windows desktop identity if auto-generation is enabled. Otherwise startup fails.

The [profile format](profile-format.md) distinguishes three identifiers.

| Identifier | What it identifies | Lifetime |
|---|---|---|
| Session ID | A run of the program and its [directory tree](../internal/platform/windows/filesystem/dirs.go) | A new ID on each launch |
| Browser profile ID | A named account and its WebView2 data directory | Reused when that account resumes |
| Identity profile ID | A set of browser, device and network values | Can change while the same account stays open |

In desktop mode the [wizard](../pkg/browser/setup.go) opens before the main browser. Its [HTML](../pkg/browser/ui/setup.html) submits choices to Go. The [result builder](../pkg/browser/setup_profile_windows.go) either builds an identity from [presets](../pkg/browser/setup_presets_windows.go) or loads the selected account's saved identity and search engine. A missing identity on resume falls back to the Windows desktop template. Closing the wizard cancels startup before the named pipe opens.

The wizard's result becomes the active identity and normally selects a persistent browser directory. Headless mode skips the wizard and retains the initial profile. That distinction explains why the first profile in the startup log can differ from the one used for browsing.

## 3. Shared services start before the window

[services.go](../cmd/ghost-silicon/services.go) creates the JSON-RPC server, registers [bridge handlers](../pkg/bridge/bridge.go) and opens a Windows named pipe. The [lifecycle manager](../internal/app/lifecycle/lifecycle.go) starts its registered hooks in order. The pipe hook begins serving connections in the background.

There are two ways for profile values to reach a consumer.

- **An external client** sends a method and parameters through the pipe. The [pipe server](bridge-model.md) dispatches to a [device](../pkg/bridge/device_handlers.go), [policy](../pkg/bridge/policy_handlers.go) or [session](../pkg/bridge/session_handlers.go) handler. Each request reads one active profile snapshot. An identity change publishes a new pointer for later requests.
- **An embedded page** receives a script prepared by [identity_script_windows.go](../pkg/browser/identity_script_windows.go). WebView2 runs [identity.js](../pkg/browser/ui/scripts/identity.js) at document creation. JavaScript reads of the overridden properties happen within that document.

A nonempty engine executable setting registers the mock adapter and its runtime. The current command does not launch that executable as the desktop renderer. Headless mode waits for a signal here. The following window and tab steps apply to desktop mode.

## 4. The window restores a list before loading pages

[runDesktop](../cmd/ghost-silicon/desktop_windows.go) passes the resolved configuration, account directory, bridge and identity store to [Window.Open](../pkg/browser/window.go). Walk provides a hidden main window and the Windows message loop. The [visible host](windows-runtime.md) contains the toolbar and the selected page.

[WebViewPanel](../pkg/browser/webview.go) sets up the toolbar, account stores and tab state. [Window layout](../pkg/browser/window_layout_windows.go) reserves a DPI-scaled strip above the selected page. The toolbar loads from its own data directory. Each live page gets a child window and a WebView2 controller using the selected account's directory.

[restoreTabs](../pkg/browser/tab_state_windows.go) validates the saved IDs, URLs and selection. Out-of-range and duplicate IDs are skipped. The selection refers to a tab ID, so moving a tab does not change which page is selected. An invalid address becomes the new-tab page in the same slot. An invalid selection falls back to the first tab. An unusable list becomes one new tab.

Only the selected restored tab needs a controller immediately. This is why a long list can appear before every website has loaded.

## 5. A click becomes a tab command

The [toolbar](../pkg/browser/ui/toolbar.html) shows a snapshot of Go's tab state. The [binding script](../pkg/browser/ui/scripts/bindings.js) sends messages to the [Go view wrapper](../pkg/browser/tab_view_windows.go). For functions returning a value, a document token and request ID match the reply to its caller.

For example, a Ctrl-click on a link follows this path.

1. The page's [overlay](../pkg/browser/ui/scripts/overlay.js) resolves the link and requests a background tab.
2. [Page bindings](../pkg/browser/content_bindings_windows.go) check that the source is still the active view and queue a command.
3. The [tab manager](../pkg/browser/tab_manager_windows.go) validates the URL and creates a controller. WebView2 processes Windows messages during creation, so the manager queues further commands until the current transition finishes.
4. Go assigns a stable ID, retains the previous selection and navigates the new page while it is hidden.
5. The toolbar receives a new snapshot. It matches elements by ID, so two tabs can share a URL and dragging a tab changes its position without changing its identity.

The plus button and [keyboard shortcuts](../pkg/browser/tab_shortcuts_windows.go) enter the same command path. A foreground new tab also gives the address bar focus.

## 6. Navigation loads a document and sends updates back

The address bar and the [new-tab search box](../pkg/browser/ui/newtab.html) share the toolbar's submission logic. It recognizes explicit web and internal addresses, handles localhost, and turns search text into a URL using the selected engine. Go validates the result.

- For an HTTP or HTTPS address, WebView2 navigates the selected controller. [Content setup](../pkg/browser/content_windows.go) attaches a [request callback](network-layer.md) that records requests, checks the [blocker](../pkg/browser/blocker.go) and can supply an empty response for blocked resources.
- For a recognized `ghost://` address, [ui_windows.go](../pkg/browser/ui_windows.go) combines a [shared layout](../pkg/browser/ui/pages/layout.html), page stylesheet and HTML body. The new-tab page has its own layout. Go encodes the resulting document as a data URL. The document reports its logical internal address so the address bar stays readable.

[Navigation events](../pkg/browser/ui/scripts/navigation.js) report title changes, loads and history transitions. Go associates each event with its originating view. A background page finishing late can update its own label without taking over the selected tab. Closed views ignore late messages.

The browser also records browsing history separately from WebView2's per-tab back and forward stack. The history page can list previous visits after a restart even though the old stack is gone.

## 7. A tab switch changes visibility and memory use

| State | What Go retains | What WebView2 retains |
|---|---|---|
| Restored, never selected | ID, address, title and position | No controller yet |
| Selected | Tab entry and a live view | Visible document and history |
| In the background | Same entry and view, plus an idle timer | Hidden document, form values and history |
| Closed while other tabs remain | Entry and view removed | Controller closed |

Go sizes and shows the incoming page before hiding the outgoing one. For a switch or title change, Go sends just the affected entry to the toolbar. On selection, it queues that update before the native visibility and focus calls. The view reuses its previous bounds when its size and position are unchanged. Adding, removing or reordering tabs sends the full list. Animations run in the toolbar independently of the WebView2 controllers.

The network, audit, privacy and downloads pages stop polling while hidden. The [shared layout](../pkg/browser/ui/pages/layout.html) refreshes them on return and skips rendering when their data is unchanged.

[Memory management](../pkg/browser/tab_memory_windows.go) requests a lower memory target for hidden pages if the runtime supports it. The timer normally waits five seconds. With at least 24 live views, it waits 1.5 seconds for pages whose last recorded navigation was at least five seconds ago. Restored tabs without controllers do not count toward the threshold. A generation counter prevents an old timer from applying to a later period of inactivity. Selecting the page cancels the timer and restores the normal target before display. Memory savings depend on WebView2 and page content.

[Docked DevTools](../pkg/browser/devtools_dock_windows.go) belongs to its page. Switching away hides the panel. Returning restores the same window if it was open. Closing the inspected tab releases its panel.

## 8. Data has different owners and lifetimes

The [browser profile store](../pkg/browser/browser_profile.go) uses a directory under `browser-profiles/<id>/`. The table explains which state can return on the next launch.

| Data | Owner and persistence |
|---|---|
| Account name, search engine and saved identity | The wizard uses `profile.json` and `identity.json` |
| Tab order, IDs, URLs, titles and selection | Go writes `tabs.json` |
| Bookmarks and visited addresses | [Bookmarks](../pkg/browser/bookmarks.go) and [history](../pkg/browser/history.go) use separate JSON files |
| Cookies and site storage | WebView2 manages its profile data subject to its own retention rules |
| Form edits, scroll position and per-tab navigation stack | The live document and controller keep them during switches |
| Download records | The browser tracks metadata for reported downloads in memory |
| Network monitor and browser audit view | The most recent 300 requests and 500 audit events stay in memory. Telemetry output has separate configuration |

[Profile bindings](../pkg/browser/profile_bindings_windows.go) can update the active identity or switch profiles in the bridge. That changes the source for future identity scripts. It does not move the browser to another account directory or write the wizard's saved identity. Already loaded documents can retain earlier values. [Automatic rotation](profile-format.md#rotation) also updates the bridge while the account remains open.

## 9. Shutdown saves state and releases resources

Closing a background tab leaves selection alone. Closing the active tab selects the next neighbor, or the previous one at the end of the strip. Closing the last tab requests window shutdown. A close request during controller creation waits until the transition finishes.

[Tab persistence](../pkg/browser/tab_session_windows.go) groups rapid updates with a 150 ms timer. The UI thread copies the list into a queue with room for one pending snapshot. Newer snapshots supersede pending ones. A single background worker encodes each snapshot it receives and writes a temporary file before replacing `tabs.json`. When the message loop ends, the panel stops the pending timer, flushes the final list and destroys live pages. This is where the example's addresses survive while the edited document goes away.

The command cancels its context and runs stop hooks in reverse order. The optional renderer stops before the pipe listener closes. In headless mode the [signal handler](../internal/app/shutdown/shutdown.go) coordinates the same shutdown with a timeout. Bootstrap closes the telemetry resources it owns.

See [service shutdown](supervisor-design.md) for failure handling and the [project map](architecture.md) for related packages.
