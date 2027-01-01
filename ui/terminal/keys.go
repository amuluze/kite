package terminal

import (
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

// Experimental: Modifiers is a bitset of keyboard modifiers.
type Modifiers uint8

// Keyboard modifiers. Meta is Command on macOS.
const (
	Shift Modifiers = 1 << iota
	Ctrl
	Alt
	Meta
)

// Experimental: Key is a normalized, platform-independent key identity.
type Key uint16

// Named keys. Printable input keeps KeyUnknown and carries its characters in
// KeyEvent.Text and KeyEvent.Typed.
const (
	KeyUnknown Key = iota
	KeyEnter
	KeyTab
	KeySpace
	KeyEscape
	KeyBackspace
	KeyDelete
	KeyInsert
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyShiftLeft
	KeyShiftRight
	KeyCtrlLeft
	KeyCtrlRight
	KeyAltLeft
	KeyAltRight
	KeyMetaLeft
	KeyMetaRight
)

// Experimental: KeyEvent is one key press in terminal vocabulary, independent
// of the host window toolkit.
type KeyEvent struct {
	Key    Key
	Mods   Modifiers
	Repeat bool
	// Text holds the characters the chord produced, even with Ctrl, Alt or
	// Meta held; emulators use it for Ctrl+letter and Alt+letter sequences.
	Text string
	// Typed holds the characters to insert; it is empty when Ctrl, Alt or
	// Meta is held.
	Typed string
}

// Experimental: KeyDecision is what a View does with a key press.
type KeyDecision uint8

// Key decisions.
const (
	// KeyForward encodes the press and sends it to Driver.WriteKey.
	KeyForward KeyDecision = iota
	// KeyBubble leaves the press unconsumed so ancestors handle it as an app shortcut.
	KeyBubble
	// KeySwallow consumes the press without sending anything.
	KeySwallow
	// KeyPaste reads the engine clipboard and sends it to Driver.Paste.
	KeyPaste
)

// Experimental: KeyFilter lets the embedder route chords to the app instead
// of the driver. When nil, Meta chords bubble except Meta+V, which pastes.
type KeyFilter func(ev KeyEvent) KeyDecision

var namedKeys = map[string]Key{
	"Enter": KeyEnter, "Tab": KeyTab, "Escape": KeyEscape, "Backspace": KeyBackspace,
	"Delete": KeyDelete, "Insert": KeyInsert, "Up": KeyUp, "Down": KeyDown,
	"Left": KeyLeft, "Right": KeyRight, "Home": KeyHome, "End": KeyEnd,
	"PageUp": KeyPageUp, "PageDown": KeyPageDown, "Space": KeySpace, " ": KeySpace,
	"Shift": KeyShiftLeft, "Control": KeyCtrlLeft, "Ctrl": KeyCtrlLeft,
	"Alt": KeyAltLeft, "Option": KeyAltLeft, "Meta": KeyMetaLeft, "Cmd": KeyMetaLeft,
	"Command": KeyMetaLeft, "Super": KeyMetaLeft,
}

// convertKey maps a Kite key event into terminal vocabulary.
func convertKey(ev ui.KeyEvent) KeyEvent {
	var mods Modifiers
	if ev.Mods&ui.ModShift != 0 {
		mods |= Shift
	}
	if ev.Mods&ui.ModCtrl != 0 {
		mods |= Ctrl
	}
	if ev.Mods&ui.ModAlt != 0 {
		mods |= Alt
	}
	if ev.Mods&ui.ModCmd != 0 {
		mods |= Meta
	}
	out := KeyEvent{Mods: mods, Repeat: ev.Repeat}
	if k, ok := namedKeys[ev.Key]; ok {
		out.Key = k
		if ev.Text != "" && mods&(Ctrl|Alt|Meta) != 0 {
			out.Text = ev.Text
		}
		return out
	}
	if strings.HasPrefix(ev.Key, "F") {
		if n, err := strconv.Atoi(ev.Key[1:]); err == nil && n >= 1 && n <= 12 {
			out.Key = KeyF1 + Key(n-1)
			return out
		}
	}
	if ev.Text != "" {
		out.Text = ev.Text
		if mods&(Ctrl|Alt|Meta) == 0 {
			out.Typed = ev.Text
		}
	}
	return out
}
