package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/tailnet"
)

func gather(ctx context.Context) doctor.Input {
	var in doctor.Input
	in.Tailnet, in.TailnetErr = tailnet.Query(ctx)
	in.Config, in.ConfigErr = engine.FindConfig()
	in.EnginePort = in.Config.Port()
	in.Engine, in.EngineErr = engine.Probe(ctx, in.EnginePort)
	return in
}

func runStatus(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	in := gather(ctx)
	if *out.json {
		v := map[string]any{"version": version, "tailnet": in.Tailnet}
		if in.TailnetErr != nil {
			v["tailnetError"] = in.TailnetErr.Error()
		}
		if in.EngineErr != nil {
			v["engineError"] = in.EngineErr.Error()
		} else {
			v["engine"] = in.Engine
		}
		return out.writeJSON(v)
	}

	w := out.stdout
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

func runDoctor(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	checks := doctor.Evaluate(gather(ctx))
	if *out.json {
		out.writeJSON(map[string]any{"checks": checks})
	} else {
		labels := map[doctor.Level]string{doctor.OK: "OK  ", doctor.Warn: "WARN", doctor.Fail: "FAIL"}
		for _, c := range checks {
			fmt.Fprintf(out.stdout, "%s  %s\n", labels[c.Level], c.Summary)
			if c.Fix != "" {
				fmt.Fprintf(out.stdout, "      fix: %s\n", c.Fix)
			}
		}
	}
	if doctor.Failed(checks) {
		return 1
	}
	return 0
}

func runACL(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	s, err := tailnet.Query(ctx)
	if err != nil {
		return out.fail(err)
	}
	if !s.Running() {
		return out.fail(fmt.Errorf("this host is not connected to a tailnet"))
	}
	ip, ok := s.IPv4()
	if !ok {
		return out.fail(fmt.Errorf("this host has no IPv4 tailnet address"))
	}
	policy, err := tailnet.StreamingPolicy(ip)
	if err != nil {
		return out.fail(err)
	}
	data, err := policy.JSON()
	if err != nil {
		return out.fail(err)
	}
	if !*out.json {
		fmt.Fprintln(out.stderr, "Merge these sections into your tailnet policy file (Tailscale admin console > Access controls).")
		fmt.Fprintln(out.stderr, "They let your tailnet's devices reach this host's streaming ports and nothing else on it.")
	}
	fmt.Fprintln(out.stdout, string(data))
	return 0
}
