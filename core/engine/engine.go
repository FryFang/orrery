// Package engine talks to a Sunshine-family streaming host such as Vibepollo,
// Apollo or Sunshine.
package engine

import (
	"bufio"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// DefaultPort is the GameStream HTTP port used when the engine config does
// not override it.
const DefaultPort = 47989

// ServerInfo is the public host description served at /serverinfo. Fields
// that only some engines report are pointers and stay nil when absent. Its
// state is left out: engines tell only paired clients whether they stream.
type ServerInfo struct {
	HostName                  string `xml:"hostname" json:"hostName"`
	AppVersion                string `xml:"appversion" json:"appVersion"`
	VirtualDisplayCapable     *bool  `xml:"VirtualDisplayCapable" json:"virtualDisplayCapable,omitempty"`
	VirtualDisplayDriverReady *bool  `xml:"VirtualDisplayDriverReady" json:"virtualDisplayDriverReady,omitempty"`
}

var client = &http.Client{Timeout: 3 * time.Second}

// Probe fetches /serverinfo from the engine on this machine.
func Probe(ctx context.Context, port int) (ServerInfo, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/serverinfo", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ServerInfo{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return ServerInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ServerInfo{}, fmt.Errorf("serverinfo: HTTP %d", resp.StatusCode)
	}
	return parseServerInfo(io.LimitReader(resp.Body, 64<<10))
}

func parseServerInfo(r io.Reader) (ServerInfo, error) {
	var doc struct {
		StatusCode int `xml:"status_code,attr"`
		ServerInfo
	}
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return ServerInfo{}, fmt.Errorf("serverinfo: %w", err)
	}
	if doc.StatusCode != http.StatusOK {
		return ServerInfo{}, fmt.Errorf("serverinfo: status_code %d", doc.StatusCode)
	}
	return doc.ServerInfo, nil
}

// Config is the engine's sunshine.conf, reduced to the keys it sets.
type Config struct {
	Path   string            `json:"path"`
	Values map[string]string `json:"-"`
}

// WebUIOrigin returns who may open the engine's admin page: "pc", "lan" or
// "wan". Engines default to "lan" when the key is unset.
func (c Config) WebUIOrigin() string {
	if v := c.Values["origin_web_ui_allowed"]; v != "" {
		return v
	}
	return "lan"
}

// IPv6 reports whether the engine also listens on IPv6.
func (c Config) IPv6() bool { return c.Values["address_family"] == "both" }

// Port returns the GameStream HTTP port.
func (c Config) Port() int {
	if p, err := strconv.Atoi(c.Values["port"]); err == nil && p > 0 && p < 65536 {
		return p
	}
	return DefaultPort
}

// ErrNoConfig means no engine config file was found in the known locations.
var ErrNoConfig = errors.New("engine config not found")

// FindConfig loads the config of the first engine installed in a known
// location.
func FindConfig() (Config, error) { return findConfig(configPaths(), true) }

// FindLeftover loads the first config in a known location, even if its engine is
// gone. Uninstalling an engine keeps its settings.
func FindLeftover() (Config, error) { return findConfig(configPaths(), false) }

func findConfig(paths []string, installed bool) (Config, error) {
	for _, p := range paths {
		if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(p)), "sunshine.exe")); installed && errors.Is(err, os.ErrNotExist) {
			continue
		}
		f, err := os.Open(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Config{Path: p}, err
		}
		values, err := parseConfig(f)
		f.Close()
		return Config{Path: p, Values: values}, err
	}
	return Config{}, ErrNoConfig
}

func configPaths() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	base := os.Getenv("ProgramFiles")
	var paths []string
	for _, dir := range []string{"Vibepollo", "Apollo", "Sunshine"} {
		paths = append(paths, filepath.Join(base, dir, "config", "sunshine.conf"))
	}
	return paths
}

func parseConfig(r io.Reader) (map[string]string, error) {
	values := map[string]string{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return values, sc.Err()
}
