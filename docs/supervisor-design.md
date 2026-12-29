# Service lifecycle and failure handling

[main.go](../cmd/ghost-silicon/main.go) coordinates the running application directly. The separate [supervisor package](../internal/app/supervisor/) is outside this command's startup path. For a normal launch, follow the [session walkthrough](how-it-works.md).

## Before the service loop

| Stage | What can stop startup |
| --- | --- |
| [Bootstrap](../internal/app/bootstrap/bootstrap.go) | Configuration, validation or resource initialization can return an error. After success, the command defers `app.Close()`. |
| [Session preparation](../cmd/ghost-silicon/session.go) | Migration, store creation, identity resolution, ID generation or directory setup can fail. Failure to save an automatically generated identity only emits a warning. |
| Desktop wizard | An error propagates to the command. Dismissing the wizard returns a nil session and exits normally before opening the pipe. |
| [Service registration](../cmd/ghost-silicon/services.go) | `registerIPC` opens the listener synchronously. A pipe open error prevents the lifecycle from starting. |

## Running and stopping

The [manager](../internal/app/lifecycle/lifecycle.go) snapshots its hooks under a mutex and invokes them outside the lock. Start hooks run in registration order and stop at the first error. They launch the pipe loop and optional [renderer runtime](renderer-adapter.md) in goroutines. A successful hook means the goroutine has been scheduled. Later service errors are logged independently.

- [Desktop mode](../cmd/ghost-silicon/desktop_windows.go) defers service shutdown until the window returns, including when opening it fails.
- Headless mode waits through the [signal handler](../internal/app/shutdown/shutdown.go). Cancellation wakes a goroutine that stops the services and closes the completion channel.

Both paths cancel the run context and create a fresh shutdown context with the configured timeout. Stop hooks run in reverse order, so the optional renderer stops before the listener closes. The manager attempts every hook, logs errors and returns the first one. The command discards that return value.
