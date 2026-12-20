package server

import (
	"net/http"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/doctor"
	"github.com/connect-orrery/orrery/core/engine"
)

// StreamDiagnosis says what slows down a device's stream.
type StreamDiagnosis struct {
	doctor.Diagnosis
	// Session is the stream it is about, or nil if there is none.
	Session *Session `json:"session"`
}

// enoughSeconds is how long a finished stream has to be to learn something
// from it.
const enoughSeconds = 25

// pickStream returns the stream to look at for a device with one of names:
// the one it is in, or the last one that was long enough.
func pickStream(active, finished []engine.Stream, names []string) (s engine.Stream, live, ok bool) {
	its := func(s engine.Stream) bool { return slices.Contains(names, s.Device) }
	if i := slices.IndexFunc(active, its); i >= 0 {
		return active[i], true, true
	}
	if i := slices.IndexFunc(finished, func(s engine.Stream) bool { return its(s) && s.Seconds >= enoughSeconds }); i >= 0 {
		return finished[i], false, true
	}
	if i := slices.IndexFunc(finished, its); i >= 0 {
		return finished[i], false, true
	}
	return engine.Stream{}, false, false
}

func (s *Server) getDiagnosis(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), r.PathValue("id")
	devices, err := s.loadDevices(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	i := slices.IndexFunc(devices, func(d Device) bool { return d.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, errNoDevice)
		return
	}
	admin, err := s.Admin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	active, err := admin.ActiveStreams(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	finished, err := admin.FinishedStreams(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	out := StreamDiagnosis{Diagnosis: doctor.Diagnosis{Checks: []doctor.Check{}}}
	// The engine knows a stream only by the name the device had then.
	stream, live, ok := pickStream(active, finished, append(s.Sessions.names(id), devices[i].Name))
	if ok {
		in := doctor.StreamInput{Type: devices[i].Type}
		if in.Stream, err = admin.Stream(ctx, stream.UUID); err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		in.Link, _, _ = admin.Link(ctx)
		start := time.UnixMilli(int64(1000 * in.Stream.Start)).UTC()
		in.Route = s.Sessions.routeAt(id, start)
		if live && s.Route != nil {
			if route, ok := s.Route(ctx); ok {
				in.Route = &route
			}
		}
		out.Diagnosis = doctor.Diagnose(in)
		out.Session = &Session{Client: id, Name: devices[i].Name, Start: start, Width: in.Stream.Width, Height: in.Stream.Height, FPS: in.Stream.FPS, Route: in.Route}
		if !live {
			end := start.Add(time.Duration(in.Stream.Seconds * float64(time.Second)))
			out.Session.End = &end
		}
	}
	writeJSON(w, http.StatusOK, out)
}
