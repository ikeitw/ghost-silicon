# Roadmap

These are ideas for future work, with no release dates or priority commitments. The [project map](architecture.md) describes the current implementation.

## Browser workflows

- Extend [bookmarks](../pkg/browser/ui/pages/bookmarks.html) with folders, drag ordering and HTML import and export.
- Connect the [download shelf](../pkg/browser/ui/scripts/overlay.js) and [downloads page](../pkg/browser/ui/pages/downloads.html) to native transfer events. Show byte progress and completion, then support pause, resume and cancel.
- Offer startup choices for restoring tabs, opening a new tab or loading a specific address.
- Let users explicitly save [settings edits](../pkg/browser/profile_bindings_windows.go) to a named account and distinguish saved values from temporary changes.
- Measure memory across large tab sets while checking that background forms, navigation history and docked inspectors survive switching.

## Privacy and permissions

- Restrict privileged [page bindings](security-model.md) to trusted internal documents and test rejection from ordinary web pages.
- Connect native permission requests to per-site prompts and profile policy.
- Explore HTTPS-only navigation, certificate error handling and browser-level proxy settings. Verify the effect on actual [WebView2 requests](network-layer.md).
- Add controls for rotation and a diagnostic page comparing observed document values with the selected identity.

## Platform integration

- Explore loading and managing extensions per account and registering the application as a Windows default browser.
- Evaluate a real [external adapter](renderer-adapter.md) with explicit launch, isolation and recovery tests.
- Assess AppContainer support and the work needed for non-Windows desktop hosts separately from the existing platform helper packages.
