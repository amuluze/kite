package terminal

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestConvertKeyMapsNamedKeysModifiersAndText(t *testing.T) {
	cases := []struct {
		name string
		ev   ui.KeyEvent
		want KeyEvent
	}{
		{"enter", ui.KeyEvent{Key: "Enter"}, KeyEvent{Key: KeyEnter}},
		{"shift left", ui.KeyEvent{Key: "Left", Mods: ui.ModShift}, KeyEvent{Key: KeyLeft, Mods: Shift}},
		{"f12", ui.KeyEvent{Key: "F12"}, KeyEvent{Key: KeyF12}},
		{"modifier only", ui.KeyEvent{Key: "Shift"}, KeyEvent{Key: KeyShiftLeft}},
		{"f13 stays unknown", ui.KeyEvent{Key: "F13"}, KeyEvent{}},
		{"plain text", ui.KeyEvent{Text: "é"}, KeyEvent{Text: "é", Typed: "é"}},
		{"shift text is typed", ui.KeyEvent{Text: "A", Mods: ui.ModShift}, KeyEvent{Mods: Shift, Text: "A", Typed: "A"}},
		{"ctrl chord keeps text but is not typed", ui.KeyEvent{Text: "c", Mods: ui.ModCtrl}, KeyEvent{Mods: Ctrl, Text: "c"}},
		{"alt chord", ui.KeyEvent{Text: "f", Mods: ui.ModAlt}, KeyEvent{Mods: Alt, Text: "f"}},
		{"meta chord", ui.KeyEvent{Text: "v", Mods: ui.ModCmd}, KeyEvent{Mods: Meta, Text: "v"}},
		{"named key with ctrl keeps text", ui.KeyEvent{Key: "Left", Text: "\x1b[1;5D", Mods: ui.ModCtrl}, KeyEvent{Key: KeyLeft, Mods: Ctrl, Text: "\x1b[1;5D"}},
		{"repeat", ui.KeyEvent{Key: "Backspace", Repeat: true}, KeyEvent{Key: KeyBackspace, Repeat: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := convertKey(tc.ev); got != tc.want {
				t.Fatalf("convertKey(%+v) = %+v, want %+v", tc.ev, got, tc.want)
			}
		})
	}
}
