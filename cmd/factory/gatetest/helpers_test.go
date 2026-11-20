package gatetest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
var (
	claimGit        = factorytest.ClaimGit
	claimItem       = factorytest.ClaimItem
	claimRepo       = factorytest.ClaimRepo
	claimSame       = factorytest.ClaimSame
	reviewGH        = factorytest.ReviewGH
	reviewRepo      = factorytest.ReviewRepo
	shipAncestor    = factorytest.ShipAncestor
	shipGH          = factorytest.ShipGH
	shipRead        = factorytest.ShipRead
	shipRun         = factorytest.ShipRun
	shipStatusCalls = factorytest.ShipStatusCalls
	toolsGit        = factorytest.ToolsGit
	toolsPathDir    = factorytest.ToolsPathDir
	toolsRun        = factorytest.ToolsRun
	toolsWrite      = factorytest.ToolsWrite
)
