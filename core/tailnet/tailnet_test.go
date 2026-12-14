package tailnet

import "testing"

func TestParseStatusRunning(t *testing.T) {
	data := []byte(`{
		"BackendState": "Running",
		"Self": {"HostName": "gaming-pc", "DNSName": "gaming-pc.example.ts.net.", "TailscaleIPs": ["100.64.0.1", "fd7a:115c:a1e0::1"]},
		"Peer": {"nodekey:a": {}, "nodekey:b": {}}
	}`)
	s, err := parseStatus(data)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Installed || !s.Running() || s.HostName != "gaming-pc" || len(s.IPs) != 2 || s.Peers != 2 {
		t.Fatalf("unexpected status: %+v", s)
	}
}

func TestParseStatusNeedsLogin(t *testing.T) {
	s, err := parseStatus([]byte(`{"BackendState": "NeedsLogin", "Self": null, "Peer": null}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Running() || s.BackendState != "NeedsLogin" || s.Peers != 0 {
		t.Fatalf("unexpected status: %+v", s)
	}
}

func TestParseStatusInvalid(t *testing.T) {
	if _, err := parseStatus([]byte("not json")); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}
