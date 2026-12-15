// Package adb runs commands on Android TVs through Google's adb program.
package adb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yulunwang/orrery/core/proc"
)

// DefaultPort is where Android listens for network debugging.
const DefaultPort = 5555

var (
	// ErrNotInstalled means adb was not found on this machine.
	ErrNotInstalled = errors.New("adb is not installed. Install it with: winget install --id Google.PlatformTools -e")
	// ErrUnauthorized means the device has not accepted this PC.
	ErrUnauthorized = errors.New("the device has not allowed this PC yet. Accept the debugging prompt on its screen, then try again")
)

// ParseAddress checks a device address, adding the default port when it has
// none. Only IP addresses on private or tailnet networks are accepted.
func ParseAddress(s string) (string, error) {
	addr, err := netip.ParseAddrPort(s)
	if err != nil {
		ip, ipErr := netip.ParseAddr(s)
		if ipErr != nil {
			return "", fmt.Errorf("%q is not an IP address", s)
		}
		addr = netip.AddrPortFrom(ip, DefaultPort)
	}
	tailnet := netip.MustParsePrefix("100.64.0.0/10")
	if ip := addr.Addr().Unmap(); !ip.IsPrivate() && !tailnet.Contains(ip) {
		return "", fmt.Errorf("%s is not on a home network or tailnet", ip)
	}
	if addr.Port() == 0 {
		return "", fmt.Errorf("%q has no valid port", s)
	}
	return addr.String(), nil
}

// Device is a connected device.
type Device struct {
	address string
	run     func(ctx context.Context, args ...string) (string, error)
}

// authorizeWait is how long Connect leaves the device's prompt open.
const authorizeWait = 75 * time.Second

// Connect opens a connection to the device at address. A device that does not
// know this PC shows a prompt, and Connect calls prompted and waits for its
// answer. Call Close when done.
func Connect(ctx context.Context, address string, prompted func()) (*Device, error) {
	bin, err := find()
	if err != nil {
		return nil, err
	}
	return connect(ctx, address, prompted, authorizeWait, func(ctx context.Context, args ...string) (string, error) {
		cmd := proc.Command(ctx, bin, args...)
		var out, errOut bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errOut
		// The adb server this may start outlives the command.
		cmd.WaitDelay = time.Second
		err := cmd.Run()
		if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
			return out.String(), fmt.Errorf("adb %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
		}
		return out.String(), nil
	})
}

func connect(ctx context.Context, address string, prompted func(), wait time.Duration, run func(context.Context, ...string) (string, error)) (*Device, error) {
	address, err := ParseAddress(address)
	if err != nil {
		return nil, err
	}
	// adb connect exits successfully even when it fails, and says so only in
	// its output. A device that is still asking about this PC counts as a
	// failure there, but stays connected.
	out, err := run(ctx, "connect", address)
	switch {
	case err != nil:
		return nil, err
	case !strings.Contains(out, "connected to") && !strings.Contains(out, "authenticate"):
		return nil, fmt.Errorf("no device answered at %s. Check that it is on and that network debugging is enabled", address)
	}
	d := &Device{address: address, run: run}
	// Disconnecting would take the prompt off the screen, so wait first.
	deadline := time.Now().Add(wait)
	for asked := false; ; asked = true {
		_, err := run(ctx, "-s", address, "get-state")
		if err == nil {
			return d, nil
		}
		unauthorized := strings.Contains(err.Error(), "unauthorized") || strings.Contains(err.Error(), "authorizing")
		if !unauthorized || !time.Now().Before(deadline) {
			d.Close()
			if unauthorized {
				return nil, ErrUnauthorized
			}
			return nil, err
		}
		if !asked {
			prompted()
		}
		select {
		case <-ctx.Done():
			d.Close()
			return nil, ctx.Err()
		case <-time.After(min(time.Second, wait/10)):
		}
	}
}

// Shell runs a command line in the device's shell. Never build one from text
// that came from a device or a user.
func (d *Device) Shell(ctx context.Context, command string) (string, error) {
	return d.run(ctx, "-s", d.address, "shell", command)
}

// Close ends the connection, so that other programs on this PC cannot use it.
func (d *Device) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	d.run(ctx, "disconnect", d.address)
}

// Installed reports whether adb is on this machine.
func Installed() bool {
	_, err := find()
	return err == nil
}

// Install installs adb for the current user with winget, which checks the
// download against the hash in its catalogue. The owner must have agreed to
// Google's terms first.
func Install(ctx context.Context) error {
	out, err := proc.Command(ctx, "winget", "install", "--id", "Google.PlatformTools", "-e", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity").CombinedOutput()
	// winget also reports an error when adb is already there.
	if Installed() {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("winget is missing from this PC. Install \"App Installer\" from the Microsoft Store, then try again")
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return fmt.Errorf("adb could not be installed: %s", strings.TrimSpace(lines[len(lines)-1]))
}

func find() (string, error) {
	if p, err := exec.LookPath("adb"); err == nil {
		return p, nil
	}
	packages := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Packages")
	found, _ := filepath.Glob(filepath.Join(packages, "Google.PlatformTools_*", "platform-tools", "adb.exe"))
	if len(found) > 0 {
		return found[0], nil
	}
	return "", ErrNotInstalled
}
