# Ghost-Silicon

Ghost-Silicon is a Windows browser written in Go. It uses Microsoft Edge
WebView2 for web content and a separate WebView2 window for the tab strip
and address bar. The setup wizard lets you create or resume a browser profile.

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
ZIP under `dist\` with the executable, configuration, profiles and README.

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
