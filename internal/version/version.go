// Package version holds the build identity of spotigo. The values are overridden at build time:
//
//	go build -ldflags "-X github.com/ClasherGeek77/spotigo/internal/version.Version=v1.2.3"
package version

import "fmt"

// Version is the release tag, or "dev" for a plain "go build".
var Version = "dev"

// Commit is the short git commit the binary was built from, when known.
var Commit = "unknown"

// String returns the one-line version shown by "spotigo version".
func String() string {
	return fmt.Sprintf("spotigo %s (commit %s)", Version, Commit)
}
