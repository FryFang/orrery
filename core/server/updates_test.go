package server

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/update"
)

func TestUpdate(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	setup := []byte("installer")
	sum := sha256.Sum256(setup)
	descriptor, sig, err := update.Sign(update.Release{Version: "1.1.0", SHA256: hex.EncodeToString(sum[:])}, private)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"/latest/download/release.json": descriptor, "/latest/download/release.sig": sig, "/download/v1.1.0/OrrerySetup.exe": setup}
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(files[r.URL.Path]) }))
	t.Cleanup(github.Close)

	s, _ := newDeviceServer(t)
	s.Version = "1.0.0"
	installed := make(chan string, 1)
	s.Updates = &Updates{Source: update.Source{URL: github.URL, Keys: []ed25519.PublicKey{public}, Client: github.Client()}, Dir: t.TempDir(),
		Install: func(path string, r update.Release) error { installed <- r.Version; return update.ErrRefused }}

	call := func(h http.Handler, path string) int {
		req := httptest.NewRequest("POST", path, nil)
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	local, phone := s.LocalHandler(), s.RemoteHandler([]string{"host"})
	if code := call(local, "/v1/update/install"); code != http.StatusConflict {
		t.Errorf("installing before a check: %d", code)
	}
	if code := call(phone, "/v1/update/check"); code != http.StatusOK || s.Updates.Status().Version != "1.1.0" {
		t.Fatalf("check: %d, %+v", code, s.Updates.Status())
	}
	if code := call(phone, "/v1/update/install"); code < 400 {
		t.Errorf("a phone could install: %d", code)
	}

	s.Sessions.list = []Session{{Client: "u-tv"}}
	if code := call(local, "/v1/update/install"); code != http.StatusConflict {
		t.Errorf("installing during a stream: %d", code)
	}
	s.Sessions.list = nil
	if code := call(local, "/v1/update/install"); code != http.StatusAccepted || <-installed != "1.1.0" {
		t.Fatalf("install: %d", code)
	}
	for end := time.Now().Add(5 * time.Second); s.Updates.Status().Working != "" && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if st := s.Updates.Status(); st.Working != "" || st.Error != update.ErrRefused.Error() || st.Version != "1.1.0" {
		t.Fatalf("after a refusal: %+v", st)
	}

	// The setting survives a change of another one.
	ask(t, s, "POST", "/v1/settings", `{"language":"auto","theme":"auto","noUpdateCheck":true}`, http.StatusOK)
	if st, _ := state.Load(must(s.StatePath())); !st.Settings.NoUpdateCheck {
		t.Error("the setting was not saved")
	}
	rec := httptest.NewRecorder()
	local.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/status", nil))
	if !strings.Contains(rec.Body.String(), `"version":"1.1.0"`) {
		t.Errorf("status: %s", rec.Body)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
