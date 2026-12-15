package adb

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParseAddress(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.1.20":       "192.168.1.20:5555",
		"192.168.1.20:37015": "192.168.1.20:37015",
		"100.101.102.103":    "100.101.102.103:5555",
	} {
		if got, err := ParseAddress(in); err != nil || got != want {
			t.Errorf("%s: got %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "-a", "tv.local", "8.8.8.8", "127.0.0.1", "192.168.1.20:0", "192.168.1.20 shell"} {
		if got, err := ParseAddress(in); err == nil {
			t.Errorf("%q was accepted as %q", in, got)
		}
	}
}

func TestConnect(t *testing.T) {
	unauthorized := errors.New("error: device unauthorized.")
	cases := []struct {
		name, connectOut string
		states           []error // one per get-state; the last repeats
		want             string
		prompted         bool
	}{
		{"ok", "connected to 192.168.1.20:5555", []error{nil}, "", false},
		{"already", "already connected to 192.168.1.20:5555", []error{nil}, "", false},
		{"accepted at the prompt", "failed to authenticate to 192.168.1.20:5555", []error{unauthorized, unauthorized, nil}, "", true},
		{"prompt ignored", "failed to authenticate to 192.168.1.20:5555", []error{unauthorized}, ErrUnauthorized.Error(), true},
		{"off", "cannot connect to 192.168.1.20:5555: timed out", nil, "no device answered", false},
		{"lost", "connected to 192.168.1.20:5555", []error{errors.New("error: device offline")}, "offline", false},
	}
	for _, c := range cases {
		calls, prompts, disconnected := 0, 0, false
		_, err := connect(context.Background(), "192.168.1.20", func() { prompts++ }, 50*time.Millisecond, func(_ context.Context, args ...string) (string, error) {
			switch args[0] {
			case "connect":
				return c.connectOut, nil
			case "disconnect":
				disconnected = true
				return "", nil
			}
			calls++
			return "device", c.states[min(calls, len(c.states))-1]
		})
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if (prompts == 1) != c.prompted || prompts > 1 {
			t.Errorf("%s: prompted %d times", c.name, prompts)
		}
		if disconnected != (c.want != "" && c.states != nil) {
			t.Errorf("%s: disconnected: %v", c.name, disconnected)
		}
	}
}
