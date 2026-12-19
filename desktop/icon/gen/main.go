// Command gen writes the app icon into the Windows resource objects the
// Go linker picks up, and as the panel's web icon and the installer's icon.
// Run it with go generate.
package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"os"

	"github.com/yulunwang/orrery/desktop/icon"
)

func main() {
	write("../../core/server/icon.png", icon.App(180, 0))
	var images [][]byte
	sizes := []int{16, 20, 24, 32, 48, 256}
	for _, size := range sizes {
		images = append(images, icon.App(size, icon.Corner))
	}
	write("../../installer/orrery.ico", iconFile(sizes, images))
	// The relocation type is IMAGE_REL_AMD64_ADDR32NB. Both programs carry the
	// icon.
	object := resourceObject(0x8664, 3, sizes, images)
	write("../../cmd/orrery/rsrc_windows_amd64.syso", object)
	write("../../cmd/orrery-desktop/rsrc_windows_amd64.syso", object)
}

// iconFile builds a .ico file of PNG images.
func iconFile(sizes []int, images [][]byte) []byte {
	le := binary.LittleEndian
	ico := le.AppendUint16(nil, 0)
	ico = le.AppendUint16(ico, 1)
	ico = le.AppendUint16(ico, uint16(len(images)))
	offset := 6 + 16*len(images)
	for i, img := range images {
		ico = append(ico, byte(sizes[i]), byte(sizes[i]), 0, 0) // 256 wraps to 0, as the format wants
		ico = le.AppendUint16(ico, 1)
		ico = le.AppendUint16(ico, 32)
		ico = le.AppendUint32(ico, uint32(len(img)))
		ico = le.AppendUint32(ico, uint32(offset))
		offset += len(img)
	}
	return append(ico, bytes.Join(images, nil)...)
}

func write(name string, data []byte) {
	if err := os.WriteFile(name, data, 0o644); err != nil {
		log.Fatal(err)
	}
}

const (
	typeIcon      = 3
	typeGroupIcon = 14
	langEnglish   = 0x409
	subdirectory  = 1 << 31
)

// resourceObject builds a COFF object whose .rsrc section holds the images
// and an icon group, icon.Resource, listing them.
func resourceObject(machine, reloc uint16, sizes []int, images [][]byte) []byte {
	le := binary.LittleEndian

	group := le.AppendUint16(nil, 0)
	group = le.AppendUint16(group, 1)
	group = le.AppendUint16(group, uint16(len(images)))
	for i, img := range images {
		group = append(group, byte(sizes[i]), byte(sizes[i]), 0, 0) // 256 wraps to 0, as the format wants
		group = le.AppendUint16(group, 1)
		group = le.AppendUint16(group, 32)
		group = le.AppendUint32(group, uint32(len(img)))
		group = le.AppendUint16(group, uint16(i+1))
	}

	// Directories come first: types, then names, then one language each.
	const header, entry, dataEntry = 16, 8, 16
	n := len(images)
	icons := header + 2*entry
	groups := icons + header + n*entry
	langs := groups + header + entry
	entries := langs + (n+1)*(header+entry)
	data := entries + (n+1)*dataEntry

	var sec []byte
	dir := func(count int) { sec = append(append(sec, make([]byte, header-2)...), byte(count), 0) }
	item := func(id, offset int) { sec = le.AppendUint32(le.AppendUint32(sec, uint32(id)), uint32(offset)) }
	dir(2)
	item(typeIcon, icons|subdirectory)
	item(typeGroupIcon, groups|subdirectory)
	dir(n)
	for i := range n {
		item(i+1, langs+i*(header+entry)|subdirectory)
	}
	dir(1)
	item(icon.Resource, langs+n*(header+entry)|subdirectory)
	for i := range n + 1 {
		dir(1)
		item(langEnglish, entries+i*dataEntry)
	}
	var blob []byte
	var relocs []int
	for _, res := range append(append([][]byte{}, images...), group) {
		relocs = append(relocs, len(sec))
		sec = le.AppendUint32(sec, uint32(data+len(blob)))
		sec = le.AppendUint32(sec, uint32(len(res)))
		sec = append(sec, make([]byte, 8)...)
		blob = append(blob, res...)
		blob = append(blob, make([]byte, -len(blob)&7)...)
	}
	sec = append(sec, blob...)

	const fileHeader, sectionHeader, relocSize = 20, 40, 10
	raw := fileHeader + sectionHeader
	symbols := raw + len(sec) + len(relocs)*relocSize
	var out bytes.Buffer
	w := func(v any) { binary.Write(&out, le, v) }
	w([]uint16{machine, 1})
	w([]uint32{0, uint32(symbols), 1})
	w([]uint16{0, 0})
	out.WriteString(".rsrc\x00\x00\x00")
	w([]uint32{0, 0, uint32(len(sec)), uint32(raw), uint32(raw + len(sec)), 0})
	w([]uint16{uint16(len(relocs)), 0})
	w(uint32(0x40000040)) // initialized data, readable
	out.Write(sec)
	for _, at := range relocs {
		w([]uint32{uint32(at), 0})
		w(reloc)
	}
	out.WriteString(".rsrc\x00\x00\x00")
	w(uint32(0))
	w([]uint16{1, 0})
	out.Write([]byte{3, 0}) // static, no auxiliary records
	w(uint32(4))            // empty string table
	return out.Bytes()
}
