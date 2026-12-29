# Windows desktop runtime

For prerequisites, build commands and shortcuts, see the [README](../README.md).

## Window ownership

[Window.Open](../pkg/browser/window.go) creates the hidden Walk window that drives the Windows message loop. [WebViewPanel](../pkg/browser/webview.go) owns the visible host, the toolbar and the live content views.

| Surface | Implementation | Data path |
| --- | --- | --- |
| Browser controls | [Toolbar HTML](../pkg/browser/ui/toolbar.html) in the host WebView2 | `.toolbar` under the selected data directory |
| Live tab | [Child window and controller](../pkg/browser/tab_view_windows.go) for one tab ID | Selected data directory shared by the account's pages |
| Docked inspector | Native DevTools window attached to its owning view | Tracked by window handle for the life of that view |

## Layout and input

[Window layout](../pkg/browser/window_layout_windows.go) handles non-client sizing and hit testing for the frameless host. The toolbar height is 82 pixels at 96 DPI, scaled using the window's DPI. A size change recalculates the toolbar bounds and available page rectangle. A docked inspector shares that rectangle with the page.

The [native WebView2 helpers](../pkg/browser/webview_native_windows.go) access controller interfaces through the Go wrapper. [Keyboard handling](../pkg/browser/tab_shortcuts_windows.go) and [toolbar bindings](../pkg/browser/toolbar_bindings_windows.go) feed the same [tab manager](../pkg/browser/tab_manager_windows.go). A close request during view creation waits for the transition to finish.

## DevTools ownership

[Docking code](../pkg/browser/devtools_dock_windows.go) reads the browser process ID and snapshots existing windows before requesting DevTools. It looks for a new matching window for up to ten seconds. Docking depends on finding that native window.

The owning view keeps its handle. A tab switch hides the previous inspector and lays out the selected view with its own inspector if open. The watcher detects a closed inspector so a later toggle can open a fresh one.
