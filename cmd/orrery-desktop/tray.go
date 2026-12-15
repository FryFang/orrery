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
	"sync"
	"time"

	"fyne.io/systray"

	"github.com/yulunwang/orrery/core/server"
)

// runTray runs the background service and the tray icon until the user quits.
func runTray(logger *log.Logger) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		err := server.RunHost(ctx, logger)
		if errors.Is(err, server.ErrAlreadyRunning) {
			logger.Print("another Orrery service is running; the tray shows its state")
		} else if err != nil {
			logger.Printf("service stopped: %v", err)
		}
	}()
	systray.Run(func() { onTrayReady(ctx, logger) }, cancel)
}

func onTrayReady(ctx context.Context, logger *log.Logger) {
	systray.SetIcon(iconIdle)
	systray.SetTooltip("Orrery")
	status := systray.AddMenuItem("Starting…", "")
	status.Disable()
	open := systray.AddMenuItem("Open Orrery", "Open the Orrery panel")
	lock := systray.AddMenuItem("Lock now", "Block every paired device and end its session")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit Orrery", "Stop the Orrery service and remove this icon")

	panel := &panelLauncher{logger: logger}
	systray.SetOnTapped(panel.open)

	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			st := trayState(ctx)
			status.SetTitle(st.title)
			systray.SetIcon(st.icon)
			systray.SetTooltip("Orrery: " + st.title)
			if st.locked {
				lock.SetTitle("Unlock")
			} else {
				lock.SetTitle("Lock now")
			}
			select {
			case <-ctx.Done():
				return
			case <-open.ClickedCh:
				panel.open()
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

// trayStatus is what the tray shows.
type trayStatus struct {
	title  string
	icon   []byte
	locked bool
}

// trayState summarizes the engine's state for the tray menu and icon.
func trayState(ctx context.Context) trayStatus {
	unavailable := trayStatus{title: "Orrery service unavailable", icon: iconError}
	resp, err := local(ctx, http.MethodGet, "/v1/status")
	if err != nil {
		return unavailable
	}
	defer resp.Body.Close()
	var status struct {
		Locked bool `json:"locked"`
		Engine *struct {
			State string `json:"state"`
		} `json:"engine"`
	}
	if json.NewDecoder(resp.Body).Decode(&status) != nil {
		return unavailable
	}
	switch {
	case status.Locked:
		return trayStatus{title: "Locked: paired devices are blocked", icon: iconError, locked: true}
	case status.Engine == nil:
		return trayStatus{title: "Streaming engine not running", icon: iconError}
	case status.Engine.State == "SUNSHINE_SERVER_BUSY":
		return trayStatus{title: "Streaming", icon: iconStreaming}
	default:
		return trayStatus{title: "Idle", icon: iconIdle}
	}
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
}

func (p *panelLauncher) open() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.proc != nil {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		p.logger.Print(err)
		return
	}
	cmd := exec.Command(exe, "panel")
	if err := cmd.Start(); err != nil {
		p.logger.Printf("opening the panel: %v", err)
		return
	}
	p.proc = cmd.Process
	go func() {
		cmd.Wait()
		p.mu.Lock()
		p.proc = nil
		p.mu.Unlock()
	}()
}
