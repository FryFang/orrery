//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/systray"

	"github.com/yulunwang/orrery/addons"
	"github.com/yulunwang/orrery/core/server"
	"github.com/yulunwang/orrery/core/setup"
	"github.com/yulunwang/orrery/core/state"
	"github.com/yulunwang/orrery/core/words"
)

// runTray runs the background service and the tray icon until the user quits. It
// also opens the panel if open is "open", or to add a device if it is "add".
func runTray(logger *log.Logger, open string) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		program, err := orreryProgram()
		installed, addonErr := addons.Installed(program)
		err = errors.Join(err, addonErr)
		if err != nil {
			logger.Printf("add-ons are unavailable: %v", err)
		}
		autostart := setup.Autostart{Sys: setup.OS{}, App: filepath.Join(filepath.Dir(program), "orrery-desktop.exe")}
		err = server.RunHost(ctx, logger, version, autostart, &server.Addons{Program: program, Installed: installed, CheckAddress: addons.CheckAddress, CheckDevice: addons.CheckDevice, Tool: addons.Tool})
		if errors.Is(err, server.ErrAlreadyRunning) {
			logger.Print("another Orrery service is running; the tray shows its state")
		} else if err != nil {
			logger.Printf("service stopped: %v", err)
		}
	}()
	systray.Run(func() { onTrayReady(ctx, logger, open) }, cancel)
}

// orreryProgram is the orrery program beside this one, which runs add-ons.
func orreryProgram() (string, error) {
	exe, err := os.Executable()
	return filepath.Join(filepath.Dir(exe), "orrery.exe"), err
}

func onTrayReady(ctx context.Context, logger *log.Logger, opening string) {
	systray.SetIcon(iconReady)
	systray.SetTooltip("Orrery")
	status := systray.AddMenuItem("", "")
	status.Disable()
	open := systray.AddMenuItem("", "")
	settings := systray.AddMenuItem("", "")
	lock := systray.AddMenuItem("", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("", "")

	panel := &panelLauncher{logger: logger}
	systray.SetOnTapped(func() { panel.open("") })

	show := func(st trayStatus) {
		set := func(item *systray.MenuItem, title, tooltip string) {
			item.SetTitle(words.Translate(st.language, title))
			item.SetTooltip(words.Translate(st.language, tooltip))
		}
		set(status, st.title, "")
		set(open, "Open Orrery", "Open the Orrery panel")
		set(settings, "Settings", "Language, appearance and startup")
		if st.locked {
			set(lock, "Unlock", "")
		} else {
			set(lock, "Lock now", "Block every paired device and end its session")
		}
		set(quit, "Quit Orrery", "Stop the Orrery service and remove this icon")
		systray.SetIcon(st.icon)
		systray.SetTooltip("Orrery: " + words.Translate(st.language, st.title))
	}
	show(trayStatus{title: "Starting…", icon: iconReady, language: systemLanguage()})
	switch opening {
	case "open":
		panel.open("")
	case "add":
		panel.open("add")
	}

	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			st := trayState(ctx)
			show(st)
			select {
			case <-ctx.Done():
				return
			case <-open.ClickedCh:
				panel.open("")
			case <-settings.ClickedCh:
				panel.open("settings")
			case <-lock.ClickedCh:
				path := "/v1/lock"
				if st.locked {
					path = "/v1/unlock"
				}
				if err := post(ctx, path); err != nil {
					logger.Printf("%s: %v", path, err)
				}
			case <-quit.ClickedCh:
				systray.Quit()
				return
			case <-tick.C:
			}
		}
	}()
}

// trayStatus is what the tray shows. Its title is in English.
type trayStatus struct {
	title    string
	icon     []byte
	locked   bool
	language string
}

// trayState summarizes the host's state for the tray menu and icon.
func trayState(ctx context.Context) trayStatus {
	st := trayStatus{title: "Orrery service unavailable", icon: iconAttention, language: systemLanguage()}
	resp, err := local(ctx, http.MethodGet, "/v1/status")
	if err != nil {
		return st
	}
	defer resp.Body.Close()
	var status struct {
		Locked    bool           `json:"locked"`
		Waiting   int            `json:"waiting"`
		Streaming bool           `json:"streaming"`
		Engine    *struct{}      `json:"engine"`
		Settings  state.Settings `json:"settings"`
	}
	if json.NewDecoder(resp.Body).Decode(&status) != nil {
		return st
	}
	if status.Settings.Language != "auto" && status.Settings.Language != "" {
		st.language = status.Settings.Language
	}
	st.locked = status.Locked
	switch {
	case status.Waiting > 0:
		st.title = "A change is waiting for your approval"
	case status.Locked:
		st.title, st.icon = "Locked: paired devices are blocked", iconLocked
	case status.Engine == nil:
		st.title = "Streaming engine not running"
	case status.Streaming:
		st.title, st.icon = "Streaming", iconStreaming
	default:
		st.title, st.icon = "Ready", iconReady
	}
	return st
}

// systemLanguage is the language Windows is shown in, or English when Orrery
// does not have it.
func systemLanguage() string {
	var name [85]uint16 // LOCALE_NAME_MAX_LENGTH
	language, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	syscall.NewLazyDLL("kernel32.dll").NewProc("LCIDToLocaleName").Call(language, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0)
	return words.Match(syscall.UTF16ToString(name[:]))
}

// local sends a request to the service's local API.
func local(ctx context.Context, method, path string) (*http.Response, error) {
	sock, err := server.SocketPath()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://orrery"+path, nil)
	if err != nil {
		return nil, err
	}
	return server.LocalClient(sock, 20*time.Second).Do(req)
}

func post(ctx context.Context, path string) error {
	resp, err := local(ctx, http.MethodPost, path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// panelLauncher opens the panel window in its own process, one at a time.
type panelLauncher struct {
	logger *log.Logger
	mu     sync.Mutex
	proc   *os.Process
	ended  chan struct{}
}

// open shows the panel on a page, or as it is. An open panel comes to the
// front; it is opened anew to get to a page.
func (p *panelLauncher) open(page string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.proc != nil {
		select {
		case <-p.ended:
		default:
			if page == "" && bringToFront(p.proc.Pid) {
				return
			}
			p.proc.Kill()
			<-p.ended
		}
	}
	exe, err := os.Executable()
	if err != nil {
		p.logger.Print(err)
		return
	}
	cmd := exec.Command(exe, "panel", page)
	if err := cmd.Start(); err != nil {
		p.logger.Printf("opening the panel: %v", err)
		return
	}
	p.proc, p.ended = cmd.Process, make(chan struct{})
	go func(ended chan struct{}) {
		cmd.Wait()
		close(ended)
	}(p.ended)
}

// bringToFront raises the panel window of process pid, and reports whether it
// has one.
func bringToFront(pid int) bool {
	user32 := syscall.NewLazyDLL("user32.dll")
	title, _ := syscall.UTF16PtrFromString(panelTitle)
	const swRestore = 9
	// Other programs' windows can have the same title.
	var window uintptr
	for {
		window, _, _ = user32.NewProc("FindWindowExW").Call(0, window, 0, uintptr(unsafe.Pointer(title)))
		if window == 0 {
			return false
		}
		var owner uint32
		user32.NewProc("GetWindowThreadProcessId").Call(window, uintptr(unsafe.Pointer(&owner)))
		if int(owner) == pid {
			break
		}
	}
	if minimized, _, _ := user32.NewProc("IsIconic").Call(window); minimized != 0 {
		user32.NewProc("ShowWindow").Call(window, swRestore)
	}
	user32.NewProc("SetForegroundWindow").Call(window)
	return true
}
