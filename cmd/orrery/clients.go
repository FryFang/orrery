package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"regexp"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/secret"
	"github.com/yulunwang/orrery/core/state"
)

var pinPattern = regexp.MustCompile(`^[0-9]{4}$`)

// engineAdmin builds an admin API client from the saved engine access.
func engineAdmin() (*engine.Admin, error) {
	path, err := state.Path()
	if err != nil {
		return nil, err
	}
	s, err := state.Load(path)
	if err != nil {
		return nil, err
	}
	if s.Engine == nil {
		return nil, errors.New("engine access is not set up on this host yet")
	}
	fp, err := hex.DecodeString(s.Engine.CertSHA256)
	if err != nil || len(fp) != 32 {
		return nil, fmt.Errorf("state file %s has an invalid engine certificate fingerprint", path)
	}
	token, err := secret.Unprotect(s.Engine.Token)
	if err != nil {
		return nil, fmt.Errorf("decrypting the engine token: %w", err)
	}
	return engine.NewAdmin(s.Engine.Port, [32]byte(fp), engine.BearerAuth(string(token))), nil
}

func runPair(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	name := fs.String("name", "", "name for the new client, such as \"Living room TV\"")
	role := fs.String("role", "tv", "client role: "+strings.Join(engine.RoleNames(), ", "))
	pos, err := parse(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) != 1 || !pinPattern.MatchString(pos[0]) {
		return out.fail(errors.New("pair needs the 4-digit PIN shown by Moonlight"))
	}
	*name = strings.TrimSpace(*name)
	if *name == "" || utf8.RuneCountInString(*name) > 64 {
		return out.fail(errors.New("--name is required and must be at most 64 characters"))
	}
	perm, err := engine.RolePerm(*role)
	if err != nil {
		return out.fail(err)
	}

	admin, err := engineAdmin()
	if err != nil {
		return out.fail(err)
	}
	before, err := admin.Clients(ctx)
	if err != nil {
		return out.fail(err)
	}
	for _, c := range before {
		if c.Name == *name {
			return out.fail(fmt.Errorf("a client named %q is already paired", *name))
		}
	}
	if err := admin.SubmitPIN(ctx, pos[0], *name); err != nil {
		return out.fail(err)
	}
	after, err := admin.Clients(ctx)
	if err != nil {
		return out.fail(err)
	}
	var paired *engine.Client
	for i := range after {
		if after[i].Name == *name {
			paired = &after[i]
		}
	}
	if paired == nil {
		return out.fail(fmt.Errorf("paired, but the engine does not list a client named %q", *name))
	}
	if err := admin.SetPerm(ctx, paired.UUID, perm); err != nil {
		return out.fail(fmt.Errorf("paired, but setting permissions failed: %w", err))
	}

	if *out.json {
		return out.writeJSON(map[string]string{"uuid": paired.UUID, "name": *name, "role": *role, "perm": perm.String()})
	}
	fmt.Fprintf(out.stdout, "Paired %q as %s: %s\n", *name, *role, perm)
	return 0
}

func runClients(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	admin, err := engineAdmin()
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
