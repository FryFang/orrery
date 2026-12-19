// Package update finds newer releases of Orrery and installs them. Each release
// names its version and the hash of its installer in a file that is signed with
// the release key, so someone who can only change what GitHub serves cannot make
// Orrery install anything.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The files of a release.
const (
	InstallerName = "OrrerySetup.exe"
	ReleaseName   = "release.json"
	SignatureName = "release.sig"
)

const (
	releases      = "https://github.com/yulunwang/orrery/releases"
	maxInstaller  = 256 << 20
	maxDescriptor = 4 << 10
	// purpose keeps the signature from being good for anything else.
	purpose = "orrery release\n"
)

// releaseKey is the public half of the release key, in base64. It is empty
// until there is one, and Orrery then offers no updates.
//
//go:embed release.pub
var releaseKey string

var (
	// ErrOffline means GitHub could not be reached.
	ErrOffline = errors.New("GitHub could not be reached. Check this PC's internet connection")
	// ErrNotGenuine means a download did not come from Orrery's makers.
	ErrNotGenuine = errors.New("the download is not a genuine Orrery release, so nothing was installed")
	// ErrRefused means the owner did not let the installer start.
	ErrRefused = errors.New("Windows did not get permission, so nothing was installed")
)

// Release is a version of Orrery.
type Release struct {
	Version string `json:"version"`
	// SHA256 is the hash of its installer.
	SHA256 string `json:"sha256"`
}

// Source is where releases come from, and the key they are signed with.
type Source struct {
	URL    string
	Key    ed25519.PublicKey
	Client *http.Client
}

// Official is the source of Orrery's own releases. It is not ok in a build
// without a release key.
func Official() (s Source, ok bool) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(releaseKey))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return Source{}, false
	}
	return Source{URL: releases, Key: key, Client: &http.Client{Timeout: 10 * time.Minute}}, true
}

// Sign describes a release and signs the description.
func Sign(r Release, key ed25519.PrivateKey) (descriptor, signature []byte, err error) {
	if _, ok := parse(r.Version); !ok {
		return nil, nil, fmt.Errorf("%q is not a version", r.Version)
	}
	if descriptor, err = json.Marshal(r); err != nil {
		return nil, nil, err
	}
	sig := ed25519.Sign(key, append([]byte(purpose), descriptor...))
	return descriptor, []byte(base64.StdEncoding.EncodeToString(sig)), nil
}

// Newer returns the latest release if it is newer than current, or else nil.
func (s Source) Newer(ctx context.Context, current string) (*Release, error) {
	descriptor, err := s.get(ctx, "/latest/download/"+ReleaseName, maxDescriptor)
	if err != nil || descriptor == nil {
		return nil, err
	}
	text, err := s.get(ctx, "/latest/download/"+SignatureName, maxDescriptor)
	if err != nil {
		return nil, err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || !ed25519.Verify(s.Key, append([]byte(purpose), descriptor...), sig) {
		return nil, ErrNotGenuine
	}
	var r Release
	if err := json.Unmarshal(descriptor, &r); err != nil {
		return nil, ErrNotGenuine
	}
	if !newer(r.Version, current) {
		return nil, nil
	}
	return &r, nil
}

// get fetches a small file. One that does not exist is nil, as before the first
// release.
func (s Source) get(ctx context.Context, path string, limit int64) ([]byte, error) {
	res, err := s.open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, ErrOffline
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return nil, ErrOffline
	}
	return data, nil
}

func (s Source) open(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.Client.Do(req)
	if err != nil {
		return nil, ErrOffline
	}
	return res, nil
}

// Download fetches the installer of r into dir, which it empties first, and
// returns its path.
func (s Source) Download(ctx context.Context, r Release, dir string) (string, error) {
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	res, err := s.open(ctx, "/download/v"+r.Version+"/"+InstallerName)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", ErrOffline
	}
	path := filepath.Join(dir, InstallerName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, io.LimitReader(res.Body, maxInstaller))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", ErrOffline
	}
	return path, nil
}

// genuine reports whether the file is the installer r names.
func genuine(f io.Reader, r Release) error {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), r.SHA256) {
		return ErrNotGenuine
	}
	return nil
}

var versionPattern = regexp.MustCompile(`^(\d{1,9})\.(\d{1,9})\.(\d{1,9})$`)

func parse(version string) (v [3]int, ok bool) {
	m := versionPattern.FindStringSubmatch(version)
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

// newer reports whether a is a later version than b. Nothing is newer than a
// build without a version.
func newer(a, b string) bool {
	x, okA := parse(a)
	y, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
