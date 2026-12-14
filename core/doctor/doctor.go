// Package doctor turns observed host state into a list of health checks.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/tailnet"
)

// Level is the outcome of a check.
type Level string

const (
	OK   Level = "ok"
	Warn Level = "warn"
	Fail Level = "fail"
)

// Check is one health check result. Fix, when set, tells the user what to do.
type Check struct {
	ID      string `json:"id"`
	Level   Level  `json:"level"`
	Summary string `json:"summary"`
	Fix     string `json:"fix,omitempty"`
}

// Input is everything the checks look at. Each probe's error is kept next to
// its result so the checks can explain failures.
type Input struct {
	Tailnet    tailnet.Status
	TailnetErr error
	Engine     engine.ServerInfo
	EngineErr  error
	EnginePort int
	Config     engine.Config
	ConfigErr  error
}

// Evaluate runs every check in a stable order.
func Evaluate(in Input) []Check {
	checks := tailnetChecks(in)
	checks = append(checks, engineChecks(in)...)
	return checks
}

// Failed reports whether any check failed.
func Failed(checks []Check) bool {
	for _, c := range checks {
		if c.Level == Fail {
			return true
		}
	}
	return false
}

func tailnetChecks(in Input) []Check {
	s := in.Tailnet
	if !s.Installed {
		return []Check{{
			ID: "tailscale.installed", Level: Fail,
			Summary: "Tailscale is not installed.",
			Fix:     "Install it with: winget install --id Tailscale.Tailscale -e",
		}}
	}
	c := Check{ID: "tailscale.connected"}
	switch {
	case in.TailnetErr != nil:
		c.Level, c.Summary = Fail, "Tailscale is installed but not responding."
		c.Fix = "Start the Tailscale service, then run orrery doctor again."
	case s.Running():
		c.Level = OK
		c.Summary = fmt.Sprintf("Connected to the tailnet as %s (%s).", strings.TrimSuffix(s.DNSName, "."), strings.Join(s.IPs, ", "))
	case s.BackendState == "NeedsLogin":
		c.Level, c.Summary = Fail, "Tailscale needs you to sign in."
		c.Fix = "Run: tailscale up"
	default:
		c.Level, c.Summary = Warn, fmt.Sprintf("Tailscale is %s.", s.BackendState)
		c.Fix = "Run: tailscale up"
	}
	return []Check{c}
}

func engineChecks(in Input) []Check {
	var checks []Check
	if in.EngineErr != nil {
		checks = append(checks, Check{
			ID: "engine.reachable", Level: Fail,
			Summary: fmt.Sprintf("No streaming engine answered on 127.0.0.1:%d.", in.EnginePort),
			Fix:     "Install Vibepollo, or start its service if it is installed.",
		})
	} else {
		state := "idle"
		if in.Engine.Streaming() {
			state = "streaming"
		}
		checks = append(checks, Check{
			ID: "engine.reachable", Level: OK,
			Summary: fmt.Sprintf("Engine on %s is %s (version %s).", in.Engine.HostName, state, in.Engine.AppVersion),
		})
		if ready := in.Engine.VirtualDisplayDriverReady; ready != nil {
			c := Check{ID: "engine.virtual-display", Level: OK, Summary: "Virtual display driver is ready."}
			if !*ready {
				c.Level, c.Summary = Warn, "Virtual display driver is not ready."
				c.Fix = "Reinstall the engine with its virtual display driver enabled."
			}
			checks = append(checks, c)
		}
	}
	return append(checks, webUICheck(in))
}

func webUICheck(in Input) Check {
	c := Check{ID: "engine.admin-page"}
	switch {
	case errors.Is(in.ConfigErr, engine.ErrNoConfig):
		c.Level, c.Summary = Warn, "Engine config not found, so admin page exposure cannot be checked."
	case in.ConfigErr != nil:
		c.Level, c.Summary = Warn, fmt.Sprintf("Engine config at %s could not be read: %v", in.Config.Path, in.ConfigErr)
	case in.Config.WebUIOrigin() == "pc":
		c.Level, c.Summary = OK, "Engine admin page only accepts this PC."
	default:
		c.Level = Fail
		c.Summary = fmt.Sprintf("Engine admin page is open to the %s.", strings.ToUpper(in.Config.WebUIOrigin()))
		c.Fix = fmt.Sprintf("Set origin_web_ui_allowed = pc in %s, then restart the engine.", in.Config.Path)
	}
	return c
}

// Gather probes this host for everything the checks look at.
func Gather(ctx context.Context) Input {
	var in Input
	in.Tailnet, in.TailnetErr = tailnet.Query(ctx)
	in.Config, in.ConfigErr = engine.FindConfig()
	in.EnginePort = in.Config.Port()
	in.Engine, in.EngineErr = engine.Probe(ctx, in.EnginePort)
	return in
}
