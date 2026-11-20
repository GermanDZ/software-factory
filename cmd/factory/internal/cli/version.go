package cli

import "runtime/debug"

// Version is the ldflags version main was built with (main.version); main
// sets it before Run, and nothing writes it after.
var Version string

// versionString is what `factory version` prints: the ldflags version, else
// the module version Go embedded (a tag for go install …@vX, a pseudo-version
// for a build in a git clone), else dev.
func versionString() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
