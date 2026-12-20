package main

import (
	"strings"
	"testing"
)

func TestChoose(t *testing.T) {
	const (
		config  = `{"config":{"scanner_name":"govulncheck"}}`
		goes    = `{"finding":{"osv":"GO-1","fixed_version":"v1.27.5","trace":[{"module":"stdlib","function":"Do"},{"module":"orrery"}]}}`
		also    = `{"finding":{"osv":"GO-2","fixed_version":"v1.27.5","trace":[{"module":"stdlib","function":"Read"}]}}`
		library = `{"finding":{"osv":"GO-3","fixed_version":"v0.52.0","trace":[{"module":"golang.org/x/sys","function":"Call"}]}}`
		unused  = `{"finding":{"osv":"GO-4","fixed_version":"v0.53.0","trace":[{"module":"golang.org/x/sys","package":"golang.org/x/sys/unix"}]}}`
		unfixed = `{"finding":{"osv":"GO-5","trace":[{"module":"golang.org/x/sys","function":"Call"}]}}`
	)
	for _, c := range []struct{ name, report, update, ids string }{
		{"nothing", config, "", ""},
		{"Go, with all that asks for it", config + unused + goes + library + also + goes, "go@1.27.5", "GO-1 GO-2"},
		{"a library", config + "\n" + library, "golang.org/x/sys@v0.52.0", "GO-3"},
		{"code that Orrery does not reach", unused, "", ""},
		{"no fix yet", unfixed, "", ""},
	} {
		update, ids, err := choose(strings.NewReader(c.report))
		if err != nil || update != c.update || strings.Join(ids, " ") != c.ids {
			t.Errorf("%s: %q %v %v", c.name, update, ids, err)
		}
	}
	if _, _, err := choose(strings.NewReader(config + "{")); err == nil {
		t.Error("half a report passed")
	}
}

func TestNext(t *testing.T) {
	if v, err := next("1.2.9"); v != "1.2.10" || err != nil {
		t.Error(v, err)
	}
	for _, bad := range []string{"", "v1.2.3", "1.2", "1.2.3-rc1"} {
		if v, err := next(bad); err == nil {
			t.Errorf("%q became %q", bad, v)
		}
	}
}
