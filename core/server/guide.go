package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/yulunwang/orrery/core/qr"
	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/tailnet"
)

// Links are the outside pages the panel's device guide points to.
var Links = map[string]string{
	"moonlight":     "https://moonlight-stream.org",
	"tailscale":     tailnet.DownloadURL,
	"tailscale-dns": tailnet.DNSSettingsURL,
}

// getGuide serves the device guide's links, with QR codes for the ones a
// phone opens.
func (s *Server) getGuide(w http.ResponseWriter, _ *http.Request) {
	links := map[string]string{}
	for k, v := range Links {
		links[k] = v
	}
	if url := s.Remote().URL; url != "" {
		links["panel"] = url
	}
	codes := map[string][]string{}
	for _, k := range []string{"moonlight", "tailscale", "panel"} {
		if code, err := qr.Encode(links[k]); err == nil && links[k] != "" {
			codes[k] = code.Rows()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": links, "qr": codes})
}

// postUsage saves where the owner streams, which turns the tailnet panel on
// or off.
func (s *Server) postUsage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Usage state.Usage `json:"usage"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.Usage.Valid() {
		writeError(w, http.StatusBadRequest, errors.New("usage must be home or anywhere"))
		return
	}
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	path, err := s.StatePath()
	if err == nil {
		var st state.State
		if st, err = state.Load(path); err == nil {
			st.Usage = req.Usage
			err = state.Save(path, st)
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.UsageChanged()
	writeJSON(w, http.StatusOK, map[string]any{"usage": req.Usage})
}
