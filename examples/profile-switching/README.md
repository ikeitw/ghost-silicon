# Simulate identity rotation

The program imports [sample profiles](../../profiles/) from `../../profiles` relative to the working directory. It uses the first imported identity as a base, simulates three new sessions and prints the final identity. See [rotation](../../docs/profile-format.md#rotation) for the distinction between changing identity and switching accounts.

Run [the example](main.go) from this directory with `go run .`.
