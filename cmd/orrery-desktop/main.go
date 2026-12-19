//go:build windows

// Command orrery-desktop opens Orrery's desktop app without a console window:
// it starts "orrery desktop" beside it with the same arguments.
package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func main() {
	self, _ := os.Executable()
	const createNoWindow = 0x08000000
	program := filepath.Join(filepath.Dir(self), "orrery.exe")
	p, err := os.StartProcess(program, append([]string{"orrery", "desktop"}, os.Args[1:]...),
		&os.ProcAttr{Files: make([]*os.File, 3), Sys: &syscall.SysProcAttr{CreationFlags: createNoWindow}})
	if err != nil {
		const iconError = 0x10
		text, _ := syscall.UTF16PtrFromString("Orrery could not start. Run OrrerySetup again to repair it.\n\n" + err.Error())
		title, _ := syscall.UTF16PtrFromString("Orrery")
		syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), iconError)
		os.Exit(1)
	}
	// The installer needs to know how its window ended.
	if len(os.Args) > 1 && os.Args[1] == "install" {
		if state, err := p.Wait(); err == nil {
			os.Exit(state.ExitCode())
		}
		os.Exit(1)
	}
}
