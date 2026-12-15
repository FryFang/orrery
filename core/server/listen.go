package server

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ErrAlreadyRunning means another Orrery service owns the local socket.
var ErrAlreadyRunning = errors.New("the Orrery service is already running")

// SocketPath is the local socket in the user's home directory, which other
// users cannot open. It is not in the application data directory because
// Windows gives packaged apps, and the AI clients among them, their own view of
// that one, through which sockets cannot be reached.
func SocketPath() (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".orrery", "orrery.sock"), nil
}

// ListenLocal opens the local socket at path, replacing a stale socket file
// left by a service that is no longer running.
func ListenLocal(path string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
		c.Close()
		return nil, ErrAlreadyRunning
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return net.Listen("unix", path)
}

// LocalClient returns an HTTP client that reaches the service through the
// local socket at path. Requests should use the base URL "http://orrery".
func LocalClient(path string, timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", path)
			},
		},
	}
}

// CertFiles serves a certificate from files that are renewed in place,
// reloading them when they change.
type CertFiles struct {
	CertFile, KeyFile string

	mu      sync.Mutex
	modTime time.Time
	cert    *tls.Certificate
}

// GetCertificate implements tls.Config.GetCertificate.
func (c *CertFiles) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	info, err := os.Stat(c.CertFile)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cert == nil || info.ModTime().After(c.modTime) {
		cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
		if err != nil {
			return nil, err
		}
		c.cert, c.modTime = &cert, info.ModTime()
	}
	return c.cert, nil
}
