package prtest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
const (
	shipFakeGH = factorytest.ShipFakeGH
)

var (
	claimGit        = factorytest.ClaimGit
	claimItem       = factorytest.ClaimItem
	factory         = factorytest.Factory
	reviewGH        = factorytest.ReviewGH
	reviewGHMore    = factorytest.ReviewGHMore
	reviewRepo      = factorytest.ReviewRepo
	shipAncestor    = factorytest.ShipAncestor
	shipGH          = factorytest.ShipGH
	shipPRRepo      = factorytest.ShipPRRepo
	shipPRRepoFiles = factorytest.ShipPRRepoFiles
	shipPRRepoGate  = factorytest.ShipPRRepoGate
	shipRead        = factorytest.ShipRead
	shipRun         = factorytest.ShipRun
	shipStatusCalls = factorytest.ShipStatusCalls
	shipVerdict     = factorytest.ShipVerdict
	states          = factorytest.States
	toolsGit        = factorytest.ToolsGit
	toolsPathDir    = factorytest.ToolsPathDir
	toolsWrite      = factorytest.ToolsWrite
)
