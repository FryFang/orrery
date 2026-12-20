package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/addons"
	"github.com/connect-orrery/orrery/core/server"
	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/tailnet"
)

// owners loads the saved owners and adds the user this host is signed in as.
func owners(ts tailnet.Status) []string {
	var st state.State
	if path, err := state.Path(); err == nil {
		st, _ = state.Load(path)
	}
	return server.Owners(st, ts)
}

func runServe(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	exe, err := os.Executable()
	if err != nil {
		return out.fail(err)
	}
	installed, err := addons.Installed(exe)
	if err != nil {
		return out.fail(err)
	}
	logger := log.New(out.stderr, "orrery: ", log.LstdFlags)
	if err := server.RunHost(ctx, logger, version, nil, &server.Addons{Program: exe, Installed: installed, CheckAddress: addons.CheckAddress, CheckDevice: addons.CheckDevice}, nil); err != nil {
		return out.fail(err)
	}
	return 0
}

// runHook reports a session event from the engine's prep command to the
// service. It always exits 0 so it can never hold up a stream.
func runHook(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintln(out.stderr, "orrery: hook needs one event: session-start or session-end")
		return 0
	}
	event := server.Event{Type: strings.Replace(pos[0], "-", ".", 1), Env: map[string]string{}}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "SUNSHINE_") || strings.HasPrefix(k, "APOLLO_") {
			event.Env[k] = v
		}
	}
	if err := postEvent(ctx, event); err != nil {
		fmt.Fprintln(out.stderr, "orrery: hook:", err)
	}
	return 0
}

func postEvent(ctx context.Context, e server.Event) error {
	sock, err := server.SocketPath()
	if err != nil {
		return err
	}
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://orrery/v1/events", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.LocalClient(sock, 2*time.Second).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("service answered HTTP %d", resp.StatusCode)
	}
	return nil
}
