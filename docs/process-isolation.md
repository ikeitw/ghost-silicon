# Process isolation on Windows

## What the application creates

[Session preparation](../cmd/ghost-silicon/session.go) generates a random session ID and calls [CreateSessionLayout](../internal/platform/windows/filesystem/dirs.go) under `storage.base_dir`. The default is `sessions` under the application data directory. Each run gets subdirectories for `cache`, `cookies`, `local_data`, `downloads`, `extensions` and `logs`.

Directory creation precedes the wizard. Even a canceled launch can leave a session directory. The command does not call `RemoveSessionLayout` on exit. A named account supplies a separate persistent WebView2 data path, described in the [session walkthrough](how-it-works.md).

## Optional child process launcher

[WindowsSandbox](../pkg/sandbox/windows_process.go) supports callers that explicitly launch an executable. The [desktop renderer](renderer-adapter.md) bypasses this path.

1. The constructor optionally creates a [Job Object](../internal/platform/windows/jobobject/).
2. When restricted tokens are enabled, `Start` parses the requested integrity level and builds a [token](../internal/platform/windows/token/) with privilege removal requested.
3. The [launcher](../internal/platform/windows/process/launcher.go) creates the child suspended. It uses `CreateProcessAsUser` with a supplied token and `CreateProcess` otherwise.
4. If a job was supplied, the launcher assigns the child before resuming its main thread. An assignment failure terminates the child. The sandbox closes its temporary token after the launch attempt and releases the job on `Close`.

The [Windows example](../examples/isolated-renderer-windows/) prints proposed options. Its CPU and memory figures do not establish limits on browser tabs. The [firewall](../internal/platform/windows/firewall/) and [AppContainer](../internal/platform/windows/appcontainer/) packages also sit outside this launch sequence.
