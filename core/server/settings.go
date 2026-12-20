package server

import (
	"errors"
	"net/http"
	"slices"

	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/words"
)

// Autostart reads and sets whether Orrery starts when the user signs in.
type Autostart interface {
	Enabled() bool
	SetEnabled(bool) error
}

// Settings are what the owner can change on the settings page.
type Settings struct {
	state.Settings
	Autostart bool `json:"autostart"`
	// Version is Orrery's own and cannot be set.
	Version string `json:"version,omitempty"`
}

func (s *Server) getSettings(w http.ResponseWriter, _ *http.Request) {
	out := Settings{Settings: s.state().Settings.WithDefaults(), Version: s.Version}
	if s.Autostart != nil {
		out.Autostart = s.Autostart.Enabled()
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) postSettings(w http.ResponseWriter, r *http.Request) {
	// What the request leaves out stays as it is.
	req := Settings{Settings: s.state().Settings.WithDefaults()}
	if s.Autostart != nil {
		req.Autostart = s.Autostart.Enabled()
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Language != "auto" && !words.Known(req.Language) || !slices.Contains([]string{"auto", "light", "dark"}, req.Theme) {
		writeError(w, http.StatusBadRequest, errors.New("unknown language or theme"))
		return
	}
	if s.Autostart != nil && s.Autostart.Enabled() != req.Autostart {
		if err := s.Autostart.SetEnabled(req.Autostart); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	s.changeState(w, func(st *state.State) error {
		st.Settings = req.Settings
		return nil
	})
}
