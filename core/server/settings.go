package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/connect-orrery/orrery/core/state"
	"github.com/connect-orrery/orrery/core/words"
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
	var body json.RawMessage
	if !readJSON(w, r, &body) {
		return
	}
	s.changeState(w, func(st *state.State) error {
		// What the request leaves out stays as it is.
		next := Settings{Settings: st.Settings.WithDefaults()}
		if s.Autostart != nil {
			next.Autostart = s.Autostart.Enabled()
		}
		before := next.Autostart
		if err := json.Unmarshal(body, &next); err != nil {
			return err
		}
		if next.Language != "auto" && !words.Known(next.Language) || !slices.Contains([]string{"auto", "light", "dark"}, next.Theme) {
			return errors.New("unknown language or theme")
		}
		if s.Autostart != nil && next.Autostart != before {
			if err := s.Autostart.SetEnabled(next.Autostart); err != nil {
				return err
			}
		}
		st.Settings = next.Settings
		return nil
	})
}
