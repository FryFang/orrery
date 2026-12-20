package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
)

func runPair(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	req := engine.PairRequest{}
	fs.StringVar(&req.Name, "name", "", "name for the new client, such as \"Living room TV\"")
	fs.StringVar(&req.Role, "role", "tv", "client role: "+strings.Join(engine.RoleNames(), ", "))
	pos, err := parse(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) == 1 {
		req.PIN = pos[0]
	}
	if _, err := req.Validate(); err != nil {
		return out.fail(err)
	}
	admin, err := hostAdmin()
	if err != nil {
		return out.fail(err)
	}
	c, err := engine.Pair(ctx, admin, req)
	if err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(map[string]string{"uuid": c.UUID, "name": c.Name, "role": req.Role, "perm": c.Perm.String()})
	}
	fmt.Fprintf(out.stdout, "Paired %q as %s: %s\n", c.Name, req.Role, c.Perm)
	return 0
}

func runClients(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	admin, err := hostAdmin()
	if err != nil {
		return out.fail(err)
	}
	clients, err := admin.Clients(ctx)
	if err != nil {
		return out.fail(err)
	}
	if *out.json {
		type row struct {
			engine.Client
			Permissions string `json:"permissions"`
		}
		rows := make([]row, len(clients))
		for i, c := range clients {
			rows[i] = row{c, c.Perm.String()}
		}
		return out.writeJSON(map[string]any{"clients": rows})
	}
	tw := tabwriter.NewWriter(out.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tENABLED\tPERMISSIONS")
	for _, c := range clients {
		fmt.Fprintf(tw, "%s\t%t\t%s\n", c.Name, c.Enabled, c.Perm)
	}
	tw.Flush()
	return 0
}

// hostAdmin opens the engine admin API using the saved engine access.
func hostAdmin() (*engine.Admin, error) {
	path, err := state.Path()
	if err != nil {
		return nil, err
	}
	s, err := state.Load(path)
	if err != nil {
		return nil, err
	}
	return s.EngineAdmin()
}

func runRole(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	pos, err := parse(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) != 2 {
		return out.fail(fmt.Errorf("usage: orrery role <client name> <%s>", strings.Join(engine.RoleNames(), "|")))
	}
	perm, err := engine.RolePerm(pos[1])
	if err != nil {
		return out.fail(err)
	}
	admin, err := hostAdmin()
	if err != nil {
		return out.fail(err)
	}
	clients, err := admin.Clients(ctx)
	if err != nil {
		return out.fail(err)
	}
	for _, c := range clients {
		if c.Name != pos[0] {
			continue
		}
		if err := admin.SetPerm(ctx, c.UUID, perm); err != nil {
			return out.fail(err)
		}
		if *out.json {
			return out.writeJSON(map[string]string{"uuid": c.UUID, "name": c.Name, "role": pos[1], "perm": perm.String()})
		}
		fmt.Fprintf(out.stdout, "%q is now %s: %s\n", c.Name, pos[1], perm)
		return 0
	}
	return out.fail(fmt.Errorf("no paired client named %q", pos[0]))
}

func runLock(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runLockChange(ctx, fs, args, out, server.Lock, "Blocked")
}

func runUnlock(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runLockChange(ctx, fs, args, out, server.Unlock, "Re-enabled")
}

func runLockChange(ctx context.Context, fs *flag.FlagSet, args []string, out output, change func(context.Context, *engine.Admin, string) (server.LockResult, error), verb string) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	admin, err := hostAdmin()
	if err != nil {
		return out.fail(err)
	}
	path, err := state.Path()
	if err != nil {
		return out.fail(err)
	}
	res, err := change(ctx, admin, path)
	if err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(res)
	}
	if len(res.Clients) == 0 {
		fmt.Fprintln(out.stdout, "No clients changed.")
	} else {
		fmt.Fprintf(out.stdout, "%s: %s\n", verb, strings.Join(res.Clients, ", "))
	}
	for _, p := range res.Problems {
		fmt.Fprintln(out.stderr, "problem:", p)
	}
	if len(res.Problems) > 0 {
		return 1
	}
	return 0
}
