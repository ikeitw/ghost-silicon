# Ghost-Silicon

Ghost-Silicon is a Windows browser written in Go. It uses Microsoft Edge
WebView2 for the toolbar and each live tab. The setup wizard lets you
create or resume a browser profile.

[How Ghost-Silicon works](docs/how-it-works.md) follows one session through startup,
profile selection, page loading, tab switching and shutdown.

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

After five seconds in the background, a tab requests WebView2's low memory
target. Selecting it restores the normal target before the page appears.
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

The [sample profiles](profiles/) include desktop, laptop, mobile and hardened
templates. Resuming a named browser profile reuses its cookies and local storage.

## Check the IPC bridge

Run the supervisor without opening the GUI in one PowerShell terminal.

```powershell
.\bin\ghost-silicon.exe -headless
```

In another terminal under the same Windows account, run the mock client.

```powershell
go run ./tools/renderer-mock -requests 1
```

The client calls the JSON-RPC methods over the configured named pipe.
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

The race detector requires a C compiler compatible with Go on Windows.
Lint runs `go vet` and uses Staticcheck when available. Packaging creates a
ZIP under `dist\` with the executable, configuration, profiles, documentation
and README. Links to Go source in the walkthrough point into the repository.

With GNU Make and a POSIX shell, `make build-windows` cross-compiles the
Windows executable. `make tools` builds the five Windows developer tools.

```powershell
go run ./tools/profile-inspector --validate --consistency --dir profiles
go run ./tools/network-debugger https://example.com
go run ./tools/sandbox-checker
go run ./tools/windows-env-checker
```

## Implementation scope

- The GUI uses the embedded renderer. Leave `engine.executable` empty.
  A nonempty value currently selects the mock adapter in the entry point.
- The repository includes network policy, process isolation and HTTP API
  packages. The desktop entry point does not route WebView2 traffic through
  the Go HTTP transport, launch WebView2 with the external launcher, or
  start the control API.
- The Windows service wrapper handles service commands only. The Linux
  container definitions are experimental and cannot build the current
  Windows-only entry point.

See the [architecture](docs/architecture.md), [startup sequence](docs/supervisor-design.md),
[profile format](docs/profile-format.md) and [examples](examples/).

## License

No project license has been specified.
