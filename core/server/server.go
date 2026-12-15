// Package server is Orrery's background service. It serves the API to this
// machine over a per-user local socket and to the host's owners over the
// tailnet.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/tailnet"
)

// Server holds the API's dependencies.
type Server struct {
	Gather func(context.Context) doctor.Input
	Admin  func() (*engine.Admin, error)
	Whois  func(ctx context.Context, remoteAddr string) (tailnet.Identity, error)
	Owners func() []string
	// StatePath locates the state file that records locked clients.
	StatePath func() (string, error)
	// Remote reports on the tailnet panel; UsageChanged makes it catch up
	// after the owner changes where they stream.
	Remote       func() RemoteStatus
	UsageChanged func()

	events eventLog
	// stateMu serializes changes to the state file.
	stateMu sync.Mutex
}

// Event is something that happened on the host, such as a session starting.
type Event struct {
	Time time.Time         `json:"time"`
	Type string            `json:"type"`
	Env  map[string]string `json:"env,omitempty"`
}

// EventTypes are the event types the local API accepts.
var EventTypes = []string{"session.start", "session.end"}

const maxBody = 64 << 10

// LocalHandler serves the full API, including event ingestion and turning
// remote use on. Only the local socket uses it.
func (s *Server) LocalHandler() http.Handler {
	mux := s.routes()
	mux.HandleFunc("POST /v1/events", s.postEvent)
	mux.HandleFunc("POST /v1/usage", s.postUsage)
	return mux
}

// RemoteHandler serves the panel and the API to tailnet peers. Requests must
// name one of hosts in the Host header, come from an owner, and not be
// cross-site.
func (s *Server) RemoteHandler(hosts []string) http.Handler {
	mux := s.routes()
	mux.HandleFunc("GET /{$}", getPanel)
	mux.HandleFunc("GET /icon.png", getIcon)
	return checkHost(hosts, s.requireOwner(http.NewCrossOriginProtection().Handler(mux)))
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", s.getStatus)
	mux.HandleFunc("GET /v1/doctor", s.getDoctor)
	mux.HandleFunc("GET /v1/clients", s.getClients)
	mux.HandleFunc("POST /v1/pair", s.postPair)
	mux.HandleFunc("POST /v1/clients/role", s.postRole)
	mux.HandleFunc("POST /v1/lock", s.postLock(Lock))
	mux.HandleFunc("POST /v1/unlock", s.postLock(Unlock))
	mux.HandleFunc("GET /v1/events", s.getEvents)
	mux.HandleFunc("GET /v1/guide", s.getGuide)
	return mux
}

func checkHost(hosts []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(hosts, strings.ToLower(r.Host)) {
			writeError(w, http.StatusMisdirectedRequest, errors.New("unknown host"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := s.Whois(r.Context(), r.RemoteAddr)
		if err != nil || id.LoginName == "" || len(id.Tags) > 0 || !slices.Contains(s.Owners(), id.LoginName) {
			writeError(w, http.StatusForbidden, errors.New("only this host's owners may use the panel"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) getStatus(w http.ResponseWriter, r *http.Request) {
	in := s.Gather(r.Context())
	st := s.state()
	v := map[string]any{"tailnet": in.Tailnet, "locked": len(st.Locked) > 0, "usage": st.Usage, "remote": s.Remote()}
	if in.EngineErr != nil {
		v["engineError"] = in.EngineErr.Error()
	} else {
		v["engine"] = in.Engine
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) getDoctor(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"checks": doctor.Evaluate(s.Gather(r.Context()))})
}

func (s *Server) getClients(w http.ResponseWriter, r *http.Request) {
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	clients, err := admin.Clients(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	type row struct {
		engine.Client
		Role        string `json:"role"`
		Permissions string `json:"permissions"`
	}
	rows := make([]row, len(clients))
	for i, c := range clients {
		rows[i] = row{c, engine.RoleOf(c.Perm), c.Perm.String()}
	}
	writeJSON(w, http.StatusOK, map[string]any{"clients": rows, "roles": engine.RoleNames()})
}

func (s *Server) postPair(w http.ResponseWriter, r *http.Request) {
	var req engine.PairRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if _, err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	c, err := engine.Pair(r.Context(), admin, req)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// RoleRequest changes a paired client's permissions to a role's.
type RoleRequest struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

func (s *Server) postRole(w http.ResponseWriter, r *http.Request) {
	var req RoleRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	perm, err := engine.RolePerm(req.Role)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	clients, err := admin.Clients(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	for _, c := range clients {
		if c.Name != req.Name {
			continue
		}
		if err := admin.SetPerm(r.Context(), c.UUID, perm); err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		c.Perm = perm
		writeJSON(w, http.StatusOK, c)
		return
	}
	writeError(w, http.StatusNotFound, errors.New("no paired client with that name"))
}

// postLock serves lock and unlock, which share their shape.
func (s *Server) postLock(change func(context.Context, *engine.Admin, string) (LockResult, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, err := s.Admin()
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err)
			return
		}
		path, err := s.StatePath()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		s.stateMu.Lock()
		defer s.stateMu.Unlock()
		res, err := change(r.Context(), admin, path)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

// state loads the state file; one that cannot be read counts as empty.
func (s *Server) state() state.State {
	path, err := s.StatePath()
	if err != nil {
		return state.State{}
	}
	st, _ := state.Load(path)
	return st
}

func (s *Server) postEvent(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !slices.Contains(EventTypes, e.Type) {
		writeError(w, http.StatusBadRequest, errors.New("unknown event type"))
		return
	}
	e.Time = time.Now().UTC()
	s.events.add(e)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"events": s.events.list()})
}

// eventLog keeps the most recent events in memory.
type eventLog struct {
	mu     sync.Mutex
	events []Event
}

const keepEvents = 100

func (l *eventLog) add(e Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, e)
	if len(l.events) > keepEvents {
		l.events = slices.Clone(l.events[len(l.events)-keepEvents:])
	}
}

func (l *eventLog) list() []Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Event{}, l.events...)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

// Owners combines the owners saved in st with the user this host is signed
// in to Tailscale as.
func Owners(st state.State, ts tailnet.Status) []string {
	owners := slices.Clone(st.Owners)
	if ts.OwnerLogin != "" && !slices.Contains(owners, ts.OwnerLogin) {
		owners = append(owners, ts.OwnerLogin)
	}
	return owners
}

// Serve runs h on ln until ctx is cancelled.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
