package statustest

import "github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
const (
	noPRFakeGH = factorytest.NoPRFakeGH
)

var (
	doneRow    = factorytest.DoneRow
	factory    = factorytest.Factory
	item       = factorytest.Item
	newRepo    = factorytest.NewRepo
	plugArgs   = factorytest.PlugArgs
	plugEnv    = factorytest.PlugEnv
	plugFake   = factorytest.PlugFake
	plugPlugin = factorytest.PlugPlugin
	plugRun    = factorytest.PlugRun
	sh         = factorytest.Sh
	shipRead   = factorytest.ShipRead
	states     = factorytest.States
	toolsRun   = factorytest.ToolsRun
	toolsWrite = factorytest.ToolsWrite
)
