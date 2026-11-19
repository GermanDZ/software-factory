package claimtest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
var (
	claimGit     = factorytest.ClaimGit
	claimItem    = factorytest.ClaimItem
	claimRepo    = factorytest.ClaimRepo
	claimSame    = factorytest.ClaimSame
	factory      = factorytest.Factory
	newRepo      = factorytest.NewRepo
	states       = factorytest.States
	toolsGit     = factorytest.ToolsGit
	toolsPathDir = factorytest.ToolsPathDir
	toolsRun     = factorytest.ToolsRun
	toolsWrite   = factorytest.ToolsWrite
)
