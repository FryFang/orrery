// Package icon draws the icon of the app and of its tray.
package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

//go:generate go run ./gen

// Resource is the ID of the app icon in the executable's resources.
const Resource = 1

// Corner is the corner radius of the icon's tile as a share of its size.
const Corner = 0.225

var (
	space = color.RGBA{0x0e, 0x11, 0x16, 0xff}
	ring  = color.RGBA{0xec, 0xe6, 0xd8, 0xff}
)

// palette colours the planet's lit and shaded sides and its moon.
type palette struct{ lit, shade, moon color.RGBA }

var (
	brassPalette = palette{
		lit:   color.RGBA{0xd9, 0xa8, 0x4c, 0xff},
		shade: color.RGBA{0xa6, 0x77, 0x2b, 0xff},
		moon:  color.RGBA{0x5f, 0xb3, 0xd9, 0xff},
	}
	bluePalette = palette{
		lit:   color.RGBA{0x5f, 0xb3, 0xd9, 0xff},
		shade: color.RGBA{0x35, 0x7a, 0x9b, 0xff},
		moon:  color.RGBA{0xd9, 0xa8, 0x4c, 0xff},
	}
	greyPalette = palette{
		lit:   color.RGBA{0xa3, 0x9f, 0x95, 0xff},
		shade: color.RGBA{0x74, 0x71, 0x6a, 0xff},
		moon:  color.RGBA{0xa3, 0x9f, 0x95, 0xff},
	}
	orangePalette = palette{
		lit:   color.RGBA{0xf0, 0x8a, 0x4b, 0xff},
		shade: color.RGBA{0xb9, 0x5c, 0x26, 0xff},
		moon:  color.RGBA{0xf0, 0x8a, 0x4b, 0xff},
	}
)

// The tray shows the host's state by the planet's colour: its own when ready,
// and grey when locked, as nothing can connect then. They are drawn when the
// tray first needs them.
var (
	Ready     = sync.OnceValue(func() []byte { return trayIcon(brassPalette) })
	Streaming = sync.OnceValue(func() []byte { return trayIcon(bluePalette) })
	Locked    = sync.OnceValue(func() []byte { return trayIcon(greyPalette) })
	Attention = sync.OnceValue(func() []byte { return trayIcon(orangePalette) })
)

// trayIcon is the icon as a 32 × 32 ICO file holding a PNG image, with the
// detail of a smaller one because Windows shrinks it for the tray.
func trayIcon(p palette) []byte {
	const size = 32
	pngData := encodePNG(drawIcon(size, Corner, p, smallDetail))
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, []uint16{0, 1, 1})
	ico.Write([]byte{size, size, 0, 0})
	binary.Write(&ico, binary.LittleEndian, []uint16{1, 32})
	binary.Write(&ico, binary.LittleEndian, []uint32{uint32(len(pngData)), 22})
	ico.Write(pngData)
	return ico.Bytes()
}

// App is the icon as a PNG. Phones round the corners of a square tile
// themselves, so theirs has corner 0.
func App(size int, corner float64) []byte {
	d := largeDetail
	switch {
	case size <= 24:
		d = smallDetail
	case size <= 48:
		d = mediumDetail
	}
	return encodePNG(drawIcon(size, corner, brassPalette, d))
}

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// detail sets the ring's thickness, the moon's radius and the gap between
// parts, on a 120-unit tile. Smaller icons need bolder parts.
type detail struct{ line, moon, gap float64 }

var (
	largeDetail  = detail{6.5, 9.5, 3.4}
	mediumDetail = detail{7.5, 11, 4}
	smallDetail  = detail{9, 13, 5}
)

// drawIcon draws a planet rising from the tile's lower left corner, a tilted
// ring around it and a moon riding on the ring.
func drawIcon(size int, corner float64, p palette, d detail) image.Image {
	const (
		unit    = 120.0
		samples = 8
	)
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scale := unit / float64(size)
	for py := range size {
		for px := range size {
			var sum [4]int
			for s := range samples * samples {
				x := (float64(px) + (float64(s%samples)+0.5)/samples) * scale
				y := (float64(py) + (float64(s/samples)+0.5)/samples) * scale
				if outsideTile(x, y, unit/2, corner*unit) {
					continue
				}
				c := iconAt(x, y, p, d)
				for i, v := range []uint8{c.R, c.G, c.B, c.A} {
					sum[i] += int(v)
				}
			}
			const n = samples * samples
			img.SetRGBA(px, py, color.RGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), uint8(sum[3] / n)})
		}
	}
	return img
}

// outsideTile reports whether a point falls outside a rounded square of the
// given half size and corner radius.
func outsideTile(x, y, half, corner float64) bool {
	dx := math.Max(math.Abs(x-half)-(half-corner), 0)
	dy := math.Max(math.Abs(y-half)-(half-corner), 0)
	return corner > 0 && math.Hypot(dx, dy) > corner
}

// iconAt returns the icon's colour at a point on the 120-unit tile.
func iconAt(x, y float64, p palette, d detail) color.RGBA {
	const (
		planetX, planetY, planetRadius = 40, 83, 48
		ringA, ringB                   = 76.5, 21.5
		tilt                           = 24 * math.Pi / 180
		moonAngle                      = -36 * math.Pi / 180
		nearSide                       = 0.22 // how much thicker the ring is in front
	)
	px, py := x-planetX, y-planetY
	// u and v run along and across the tilted ring.
	u := px*math.Cos(tilt) - py*math.Sin(tilt)
	v := px*math.Sin(tilt) + py*math.Cos(tilt)

	toMoon := math.Hypot(u-ringA*math.Cos(moonAngle), v-ringB*math.Sin(moonAngle))
	if toMoon <= d.moon {
		return p.moon
	}
	if toMoon <= d.moon+d.gap {
		return space
	}

	toRing, angle := ellipseDistance(u, v, ringA, ringB)
	half := d.line * (1 + nearSide*math.Sin(angle)) / 2
	inPlanet := math.Hypot(px, py) <= planetRadius
	inFront := v >= 0
	switch {
	case toRing <= half && (inFront || !inPlanet):
		return ring
	case !inPlanet || inFront && toRing <= half+d.gap:
		return space
	case math.Hypot(px+12, py+10) <= planetRadius+1:
		return p.lit
	default:
		return p.shade
	}
}

// ellipseDistance returns the distance from a point to an ellipse centred on
// the origin, and the angle parameter of the nearest point on it.
func ellipseDistance(x, y, a, b float64) (distance, angle float64) {
	t := math.Atan2(y/b, x/a)
	for range 6 { // Newton steps
		sin, cos := math.Sincos(t)
		dx, dy := a*cos-x, b*sin-y
		slope := -dx*a*sin + dy*b*cos
		curve := a*a*sin*sin + b*b*cos*cos - dx*a*cos - dy*b*sin
		if math.Abs(curve) < 1e-6 {
			break
		}
		t -= max(-0.3, min(0.3, slope/curve))
	}
	return math.Hypot(x-a*math.Cos(t), y-b*math.Sin(t)), t
}
