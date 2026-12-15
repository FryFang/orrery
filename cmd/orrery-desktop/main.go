//go:build windows

// Command orrery-desktop is Orrery's desktop app: a tray icon that runs the
// background service, and a panel window opened from it. Without arguments it
// opens the panel; "background" only shows the icon, and "add" opens the panel
// to add a device.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/yulunwang/orrery/core/words"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	logger := openLog()
	scale := enableHighDPI()
	arg := func(i int) string {
		if i < len(os.Args) {
			return os.Args[i]
		}
		return ""
	}
	var code int
	var err error
	switch arg(1) {
	case "panel":
		err = runPanel(scale, arg(2))
	case "install":
		code, err = runInstall(scale, logger, arg(2) == "update")
	default:
		runTray(logger, arg(1))
	}
	if err != nil {
		logger.Print(err)
		messageBox("Orrery", words.Translate(systemLanguage(), err.Error()))
		code = 1
	}
	os.Exit(code)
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
