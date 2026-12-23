//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestKeyEventControlLetterShortcuts(t *testing.T) {
	for code, want := range map[uint16]string{
		0:  "a",
		6:  "z",
		7:  "x",
		8:  "c",
		9:  "v",
		25: "y",
	} {
		ev := keyEvent(code, string(rune(code)), ui.ModCtrl, false)
		if ev.Key != "" || ev.Text != want {
			t.Fatalf("Ctrl key code %d -> Key=%q Text=%q, want Text=%q", code, ev.Key, ev.Text, want)
		}
	}
}
