// Command factory-bridge shows what factory dashboards know on a Kaneo
// board: a project per repository, a card per item (T-151, D-272 §9). It
// reads the dashboards and writes only to Kaneo. Its logic is bridge.Run.
//
//	factory-bridge --config <file> [--once]
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/GermanDZ/software-factory/internal/bridge"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(bridge.Run(ctx, os.Args[1:], os.Getenv, os.Stderr))
}
