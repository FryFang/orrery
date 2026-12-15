package tailnet

import (
	"context"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// command builds a tailscale CLI invocation that never opens a console
// window, so callers without a console (the tray app) stay silent.
func command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd
}
