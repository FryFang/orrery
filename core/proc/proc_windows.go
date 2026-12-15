// Package proc starts other programs without showing console windows.
package proc

import (
	"context"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// Command is exec.CommandContext for a program whose console window must stay
// hidden, because callers such as the tray app have no console to share.
func Command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd
}
