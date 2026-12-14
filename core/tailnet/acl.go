package tailnet

import (
	"encoding/json"
	"fmt"
	"net/netip"
)

// StreamPorts are the engine ports Moonlight clients need. The engine's admin
// port is deliberately absent.
var StreamPorts = []string{"tcp:47984", "tcp:47989", "tcp:48010", "udp:47998-48000"}

// HostAlias is the name the policy snippet gives the streaming host.
const HostAlias = "orrery-host"

// Policy is the part of a Tailscale policy file Orrery generates.
type Policy struct {
	Hosts  map[string]string `json:"hosts"`
	Grants []Grant           `json:"grants"`
}

// Grant is one Tailscale access grant.
type Grant struct {
	Src []string `json:"src"`
	Dst []string `json:"dst"`
	IP  []string `json:"ip"`
}

// StreamingPolicy lets the tailnet's members reach the host's streaming ports
// and nothing else on it.
func StreamingPolicy(hostIP string) (Policy, error) {
	addr, err := netip.ParseAddr(hostIP)
	if err != nil || !addr.Is4() {
		return Policy{}, fmt.Errorf("host address %q is not an IPv4 tailnet address", hostIP)
	}
	return Policy{
		Hosts: map[string]string{HostAlias: addr.String()},
		Grants: []Grant{{
			Src: []string{"autogroup:member"},
			Dst: []string{HostAlias},
			IP:  StreamPorts,
		}},
	}, nil
}

// IPv4 returns the node's first IPv4 tailnet address.
func (s Status) IPv4() (string, bool) {
	for _, ip := range s.IPs {
		if a, err := netip.ParseAddr(ip); err == nil && a.Is4() {
			return ip, true
		}
	}
	return "", false
}

// JSON renders the policy for pasting into the tailnet policy file.
func (p Policy) JSON() ([]byte, error) { return json.MarshalIndent(p, "", "  ") }
