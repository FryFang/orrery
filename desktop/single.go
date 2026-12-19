//go:build windows

package desktop

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

// claim takes a name that only one process of this user can have at a time, and
// reports whether it was free. Windows frees it when the process ends.
func claim(name string) (mutex uintptr, first bool) {
	n, _ := syscall.UTF16PtrFromString(`Local\` + name)
	mutex, _, err := kernel32.NewProc("CreateMutexW").Call(0, 1, uintptr(unsafe.Pointer(n)))
	return mutex, err != syscall.ERROR_ALREADY_EXISTS
}

// claimPanel makes this process the one that shows the panel. An open panel
// comes to the front and stays if page is empty; otherwise it gives way to this
// one, which opens on that page.
func claimPanel(page string) bool {
	mutex, first := claim("OrreryPanel")
	if first {
		return true
	}
	if page == "" {
		raisePanel()
		return false
	}
	const wmClose, wait = 0x0010, 5000 // milliseconds
	if window := panelWindow(); window != 0 {
		user32.NewProc("PostMessageW").Call(window, wmClose, 0, 0)
	}
	const abandoned = 0x80
	got, _, _ := kernel32.NewProc("WaitForSingleObject").Call(mutex, wait)
	return got == 0 || got == abandoned
}

// panelWindow finds the panel's window. Other programs can have the same title,
// so it also goes by the kind of window.
func panelWindow() uintptr {
	class, _ := syscall.UTF16PtrFromString("webview")
	title, _ := syscall.UTF16PtrFromString(panelTitle)
	window, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
	return window
}

// raisePanel brings an open panel to the front, and reports whether there is
// one.
func raisePanel() bool {
	window := panelWindow()
	if window == 0 {
		return false
	}
	const swRestore = 9
	if minimized, _, _ := user32.NewProc("IsIconic").Call(window); minimized != 0 {
		user32.NewProc("ShowWindow").Call(window, swRestore)
	}
	user32.NewProc("SetForegroundWindow").Call(window)
	return true
}
