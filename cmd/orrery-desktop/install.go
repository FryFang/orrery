//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	webview2 "github.com/jchv/go-webview2"

	"github.com/yulunwang/orrery/core/engine"
	"github.com/yulunwang/orrery/core/proc"
	"github.com/yulunwang/orrery/core/server"
	"github.com/yulunwang/orrery/core/state"
)

// Exit codes of the install window, which tell the installer how to go on.
const (
	installDone      = 0
	installCancelled = 2
	installAddDevice = 3
	installOpen      = 4
)

// runInstall shows the window that sets this PC up, which the installer opens
// with administrator rights. An update asks nothing. It returns one of the exit
// codes above.
func runInstall(scale float64, logger *log.Logger, update bool) (int, error) {
	// The panel's browser data must not end up with files that only an
	// administrator can change.
	data, err := os.MkdirTemp("", "orrery-install-")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(data)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  data,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Orrery",
			Width:  uint(920 * scale),
			Height: uint(640 * scale),
			Center: true,
			IconId: iconResource,
		},
	})
	if w == nil {
		return 1, errors.New("Orrery needs the Microsoft Edge WebView2 Runtime. Install it from Microsoft, then run this again.")
	}
	defer w.Destroy()
	w.SetSize(int(920*scale), int(640*scale), webview2.HintFixed)

	var (
		work     sync.WaitGroup // the setup that runs
		language = ownerLanguage()
		code     = installCancelled
	)
	call := func(function string, args ...any) {
		var js []string
		for _, a := range args {
			b, _ := json.Marshal(a) // only text
			js = append(js, string(b))
		}
		w.Dispatch(func() { w.Eval(function + "(" + strings.Join(js, ", ") + ")") })
	}
	err = errors.Join(
		w.Bind("orreryLanguage", func(l string) { language = l }),
		w.Bind("orreryInstall", func(usage string) {
			code = installDone
			work.Go(func() {
				manual, err := setUp(usage, func(step string) { call("orreryStep", step) })
				message := ""
				if err != nil {
					logger.Printf("setup: %v", err)
					message = err.Error()
				}
				call("orreryDone", message, manual)
			})
		}),
		w.Bind("orreryFinish", func(next string) {
			switch next {
			case "add":
				code = installAddDevice
			case "open":
				code = installOpen
			}
			w.Terminate()
		}))
	if err != nil {
		return 1, err
	}
	_, confErr := engine.FindConfig()
	w.SetHtml(server.InstallPage(language, version, confErr == nil, update))
	w.Run()
	// Closing the window does not stop what has begun, so that the engine is
	// not left half set up.
	work.Wait()
	if code != installCancelled && language != ownerLanguage() {
		if err := saveLanguage(language); err != nil {
			logger.Printf("saving the language: %v", err)
		}
	}
	return code, nil
}

// setUp runs orrery setup, reports its steps and returns the IDs of those left
// to the owner.
func setUp(usage string, report func(step string)) ([]string, error) {
	program, err := orreryProgram()
	if err != nil {
		return nil, err
	}
	args := []string{"setup", "--yes", "--progress"}
	if usage != "" {
		args = append(args, "--for", usage)
	}
	cmd := proc.Command(context.Background(), program, args...)
	var problems strings.Builder
	cmd.Stderr = &problems
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var manual []string
	for lines := bufio.NewScanner(out); lines.Scan(); {
		kind, id, _ := strings.Cut(lines.Text(), " ")
		switch kind {
		case "step":
			report(id)
		case "manual":
			manual = append(manual, id)
		}
	}
	if err := cmd.Wait(); err != nil {
		if text := strings.TrimSpace(problems.String()); text != "" {
			return nil, errors.New(strings.TrimPrefix(text, "orrery: "))
		}
		return nil, fmt.Errorf("orrery setup: %w", err)
	}
	return manual, nil
}

// ownerLanguage is the language the owner chose in Orrery before, or that of
// Windows.
func ownerLanguage() string {
	if path, err := state.Path(); err == nil {
		if st, err := state.Load(path); err == nil && st.Settings.Language != "" && st.Settings.Language != "auto" {
			return st.Settings.Language
		}
	}
	return systemLanguage()
}

func saveLanguage(language string) error {
	path, err := state.Path()
	if err != nil {
		return err
	}
	st, err := state.Load(path)
	if err != nil {
		return err
	}
	st.Settings.Language = language
	return state.Save(path, st)
}
