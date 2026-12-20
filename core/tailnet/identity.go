package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/connect-orrery/orrery/core/proc"
)

// ErrNotInstalled means the tailscale CLI was not found.
var ErrNotInstalled = errors.New("tailscale is not installed")

// Identity is who is behind a tailnet connection.
type Identity struct {
	LoginName string   `json:"loginName"`
	NodeName  string   `json:"nodeName"`
	Tags      []string `json:"tags,omitempty"`
}

// Whois identifies the tailnet node and user behind a remote address such as
// "100.64.0.2:51234". Tailscale guarantees the address cannot be spoofed
// inside the tailnet.
func Whois(ctx context.Context, remoteAddr string) (Identity, error) {
	bin, ok := cliPath()
	if !ok {
		return Identity{}, ErrNotInstalled
	}
	out, err := proc.Command(ctx, bin, "whois", "--json", remoteAddr).Output()
	if err != nil {
		return Identity{}, fmt.Errorf("tailscale whois %s: %w", remoteAddr, err)
	}
	return parseWhois(out)
}

func parseWhois(data []byte) (Identity, error) {
	var raw struct {
		Node *struct {
			Name string
			Tags []string
		}
		UserProfile *struct {
			LoginName string
		}
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Identity{}, fmt.Errorf("tailscale whois: %w", err)
	}
	if raw.Node == nil {
		return Identity{}, errors.New("tailscale whois: no node in response")
	}
	id := Identity{NodeName: raw.Node.Name, Tags: raw.Node.Tags}
	if raw.UserProfile != nil {
		id.LoginName = raw.UserProfile.LoginName
	}
	return id, nil
}

// Cert has Tailscale issue (or renew) the HTTPS certificate for this node's
// DNS name and returns the certificate and key file paths in dir. The tailnet
// must have HTTPS certificates enabled.
func Cert(ctx context.Context, dnsName, dir string) (certFile, keyFile string, err error) {
	bin, ok := cliPath()
	if !ok {
		return "", "", ErrNotInstalled
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	certFile = filepath.Join(dir, dnsName+".crt")
	keyFile = filepath.Join(dir, dnsName+".key")
	cmd := proc.Command(ctx, bin, "cert", "--cert-file", certFile, "--key-file", keyFile, dnsName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", "", fmt.Errorf("tailscale cert: %w: %s", err, out)
	}
	return certFile, keyFile, nil
}
