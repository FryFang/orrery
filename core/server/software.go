package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/yulunwang/orrery/core/doctor"
	"github.com/yulunwang/orrery/core/proc"
	"github.com/yulunwang/orrery/core/setup"
	"github.com/yulunwang/orrery/core/tailnet"
	"github.com/yulunwang/orrery/core/update"
)

// The programs Orrery works with, which it can update.
const (
	softwareEngine    = "engine"
	softwareTailscale = "tailscale"
)

var (
	errInstalled = errors.New("Tailscale is already installed")
	errInstall   = errors.New("Tailscale could not be installed. Download it from tailscale.com instead")
)

var errUpdateSlow = errors.New("the update is not finished yet. Look again in a few minutes")

// SoftwareStatus is a program, its version and the one it can be updated to.
type SoftwareStatus struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	// Next is the version an update installs, or empty.
	Next string `json:"next,omitempty"`
	// Tested is the version this Orrery was tested with.
	Tested  string `json:"tested,omitempty"`
	Working bool   `json:"working,omitempty"`
	Restart bool   `json:"restart,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Software updates the programs Orrery works with, one at a time.
type Software struct {
	// Update starts the update of each program and waits for it.
	Update map[string]func(context.Context) error
	// InstallTailscale installs Tailscale, and Connect turns it on. Connect
	// returns an address if the owner has to sign in there, which Open opens.
	InstallTailscale func(context.Context) error
	Connect          func(context.Context) (signIn string, err error)
	Open             func(address string) error

	mu   sync.Mutex
	jobs map[string]SoftwareStatus // only Working, Restart and Error
}

// NewSoftware updates the programs on this PC.
func NewSoftware() *Software {
	return &Software{
		Update: map[string]func(context.Context) error{
			softwareEngine: setup.UpdateEngine,
			softwareTailscale: func(ctx context.Context) error {
				return update.RunElevated(ctx, tailnet.Program(), "update --yes")
			},
		},
		InstallTailscale: tailnet.Install,
		Connect:          tailnet.Connect,
		Open:             proc.OpenURL,
	}
}

// softwareIn lists the programs as in describes them. The engine is only
// updated to the version this Orrery was tested with, and never taken back.
func softwareIn(in doctor.Input) map[string]SoftwareStatus {
	engine := SoftwareStatus{Name: in.EngineName, Version: in.EngineVersion}
	if engine.Name == setup.EngineName {
		engine.Tested = setup.EngineRelease.Version
		if update.Later(engine.Tested, engine.Version) {
			engine.Next = engine.Tested
		}
	}
	return map[string]SoftwareStatus{
		softwareEngine:    engine,
		softwareTailscale: {Version: in.Tailnet.Version, Next: in.Tailnet.Latest},
	}
}

func (s *Server) software(ctx context.Context) map[string]SoftwareStatus {
	all := softwareIn(s.Gather(ctx))
	s.Software.mu.Lock()
	defer s.Software.mu.Unlock()
	for id, p := range all {
		job := s.Software.jobs[id]
		p.Working, p.Restart, p.Error = job.Working, job.Restart, job.Error
		all[id] = p
	}
	return all
}

func (s *Server) getSoftware(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.software(r.Context()))
}

func (s *Server) postSoftwareUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	next := s.software(r.Context())[id].Next
	run := s.Software.Update[id]
	switch {
	case run == nil || next == "":
		writeError(w, http.StatusConflict, errNoUpdate)
		return
	case s.Sessions.streaming():
		writeError(w, http.StatusConflict, errUpdateStreaming)
		return
	case !s.Software.begin(id):
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	go func() {
		err := run(ctx)
		if err == nil {
			err = s.awaitVersion(ctx, id, next)
		}
		s.Software.end(id, err)
	}()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postTailscaleInstall installs Tailscale. Its progress is that of an update.
func (s *Server) postTailscaleInstall(w http.ResponseWriter, r *http.Request) {
	switch {
	case s.Gather(r.Context()).Tailnet.Installed:
		writeError(w, http.StatusConflict, errInstalled)
		return
	case !s.Software.begin(softwareTailscale):
		writeError(w, http.StatusConflict, errUpdateBusy)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	go func() {
		err := s.Software.InstallTailscale(ctx)
		// winget can fail after the installation went well.
		if err != nil && !s.Gather(ctx).Tailnet.Installed {
			s.Software.end(softwareTailscale, errInstall)
			return
		}
		s.Software.end(softwareTailscale, nil)
	}()
	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

// postTailscaleConnect turns Tailscale on and opens the page to sign in at if
// that is needed.
func (s *Server) postTailscaleConnect(w http.ResponseWriter, r *http.Request) {
	address, err := s.Software.Connect(r.Context())
	if err == nil && address != "" {
		err = s.Software.Open(address)
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"signIn": address != ""})
}

// begin claims Software for the update of a program.
func (p *Software) begin(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, job := range p.jobs {
		if job.Working {
			return false
		}
	}
	if p.jobs == nil {
		p.jobs = map[string]SoftwareStatus{}
	}
	p.jobs[id] = SoftwareStatus{Working: true}
	return true
}

func (p *Software) end(id string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	job := SoftwareStatus{Restart: errors.Is(err, update.ErrRestart)}
	if err != nil && !job.Restart {
		job.Error = err.Error()
	}
	p.jobs[id] = job
}

// versionWait is how long an update may go on after its program ended.
var versionWait = 4 * time.Minute

// awaitVersion waits until a program has the version next, because Tailscale
// goes on updating after its command has ended.
func (s *Server) awaitVersion(ctx context.Context, id, next string) error {
	for end := time.Now().Add(versionWait); ; time.Sleep(time.Second) {
		if v := softwareIn(s.Gather(ctx))[id].Version; v != "" && !update.Later(next, v) {
			return nil
		}
		if time.Now().After(end) {
			return errUpdateSlow
		}
	}
}
