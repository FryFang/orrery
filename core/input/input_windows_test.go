package input

import (
	"testing"
	"unsafe"
)

// TestSizes holds the structures to the size of INPUT, which Windows checks.
func TestSizes(t *testing.T) {
	want := uintptr(40)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 28
	}
	if m, k := unsafe.Sizeof(mouseEvent{}), unsafe.Sizeof(keyEvent{}); m != want || k != want {
		t.Fatalf("mouse %d, key %d, want %d", m, k, want)
	}
}
