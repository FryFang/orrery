//go:build windows

// Command orrery-desktop is Orrery's desktop app: a tray icon that runs the
// background service, and a panel window opened from it.
package main

import (
	"log"
	"os"
	"path/filepath"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	logger := openLog()
	scale := enableHighDPI()
	if len(os.Args) > 1 && os.Args[1] == "panel" {
		if err := runPanel(scale, len(os.Args) > 2 && os.Args[2] == "settings"); err != nil {
			logger.Print(err)
			messageBox("Orrery", err.Error())
			os.Exit(1)
		}
		return
	}
	runTray(logger)
}

// openLog writes to a log file, since the app has no console.
func openLog() *log.Logger {
	dir, err := os.UserCacheDir()
	if err == nil {
		dir = filepath.Join(dir, "Orrery")
		err = os.MkdirAll(dir, 0o700)
	}
	if err != nil {
		return log.New(os.Stderr, "orrery: ", log.LstdFlags)
	}
	f, err := os.OpenFile(filepath.Join(dir, "orrery-desktop.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return log.New(os.Stderr, "orrery: ", log.LstdFlags)
	}
	return log.New(f, "orrery: ", log.LstdFlags)
}
