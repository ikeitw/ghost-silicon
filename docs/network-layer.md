# Network handling

Which rules apply depends on who issues the request.

## A page loads a resource

1. [Content setup](../pkg/browser/content_windows.go) registers a WebView2 resource callback for each live tab. WebView2 owns the connection.
2. The [blocker](../pkg/browser/blocker.go) starts with the embedded [blocklist](../pkg/browser/blocklist.txt). It checks the hostname and parent domains, then searches the lowercased URL for pattern substrings. A URL without a hostname passes this check.
3. The callback records the URL, host and decision in the [network log](../pkg/browser/network_log.go). A match also records the host in the [audit log](../pkg/browser/audit_log.go). Go attempts to supply an empty HTTP 200 response. A blocked entry records the match even if creating or setting that response fails.
4. Request-count [rotation](profile-format.md#rotation) counts observed requests, including matches. One navigation can produce many requests.

## A Go client sends an HTTP request

[BuildTransport](../internal/app/bootstrap/wiring.go) constructs a transport from configuration for callers that opt in. It configures proxy selection, DNS, dialing, connection pooling, headers and TLS. The desktop entry point does not install it in WebView2. Reading a proxy or DNS value from `network.getProfile` also leaves WebView2 routing unchanged.

[Transport.RoundTrip](../pkg/network/transport.go) checks the [policy](../pkg/network/policy.go) before handing the request to Go's HTTP transport.

- A blocked host takes precedence over an allowed host. A nonempty allowlist requires a match.
- Host matching ignores case. `*.example.com` matches `a.example.com` and excludes the bare `example.com`.
- The port allowlist applies only when the URL contains an explicit port.
- An empty policy allows all requests.

The [local policy example](../examples/custom-network-policy/) compares two Go clients without contacting an external website.
