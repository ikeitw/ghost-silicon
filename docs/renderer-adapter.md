# Renderer selection

[Service registration](../cmd/ghost-silicon/services.go) branches on `engine.executable`.

| Value | Lifecycle behavior |
| --- | --- |
| Empty | Skip the renderer hook. This is the usual setting. |
| Nonempty | Request the `mock` adapter from the [registry](../internal/engine/adapter/registry.go), falling back to a new mock if lookup fails. |

The desktop window uses [embedded WebView2](windows-runtime.md) in both cases. Headless mode creates no browser window. Supplying an executable path does not start a child browser.

## Adapter contract

The [renderer interface](../pkg/renderer/interface.go) defines an adapter with `Name` and `Start`. The command passes profile and session IDs, the pipe name, the session root and cache paths, and extra arguments. A successful start returns a process with `PID`, `Wait`, `Terminate` and `IsRunning`.

The [runtime](../internal/engine/runtime/runtime.go) waits for that process. Unexpected exits enter crash accounting and the [restart policy](../internal/platform/windows/process/restart.go). The command supplies the crash limit, initial delay and a maximum delay ten times the initial delay. It does not start a periodic health monitor.

## Two different mocks

- The [adapter mock](../internal/engine/adapter/adapter.go) returns an in-memory process whose `Wait` returns immediately. It produces no window and can exercise the restart loop.
- The [renderer-mock tool](../tools/renderer-mock/) is a separate client for the [session bridge](bridge-model.md). It can run with `engine.executable` empty.
