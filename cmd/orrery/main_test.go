package main

import (
	"bytes"
	"flag"
	"io"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/core/addonhost"
)

func TestParseInterspersedFlags(t *testing.T) {
	fs := flag.NewFlagSet("pair", flag.ContinueOnError)
	name := fs.String("name", "", "")
	role := fs.String("role", "tv", "")
	pos, err := parse(fs, []string{"1234", "--name", "Living room TV", "--role=pc"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pos, []string{"1234"}) || *name != "Living room TV" || *role != "pc" {
		t.Fatalf("pos=%v name=%q role=%q", pos, *name, *role)
	}
}

func TestRunExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		code int
		msg  string
	}{
		{nil, 2, "Usage"},
		{[]string{"help"}, 0, "Usage"},
		{[]string{"bogus"}, 2, "unknown command"},
		{[]string{"version"}, 0, "orrery dev"},
		{[]string{"pair", "12"}, 1, "4 digits"},
		{[]string{"pair", "1234"}, 1, "name is required"},
		{[]string{"pair", "1234", "--name", "TV", "--role", "admin"}, 1, "unknown role"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		code := run(c.args, &out, &out)
		if code != c.code || !strings.Contains(out.String(), c.msg) {
			t.Errorf("run(%q) = %d, output %q; want %d containing %q", c.args, code, out.String(), c.code, c.msg)
		}
	}
	if code := run([]string{"version", "--json"}, io.Discard, io.Discard); code != 0 {
		t.Errorf("version --json exited %d", code)
	}
}

func TestUsageListsRegisteredCommands(t *testing.T) {
	listed := map[string]bool{}
	section := strings.SplitN(usage, "Commands:\n", 2)[1]
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "  ") {
			name := strings.Fields(line)[0]
			listed[name] = true
			if _, ok := commands[name]; !ok && (name != "desktop" || runtime.GOOS == "windows") {
				t.Errorf("usage lists %q but it is not registered", name)
			}
		}
	}
	for name := range commands {
		if !listed[name] {
			t.Errorf("command %q is missing from usage", name)
		}
	}
}

func TestAddonArguments(t *testing.T) {
	c := addonhost.Command{Args: map[string]addonhost.Arg{"packages": {Type: addonhost.TypeStrings}, "note": {Type: addonhost.TypeString}}}
	got, err := parseArgs(c, []string{"packages=com.a,com.b", "note=x=y, z"})
	if err != nil || string(got) != `{"note":"x=y, z","packages":["com.a","com.b"]}` {
		t.Fatalf("got %s, %v", got, err)
	}
	if _, err := parseArgs(c, []string{"packages"}); err == nil {
		t.Fatal("an argument without a value was accepted")
	}
}

func TestCommandHelpShowsHowToAsk(t *testing.T) {
	m := addonhost.Manifest{ID: "tv/x", Commands: map[string]addonhost.Command{"off": {Title: "Turn off", Writes: true,
		Args: map[string]addonhost.Arg{"packages": {Type: addonhost.TypeStrings, Required: true}}}}}
	got := commandHelp("orrery.exe", m, "Den")
	for _, want := range []string{"addon run tv/x off packages=<one>,<two>", `--device "Den"`, "--reason"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing from:\n%s", want, got)
		}
	}
}
