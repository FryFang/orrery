package server

import (
	"context"
	"runtime"
	"time"
)

// awakeInterval is how soon a change of the setting or of the power source
// takes effect.
const awakeInterval = 10 * time.Second

// keepAwake keeps this PC from going to sleep by itself while the owner wants
// that and it has mains power. The display may still turn off.
func (s *Server) keepAwake(ctx context.Context) {
	// Windows ties the request to the thread that makes it.
	runtime.LockOSThread()
	tick := time.NewTicker(awakeInterval)
	defer tick.Stop()
	for held := false; ; {
		if want := s.state().Settings.KeepAwake && onMains(); want != held {
			holdAwake(want)
			held = want
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
