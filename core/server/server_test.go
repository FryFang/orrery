package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/tailnet"
)

var identities = map[string]tailnet.Identity{
	"100.64.0.2:1000": {LoginName: "owner@example.com", NodeName: "phone"},
	"100.64.0.3:1000": {LoginName: "guest@example.com", NodeName: "laptop"},
	"100.64.0.4:1000": {LoginName: "owner@example.com", NodeName: "tv", Tags: []string{"tag:screen"}},
}

func testServer() *Server {
	return &Server{
		Gather: func(context.Context) doctor.Input {
			return doctor.Input{Tailnet: tailnet.Status{Installed: true, BackendState: "Running"}, EngineErr: errors.New("down")}
		},
		Admin: func() (*engine.Admin, error) { return nil, state.ErrNoEngineAccess },
		Whois: func(_ context.Context, addr string) (tailnet.Identity, error) {
			id, ok := identities[addr]
			if !ok {
				return tailnet.Identity{}, errors.New("unknown peer")
			}
			return id, nil
		},
		Owners: func() []string { return []string{"owner@example.com"} },
	}
}

func TestRemoteAccess(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host.example.ts.net", "host.example.ts.net:47900"})
	cases := []struct {
		name, host, remote string
		headers            map[string]string
		method             string
		want               int
	}{
		{"owner", "host.example.ts.net:47900", "100.64.0.2:1000", nil, http.MethodGet, http.StatusOK},
		{"wrong host header", "evil.example", "100.64.0.2:1000", nil, http.MethodGet, http.StatusMisdirectedRequest},
		{"non-owner", "host.example.ts.net", "100.64.0.3:1000", nil, http.MethodGet, http.StatusForbidden},
		{"tagged device", "host.example.ts.net", "100.64.0.4:1000", nil, http.MethodGet, http.StatusForbidden},
		{"unknown peer", "host.example.ts.net", "100.64.0.9:1000", nil, http.MethodGet, http.StatusForbidden},
		{"forged identity header", "host.example.ts.net", "100.64.0.3:1000", map[string]string{"Tailscale-User-Login": "owner@example.com"}, http.MethodGet, http.StatusForbidden},
		{"cross-site write", "host.example.ts.net", "100.64.0.2:1000", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.MethodPost, http.StatusForbidden},
	}
	for _, c := range cases {
		path := "/v1/status"
		if c.method == http.MethodPost {
			path = "/v1/pair"
		}
		req := httptest.NewRequest(c.method, path, strings.NewReader(`{}`))
		req.Host = c.host
		req.RemoteAddr = c.remote
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d (%s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
}

func TestRemoteHandlerHasNoEventIngestion(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host"})
	req := httptest.NewRequest(http.MethodPost, "/v1/events", strings.NewReader(`{"type":"session.start"}`))
	req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}

func TestPairRejectsInvalidRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/pair", strings.NewReader(`{"pin":"12","name":"TV","role":"tv"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestLocalSocketEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "o.sock")
	ln, err := ListenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, testServer().LocalHandler()) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	if _, err := ListenLocal(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second listener: got %v, want ErrAlreadyRunning", err)
	}

	client := LocalClient(path, 5*time.Second)
	for _, body := range []string{`{"type":"session.start","env":{"SUNSHINE_CLIENT_WIDTH":"3840"}}`, `{"type":"bogus"}`} {
		resp, err := client.Post("http://orrery/v1/events", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	resp, err := client.Get("http://orrery/v1/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct{ Events []Event }
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Events) != 1 || out.Events[0].Type != "session.start" || out.Events[0].Env["SUNSHINE_CLIENT_WIDTH"] != "3840" {
		t.Fatalf("unexpected events: %+v", out.Events)
	}
}

func TestEventLogKeepsRecent(t *testing.T) {
	var l eventLog
	for i := 0; i < keepEvents+5; i++ {
		l.add(Event{Type: "session.start"})
	}
	if len(l.list()) != keepEvents {
		t.Fatalf("kept %d events", len(l.list()))
	}
}

func TestOwners(t *testing.T) {
	got := Owners(state.State{Owners: []string{"a@example.com", "b@example.com"}}, tailnet.Status{OwnerLogin: "b@example.com"})
	if !reflect.DeepEqual(got, []string{"a@example.com", "b@example.com"}) {
		t.Fatalf("got %v", got)
	}
	got = Owners(state.State{}, tailnet.Status{OwnerLogin: "c@example.com"})
	if !reflect.DeepEqual(got, []string{"c@example.com"}) {
		t.Fatalf("got %v", got)
	}
}
