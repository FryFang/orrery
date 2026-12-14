// Package tailnet reports the state of the local Tailscale node.
//
// It reads state through the tailscale CLI's JSON output rather than linking
// Tailscale's client libraries.
package tailnet

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
)

// Status is the subset of the local node's state that Orrery uses.
type Status struct {
	Installed    bool     `json:"installed"`
	BackendState string   `json:"backendState,omitempty"`
	HostName     string   `json:"hostName,omitempty"`
	DNSName      string   `json:"dnsName,omitempty"`
	IPs          []string `json:"ips,omitempty"`
	// OwnerLogin is the user this node is signed in as. It is empty for
	// tagged nodes, which have no user.
	OwnerLogin string `json:"ownerLogin,omitempty"`
	Peers      int    `json:"peers"`
}

// Running reports whether the node is logged in and connected.
func (s Status) Running() bool { return s.BackendState == "Running" }

// Query runs `tailscale status --json`. A machine without Tailscale yields a
// Status with Installed set to false and no error.
func Query(ctx context.Context) (Status, error) {
	bin, ok := cliPath()
	if !ok {
		return Status{}, nil
	}
	out, err := exec.CommandContext(ctx, bin, "status", "--json").Output()
	if err != nil && len(out) == 0 {
		return Status{Installed: true}, fmt.Errorf("tailscale status: %w", err)
	}
	return parseStatus(out)
}

func parseStatus(data []byte) (Status, error) {
	var raw struct {
		BackendState string
		Self         *struct {
			HostName     string
			DNSName      string
			TailscaleIPs []string
			UserID       int64
			Tags         []string
		}
		Peer map[string]json.RawMessage
		User map[string]struct{ LoginName string }
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Status{Installed: true}, fmt.Errorf("tailscale status: %w", err)
	}
	s := Status{Installed: true, BackendState: raw.BackendState, Peers: len(raw.Peer)}
	if raw.Self != nil {
		s.HostName = raw.Self.HostName
		s.DNSName = raw.Self.DNSName
		s.IPs = raw.Self.TailscaleIPs
		if len(raw.Self.Tags) == 0 {
			s.OwnerLogin = raw.User[strconv.FormatInt(raw.Self.UserID, 10)].LoginName
		}
	}
	return s, nil
}

func cliPath() (string, bool) {
	if p, err := exec.LookPath("tailscale"); err == nil {
		return p, true
	}
	var p string
	switch runtime.GOOS {
	case "windows":
		p = filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe")
	case "darwin":
		p = "/Applications/Tailscale.app/Contents/MacOS/Tailscale"
	default:
		return "", false
	}
	if _, err := os.Stat(p); err != nil {
		return "", false
	}
	return p, true
}
