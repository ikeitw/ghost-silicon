# Identity profile format

Start with [default.profile.json](../profiles/default.profile.json) for a complete version 1 document. The [Go model](../pkg/identity/profile.go) defines the JSON keys. A profile holds values that the bridge and browser can read. The fields each consumer uses depend on its implementation.

## Files and identifiers

- The [identity library](../pkg/identity/store.go) stores `<id>.profile.json` under the configured profile directory. Loading by ID passes the JSON through [schema migration](../pkg/identity/schema.go). The sample ID `default` is valid here.
- The [browser account store](../pkg/browser/browser_profile.go) uses a canonical lowercase UUID as its directory name. The ID in `profile.json` must match that directory. The account's `identity.json` contains the identity document, whose ID can differ from the account ID.

## Fields and checks

The metadata includes `id`, `name`, `schema_version`, `created_at` and `updated_at`. Use RFC 3339 timestamps in chronological order. `description` and `tags` are optional.

| Section | Contents | Checks or interpretation |
| --- | --- | --- |
| `hardware` | CPU cores, RAM in MB, GPU vendor and renderer, platform, touch points | Core count, RAM and platform use allowed sets. Touch points range from 0 to 10. |
| `browser` | User agent, app version, vendor, product, languages, tracking preference and cookie flag | The user agent starts with `Mozilla/`. Include at least one language. |
| `screen` | Full and available dimensions, depth, pixel ratio and orientation | Available dimensions cannot exceed the full size. Pixel and color depth must agree. |
| `network` | Timezone, optional proxy URL and DNS servers | A proxy needs a host and an HTTP, HTTPS or SOCKS5 scheme. See [network handling](network-layer.md). |
| `noise` | Canvas, audio, WebGL and font seeds | The [bridge](bridge-model.md) exposes the four seeds individually. |
| `storage` | Cookie, storage, cache and service worker flags, size limits in MB | The two size limits must be nonnegative. |
| `permissions` | States keyed by permission name, including `full_screen` and `payment_handler` | Use `deny`, `prompt` or `grant`. |

[Validation](../pkg/identity/validator.go) checks individual values. [Consistency checks](../pkg/identity/consistency.go) compare related values across fields. The [creation example](../examples/basic-profile/) runs both before saving.

## Rotation

[RotationState](../pkg/identity/rotation.go) tracks the current identity and trigger. An empty trigger or `never` disables browser rotation. The panel handles `on_session` during creation, checks `on_interval` every ten seconds and counts observed requests for `on_request_count`.

[Applying a rotation](../pkg/browser/identity_script_windows.go) ignores stale callbacks after a switch or shutdown. The bridge can publish a new identity while the account directory, cookies and tabs stay in place. The [rotation example](../examples/profile-switching/) exercises the session trigger in memory.
