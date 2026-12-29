package sessiontest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
const (
	fileFake  = factorytest.FileFake
	ownerBase = factorytest.OwnerBase
)

var (
	factory    = factorytest.Factory
	ownerRepo  = factorytest.OwnerRepo
	plugArgs   = factorytest.PlugArgs
	plugBuild  = factorytest.PlugBuild
	plugEnv    = factorytest.PlugEnv
	plugFake   = factorytest.PlugFake
	plugGit    = factorytest.PlugGit
	plugPlugin = factorytest.PlugPlugin
	plugRepo   = factorytest.PlugRepo
	plugRun    = factorytest.PlugRun
	plugWrite  = factorytest.PlugWrite
	sh         = factorytest.Sh
	states     = factorytest.States
	toolsWrite = factorytest.ToolsWrite
)
