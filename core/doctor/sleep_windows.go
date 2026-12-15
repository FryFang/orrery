package doctor

import (
	"syscall"
	"time"
	"unsafe"
)

// sleepAfter returns how long this PC waits before it goes to sleep by itself
// on mains power. Zero means never.
func sleepAfter() (time.Duration, error) {
	powrprof := syscall.NewLazyDLL("powrprof.dll")
	var scheme *syscall.GUID
	if code, _, _ := powrprof.NewProc("PowerGetActiveScheme").Call(0, uintptr(unsafe.Pointer(&scheme))); code != 0 {
		return 0, syscall.Errno(code)
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(scheme)))
	// GUID_SLEEP_SUBGROUP and GUID_STANDBY_TIMEOUT.
	sleep := syscall.GUID{Data1: 0x238c9fa8, Data2: 0x0aad, Data3: 0x41ed, Data4: [8]byte{0x83, 0xf4, 0x97, 0xbe, 0x24, 0x2c, 0x8f, 0x20}}
	timeout := syscall.GUID{Data1: 0x29f6c1db, Data2: 0x86da, Data3: 0x48c5, Data4: [8]byte{0x9f, 0xdb, 0xf2, 0xb6, 0x7b, 0x1f, 0x44, 0xda}}
	var seconds uint32
	code, _, _ := powrprof.NewProc("PowerReadACValueIndex").Call(0, uintptr(unsafe.Pointer(scheme)),
		uintptr(unsafe.Pointer(&sleep)), uintptr(unsafe.Pointer(&timeout)), uintptr(unsafe.Pointer(&seconds)))
	if code != 0 {
		return 0, syscall.Errno(code)
	}
	return time.Duration(seconds) * time.Second, nil
}
