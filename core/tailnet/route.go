package tailnet

import (
	"context"
	"encoding/json"
	"net/netip"
	"regexp"
	"strconv"
	"time"

	"github.com/connect-orrery/orrery/core/proc"
)

// Route is how this host reaches a device on the tailnet.
type Route struct {
	Device string `json:"device"`
	// Near means the device is on this host's own network.
	Near bool `json:"near"`
	// Relay means the traffic takes a detour over a Tailscale server.
	Relay bool `json:"relay"`
	// Delay is the time there and back, or 0 if the device did not answer.
	Delay time.Duration `json:"delay"`
}

// streamRate is more than anything but a stream sends, in bytes per second.
const streamRate = 100 << 10

type traffic struct {
	Name    string
	CurAddr string
	Relay   string
	Tx      int64
}

func parseTraffic(data []byte) map[string]traffic {
	var raw struct {
		Peer map[string]struct {
			DNSName string
			CurAddr string
			Relay   string
			TxBytes int64
		}
	}
	json.Unmarshal(data, &raw)
	out := map[string]traffic{}
	for k, p := range raw.Peer {
		out[k] = traffic{Name: p.DNSName, CurAddr: p.CurAddr, Relay: p.Relay, Tx: p.TxBytes}
	}
	return out
}

// streaming returns the device that was sent the most between two looks, if
// that was enough for a stream.
func streaming(before, after map[string]traffic, d time.Duration) (traffic, bool) {
	var best traffic
	most := int64(d.Seconds() * streamRate)
	found := false
	for k, p := range after {
		if b, ok := before[k]; ok && p.Tx-b.Tx >= most {
			best, most, found = p, p.Tx-b.Tx, true
		}
	}
	return best, found
}

// near reports whether a device reached at addr is on a home network.
func near(addr string) bool {
	a, err := netip.ParseAddrPort(addr)
	return err == nil && (a.Addr().IsPrivate() || a.Addr().IsLinkLocalUnicast())
}

var pongDelay = regexp.MustCompile(` in (\d+)ms`)

// StreamRoute returns the route of the stream this host sends over the
// tailnet now. ok is false if it sends none, as with a device at home.
func StreamRoute(ctx context.Context) (r Route, ok bool) {
	bin, found := cliPath()
	if !found {
		return Route{}, false
	}
	look := func() map[string]traffic {
		out, _ := proc.Command(ctx, bin, "status", "--json").Output()
		return parseTraffic(out)
	}
	const apart = 2 * time.Second
	before, start := look(), time.Now()
	select {
	case <-ctx.Done():
		return Route{}, false
	case <-time.After(apart):
	}
	p, ok := streaming(before, look(), time.Since(start))
	if !ok {
		return Route{}, false
	}
	r = Route{Device: p.Name, Near: near(p.CurAddr), Relay: p.CurAddr == "" && p.Relay != ""}
	out, _ := proc.Command(ctx, bin, "ping", "--c", "1", "--until-direct=false", "--timeout", "3s", p.Name).Output()
	if m := pongDelay.FindSubmatch(out); m != nil {
		ms, _ := strconv.Atoi(string(m[1]))
		r.Delay = time.Duration(ms) * time.Millisecond
	}
	return r, true
}
