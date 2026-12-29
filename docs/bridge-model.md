# Session bridge

[Bridge.Register](../pkg/bridge/bridge.go) defines the public method set for the desktop and headless pipe server. The toolbar and embedded pages communicate through [WebView2 bindings](../pkg/browser/tab_view_windows.go) separately.

## Connection and framing

The [listener](../internal/ipc/namedpipe/listener.go) delegates to the [Windows pipe server](../internal/platform/windows/namedpipe/server.go). The server builds a [security descriptor](../internal/platform/windows/namedpipe/security.go) for the current Windows user. The command registers handlers directly, without a separate per-method authorization step.

Each [frame](../internal/ipc/protocol/frame.go) starts with a four-byte big-endian payload length. The payload is a JSON-RPC 2.0 message of at most 4 MiB. For example, the following request and possible response show only the JSON payloads.

```json
{"jsonrpc":"2.0","id":1,"method":"hardware.getCPUCores"}
```

```json
{"jsonrpc":"2.0","id":1,"result":{"cores":8}}
```

The [server](../internal/ipc/jsonrpc/server.go) processes requests in order on each connection. A string or integer ID pairs a response with its request. Omitting the ID sends a notification with no reply. An unknown method with an ID returns error `-32601`.

## Registered methods

| Handler | Methods |
| --- | --- |
| [Device](../pkg/bridge/device_handlers.go) | `hardware.getCPUCores`, `hardware.getRAM`, `hardware.getGPU`, `navigator.getProfile`, `screen.getProfile` |
| [Seeds](../pkg/bridge/device_handlers.go) | `noise.getCanvasSeed`, `noise.getAudioSeed`, `noise.getWebGLSeed`, `noise.getFontSeed` |
| [Policy](../pkg/bridge/policy_handlers.go) | `storage.getPolicy`, `permissions.getState` |
| [Session](../pkg/bridge/session_handlers.go) | `session.getInfo`, `network.getProfile`, `renderer.event` |

Only two methods take [parameters](../internal/ipc/messages/).

- `permissions.getState` looks up `permission` in the active profile, records the decision and returns `deny` for unknown names. The lookup does not vary by origin.
- `renderer.event` records a renderer report in logging and audit output and returns `{"ok":true}` for a request with an ID.

Profile changes replace an atomic pointer. A single lookup sees one snapshot, while successive calls can see different profile IDs within a session.

The [in-process example](../examples/named-pipe-bridge/) skips framing. The [live bridge check](../README.md#check-the-ipc-bridge) uses the pipe.
