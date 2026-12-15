// Package qr encodes short texts, such as the panel's address, as QR codes.
//
// It covers versions 1 to 5 at error correction level L (ISO/IEC 18004),
// which hold up to 106 bytes in a single error correction block.
package qr

import "errors"

// ErrTooLong means the text does not fit in the largest supported code.
var ErrTooLong = errors.New("text is too long for a QR code")

// versions lists the data and error correction codewords of versions 1 to 5.
var versions = []struct{ data, ecc int }{{19, 7}, {34, 10}, {55, 15}, {80, 20}, {108, 26}}

// Code is a QR code's modules by row and column; true is dark. It has no
// quiet zone, so leave four light modules around it.
type Code [][]bool

// Rows renders the code as one string of 0s and 1s per row.
func (c Code) Rows() []string {
	rows := make([]string, len(c))
	for y, row := range c {
		b := make([]byte, len(row))
		for x, dark := range row {
			b[x] = '0'
			if dark {
				b[x] = '1'
			}
		}
		rows[y] = string(b)
	}
	return rows
}

// Encode returns the smallest QR code holding text.
func Encode(text string) (Code, error) {
	for i, v := range versions {
		// The mode, length and terminator take two bytes.
		if len(text) > v.data-2 {
			continue
		}
		data := dataCodewords(text, v.data)
		bits := append(data, reedSolomon(data, v.ecc)...)
		return draw(i+1, bits), nil
	}
	return nil, ErrTooLong
}

// dataCodewords packs text in byte mode and pads it to size.
func dataCodewords(text string, size int) []byte {
	out := make([]byte, 0, size)
	prev := byte(0b0100) // byte mode
	for _, b := range append([]byte{byte(len(text))}, text...) {
		out = append(out, prev<<4|b>>4)
		prev = b & 0x0f
	}
	out = append(out, prev<<4)
	for pad := byte(0xec); len(out) < size; pad ^= 0xec ^ 0x11 {
		out = append(out, pad)
	}
	return out
}

// reedSolomon returns data's n error correction codewords over GF(256).
func reedSolomon(data []byte, n int) []byte {
	generator := make([]byte, n)
	generator[n-1] = 1
	root := byte(1)
	for range n {
		for i := range generator {
			generator[i] = multiply(generator[i], root)
			if i+1 < n {
				generator[i] ^= generator[i+1]
			}
		}
		root = multiply(root, 2)
	}
	rem := make([]byte, n)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[n-1] = 0
		for i, g := range generator {
			rem[i] ^= multiply(g, factor)
		}
	}
	return rem
}

func multiply(a, b byte) byte {
	var p byte
	for ; b > 0; b >>= 1 {
		if b&1 == 1 {
			p ^= a
		}
		carry := a & 0x80
		a <<= 1
		if carry != 0 {
			a ^= 0x1d
		}
	}
	return p
}

// draw places the fixed patterns and codewords, trying each mask and keeping
// the easiest to scan.
func draw(version int, codewords []byte) Code {
	size := 17 + 4*version
	code, fixed := newGrid(size), newGrid(size)
	set := func(x, y int, dark bool) { code[y][x], fixed[y][x] = dark, true }

	for i := range size {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	for _, f := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				x, y, d := f[0]+dx, f[1]+dy, max(dx, -dx, dy, -dy)
				if x >= 0 && x < size && y >= 0 && y < size {
					set(x, y, d != 2 && d != 4)
				}
			}
		}
	}
	if version > 1 {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				set(size-7+dx, size-7+dy, max(dx, -dx, dy, -dy) != 1)
			}
		}
	}
	drawFormat(set, size, 0)

	bit := 0
	for right := size - 1; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for i := range size {
			y := i
			if (right+1)&2 == 0 {
				y = size - 1 - i
			}
			for x := right; x > right-2; x-- {
				if !fixed[y][x] && bit < len(codewords)*8 {
					code[y][x] = codewords[bit/8]>>(7-bit%8)&1 == 1
					bit++
				}
			}
		}
	}

	var best Code
	for mask := range masks {
		masked := newGrid(size)
		for y := range size {
			for x := range size {
				masked[y][x] = code[y][x] != (!fixed[y][x] && masks[mask](x, y))
			}
		}
		drawFormat(func(x, y int, dark bool) { masked[y][x] = dark }, size, mask)
		if best == nil || penalty(masked) < penalty(best) {
			best = masked
		}
	}
	return best
}

func newGrid(size int) Code {
	g := make(Code, size)
	for i := range g {
		g[i] = make([]bool, size)
	}
	return g
}

var masks = []func(x, y int) bool{
	func(x, y int) bool { return (x+y)%2 == 0 },
	func(x, y int) bool { return y%2 == 0 },
	func(x, y int) bool { return x%3 == 0 },
	func(x, y int) bool { return (x+y)%3 == 0 },
	func(x, y int) bool { return (x/3+y/2)%2 == 0 },
	func(x, y int) bool { return x*y%2+x*y%3 == 0 },
	func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 },
	func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 },
}

// formatBits is the protected level and mask number, for level L.
func formatBits(mask int) int {
	data := 0b01<<3 | mask
	rem := data
	for range 10 {
		rem = rem<<1 ^ (rem>>9)*0x537
	}
	return (data<<10 | rem) ^ 0x5412
}

// drawFormat writes both copies of the format bits and the dark module.
func drawFormat(set func(x, y int, dark bool), size, mask int) {
	bits := formatBits(mask)
	get := func(i int) bool { return bits>>i&1 == 1 }
	for i := range 6 {
		set(8, i, get(i))
	}
	set(8, 7, get(6))
	set(8, 8, get(7))
	set(7, 8, get(8))
	for i := 9; i < 15; i++ {
		set(14-i, 8, get(i))
	}
	for i := range 8 {
		set(size-1-i, 8, get(i))
	}
	for i := 8; i < 15; i++ {
		set(8, size-15+i, get(i))
	}
	set(8, size-8, true)
}

// penalty scores how hard a code is to scan: long runs and solid squares of
// one colour. Any mask is valid, so the standard's rarer patterns are left out.
func penalty(c Code) int {
	score, size := 0, len(c)
	for i := range size {
		row, col := 0, 0
		for j := range size {
			if j > 0 && c[i][j] == c[i][j-1] {
				row++
			} else {
				row = 1
			}
			if j > 0 && c[j][i] == c[j-1][i] {
				col++
			} else {
				col = 1
			}
			for _, run := range []int{row, col} {
				if run == 5 {
					score += 3
				} else if run > 5 {
					score++
				}
			}
			if i > 0 && j > 0 && c[i][j] == c[i-1][j] && c[i][j] == c[i][j-1] && c[i][j] == c[i-1][j-1] {
				score += 3
			}
		}
	}
	return score
}
