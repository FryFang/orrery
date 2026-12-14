// Command orrery manages streaming from one host to every screen in the home.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/tailnet"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Usage: orrery <command> [--json]

Commands:
  status   Show the tailnet and streaming engine state
  doctor   Check that this host is set up correctly
  version  Print the Orrery version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd := args[0]
	if cmd == "help" || cmd == "-h" || cmd == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}

	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print machine-readable JSON")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	switch cmd {
	case "version":
		if *asJSON {
			return writeJSON(stdout, map[string]string{"version": version})
		}
		fmt.Fprintln(stdout, "orrery", version)
		return 0
	case "status":
		return status(stdout, gather(ctx), *asJSON)
	case "doctor":
		checks := doctor.Evaluate(gather(ctx))
		if *asJSON {
			writeJSON(stdout, map[string]any{"checks": checks})
		} else {
			printChecks(stdout, checks)
		}
		if doctor.Failed(checks) {
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "orrery: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
}

func gather(ctx context.Context) doctor.Input {
	var in doctor.Input
	in.Tailnet, in.TailnetErr = tailnet.Query(ctx)
	in.Config, in.ConfigErr = engine.FindConfig()
	in.EnginePort = in.Config.Port()
	in.Engine, in.EngineErr = engine.Probe(ctx, in.EnginePort)
	return in
}

func status(w io.Writer, in doctor.Input, asJSON bool) int {
	if asJSON {
		out := map[string]any{"version": version, "tailnet": in.Tailnet}
		if in.TailnetErr != nil {
			out["tailnetError"] = in.TailnetErr.Error()
		}
		if in.EngineErr != nil {
			out["engineError"] = in.EngineErr.Error()
		} else {
			out["engine"] = in.Engine
		}
		return writeJSON(w, out)
	}

	switch s := in.Tailnet; {
	case !s.Installed:
		fmt.Fprintln(w, "Tailscale  not installed")
	case in.TailnetErr != nil:
		fmt.Fprintln(w, "Tailscale  not responding:", in.TailnetErr)
	default:
		fmt.Fprintf(w, "Tailscale  %s  %s  %s  (%d peers)\n", strings.ToLower(s.BackendState), strings.TrimSuffix(s.DNSName, "."), strings.Join(s.IPs, " "), s.Peers)
	}
	if in.EngineErr != nil {
		fmt.Fprintf(w, "Engine     not reachable on port %d\n", in.EnginePort)
	} else {
		state := "idle"
		if in.Engine.Streaming() {
			state = "streaming"
		}
		fmt.Fprintf(w, "Engine     %s  %s  %s\n", in.Engine.HostName, in.Engine.AppVersion, state)
	}
	return 0
}

func printChecks(w io.Writer, checks []doctor.Check) {
	labels := map[doctor.Level]string{doctor.OK: "OK  ", doctor.Warn: "WARN", doctor.Fail: "FAIL"}
	for _, c := range checks {
		fmt.Fprintf(w, "%s  %s\n", labels[c.Level], c.Summary)
		if c.Fix != "" {
			fmt.Fprintf(w, "      fix: %s\n", c.Fix)
		}
	}
}

func writeJSON(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return 1
	}
	return 0
}
