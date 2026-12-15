package server

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/yulunwang/orrery/core/engine"
)

// When a device disconnects, the engine keeps what it streamed open, and with
// it the virtual display, so that the device can come back. That display is
// often the main one, which leaves the owner at the PC without a taskbar.
const (
	pausedPoll = 10 * time.Second
	// pausedGrace is how long a device whose connection dropped has to come
	// back to the desktop.
	pausedGrace = 20 * time.Second
)

// paused follows what the engine holds open for a device that left.
type paused struct {
	mu    sync.Mutex
	app   string
	since time.Time
}

// see takes what the engine runs now and reports whether to end it: the
// desktop loses nothing, while any other app may have unsaved work and is the
// owner's to end.
func (p *paused) see(r engine.Running, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !r.Paused {
		p.app = ""
		return false
	}
	if p.app != r.App {
		p.app, p.since = r.App, now
	}
	return r.App == engine.DesktopApp && now.Sub(p.since) >= pausedGrace
}

// waiting returns the app the owner may want to end, if any.
func (p *paused) waiting() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.app == engine.DesktopApp {
		return ""
	}
	return p.app
}

// watchPaused gives the PC its screens back after a device has left.
func (s *Server) watchPaused(ctx context.Context, logger *log.Logger) {
	tick := time.NewTicker(pausedPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		admin, err := s.Admin()
		if err != nil {
			continue
		}
		running, err := admin.Running(ctx)
		if err != nil || !s.paused.see(running, time.Now()) {
			continue
		}
		if err := admin.CloseApp(ctx); err != nil {
			logger.Printf("ending the paused desktop: %v", err)
		}
	}
}

// postEnd ends what a device that left has paused.
func (s *Server) postEnd(w http.ResponseWriter, r *http.Request) {
	admin, err := s.Admin()
	if err == nil {
		err = admin.CloseApp(r.Context())
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	s.paused.see(engine.Running{}, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
