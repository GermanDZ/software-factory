// Package release names the running factory's release: what `factory
// version` prints and what a judge's verdict records as `release` (T-039).
// It sits below cmd/factory/internal/cli, so internal/brief can read it too.
package release

import "runtime/debug"

// Version is the ldflags version main was built with (main.version); main
// sets it before cli.Run, and nothing writes it after.
var Version string

// String is the ldflags version, else the module version Go embedded (a tag
// for go install …@vX, a pseudo-version for a build in a git clone), else dev.
func String() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
