package server

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Session is one time a device streamed.
type Session struct {
	Client string     `json:"client"`
	Name   string     `json:"name"`
	Start  time.Time  `json:"start"`
	End    *time.Time `json:"end,omitempty"` // missing while it lasts
	App    string     `json:"app,omitempty"`
	Width  int        `json:"width,omitempty"`
	Height int        `json:"height,omitempty"`
	FPS    int        `json:"fps,omitempty"`
}

// Sessions is the history of sessions, kept in a file.
type Sessions struct {
	mu   sync.Mutex
	path string
	list []Session // oldest first
}

const (
	keepSessions   = 200
	recentSessions = 20
)

// OpenSessions reads the history at path. One that cannot be read starts
// empty: it is only a record.
func OpenSessions(path string) *Sessions {
	s := &Sessions{path: path}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &s.list)
	}
	return s
}

// Record adds what an engine event says.
func (s *Sessions) Record(e Event) error {
	first := func(names ...string) string {
		for _, n := range names {
			if v := e.Env[n]; v != "" {
				return v
			}
		}
		return ""
	}
	client := first("APOLLO_CLIENT_UUID", "SUNSHINE_CLIENT_UUID")
	s.mu.Lock()
	defer s.mu.Unlock()
	// A start also ends what was open before: a device has one session, and
	// the engine may have stopped without saying so.
	s.end(client, e.Time)
	if e.Type == "session.start" {
		number := func(name string) int {
			f, _ := strconv.ParseFloat(e.Env[name], 64)
			return int(f + 0.5)
		}
		s.list = append(s.list, Session{
			Client: client, Name: first("APOLLO_CLIENT_NAME", "SUNSHINE_CLIENT_NAME"), Start: e.Time,
			App:   first("APOLLO_APP_NAME", "SUNSHINE_APP_NAME"),
			Width: number("SUNSHINE_CLIENT_WIDTH"), Height: number("SUNSHINE_CLIENT_HEIGHT"), FPS: number("SUNSHINE_CLIENT_FPS"),
		})
		if extra := len(s.list) - keepSessions; extra > 0 {
			s.list = slices.Delete(s.list, 0, extra)
		}
	}
	return s.save()
}

// end closes client's open session. An end that names no client closes all.
// The caller holds mu.
func (s *Sessions) end(client string, at time.Time) bool {
	changed := false
	for i := range s.list {
		if s.list[i].End == nil && (client == "" || s.list[i].Client == client) {
			s.list[i].End = &at
			changed = true
		}
	}
	return changed
}

// settle closes sessions left open when the engine streams to nobody.
func (s *Sessions) settle(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	const starting = 30 * time.Second // the event can come before the stream
	for _, x := range s.list {
		if x.End == nil && now.Sub(x.Start) < starting {
			return
		}
	}
	if s.end("", now) {
		s.save()
	}
}

// of returns a client's open session and its last finished one.
func (s *Sessions) of(client string) (active, last *Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.list) - 1; i >= 0; i-- {
		x := s.list[i]
		if x.Client != client {
			continue
		}
		if x.End == nil && active == nil {
			active = &x
		} else if x.End != nil {
			return active, &x
		}
	}
	return active, nil
}

// recent returns the latest n sessions, newest first.
func (s *Sessions) recent(n int) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.list[max(0, len(s.list)-n):])
	slices.Reverse(out)
	return append([]Session{}, out...)
}

// save writes the history. The caller holds mu.
func (s *Sessions) save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(s.list)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	return errors.Join(os.WriteFile(tmp, data, 0o600), os.Rename(tmp, s.path))
}
