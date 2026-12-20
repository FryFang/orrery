// Command gen writes the app icon as the panel's web icon and the installer's
// icon. Run it with go generate. Given a version, it instead writes the icon and
// the version into the Windows resource objects that the Go linker picks up.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"unicode/utf16"

	"github.com/connect-orrery/orrery/desktop/icon"
)

func main() {
	var images [][]byte
	sizes := []int{16, 20, 24, 32, 48, 256}
	for _, size := range sizes {
		images = append(images, icon.App(size, icon.Corner))
	}
	if len(os.Args) == 2 {
		const amd64, reloc = 0x8664, 3 // IMAGE_REL_AMD64_ADDR32NB
		version, err := versionResource(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		object := resourceObject(amd64, reloc, append(iconResources(sizes, images), version))
		write("../../cmd/orrery/rsrc_windows_amd64.syso", object)
		write("../../cmd/orrery-desktop/rsrc_windows_amd64.syso", object)
		return
	}
	write("../../core/server/icon.png", icon.App(180, 0))
	write("../../installer/orrery.ico", iconFile(sizes, images))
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
	typeVersion   = 16
	langEnglish   = 0x409
	subdirectory  = 1 << 31
)

// resource is one entry of a program's resources.
type resource struct {
	kind, id int
	data     []byte
}

// iconResources are the images and an icon group, icon.Resource, listing them.
func iconResources(sizes []int, images [][]byte) []resource {
	le := binary.LittleEndian
	var all []resource
	group := le.AppendUint16(nil, 0)
	group = le.AppendUint16(group, 1)
	group = le.AppendUint16(group, uint16(len(images)))
	for i, img := range images {
		all = append(all, resource{typeIcon, i + 1, img})
		group = append(group, byte(sizes[i]), byte(sizes[i]), 0, 0) // 256 wraps to 0, as the format wants
		group = le.AppendUint16(group, 1)
		group = le.AppendUint16(group, 32)
		group = le.AppendUint32(group, uint32(len(img)))
		group = le.AppendUint16(group, uint16(i+1))
	}
	return append(all, resource{typeGroupIcon, icon.Resource, group})
}

// versionResource is what Windows shows as the program's name and version, such
// as 1.2.3.
func versionResource(version string) (resource, error) {
	var parts [3]uint16
	if n, err := fmt.Sscanf(version, "%d.%d.%d", &parts[0], &parts[1], &parts[2]); n != 3 {
		return resource{}, fmt.Errorf("the version must look like 1.2.3, not %q: %w", version, err)
	}
	le := binary.LittleEndian
	text := func(s string) []byte {
		var b []byte
		for _, c := range utf16.Encode([]rune(s + "\x00")) {
			b = le.AppendUint16(b, c)
		}
		return b
	}
	pad := func(b []byte) []byte { return append(b, make([]byte, -len(b)&3)...) }
	// block is a length, the length of its value, whether that is text, a key,
	// the value and more blocks, each of which starts at a multiple of 4 bytes.
	block := func(key string, value []byte, length int, isText uint16, children ...[]byte) []byte {
		b := le.AppendUint16(make([]byte, 2), uint16(length))
		b = pad(append(le.AppendUint16(b, isText), text(key)...))
		b = append(b, value...)
		for _, c := range children {
			b = append(pad(b), c...)
		}
		le.PutUint16(b, uint16(len(b)))
		return b
	}
	var texts [][]byte
	for _, t := range [][2]string{
		{"CompanyName", "Orrery contributors"}, {"FileDescription", "Orrery"}, {"FileVersion", version},
		{"LegalCopyright", "Apache License 2.0"}, {"ProductName", "Orrery"}, {"ProductVersion", version},
	} {
		value := text(t[1])
		texts = append(texts, block(t[0], value, len(value)/2, 1))
	}
	high, low := uint32(parts[0])<<16|uint32(parts[1]), uint32(parts[2])<<16
	var fixed []byte // VS_FIXEDFILEINFO
	const forWindows, program = 0x40004, 1
	for _, v := range []uint32{0xFEEF04BD, 0x10000, high, low, high, low, 0x3F, 0, forWindows, program, 0, 0, 0} {
		fixed = le.AppendUint32(fixed, v)
	}
	const unicode = 1200
	translation := le.AppendUint16(le.AppendUint16(nil, langEnglish), unicode)
	return resource{typeVersion, 1, block("VS_VERSION_INFO", fixed, len(fixed), 0,
		block("StringFileInfo", nil, 0, 1, block("040904B0", nil, 0, 1, texts...)),
		block("VarFileInfo", nil, 0, 1, block("Translation", translation, len(translation), 0)))}, nil
}

// resourceObject builds a COFF object whose .rsrc section holds the resources,
// which are in the order of their kind and id.
func resourceObject(machine, reloc uint16, all []resource) []byte {
	le := binary.LittleEndian
	var kinds []int
	count := map[int]int{}
	for _, r := range all {
		if count[r.kind]++; count[r.kind] == 1 {
			kinds = append(kinds, r.kind)
		}
	}

	// Directories come first: types, then names, then one language each.
	const header, entry, dataEntry = 16, 8, 16
	n := len(all)
	names := header + len(kinds)*entry
	langs := names + len(kinds)*header + n*entry
	entries := langs + n*(header+entry)
	data := entries + n*dataEntry

	var sec []byte
	dir := func(count int) { sec = append(append(sec, make([]byte, header-2)...), byte(count), 0) }
	item := func(id, offset int) { sec = le.AppendUint32(le.AppendUint32(sec, uint32(id)), uint32(offset)) }
	dir(len(kinds))
	for i, at := 0, names; i < len(kinds); i++ {
		item(kinds[i], at|subdirectory)
		at += header + count[kinds[i]]*entry
	}
	for i, r := range all {
		if i == 0 || all[i-1].kind != r.kind {
			dir(count[r.kind])
		}
		item(r.id, langs+i*(header+entry)|subdirectory)
	}
	for i := range n {
		dir(1)
		item(langEnglish, entries+i*dataEntry)
	}
	var blob []byte
	var relocs []int
	for _, r := range all {
		relocs = append(relocs, len(sec))
		sec = le.AppendUint32(sec, uint32(data+len(blob)))
		sec = le.AppendUint32(sec, uint32(len(r.data)))
		sec = append(sec, make([]byte, 8)...)
		blob = append(blob, r.data...)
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
