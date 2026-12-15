//go:build !windows

// Package proc starts other programs without showing console windows.
package proc

import (
	"context"
	"os/exec"
)

// Command is exec.CommandContext: only Windows opens console windows.
func Command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, bin, args...)
}
