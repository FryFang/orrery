package server

import (
	"crypto/sha256"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/state"
)

// fakeEngine is an engine with paired clients and one device waiting to pair
// with the PIN 1234.
type fakeEngine struct {
	mu      sync.Mutex
	clients []map[string]any
	// pairing is a device that finishes pairing at the time ready.
	pairing map[string]any
	ready   time.Time
	// app is what a device that left has paused.
	app string
	// refuse makes every change to a client fail.
	refuse bool
}

func (e *fakeEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var in map[string]any
	json.NewDecoder(r.Body).Decode(&in)
	if e.pairing != nil && time.Now().After(e.ready) {
		e.clients, e.pairing = append(e.clients, e.pairing), nil
	}
	i := slices.IndexFunc(e.clients, func(c map[string]any) bool { return c["uuid"] == in["uuid"] })
	ok := i >= 0
	switch r.URL.Path {
	case "/api/clients/list":
		json.NewEncoder(w).Encode(map[string]any{"named_certs": e.clients})
		return
	case "/api/pin":
		if ok = in["pin"] == "1234"; ok {
			e.pairing = map[string]any{"uuid": "new", "name": in["name"], "enabled": true, "perm": 0x3000000}
			e.ready = time.Now().Add(400 * time.Millisecond)
		}
	case "/api/session/status":
		json.NewEncoder(w).Encode(map[string]any{"appName": e.app, "paused": e.app != ""})
		return
	case "/api/apps/close":
		e.app, ok = "", true
	case "/api/clients/update":
		if ok = ok && !e.refuse; ok {
			e.clients[i] = in
		}
	case "/api/clients/unpair":
		if ok {
			e.clients = slices.Delete(e.clients, i, i+1)
		}
	}
	json.NewEncoder(w).Encode(map[string]bool{"status": ok})
}

func newDeviceServer(t *testing.T) (*Server, *fakeEngine) {
	t.Helper()
	e := &fakeEngine{clients: []map[string]any{
		{"uuid": "u-tv", "name": "Den", "enabled": true, "perm": engine.Roles["tv"], "hdr_profile": "keep me"},
		{"uuid": "u-phone", "name": "Phone", "enabled": true, "perm": engine.Roles["mobile"]},
	}}
	srv := httptest.NewTLSServer(e)
	t.Cleanup(srv.Close)
	_, p, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(p)
	s := testServer()
	s.Admin = func() (*engine.Admin, error) {
		return engine.NewAdmin(port, sha256.Sum256(srv.Certificate().Raw), engine.BearerAuth("t")), nil
	}
	path := filepath.Join(t.TempDir(), "state.json")
	s.StatePath = func() (string, error) { return path, nil }
	return s, e
}

func ask(t *testing.T, s *Server, method, path, body string, want int) []Device {
	t.Helper()
	rec := httptest.NewRecorder()
	s.LocalHandler().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if rec.Code != want {
		t.Fatalf("%s %s %s: got %d, want %d: %s", method, path, body, rec.Code, want, rec.Body)
	}
	var out struct{ Devices []Device }
	json.Unmarshal(rec.Body.Bytes(), &out)
	return out.Devices
}

func TestDevicesJoinWhatIsKnown(t *testing.T) {
	s, _ := newDeviceServer(t)
	path, _ := s.StatePath()
	// An add-on device saved before it was linked, and one that is gone.
	state.Save(path, state.State{Devices: []state.Device{
		{Name: "den", Kind: "android-tv", Address: "192.168.1.2:5555", Addons: []string{"a/b"}},
		{ID: "u-gone", Name: "Gone"},
	}})
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 2 {
		t.Fatalf("devices: %+v", got)
	}
	tv, phone := got[0], got[1]
	if tv.ID != "u-tv" || tv.Name != "Den" || tv.Type != "tv" || tv.Role != "tv" || tv.Address == "" || len(tv.Addons) != 1 {
		t.Errorf("tv: %+v", tv)
	}
	if phone.Type != "phone" || phone.Role != "mobile" || !phone.Enabled {
		t.Errorf("phone: %+v", phone)
	}
}

func TestPairAPhone(t *testing.T) {
	s, e := newDeviceServer(t)
	for _, body := range []string{
		`{"pin":"1234","name":"Tablet","type":"fridge"}`,
		`{"pin":"12","name":"Tablet","type":"phone"}`,
		`{"pin":"1234","name":"a\"; x","type":"phone"}`,
		`{"pin":"1234","name":"Tablet","type":"phone","role":"admin"}`,
	} {
		ask(t, s, "POST", "/v1/devices/pair", body, http.StatusBadRequest)
	}
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"9999","name":"Tablet","type":"phone"}`, http.StatusConflict)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 3 || got[2].Type != "phone" || got[2].Role != "mobile" {
		t.Fatalf("devices: %+v, engine %v", got, e.clients)
	}
}

// TestPairWhileThePanelRefreshes has the panel list devices while one is
// pairing, which shows it before its type is known.
func TestPairWhileThePanelRefreshes(t *testing.T) {
	s, _ := newDeviceServer(t)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
				s.loadDevices(t.Context())
			}
		}
	}()
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
	close(stop)
	<-done
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)
	if len(got) != 3 || got[2].Type != "phone" || got[2].Role != "mobile" {
		t.Fatalf("devices: %+v", got)
	}
}

func TestNothingPairsWhileLocked(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/lock", "", http.StatusOK)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusConflict)
	if len(e.clients) != 2 {
		t.Fatalf("paired while locked: %v", e.clients)
	}
}

func TestAnotherPCOnlySeesThePicture(t *testing.T) {
	s, _ := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Laptop","type":"pc"}`, http.StatusOK)
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[2].Role != "monitor" {
		t.Fatalf("a new PC got the role %q without being asked for", got[2].Role)
	}
}

