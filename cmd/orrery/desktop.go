//go:build windows

package main

import (
	"context"
	"flag"

	"github.com/orrery-app/orrery/desktop"
)

func init() {
	commands["desktop"] = func(_ context.Context, _ *flag.FlagSet, args []string, _ output) int {
		return desktop.Run(version, args)
	}
}
