package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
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
		Owners:       func() []string { return []string{"owner@example.com"} },
		StatePath:    func() (string, error) { return filepath.Join(os.TempDir(), "orrery-test-missing-state.json"), nil },
		Remote:       func() RemoteStatus { return RemoteStatus{State: RemoteReady, URL: "https://host.example.ts.net:47900"} },
		UsageChanged: func() {},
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

func TestRemotePanelPage(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host"})
	for remote, want := range map[string]int{"100.64.0.2:1000": http.StatusOK, "100.64.0.3:1000": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host, req.RemoteAddr = "host", remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: got %d, want %d", remote, rec.Code, want)
		}
		if want == http.StatusOK {
			if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
				t.Errorf("panel served without its CSP header")
			}
			if strings.Contains(rec.Body.String(), "/*TOKENS*/") || !strings.Contains(rec.Body.String(), "<html") {
				t.Errorf("panel page not assembled")
			}
		}
	}
}

func TestLocalOnlyRoutes(t *testing.T) {
	h := testServer().RemoteHandler([]string{"host"})
	for path, want := range map[string]int{"/v1/events": http.StatusMethodNotAllowed, "/v1/usage": http.StatusNotFound} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Host, req.RemoteAddr = "host", "100.64.0.2:1000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s over the tailnet: got %d, want %d", path, rec.Code, want)
		}
	}
}

func TestUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := state.Save(path, state.State{Locked: []string{"uuid"}}); err != nil {
		t.Fatal(err)
	}
	woken := 0
	s := testServer()
	s.StatePath = func() (string, error) { return path, nil }
	s.UsageChanged = func() { woken++ }
	for body, want := range map[string]int{`{"usage":"home"}`: http.StatusOK, `{"usage":"moon"}`: http.StatusBadRequest, `nope`: http.StatusBadRequest} {
		rec := httptest.NewRecorder()
		s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/usage", strings.NewReader(body)))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", body, rec.Code, want)
		}
	}
	st, err := state.Load(path)
	if err != nil || st.Usage != state.UsageHome || len(st.Locked) != 1 || woken != 1 {
		t.Fatalf("state=%+v err=%v woken=%d", st, err, woken)
	}
}

func TestRedirectIgnoresTheRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://evil.example//evil.example/x", nil)
	rec := httptest.NewRecorder()
	redirectTo(panelURL("host.example.ts.net", 443)).ServeHTTP(rec, req)
	if got := rec.Header().Get("Location"); rec.Code != http.StatusFound || got != "https://host.example.ts.net" {
		t.Fatalf("got %d to %q", rec.Code, got)
	}
}

func TestRemoteState(t *testing.T) {
	ready := tailnet.Status{Installed: true, BackendState: "Running", HTTPS: true}
	noHTTPS, signedOut := ready, ready
	noHTTPS.HTTPS, signedOut.BackendState = false, "NeedsLogin"
	cases := []struct {
		usage state.Usage
		ts    tailnet.Status
		want  RemoteState
	}{
		{state.UsageHome, ready, RemoteOff},
		{"", ready, RemoteStarting},
		{state.UsageAnywhere, ready, RemoteStarting},
		{state.UsageAnywhere, noHTTPS, RemoteNoHTTPS},
		{state.UsageAnywhere, signedOut, RemoteSignedOut},
		{state.UsageAnywhere, tailnet.Status{}, RemoteNoTailscale},
	}
	for _, c := range cases {
		if got := remoteState(c.usage, c.ts, nil); got != c.want {
			t.Errorf("usage %q, %+v: got %s, want %s", c.usage, c.ts, got, c.want)
		}
	}
}

func TestGuideHasPanelCode(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().LocalHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/guide", nil))
	var got struct {
		Links map[string]string
		QR    map[string][]string
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Links["panel"] != "https://host.example.ts.net:47900" || len(got.QR["panel"]) == 0 || len(got.QR["tailscale"]) == 0 {
		t.Fatalf("unexpected guide: %+v", got)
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

func TestRoleRequestValidation(t *testing.T) {
	h := testServer().LocalHandler()
	for body, want := range map[string]int{
		`{"name":"TV","role":"root"}`: http.StatusBadRequest,
		`not json`:                    http.StatusBadRequest,
		`{"name":"TV","role":"tv"}`:   http.StatusServiceUnavailable,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/clients/role", strings.NewReader(body)))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", body, rec.Code, want)
		}
	}
}
