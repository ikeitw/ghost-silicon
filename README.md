# Ghost-Silicon

Ghost-Silicon is a Windows browser written in Go. It uses Microsoft Edge
WebView2 for the toolbar and each live tab. The setup wizard lets you
create or resume a browser profile.

[How Ghost-Silicon works](docs/how-it-works.md) follows one session through startup,
profile selection, page loading, tab switching and shutdown.

**Before browsing untrusted sites**, review the [security boundaries](docs/security-model.md).
The browser injects scripts for navigation and overlays into content pages.

## Run on Windows

Use Windows 11 on amd64 with Go 1.22 or later and the WebView2 Runtime.
Run these commands in PowerShell from the repository root.

```powershell
.\scripts\build.ps1
.\bin\ghost-silicon.exe -version
.\bin\ghost-silicon.exe
```

For development, `.\scripts\dev.ps1` runs the browser with debug logging.
The Windows manifest is already embedded in the checked-in resource object.
After changing the manifest, regenerate the object with
`go generate ./cmd/ghost-silicon` using MinGW's `windres`.

## Working with tabs

Switching tabs keeps each page loaded with its own form contents, scroll
position and navigation history. Drag a tab to reorder it. When the strip
fills up, scroll over it with the mouse wheel.

The tab indicator moves toward the selected tab. Opening a tab or built-in
page uses a brief entrance animation. The browser respects the system's
reduced-motion preference. Switching pages never waits for an animation.

Background tabs normally request WebView2's low memory target after five
seconds. With 24 or more live tabs, pages that have been open for at least
five seconds request it after 1.5 seconds in the background. Selecting a
tab restores the normal target before the page appears.
This keeps the live document in memory. Savings vary with the page and
runtime. Older runtimes without this option keep the normal target.

DevTools stays with its tab. Switch back to resume inspecting the same
page, or toggle the panel off to keep it hidden.

| Action | Shortcut |
|---|---|
| Open a tab and focus the address bar | Ctrl+T |
| Close a tab | Ctrl+W or middle-click the tab |
| Select the next or previous tab | Ctrl+Tab or Ctrl+Shift+Tab |
| Select a tab by position | Ctrl+1 through Ctrl+8, or Ctrl+9 for the last tab |
| Focus the address bar | Ctrl+L |
| Open a link in the background | Ctrl+click or middle-click |
| Open a link and switch to it | Ctrl+Shift+click |
| Go back or forward | Alt+Left or Alt+Right |
| Reload the current page | Ctrl+R or F5 |
| Toggle DevTools for this tab | F12 or Ctrl+Shift+I |

Closing the last tab closes the window. Resuming the same profile restores
tab addresses, order and selection. Only the selected tab loads immediately.
Unsaved form contents and navigation history within a tab last for the live
session only.

## Configuration and data

The browser looks for `configs\ghost-silicon.yaml` beside the executable,
then one directory up. It next checks `%APPDATA%\ghost-silicon\ghost-silicon.yaml`
and otherwise uses built-in defaults. Use `-config` to choose a file explicitly.

```powershell
.\bin\ghost-silicon.exe -config .\configs\ghost-silicon.yaml
```

[Environment overrides](internal/config/loader/env.go) apply after YAML.
The default data directory is `%APPDATA%\ghost-silicon`. Set `GS_DATA_DIR`
to use a separate directory for testing.

| Directory under the data root | Contents |
| --- | --- |
| `browser-profiles\` | Named accounts, WebView2 data, tabs, bookmarks and history |
| `profiles\` | Identity profiles used by the supervisor |
| `sessions\` | Per-launch working directories |

These are the default locations. The identity library and session directory
can be moved with `identity.profile_dir` and `storage.base_dir`.

The [sample profiles](profiles/) include desktop, laptop, mobile and hardened
templates. Resuming a named browser profile reuses its cookies and local storage.

## Built-in pages

Enter an address in the toolbar to open a browser page.

| Purpose | Addresses |
| --- | --- |
| Start and search | `ghost://newtab` |
| Saved and recent activity | `ghost://bookmarks`, `ghost://history`, `ghost://downloads` |
| Active identity and preferences | `ghost://profiles`, `ghost://privacy`, `ghost://settings` |
| Current run diagnostics | `ghost://network`, `ghost://audit` |

## Check the IPC bridge

Run the supervisor without opening the GUI in one PowerShell terminal.

```powershell
.\bin\ghost-silicon.exe -headless
```

In another terminal under the same Windows account, run the mock client.

```powershell
go run ./tools/renderer-mock -requests 1
```

The client defaults to `\\.\pipe\ghost-silicon-bridge`. If you set a custom
pipe name, pass the same full name to the client with `-pipe`.
Press Ctrl+C in the supervisor terminal to stop it. Use different
`GS_PIPE_NAME` values for simultaneous supervisor instances.

## Test and package

```powershell
.\scripts\test.ps1
.\scripts\test.ps1 -Cover
.\scripts\test.ps1 -Race
.\scripts\lint.ps1
.\scripts\package.ps1
```

The optional [UI checks](test/ui/toolbar.py) run separately with Python,
Playwright and its Chromium browser installed. Run `python test/ui/toolbar.py`
from the repository root. They exercise the embedded HTML with simulated
Go bindings, including rapid switches, overlays and narrow layouts.

For a live Windows run, see the [tab stress test and measurements](docs/tab-stress.md).
It opens the compiled application in a temporary profile and samples its process tree.

The race detector requires a C compiler compatible with Go on Windows.
Lint runs `go vet` and uses Staticcheck when available. Packaging creates a
ZIP under `dist\` with the executable, configuration, profiles, documentation
and README. Links to source files, tools and examples require the repository checkout.

With GNU Make and a POSIX shell, `make build-windows` cross-compiles the
Windows executable. `make tools` builds the five Windows developer tools.

```powershell
go run ./tools/profile-inspector --validate --consistency --dir profiles
go run ./tools/network-debugger https://example.com
go run ./tools/sandbox-checker
go run ./tools/windows-env-checker
```

## Project documentation

- [Project map](docs/architecture.md) and [service lifecycle](docs/supervisor-design.md)
- [Windows runtime and DevTools](docs/windows-runtime.md) and [renderer selection](docs/renderer-adapter.md)
- [Identity format and rotation](docs/profile-format.md) and [session bridge](docs/bridge-model.md)
- [Network handling](docs/network-layer.md), [process isolation](docs/process-isolation.md) and [security boundaries](docs/security-model.md)
- [Examples](examples/) and [roadmap](docs/roadmap.md)

## License

No project license has been specified.
