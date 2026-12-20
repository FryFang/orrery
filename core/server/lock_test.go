package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/connect-orrery/orrery/core/engine"
	"github.com/connect-orrery/orrery/core/state"
)

type lockEngine struct {
	mu           sync.Mutex
	enabled      map[string]bool
	names        map[string]string
	disconnected []string
}

func (e *lockEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var in map[string]any
	json.NewDecoder(r.Body).Decode(&in)
	switch r.URL.Path {
	case "/api/clients/list":
		var list []map[string]any
		for _, uuid := range []string{"tv", "pc", "old"} {
			list = append(list, map[string]any{"uuid": uuid, "name": e.names[uuid], "enabled": e.enabled[uuid]})
		}
		json.NewEncoder(w).Encode(map[string]any{"named_certs": list})
	case "/api/clients/update":
		e.enabled[in["uuid"].(string)] = in["enabled"].(bool)
		json.NewEncoder(w).Encode(map[string]bool{"status": true})
	case "/api/clients/disconnect":
		e.disconnected = append(e.disconnected, in["uuid"].(string))
		json.NewEncoder(w).Encode(map[string]bool{"status": true})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestLockAndUnlock(t *testing.T) {
	e := &lockEngine{
		enabled: map[string]bool{"tv": true, "pc": true, "old": false},
		names:   map[string]string{"tv": "TV", "pc": "PC", "old": "Old phone"},
	}
	srv := httptest.NewTLSServer(e)
	t.Cleanup(srv.Close)
	_, p, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ := strconv.Atoi(p)
	admin := engine.NewAdmin(port, sha256.Sum256(srv.Certificate().Raw), engine.BearerAuth("t"))
	path := filepath.Join(t.TempDir(), "state.json")
	ctx := context.Background()

	res, err := Lock(ctx, admin, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Clients) != 2 || e.enabled["tv"] || e.enabled["pc"] || len(e.disconnected) != 2 {
		t.Fatalf("after lock: res=%+v enabled=%v disconnected=%v", res, e.enabled, e.disconnected)
	}
	if st, _ := state.Load(path); len(st.Locked) != 2 {
		t.Fatalf("locked clients not saved: %v", st.Locked)
	}

	if _, err := Unlock(ctx, admin, path); err != nil {
		t.Fatal(err)
	}
	if !e.enabled["tv"] || !e.enabled["pc"] || e.enabled["old"] {
		t.Fatalf("unlock must restore only what lock blocked: %v", e.enabled)
	}
	if st, _ := state.Load(path); len(st.Locked) != 0 {
		t.Fatalf("locked list not cleared: %v", st.Locked)
	}
}
