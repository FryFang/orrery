package secret

import (
	"syscall"
	"unsafe"
)

var (
	crypt32           = syscall.NewLazyDLL("crypt32.dll")
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	procProtectData   = crypt32.NewProc("CryptProtectData")
	procUnprotectData = crypt32.NewProc("CryptUnprotectData")
	procLocalFree     = kernel32.NewProc("LocalFree")
)

const cryptprotectUIForbidden = 0x1

type dataBlob struct {
	size uint32
	data *byte
}

func blobOf(b []byte) *dataBlob {
	if len(b) == 0 {
		return &dataBlob{}
	}
	return &dataBlob{size: uint32(len(b)), data: &b[0]}
}

func (b *dataBlob) take() []byte {
	if b.data == nil {
		return nil
	}
	out := append([]byte(nil), unsafe.Slice(b.data, b.size)...)
	procLocalFree.Call(uintptr(unsafe.Pointer(b.data)))
	return out
}

// Protect encrypts plaintext for the current user.
func Protect(plaintext []byte) ([]byte, error) {
	var out dataBlob
	r, _, err := procProtectData.Call(uintptr(unsafe.Pointer(blobOf(plaintext))), 0, 0, 0, 0, cryptprotectUIForbidden, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, err
	}
	return out.take(), nil
}

// Unprotect decrypts data produced by Protect for the same user.
func Unprotect(ciphertext []byte) ([]byte, error) {
	var out dataBlob
	r, _, err := procUnprotectData.Call(uintptr(unsafe.Pointer(blobOf(ciphertext))), 0, 0, 0, 0, cryptprotectUIForbidden, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, err
	}
	return out.take(), nil
}
