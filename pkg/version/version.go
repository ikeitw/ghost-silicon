package version

const (
	Major = 0
	Minor = 1
	Patch = 0

	AppName = "ghost-silicon"
)

// Version can be overridden by a release build using -ldflags -X.
var Version = "0.1.0"
