package tailnet

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStreamingPolicy(t *testing.T) {
	p, err := StreamingPolicy("100.64.0.1")
	if err != nil {
		t.Fatal(err)
	}
	data, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var back Policy
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Hosts[HostAlias] != "100.64.0.1" || len(back.Grants) != 1 {
		t.Fatalf("unexpected policy: %s", data)
	}
	if strings.Contains(string(data), "47990") {
		t.Fatal("policy must not open the engine admin port")
	}
}

func TestStreamingPolicyRejectsBadAddress(t *testing.T) {
	for _, ip := range []string{"", "not-an-ip", "fd7a:115c:a1e0::1"} {
		if _, err := StreamingPolicy(ip); err == nil {
			t.Errorf("expected an error for %q", ip)
		}
	}
}

func TestIPv4(t *testing.T) {
	s := Status{IPs: []string{"fd7a:115c:a1e0::1", "100.64.0.7"}}
	if ip, ok := s.IPv4(); !ok || ip != "100.64.0.7" {
		t.Fatalf("got %q %v", ip, ok)
	}
}
