package addonhost

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/connect-orrery/orrery/core/state"
)

// TestMain lets the test binary stand in for an add-on program.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "fake-addon" {
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		switch os.Args[2] {
		case "echo":
			fmt.Println(`{"type":"progress","text":"working"}`)
			fmt.Printf("{\"type\":\"result\",\"data\":%s}\n", strings.TrimSpace(line))
		case "fail":
			fmt.Println(`{"type":"error","text":"the TV is off"}`)
		case "crash":
			fmt.Fprintln(os.Stderr, "boom")
			os.Exit(3)
		case "silent":
		case "garbage":
			fmt.Println("hello")
			time.Sleep(time.Minute)
		case "hang":
			time.Sleep(time.Minute)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const manifest = `{"id":"android-tv/test","api":1,"name":"n","description":"d","targets":["android-*"],"needs":["adb"],"commands":{"report":{"title":"t"}}}`

func fake(t *testing.T, behaviour string) Addon {
	t.Helper()
	m, err := ParseManifest([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Addon{Manifest: m, Exec: []string{exe, "fake-addon", behaviour}}
}

var tv = state.Device{Name: "TV", Kind: "android-tv", Address: "192.168.1.20:5555"}

func TestRun(t *testing.T) {
	h := Host{DataDir: t.TempDir(), Timeout: 20 * time.Second}
	var progress []string
	out, err := h.Run(context.Background(), fake(t, "echo"), "report", nil, tv, func(s string) { progress = append(progress, s) })
	if err != nil {
		t.Fatal(err)
	}
	if len(progress) != 1 || !strings.Contains(string(out), `"address":"192.168.1.20:5555"`) || !strings.Contains(string(out), `"command":"report"`) {
		t.Fatalf("progress %v, result %s", progress, out)
	}

	noAccess := fake(t, "echo")
	noAccess.Manifest.Needs = nil
	out, err = h.Run(context.Background(), noAccess, "report", nil, tv, nil)
	if err != nil || strings.Contains(string(out), "192.168") {
		t.Fatalf("an add-on without needs got %s, %v", out, err)
	}
}

func TestRunFailures(t *testing.T) {
	for behaviour, want := range map[string]string{
		"fail": "the TV is off", "crash": "boom", "silent": "without a result", "garbage": "invalid message", "hang": "did not finish",
	} {
		h := Host{DataDir: t.TempDir(), Timeout: 10 * time.Second}
		if behaviour == "hang" {
			h.Timeout = time.Second
		}
		start := time.Now()
		_, err := h.Run(context.Background(), fake(t, behaviour), "report", nil, tv, nil)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", behaviour, err, want)
		}
		if took := time.Since(start); took > 9*time.Second {
			t.Errorf("%s: took %s", behaviour, took)
		}
	}
}

func TestRunRefusals(t *testing.T) {
	h := Host{DataDir: t.TempDir()}
	a := fake(t, "echo")
	for name, run := range map[string]func() error{
		"undeclared command": func() error { _, err := h.Run(context.Background(), a, "erase", nil, tv, nil); return err },
		"other platform": func() error {
			_, err := h.Run(context.Background(), a, "report", nil, state.Device{Kind: "apple-tv"}, nil)
			return err
		},
	} {
		if run() == nil {
			t.Errorf("%s was allowed", name)
		}
	}
}

func TestParseManifestRejects(t *testing.T) {
	for name, change := range map[string][2]string{
		"path in id":      {"android-tv/test", "../test"},
		"newer protocol":  {`"api":1`, `"api":2`},
		"unknown need":    {`"adb"`, `"root"`},
		"unknown field":   {`"description"`, `"descripton"`},
		"bad command":     {`"report"`, `"--help"`},
		"bad target":      {`android-*`, `android-[`},
		"guide alone":     {`"api":1`, `"api":1,"guide":"GUIDE.md"`},
		"no targets":      {`["android-*"]`, `[]`},
		"no commands":     {`{"report":{"title":"t"}}`, `{}`},
		"not a json file": {"{", "["},
	} {
		if _, err := ParseManifest([]byte(strings.Replace(manifest, change[0], change[1], 1))); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestCheckArgs(t *testing.T) {
	c := Command{Args: map[string]Arg{"packages": {Type: TypeStrings, Required: true}, "note": {Type: TypeString}}}
	got, err := c.CheckArgs([]byte(`{"packages":["a"],"note":"n"}`))
	if err != nil || string(got) != `{"note":"n","packages":["a"]}` {
		t.Fatalf("got %s, %v", got, err)
	}
	for _, args := range []string{"", "[]", `{}`, `{"packages":[]}`, `{"packages":"a"}`, `{"packages":[1]}`, `{"packages":["a"],"shell":"rm"}`} {
		if _, err := c.CheckArgs([]byte(args)); err == nil {
			t.Errorf("%q was accepted", args)
		}
	}
}
