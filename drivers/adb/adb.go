// Package adb runs commands on Android TVs over the network, with the Android
// Debug Bridge protocol. It needs no other program.
package adb

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"
)

// DefaultPort is where Android listens for network debugging.
const DefaultPort = 5555

// ErrUnauthorized means the device has not accepted this PC.
var ErrUnauthorized = errors.New("the device has not allowed this PC yet. Accept the debugging prompt on its screen, then try again")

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

const (
	dialTimeout = 5 * time.Second
	// answerTimeout is how long a device may take to answer a message.
	answerTimeout = 10 * time.Second
	// authorizeWait is how long Connect leaves the device's prompt open.
	authorizeWait = 75 * time.Second
)

// Connect opens a connection to the device at address. A device that does not
// know this PC shows a prompt, and Connect calls prompted and waits for its
// answer. Call Close when done.
func Connect(ctx context.Context, address string, prompted func()) (*Device, error) {
	address, err := ParseAddress(address)
	if err != nil {
		return nil, err
	}
	key, err := loadKey()
	if err != nil {
		return nil, fmt.Errorf("the key for debugging TVs: %w", err)
	}
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", address)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("no device answered at %s. Check that it is on and that network debugging is enabled", address)
	}
	d, err := handshake(ctx, conn, key, prompted, authorizeWait)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return d, nil
}
