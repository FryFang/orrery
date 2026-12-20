package doctor

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

func healthy() Input {
	ready := true
	return Input{
		Tailnet:    tailnet.Status{Installed: true, BackendState: "Running", DNSName: "pc.example.ts.net.", IPs: []string{"100.64.0.1"}, HTTPS: true},
		Engine:     engine.ServerInfo{HostName: "PC", AppVersion: "1", VirtualDisplayDriverReady: &ready},
		EnginePort: engine.DefaultPort,
		Config:     engine.Config{Path: "sunshine.conf", Values: map[string]string{"origin_web_ui_allowed": "pc"}},
	}
}

func levels(checks []Check) map[string]Level {
	m := map[string]Level{}
	for _, c := range checks {
		m[c.ID] = c.Level
	}
	return m
}

func TestHealthyHostPasses(t *testing.T) {
	checks := Evaluate(healthy())
	if Failed(checks) {
		t.Fatalf("expected no failures: %+v", checks)
	}
	for _, c := range checks {
		if c.Level != OK {
			t.Fatalf("expected every check to be ok: %+v", c)
		}
	}
}

func TestAdminPageOpenToLANFails(t *testing.T) {
	in := healthy()
	in.Config.Values = map[string]string{}
	c := levels(Evaluate(in))
	if c["engine.admin-page"] != Fail {
		t.Fatalf("expected admin page check to fail, got %v", c)
	}
}

func TestHomeUseNeedsNoTailscale(t *testing.T) {
	in := healthy()
	in.Tailnet, in.Usage = tailnet.Status{}, state.UsageHome
	if checks := Evaluate(in); Failed(checks) {
		t.Fatalf("home use without Tailscale failed: %+v", checks)
	}
}

func TestMissingCertificatesWarn(t *testing.T) {
	in := healthy()
	in.Tailnet.HTTPS = false
	if c := levels(Evaluate(in)); c["tailscale.https"] != Warn || c["tailscale.connected"] != OK {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestMobileDataWarns(t *testing.T) {
	in := healthy()
	for _, c := range []struct {
		usage  state.Usage
		family string
		err    error
		want   Level
	}{
		{state.UsageAnywhere, "", nil, Warn},
		{state.UsageAnywhere, "both", nil, ""},
		{state.UsageAnywhere, "", engine.ErrNoConfig, ""},
		{state.UsageHome, "", nil, ""},
	} {
		in.Usage, in.ConfigErr = c.usage, c.err
		in.Config.Values["address_family"] = c.family
		if got := levels(Evaluate(in))["engine.mobile-data"]; got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestSleepWarns(t *testing.T) {
	in := healthy()
	in.SleepAfter = 30 * time.Minute
	if c := levels(Evaluate(in)); c["host.sleep"] != Warn {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestTextsAreFilled(t *testing.T) {
	in := healthy()
	in.Config.Values = map[string]string{}
	in.Tailnet.HTTPS = false
	in.SleepAfter = time.Hour
	for _, c := range Evaluate(in) {
		if c.Summary == "" || strings.ContainsAny(c.Summary+c.Fix, "{}") {
			t.Errorf("%s: unfilled text %q / %q", c.ID, c.Summary, c.Fix)
		}
	}
}

func TestMissingPieces(t *testing.T) {
	in := Input{
		EngineErr:  errors.New("connection refused"),
		EnginePort: engine.DefaultPort,
		ConfigErr:  engine.ErrNoConfig,
	}
	c := levels(Evaluate(in))
	if c["tailscale.installed"] != Fail || c["engine.reachable"] != Fail || c["engine.admin-page"] != Warn {
		t.Fatalf("unexpected levels: %v", c)
	}
}

func TestTailscaleNeedsLogin(t *testing.T) {
	in := healthy()
	in.Tailnet = tailnet.Status{Installed: true, BackendState: "NeedsLogin"}
	if levels(Evaluate(in))["tailscale.connected"] != Fail {
		t.Fatal("expected a signed-out tailnet to fail")
	}
}
