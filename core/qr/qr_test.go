package qr

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReedSolomon(t *testing.T) {
	data := []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}
	want := []byte{196, 35, 39, 119, 235, 215, 231, 226, 93, 23}
	if got := reedSolomon(data, 10); !bytes.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFormatBits(t *testing.T) {
	if got := formatBits(0); got != 0b111011111000100 {
		t.Fatalf("level L, mask 0: got %015b", got)
	}
	if got := formatBits(7); got != 0b110100101110110 {
		t.Fatalf("level L, mask 7: got %015b", got)
	}
}

func TestEncodeSizes(t *testing.T) {
	for length, size := range map[int]int{1: 21, 17: 21, 18: 25, 53: 29, 78: 33, 106: 37} {
		code, err := Encode(strings.Repeat("a", length))
		if err != nil || len(code) != size || len(code.Rows()[0]) != size {
			t.Errorf("%d bytes: size %d, err %v; want size %d", length, len(code), err, size)
		}
	}
	if _, err := Encode(strings.Repeat("a", 107)); !errors.Is(err, ErrTooLong) {
		t.Errorf("107 bytes: got %v, want ErrTooLong", err)
	}
}
