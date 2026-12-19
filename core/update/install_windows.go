package update

import (
	"os"
	"syscall"
	"unsafe"
)

// Install starts the installer at path if it is the one r names. Windows asks
// the owner for permission first, and Install waits for the answer. The
// installer then closes Orrery by itself.
func Install(path string, r Release) error {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Nobody can change the file while it is open like this. It stays open, so
	// that what was checked is also what the installer reads.
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(h), path)
	if err := genuine(f, r); err != nil {
		f.Close()
		return err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	const showNormal, started = 1, 32
	code, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(name)), 0, 0, showNormal)
	if code <= started {
		f.Close()
		return ErrRefused
	}
	open = f
	return nil
}

// open is the installer that runs.
var open *os.File
