package main

import (
	"github.com/GermanDZ/software-factory/cmd/factory/internal/cli"
	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// The helpers this package shares with the other test packages, under the
// names its tests call them by (T-061).
const (
	fileFake = factorytest.FileFake
)

var (
	// factory's own commands and their usages, now cli's (T-064).
	commands = cli.Commands
	usages   = cli.Usages

	plugArgs   = factorytest.PlugArgs
	plugBuild  = factorytest.PlugBuild
	plugEnv    = factorytest.PlugEnv
	plugFake   = factorytest.PlugFake
	plugPlugin = factorytest.PlugPlugin
	plugRepo   = factorytest.PlugRepo
	plugRun    = factorytest.PlugRun
)
