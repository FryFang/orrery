package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

func TestTrayIconIsAValidICO(t *testing.T) {
	ico := trayIcon(brassPalette)
	var header [3]uint16
	if err := binary.Read(bytes.NewReader(ico[:6]), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if header != [3]uint16{0, 1, 1} || ico[6] != 32 || ico[7] != 32 {
		t.Fatalf("bad ICO header: % x", ico[:8])
	}
	size := binary.LittleEndian.Uint32(ico[14:18])
	offset := binary.LittleEndian.Uint32(ico[18:22])
	if int(offset+size) != len(ico) {
		t.Fatalf("image entry %d+%d does not match file size %d", offset, size, len(ico))
	}
	img, err := png.Decode(bytes.NewReader(ico[offset:]))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := img.At(16, 16).RGBA(); a != 0xffff {
		t.Error("the centre should be opaque")
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("the corner should be transparent")
	}
}
