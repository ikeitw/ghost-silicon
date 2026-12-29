# Compare two HTTP clients

Two local test servers listen on loopback. The first client blocks `127.0.0.1` and the second uses a separate transport with no policy. Expect `BLOCKED` followed by `STATUS 200`. See [network handling](../../docs/network-layer.md) for how browser requests differ.

Run [the example](main.go) from this directory with `go run .`.
