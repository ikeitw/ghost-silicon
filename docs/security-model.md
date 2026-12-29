# Security and privacy boundaries

## What a website can observe

[Identity injection](../pkg/browser/identity_script_windows.go) serializes selected profile values into a [document script](../pkg/browser/ui/scripts/identity.js). The script changes JavaScript-visible properties. It cannot establish that all browser signals agree with the profile. For example, changing `navigator.userAgent` in a document does not configure the HTTP headers sent by WebView2.

The [request callback](network-layer.md) can substitute responses for matching URLs. It provides no general guarantee about routing, DNS or what data leaves the machine.

## Which code can request an action

| Entry point | Boundary |
| --- | --- |
| [Toolbar](../pkg/browser/toolbar_bindings_windows.go) | A dedicated view sends commands to the tab manager. Go validates navigation targets and tab IDs. |
| [Content views](../pkg/browser/content_windows.go) | Each live page receives bindings for navigation, library data, profiles and diagnostics. Some actions check the active view. These checks do not authenticate the document's origin. |
| [Session pipe](bridge-model.md) | Access uses the current Windows user's security descriptor. Other processes running as that user may also connect. A permission query reports a profile value. It does not enforce a native WebView2 permission decision. |

The content bindings include [history operations](../pkg/browser/content_bindings_windows.go) and [identity changes](../pkg/browser/profile_bindings_windows.go). Treat these as exposed to page content when assessing whether to browse untrusted sites. The browser has no general origin restriction on these bindings.

## What survives a restart

- Resuming an account reuses its WebView2 site data. Changing the active identity can leave cookies and other identifiers intact.
- [Browser persistence](../pkg/browser/persistence.go) writes JSON to disk. Temporary files and replacement protect against partial writes. The browser does not encrypt these JSON files through the separate [security utilities](../pkg/security/).
- The browser's in-memory audit view and the [telemetry audit output](../internal/telemetry/audit/) have different lifetimes. Renderer reports can include URLs and messages.
- [Session directories](process-isolation.md) can remain on disk. A separate directory alone provides no process sandbox.
