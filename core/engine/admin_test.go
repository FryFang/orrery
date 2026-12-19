package engine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

// fakeEngine imitates the engine's admin API, including its habit of
// resetting every client field an update omits.
type fakeEngine struct {
	mu      sync.Mutex
	clients []map[string]any
	pending string
}

func (f *fakeEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != BearerAuth("tok") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost && r.Header.Get("Content-Type") != "application/json" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var in map[string]any
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(&in)
	}
	out := map[string]any{}
	switch r.URL.Path {
	case "/api/token":
		out["token"] = "minted"
	case "/api/pin":
		ok := in["pin"] == f.pending
		if ok {
			f.clients = append(f.clients, map[string]any{"uuid": "u-new", "name": in["name"], "perm": float64(PermList | PermView), "enabled": true})
		}
		out["status"] = ok
	case "/api/clients/list":
		out["named_certs"] = f.clients
	case "/api/clients/update":
		for i, c := range f.clients {
			if c["uuid"] == in["uuid"] {
				f.clients[i] = map[string]any{"uuid": in["uuid"], "name": in["name"], "perm": in["perm"], "enabled": c["enabled"], "do": in["do"]}
			}
		}
		out["status"] = true
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(out)
}

func startFake(t *testing.T, f *fakeEngine) (*Admin, [32]byte) {
	srv := httptest.NewTLSServer(f)
	t.Cleanup(srv.Close)
	_, portStr, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(portStr)
	fp := sha256.Sum256(srv.Certificate().Raw)
	return NewAdmin(port, fp, BearerAuth("tok")), fp
}

func TestPairAndSetPermPreservesOtherFields(t *testing.T) {
	f := &fakeEngine{pending: "1234", clients: []map[string]any{
		{"uuid": "u-1", "name": "Living room TV", "perm": float64(PermList | PermView), "enabled": true, "do": []any{map[string]any{"cmd": "x"}}},
	}}
	a, _ := startFake(t, f)
	ctx := context.Background()

	if err := a.SubmitPIN(ctx, "0000", "Bedroom TV"); !errors.Is(err, ErrNoPendingPair) {
		t.Fatalf("expected ErrNoPendingPair, got %v", err)
	}
	if err := a.SubmitPIN(ctx, "1234", "Bedroom TV"); err != nil {
		t.Fatal(err)
	}
	if err := a.SetPerm(ctx, "u-1", Roles["tv"]); err != nil {
		t.Fatal(err)
	}
	clients, err := a.Clients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(clients) != 2 || clients[0].Name != "Living room TV" || clients[0].Perm != Roles["tv"] || clients[1].Name != "Bedroom TV" {
		t.Fatalf("unexpected clients: %+v", clients)
	}
	if f.clients[0]["do"] == nil {
		t.Fatal("SetPerm dropped the client's do commands")
	}
	if err := a.SetPerm(ctx, "missing", PermView); err == nil {
		t.Fatal("expected an error for an unknown client")
	}
}

func TestCreateToken(t *testing.T) {
	a, _ := startFake(t, &fakeEngine{})
	tok, err := a.CreateToken(context.Background(), OrreryScopes)
	if err != nil || tok != "minted" {
		t.Fatalf("token=%q err=%v", tok, err)
	}
}

func TestPinnedCertificateMismatch(t *testing.T) {
	srv := httptest.NewTLSServer(&fakeEngine{})
	t.Cleanup(srv.Close)
	_, portStr, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(portStr)
	wrong := sha256.Sum256(srv.Certificate().Raw)
	wrong[0] ^= 0xff
	a := NewAdmin(port, wrong, BearerAuth("tok"))
	if _, err := a.Clients(context.Background()); !errors.Is(err, ErrCertMismatch) {
		t.Fatalf("expected ErrCertMismatch, got %v", err)
	}
}

func TestRolesNeverGrantDangerousPermsToScreens(t *testing.T) {
	dangerous := PermServerCommand | PermFileUpload | PermFileDownload | PermClipboardRead | PermClipboardSet
	for name, p := range Roles {
		if p&dangerous != 0 {
			t.Errorf("role %s grants %s", name, p&dangerous)
		}
	}
	if Roles["pc"]&PermTouch == 0 {
		t.Error("full control cannot use touch")
	}
	if Roles["tv"]&(PermKeyboard|PermMouse) != 0 {
		t.Error("tv role must not grant keyboard or mouse")
	}
	if Roles["monitor"]&(PermKeyboard|PermMouse|PermTouch|PermController) != 0 {
		t.Error("monitor role must not control the PC")
	}
}

func TestPair(t *testing.T) {
	f := &fakeEngine{pending: "4321", clients: []map[string]any{{"uuid": "u-1", "name": "Living room TV", "perm": float64(PermView)}}}
	a, _ := startFake(t, f)
	ctx := context.Background()

	if _, err := Pair(ctx, a, PairRequest{PIN: "4321", Name: "Living room TV", Role: "tv"}); err == nil {
		t.Fatal("expected an error for a duplicate name")
	}
	c, err := Pair(ctx, a, PairRequest{PIN: "4321", Name: " Study PC ", Role: "pc"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Study PC" || c.Perm != Roles["pc"] {
		t.Fatalf("unexpected client: %+v", c)
	}
	if _, err := Pair(ctx, a, PairRequest{PIN: "4321", Name: "Kitchen", Role: "root"}); err == nil {
		t.Fatal("expected an error for an unknown role")
	}
}

// TestPairWithAWrongPIN covers an engine that takes any PIN and a device that
// then does not come back.
func TestPairWithAWrongPIN(t *testing.T) {
	defer func(d time.Duration) { pairWait = d }(pairWait)
	pairWait = 300 * time.Millisecond
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":true,"named_certs":[]}`)
	}))
	t.Cleanup(srv.Close)
	_, portStr, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(portStr)
	a := NewAdmin(port, sha256.Sum256(srv.Certificate().Raw), BearerAuth("t"))
	if _, err := Pair(context.Background(), a, PairRequest{PIN: "1111", Name: "Phone", Role: "mobile"}); !errors.Is(err, ErrPairUnfinished) {
		t.Fatalf("got %v, want ErrPairUnfinished", err)
	}
}

func TestRoleOf(t *testing.T) {
	for name, p := range Roles {
		if RoleOf(p) != name {
			t.Errorf("RoleOf(%s) = %q", name, RoleOf(p))
		}
	}
	if RoleOf(Roles["pc"]&^PermTouch) != "pc" {
		t.Error("a computer paired without touch lost its role")
	}
	if RoleOf(PermView|PermKeyboard) != "" {
		t.Error("a custom mask matched a role")
	}
}

func TestEveryRoleCanOpenTheDesktop(t *testing.T) {
	for name, p := range Roles {
		if need := PermList | PermView | PermLaunch; p&need != need {
			t.Errorf("%s cannot start a stream", name)
		}
	}
}
