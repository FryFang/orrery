package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/connect-orrery/orrery/core/update"
)

const (
	// updateDelay keeps the first check out of the way of signing in.
	updateDelay    = 2 * time.Minute
	updateInterval = 24 * time.Hour
	// checkPatience is how long the owner waits for a check, which is less than
	// the desktop app waits for an answer.
	checkPatience = 20 * time.Second
)

// Updates finds new releases of Orrery and installs one when the owner says so.
type Updates struct {
	Source update.Source
	// Dir is where an installer is downloaded to. It holds nothing else.
	Dir     string
	Install func(path string, r update.Release) error

	mu      sync.Mutex
	found   *update.Release
	checked time.Time
	// working is what it does right now, or empty.
	working string
	err     string
}

// What Updates can be doing.
const (
	updateChecking    = "checking"
	updateDownloading = "downloading"
	updateInstalling  = "installing"
)

var (
	errUpdateBusy      = errors.New("an update is already running")
	errUpdateStreaming = errors.New("a device is streaming. Update when it is done")
	errNoUpdate        = errors.New("there is no update to install")
)

// UpdateStatus is what the panel shows about updates.
type UpdateStatus struct {
	// Version is the release that can be installed, or empty.
	Version string     `json:"version,omitempty"`
	Checked *time.Time `json:"checked,omitempty"`
	Working string     `json:"working,omitempty"`
	Error   string     `json:"error,omitempty"`
}

// Status reports on updates, or returns nil in a build without them.
func (u *Updates) Status() *UpdateStatus {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	st := &UpdateStatus{Working: u.working, Error: u.err}
	if u.found != nil {
		st.Version = u.found.Version
	}
	if !u.checked.IsZero() {
		checked := u.checked
		st.Checked = &checked
	}
	return st
}

// begin claims Updates for one piece of work.
func (u *Updates) begin(work string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.working != "" {
		return errUpdateBusy
	}
	if work == updateDownloading && u.found == nil {
		return errNoUpdate
	}
	u.working, u.err = work, ""
	return nil
}

func (u *Updates) end(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.working = ""
	if err != nil {
		u.err = err.Error()
	}
}

// Check looks for a release newer than current.
func (u *Updates) Check(ctx context.Context, current string) error {
	if err := u.begin(updateChecking); err != nil {
		return err
	}
	r, err := u.Source.Newer(ctx, current)
	if err == nil {
		u.mu.Lock()
		u.found, u.checked = r, time.Now().UTC()
		u.mu.Unlock()
	}
	u.end(err)
	return err
}

// install downloads the release it found and starts its installer, which then
// closes Orrery.
func (u *Updates) install(ctx context.Context) error {
	u.mu.Lock()
	r := *u.found
	u.mu.Unlock()
	path, err := u.Source.Download(ctx, r, u.Dir)
	if err != nil {
		return err
	}
	u.mu.Lock()
	u.working = updateInstalling
	u.mu.Unlock()
	return u.Install(path, r)
}

// watchUpdates looks for updates of Orrery and for tested engine versions once a
// day while the owner wants that.
func (s *Server) watchUpdates(ctx context.Context) {
	for wait := updateDelay; ; wait = updateInterval {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if !s.state().Settings.NoUpdateCheck {
			s.Software.look(ctx)
			if s.Updates != nil {
				s.Updates.Check(ctx, s.Version) // the panel shows what went wrong
			}
		}
	}
}

func (s *Server) postUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), checkPatience)
	defer cancel()
	var looking sync.WaitGroup
	looking.Go(func() { s.Software.look(ctx) })
	err := s.Updates.Check(ctx, s.Version)
	looking.Wait()
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, s.Updates.Status())
}

// postUpdateInstall starts the update. Its progress is part of the status.
func (s *Server) postUpdateInstall(w http.ResponseWriter, r *http.Request) {
	if s.Sessions.streaming() {
		writeError(w, http.StatusConflict, errUpdateStreaming)
		return
	}
	if err := s.Updates.begin(updateDownloading); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	go func() { s.Updates.end(s.Updates.install(ctx)) }()
	writeJSON(w, http.StatusAccepted, s.Updates.Status())
}
