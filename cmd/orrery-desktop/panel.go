//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"

	"github.com/yulunwang/orrery/core/server"
	"github.com/yulunwang/orrery/core/state"
)

// panelTitle is the panel window's title.
const panelTitle = "Orrery"

// runPanel shows the panel window, on its settings page if asked. The page reaches the service only through
// the bound orreryStart function, which forwards to the local socket, so no
// port is opened on this machine.
func runPanel(scale float64, settings bool) error {
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	sock, err := server.SocketPath()
	if err != nil {
		return err
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(cache, "Orrery", "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  panelTitle,
			Width:  uint(1040 * scale),
			Height: uint(760 * scale),
			Center: true,
			IconId: iconResource,
		},
	})
	if w == nil {
		return errors.New("Orrery needs the Microsoft Edge WebView2 Runtime. Install it from Microsoft, then open Orrery again.")
	}
	defer w.Destroy()

	api := &localAPI{client: server.LocalClient(sock, 30*time.Second)}
	// Bound functions run on the window's UI thread, so each request runs in
	// the background and its result is delivered to window.orreryDone.
	start := func(id int, method, path, body string) {
		go func() {
			res, err := api.call(method, path, body)
			ok, value := err == nil, any(res)
			if err != nil {
				value = err.Error()
			}
			payload, err := json.Marshal(value)
			if err != nil {
				ok, payload = false, []byte(`"invalid response"`)
			}
			w.Dispatch(func() {
				w.Eval(fmt.Sprintf("window.orreryDone(%d, %t, %s)", id, ok, payload))
			})
		}()
	}
	if err := w.Bind("orreryStart", start); err != nil {
		return err
	}
	// The page names one of the guide's links; it cannot open other addresses.
	if err := w.Bind("orreryOpen", func(name string) {
		if url, ok := server.Links[name]; ok {
			openInBrowser(url)
		}
	}); err != nil {
		return err
	}
	load := func(settings bool) {
		var st state.State
		if path, err := state.Path(); err == nil {
			st, _ = state.Load(path)
		}
		w.SetHtml(server.PanelPage(st.Settings, settings))
	}
	// Bound functions must return before the page they were called from goes.
	if err := w.Bind("orreryReload", func() { go w.Dispatch(func() { load(true) }) }); err != nil {
		return err
	}
	load(settings)
	w.Run()
	return nil
}

// enableHighDPI makes the process render at the monitor's native resolution
// instead of being bitmap-scaled by Windows, and returns the system scale
// factor for sizing the window.
func enableHighDPI() float64 {
	user32 := syscall.NewLazyDLL("user32.dll")
	const perMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	user32.NewProc("SetProcessDpiAwarenessContext").Call(perMonitorAwareV2)
	if dpi, _, _ := user32.NewProc("GetDpiForSystem").Call(); dpi > 0 {
		return float64(dpi) / 96
	}
	return 1
}

func openInBrowser(url string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(url)
	const swShowNormal = 1
	syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, swShowNormal)
}

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	const mbIconError = 0x10
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconError)
}
