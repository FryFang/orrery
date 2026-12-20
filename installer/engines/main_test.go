package main

import (
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/setup"
)

func TestChoose(t *testing.T) {
	now := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	make := func(tag string, daysOld int, prerelease bool) release {
		r := release{Tag: tag, Prerelease: prerelease, Published: now.AddDate(0, 0, -daysOld)}
		r.Assets = append(r.Assets, struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
		}{"VibepolloSetup.exe", "sha256:" + strings.Repeat("ab", 32)})
		return r
	}
	draft, noHash := make("99.0.0", 30, false), make("98.0.0", 30, false)
	draft.Draft = true
	noHash.Assets[0].Digest = ""
	all := []release{draft, noHash, make("97.0.0-nightly.d20260101", 30, true), make("50.3.0", 0, true), make("50.2.0", 2, false), make("50.1.0", 9, false), make("50.0.0", 20, false)}
	version := func(e *setup.TestedEngine) string {
		if e == nil {
			return ""
		}
		return e.Version
	}
	entry := func(v string) *setup.TestedEngine { return all[6].withVersion(v) }
	for _, c := range []struct {
		name          string
		releases      []release
		list          setup.EngineList
		stable, early string
	}{
		{"first run", all, setup.EngineList{}, "50.1.0", "50.3.0"},
		{"nothing new", all, setup.EngineList{Stable: entry("50.1.0"), Early: entry("50.3.0")}, "", ""},
		{"only a new early one", all, setup.EngineList{Stable: entry("50.1.0"), Early: entry("50.2.0")}, "", "50.3.0"},
		{"has had its week", all, setup.EngineList{Stable: entry("50.0.0"), Early: entry("50.3.0")}, "50.1.0", ""},
		{"the same for both", all[5:], setup.EngineList{}, "50.1.0", ""},
	} {
		stable, early := choose(c.releases, c.list, "1.0.0", now)
		if version(stable) != c.stable || version(early) != c.early {
			t.Errorf("%s: stable %q, early %q", c.name, version(stable), version(early))
		}
	}
}

func (r release) withVersion(v string) *setup.TestedEngine {
	e := r.engine("1.0.0")
	e.Version = v
	return e
}

const permissionSource = `
  enum class PERM : uint32_t {
    _reserved = 1,

    _input = _reserved << 8,  // Input permission group
    input_controller = _input << 0,  // Allow controller input
    input_touch = _input << 1,
    input_pen = _input << 2,
    input_mouse = _input << 3,
    input_kbd = _input << 4,
    _all_inputs = input_controller | input_touch | input_pen | input_mouse | input_kbd,

    _operation = _input << 8,
    clipboard_set = _operation << 0,
    clipboard_read = _operation << 1,
    file_upload = _operation << 2,
    file_dwnload = _operation << 3,
    server_cmd = _operation << 4,

    _action = _operation << 8,
    list = _action << 0,
    view = _action << 1,
    launch = _action << 2,
    _default = view | list,  // Default permissions, for new clients
    _no = 0,
  };`

func TestComparePermissions(t *testing.T) {
	if err := comparePermissions(permissionSource); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string][2]string{
		"two bits changed places": {"input_mouse = _input << 3", "input_mouse = _input << 4"},
		"a group moved":           {"_action = _operation << 8", "_action = _operation << 9"},
		"a new permission":        {"_action = ", "wake = _operation << 5,\n _action = "},
		"one is gone":             {"input_pen = _input << 2,", ""},
		"a new way to write it":   {"list = _action << 0", "list = bit(24)"},
		"it has no value":         {"view = _action << 1", "view"},
		"another type":            {"PERM : uint32_t", "PERM : uint64_t"},
	} {
		if source := strings.Replace(permissionSource, change[0], change[1], 1); comparePermissions(source) == nil || source == permissionSource {
			t.Errorf("%s: nothing was said", name)
		}
	}
}
