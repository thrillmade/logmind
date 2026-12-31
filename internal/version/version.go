// Package version holds the version logmind reports.
package version

// Version is what `logmind --version` prints. A release sets it from its tag
// with -ldflags (.goreleaser.yaml).
var Version = "2.0.0"
