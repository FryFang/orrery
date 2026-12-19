// Package input moves the mouse and types on this PC, as its own mouse and
// keyboard would.
package input

import "errors"

// ErrBlocked means Windows kept the input from where it would have gone: the
// lock screen, a permission prompt or a window with administrator rights.
var ErrBlocked = errors.New("Windows did not let this through")

// Event is one thing to do. Only one of its parts is set; without any it does
// nothing.
type Event struct {
	// Move moves the mouse right and down, in points of 1/96 inch.
	Move [2]float64 `json:"move,omitzero"`
	// Scroll turns the wheel right and up. A notch is 120.
	Scroll [2]float64 `json:"scroll,omitzero"`
	// Button is "left" or "right". It stays down until an event without Down.
	Button string `json:"button,omitempty"`
	Down   bool   `json:"down,omitempty"`
	// Key is one of Keys, pressed and let go.
	Key string `json:"key,omitempty"`
	// Text is typed as it is, whatever the keyboard layout.
	Text string `json:"text,omitempty"`
}

// Keys are the keys and shortcuts an Event can press, as Windows virtual keys.
// There are no others, so that an Event cannot name a key nobody thought of.
var Keys = map[string][]uint16{
	"escape":    {0x1B},
	"tab":       {0x09},
	"backspace": {0x08},
	"enter":     {0x0D},
	"left":      {0x25},
	"up":        {0x26},
	"right":     {0x27},
	"down":      {0x28},
	"windows":   {0x5B},
	"copy":      {0x11, 'C'},
	"paste":     {0x11, 'V'},
	"undo":      {0x11, 'Z'},
	"all":       {0x11, 'A'},
	"tasks":     {0x5B, 0x09},
	"desktop":   {0x5B, 'D'},
	"quieter":   {0xAE},
	"louder":    {0xAF},
	"mute":      {0xAD},
	"play":      {0xB3},
}

// limit keeps a movement within what a hand can do at once.
func limit(v float64) float64 { return max(-5000, min(5000, v)) }

// whole returns the whole part of *rest plus v and keeps what is left for the
// next time, so that slow movements are not lost.
func whole(rest *float64, v float64) int32 {
	*rest += limit(v)
	n := int32(*rest)
	*rest -= float64(n)
	return n
}