func TestRenameAndRole(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"phone"}`, http.StatusConflict)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"$(x)"}`, http.StatusBadRequest)
	ask(t, s, "POST", "/v1/devices/u-none/name", `{"name":"Attic"}`, http.StatusNotFound)
	ask(t, s, "POST", "/v1/devices/u-tv/name", `{"name":"Télé du salon"}`, http.StatusOK)
	ask(t, s, "POST", "/v1/devices/u-tv/role", `{"role":"monitor"}`, http.StatusOK)
	ask(t, s, "POST", "/v1/devices/u-tv/role", `{"role":"admin"}`, http.StatusBadRequest)
	got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK)[0]
	if got.Name != "Télé du salon" || got.Role != "monitor" || got.Type != "tv" {
		t.Fatalf("tv: %+v", got)
	}
	if e.clients[0]["hdr_profile"] != "keep me" {
		t.Fatalf("the change reset another setting: %v", e.clients[0])
	}
}

func TestRemoveDevice(t *testing.T) {
	s, e := newDeviceServer(t)
	ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusOK)
	if len(e.clients) != 1 || e.clients[0]["uuid"] != "u-phone" {
		t.Fatalf("still paired: %v", e.clients)
	}
	ask(t, s, "POST", "/v1/devices/u-tv/remove", "", http.StatusNotFound)
}

func TestSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	s := OpenSessions(path)
	at := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	event := func(kind, client string, minutes int) {
		e := Event{Time: at.Add(time.Duration(minutes) * time.Minute), Type: kind, Env: map[string]string{
			"APOLLO_CLIENT_UUID": client, "APOLLO_CLIENT_NAME": "Den", "SUNSHINE_CLIENT_WIDTH": "3840", "SUNSHINE_CLIENT_HEIGHT": "2160", "SUNSHINE_CLIENT_FPS": "119.88"}}
		if err := s.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	event("session.start", "tv", 0)
	event("session.end", "tv", 30)
	event("session.start", "tv", 60)
	event("session.start", "phone", 61)
	s = OpenSessions(path) // a restart keeps the history

	active, last := s.of("tv")
	if active == nil || active.FPS != 120 || active.Height != 2160 || last == nil || last.End.Sub(last.Start) != 30*time.Minute {
		t.Fatalf("active %+v, last %+v", active, last)
	}
	s.settle(at.Add(61*time.Minute + 10*time.Second))
	if active, _ := s.of("phone"); active == nil {
		t.Fatal("a session that is just starting was ended")
	}
	s.settle(at.Add(70 * time.Minute))
	if active, _ := s.of("tv"); active != nil {
		t.Fatal("a session was left open while the engine is idle")
	}
	if got := s.recent(2); len(got) != 2 || got[0].Client != "phone" {
		t.Fatalf("recent: %+v", got)
	}
}

// TestPairCanStartOver leaves nothing behind when pairing fails half way.
func TestPairCanStartOver(t *testing.T) {
	s, e := newDeviceServer(t)
	e.refuse = true
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusConflict)
	if len(e.clients) != 2 {
		t.Fatalf("a device without its permissions stayed paired: %v", e.clients)
	}
	e.refuse = false
	ask(t, s, "POST", "/v1/devices/pair", `{"pin":"1234","name":"Tablet","type":"phone"}`, http.StatusOK)
}

// TestLockEndsThePausedDesktop gives the PC its screens back on lock, but
// leaves an app with possibly unsaved work open.
func TestLockEndsThePausedDesktop(t *testing.T) {
	for app, want := range map[string]string{"Desktop": "", "Some game": "Some game"} {
		s, e := newDeviceServer(t)
		e.app = app
		admin, err := s.Admin()
		if err != nil {
			t.Fatal(err)
		}
		path, _ := s.StatePath()
		if res, err := Lock(t.Context(), admin, path); err != nil || len(res.Problems) > 0 {
			t.Fatalf("lock: %+v %v", res, err)
		}
		if e.app != want {
			t.Errorf("locking with %s open left %q", app, e.app)
		}
	}
}

func TestScreen(t *testing.T) {
	s, e := newDeviceServer(t)
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen != nil {
		t.Fatalf("offered a choice the engine does not have: %v", *got[0].Screen)
	}
	e.clients[0]["virtual_display_mode"], e.clients[0]["virtual_display_layout"] = "", ""
	if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen == nil || *got[0].Screen != "" {
		t.Fatalf("a device without its own setting: %+v", got[0])
	}
	for _, want := range []engine.Screen{engine.ScreenMirror, engine.ScreenOnly, engine.ScreenExtend} {
		ask(t, s, "POST", "/v1/devices/u-tv/screen", `{"screen":"`+string(want)+`"}`, http.StatusOK)
		if got := ask(t, s, "GET", "/v1/devices", "", http.StatusOK); got[0].Screen == nil || *got[0].Screen != want {
			t.Fatalf("set %s, got %+v", want, got[0])
		}
	}
	if e.clients[0]["hdr_profile"] != "keep me" || e.clients[0]["virtual_display_layout"] != "extended" {
		t.Fatalf("client after the change: %v", e.clients[0])
	}
	ask(t, s, "POST", "/v1/devices/u-tv/screen", `{"screen":"upside-down"}`, http.StatusConflict)
}
