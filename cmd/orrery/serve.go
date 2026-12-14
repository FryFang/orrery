package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/server"
	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/tailnet"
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
	logger := log.New(out.stderr, "orrery: ", log.LstdFlags)

	sock, err := server.SocketPath()
	if err != nil {
		return out.fail(err)
	}
	ln, err := server.ListenLocal(sock)
	if err != nil {
		return out.fail(err)
	}

	ts, tsErr := tailnet.Query(ctx)
	srv := &server.Server{
		Gather: doctor.Gather,
		Admin:  hostAdmin,
		Whois:  tailnet.Whois,
		Owners: func() []string { return owners(ts) },
	}

	errs := make(chan error, 2)
	go func() { errs <- server.Serve(ctx, ln, srv.LocalHandler()) }()
	logger.Printf("local API on %s", sock)

	remote := 1
	if err := serveTailnet(ctx, srv, ts, tsErr, errs, logger); err != nil {
		logger.Printf("tailnet panel disabled: %v", err)
		remote = 0
	}
	for range 1 + remote {
		if err := <-errs; err != nil {
			return out.fail(err)
		}
	}
	return 0
}

// serveTailnet starts the owner-only panel API on this host's tailnet
// address with a certificate issued by Tailscale.
func serveTailnet(ctx context.Context, srv *server.Server, ts tailnet.Status, tsErr error, errs chan<- error, logger *log.Logger) error {
	if tsErr != nil {
		return tsErr
	}
	if !ts.Running() {
		return errors.New("this host is not connected to a tailnet")
	}
	ip, ok := ts.IPv4()
	dns := strings.TrimSuffix(ts.DNSName, ".")
	if !ok || dns == "" {
		return errors.New("this host has no tailnet address or DNS name")
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	certFile, keyFile, err := tailnet.Cert(ctx, dns, filepath.Join(cacheDir, "Orrery", "tls"))
	if err != nil {
		return fmt.Errorf("%w (enable HTTPS certificates in the Tailscale admin console)", err)
	}
	certs := &server.CertFiles{CertFile: certFile, KeyFile: keyFile}
	go renewCert(ctx, dns, filepath.Dir(certFile), logger)

	addr := net.JoinHostPort(ip, fmt.Sprint(tailnet.PanelPort))
	tcp, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	ln := tls.NewListener(tcp, &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: certs.GetCertificate})
	hosts := []string{strings.ToLower(dns), strings.ToLower(net.JoinHostPort(dns, fmt.Sprint(tailnet.PanelPort))), addr}
	go func() { errs <- server.Serve(ctx, ln, srv.RemoteHandler(hosts)) }()
	logger.Printf("panel on https://%s:%d", dns, tailnet.PanelPort)
	return nil
}

func renewCert(ctx context.Context, dns, dir string, logger *log.Logger) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, _, err := tailnet.Cert(ctx, dns, dir); err != nil {
				logger.Printf("renewing the tailnet certificate: %v", err)
			}
		}
	}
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
