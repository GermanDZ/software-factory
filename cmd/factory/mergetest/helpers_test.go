package mergetest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
const (
	noPRFakeGH    = factorytest.NoPRFakeGH
	ownerBase     = factorytest.OwnerBase
	ownerDecision = factorytest.OwnerDecision
)

var (
	claimGit        = factorytest.ClaimGit
	claimItem       = factorytest.ClaimItem
	claimRepo       = factorytest.ClaimRepo
	doneRow         = factorytest.DoneRow
	item            = factorytest.Item
	ownerRepo       = factorytest.OwnerRepo
	plugBuild       = factorytest.PlugBuild
	plugEnv         = factorytest.PlugEnv
	plugFake        = factorytest.PlugFake
	plugGit         = factorytest.PlugGit
	plugPlugin      = factorytest.PlugPlugin
	plugRepo        = factorytest.PlugRepo
	plugRun         = factorytest.PlugRun
	plugWrite       = factorytest.PlugWrite
	sh              = factorytest.Sh
	shipGH          = factorytest.ShipGH
	shipPRRepo      = factorytest.ShipPRRepo
	shipPRRepoFiles = factorytest.ShipPRRepoFiles
	shipRead        = factorytest.ShipRead
	shipRun         = factorytest.ShipRun
	toolsGit        = factorytest.ToolsGit
	toolsPathDir    = factorytest.ToolsPathDir
	toolsRun        = factorytest.ToolsRun
	toolsWrite      = factorytest.ToolsWrite
)
