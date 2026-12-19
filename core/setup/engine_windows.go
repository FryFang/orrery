package setup

import (
	"context"
	"errors"
	"syscall"
	"unsafe"
)

// StartEngine starts the installed engine's service. Windows asks the owner
// for permission first, and StartEngine does not wait for the answer.
func StartEngine(ctx context.Context) error {
	service := engineService(ctx, OS{})
	if service == "" {
		return errors.New("no engine service found")
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	program, _ := syscall.UTF16PtrFromString("net.exe")
	args, _ := syscall.UTF16PtrFromString("start " + service)
	go func() {
		const hidden = 0
		syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)),
			uintptr(unsafe.Pointer(program)), uintptr(unsafe.Pointer(args)), 0, hidden)
	}()
	return nil
}
