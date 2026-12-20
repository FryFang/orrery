package setup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/core/update"
)

// Release is an engine installer pinned by version and SHA-256. Orrery only
// installs the exact file that its own release or a signed EngineList names.
type Release struct {
	Version string
	URL     string
	SHA256  string
}

// EngineRelease is the Vibepollo release setup installs, and the oldest one that
// an update installs.
var EngineRelease = Release{
	Version: "2.18.9",
	URL:     "https://github.com/Nonary/Vibepollo/releases/download/2.18.9/VibepolloSetup-v2.18.9.exe",
	SHA256:  "cc840f867ed4b4462f10d12a5572e8a17748e75aefd495b5af54951a81278bed",
}

// EngineName is the engine that EngineRelease is a version of.
const EngineName = "Vibepollo"

// UpdateEngine replaces an older engine with r. Its settings and paired devices
// stay. Windows asks the owner for permission.
func UpdateEngine(ctx context.Context, r Release) error {
	installer, err := download(ctx, r, os.TempDir())
	if network := new(url.Error); errors.As(err, &network) {
		return update.ErrOffline
	}
	if err != nil {
		return err
	}
	defer os.Remove(installer)
	return update.RunChecked(ctx, installer, r.SHA256, "/qn /norestart")
}

const maxInstallerSize = 512 << 20

var downloadClient = &http.Client{Timeout: 15 * time.Minute}

// download fetches r into a new file in dir and returns its path. The file is
// removed again unless its SHA-256 matches r.SHA256.
func download(ctx context.Context, r Release, dir string) (string, error) {
	if !strings.HasPrefix(r.URL, "https://") {
		return "", errors.New("engine installer URL must use HTTPS")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading %s: HTTP %d", r.URL, resp.StatusCode)
	}
	f, err := os.CreateTemp(dir, "engine-*.exe")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxInstallerSize+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxInstallerSize {
		err = errors.New("engine installer is larger than expected")
	}
	if got := hex.EncodeToString(h.Sum(nil)); err == nil && got != r.SHA256 {
		err = fmt.Errorf("engine installer checksum mismatch: got %s, want %s", got, r.SHA256)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
