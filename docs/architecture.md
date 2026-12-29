# Project map

Start with the [session walkthrough](how-it-works.md) to follow one launch. This map identifies which files own each decision.

## Application and services

| Responsibility | Source |
| --- | --- |
| Flags, configuration discovery and mode selection | [main.go](../cmd/ghost-silicon/main.go) |
| Defaults, YAML, environment and validation | [internal/config](../internal/config/), [bootstrap](../internal/app/bootstrap/) |
| Identity selection and account directory | [session.go](../cmd/ghost-silicon/session.go), [setup wizard](../pkg/browser/setup.go) |
| Pipe and optional adapter hooks | [services.go](../cmd/ghost-silicon/services.go), [lifecycle and failure handling](supervisor-design.md) |
| Active identity and RPC handlers | [pkg/bridge](../pkg/bridge/), [protocol](bridge-model.md) |
| Identity schema, generation and storage | [pkg/identity](../pkg/identity/), [pkg/storage](../pkg/storage/), [profile format](profile-format.md) |

## Browser code

The [desktop entry point](../cmd/ghost-silicon/desktop_windows.go) hands control to [pkg/browser](../pkg/browser/). The UI thread owns tab state. The toolbar receives a snapshot and sends commands back to Go.

| To change | Start here |
| --- | --- |
| Window bounds, DPI or inspector docking | [Windows runtime](windows-runtime.md) |
| Tab strip, address bar or toolbar commands | [toolbar.html](../pkg/browser/ui/toolbar.html) and [toolbar bindings](../pkg/browser/toolbar_bindings_windows.go) |
| Ordering, selection and restore rules | [Tab state](../pkg/browser/tab_state_windows.go) and [session writes](../pkg/browser/tab_session_windows.go) |
| Command ordering and live page creation | [Tab manager](../pkg/browser/tab_manager_windows.go) and [view wrapper](../pkg/browser/tab_view_windows.go) |
| Background memory targets | [Tab memory](../pkg/browser/tab_memory_windows.go) |
| Internal addresses and page templates | [Embedded assets](../pkg/browser/ui_windows.go), [new tab](../pkg/browser/ui/newtab.html) and [shared pages](../pkg/browser/ui/pages/) |
| Website events and native callbacks | [Scripts](../pkg/browser/ui/scripts/), [content setup](../pkg/browser/content_windows.go) and [page actions](../pkg/browser/content_bindings_windows.go) |
| Settings and identity changes | [Profile bindings](../pkg/browser/profile_bindings_windows.go) and [identity script preparation](../pkg/browser/identity_script_windows.go) |

## Integration boundaries

The executable uses WebView2 for rendering and resource requests. The [adapter runtime](renderer-adapter.md), [Go transport](network-layer.md) and [child process launcher](process-isolation.md) have separate entry points. The command does not start the [HTTP API](../pkg/api/). See [security boundaries](security-model.md) for what the running browser enforces.

## Supporting files

- [Configurations](../configs/) and [sample identities](../profiles/) supply example inputs.
- [Package tests](../pkg/browser/) cover local behavior. [Cross-package tests](../test/) exercise interactions.
- [Tools](../tools/) provide diagnostics. [Examples](../examples/) demonstrate individual packages.
- [Scripts](../scripts/) build, test and package the Windows application. [Deployments](../deployments/) contains separate service and container work.
