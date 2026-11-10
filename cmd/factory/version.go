package main

import "runtime/debug"

// version is the release version, set at build time with
// -ldflags "-X main.version=…" (make dist does). Keep the name: -X on a
// variable that does not exist is silently ignored.
var version string

// versionString is what `factory version` prints: the ldflags version, else
// the module version Go embedded (a tag for go install …@vX, a pseudo-version
// for a build in a git clone), else dev.
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
