package doctor

import (
	"errors"
	"testing"

	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/tailnet"
)

func healthy() Input {
	ready := true
	return Input{
		Tailnet:    tailnet.Status{Installed: true, BackendState: "Running", DNSName: "pc.example.ts.net.", IPs: []string{"100.64.0.1"}},
		Engine:     engine.ServerInfo{HostName: "PC", AppVersion: "1", State: "SUNSHINE_SERVER_FREE", VirtualDisplayDriverReady: &ready},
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
