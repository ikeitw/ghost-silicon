# Renderer Adapter

## Default Mode: Embedded WebView2

Leave `engine.executable` empty to use the embedded WebView2 runtime.
The browser creates a dedicated toolbar and a content view for each live
tab. Each content view receives the profile script.

## External renderer support

The command currently selects the mock adapter when `engine.executable` is
set. The Windows launcher and adapter interfaces below are available for
development. Supplying an executable path alone does not start that program.

## Adapter Interface

```go
// pkg/renderer/interface.go

type Adapter interface {
    Start(ctx context.Context, opts StartOptions) (Process, error)
    Name() string
}

type Process interface {
    PID() uint32
    Wait(ctx context.Context) (uint32, error)
    Terminate() error
    IsRunning() bool
}
```

## StartOptions

| Field | Purpose |
|---|---|
| `ProfileID` | Identity profile bound to this session |
| `SessionID` | Unique session identifier |
| `PipeName` | Named pipe path for the IPC bridge |
| `UserDataDir` | Isolated filesystem root for the renderer |
| `CacheDir` | HTTP cache directory |
| `ExtraArgs` | Additional command-line arguments |
| `Env` | Environment block (nil = inherit supervisor env) |

## Built-in Adapters

### Mock Adapter (`internal/engine/adapter`)

Used in tests and developer tooling. Starts immediately, reports
`IsRunning() == true` forever, and `Wait()` returns 0 without blocking.

```go
adapter.Global.Get("mock", "")
```

### Windows Launcher (`internal/engine/launcher`)

The launcher package contains code for the following operations.

1. Builds command-line args via `ArgBuilder`
2. Builds environment block with `GS_SESSION_ID`, `GS_PROFILE_ID`, `GS_PIPE_NAME`
3. Optionally builds a restricted token via `token.Build()`
4. Calls `CreateProcess` / `CreateProcessAsUser` with `CREATE_SUSPENDED`
5. Assigns the process to the Job Object
6. Calls `ResumeThread`

## Registering a Custom Adapter

```go
adapter.Global.Register("chromium", func(executable string) renderer.Adapter {
    return &ChromiumAdapter{executable: executable}
})
```

After registering a custom adapter, select it in `cmd/ghost-silicon/services.go`.

## Command-Line Arguments (external renderer)

`ArgBuilder` appends:

```
--user-data-dir=<session-root>
--disk-cache-dir=<session-cache>
--gs-pipe-name=<pipe-name>
--log-file=<session-logs>/renderer.log
[extra args from config]
[extra args from StartOptions]
```

## Crash Restart

The `runtime.Runtime` supervise loop (external renderer only):

1. `Process.Wait(ctx)` — blocks until exit
2. `Restarter.RecordCrash(exitCode)` — increments counter
3. Limit exceeded → return `ErrCrashLimitExceeded`
4. Otherwise → `Restarter.WaitBeforeRestart(ctx)` (exponential backoff)
5. Re-call `adapter.Start()` with the same `StartOptions`

Configure in `configs/ghost-silicon.yaml`:

```yaml
engine:
  crash_restart_limit: 3
  crash_restart_delay: 2s
```

## Health Monitoring (external renderer)

`internal/engine/health` provides an optional polling monitor. The current
entry point does not start it.

Probes available:
- `ProcessProbe` — checks `IsRunning()` directly
- `HTTPProbe` — HTTP GET to a local health endpoint
