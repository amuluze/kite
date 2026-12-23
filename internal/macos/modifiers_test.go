//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestModifiersFromFlags(t *testing.T) {
	const otherFlag = uintptr(1 << 1) // CapsLock or other non-device mask bits ignored
	cases := []struct {
		flags uintptr
		want  ui.Modifiers
	}{
		{otherFlag, 0},
		{1 << 17, ui.ModShift},
		{1 << 18, ui.ModCtrl},
		{1 << 19, ui.ModAlt},
		{1 << 20, ui.ModCmd},
		{(1 << 17) | (1 << 20) | otherFlag, ui.ModShift | ui.ModCmd},
		{(1 << 18) | (1 << 19), ui.ModCtrl | ui.ModAlt},
	}
	for _, tc := range cases {
		if got := modifiersFromFlags(tc.flags); got != tc.want {
			t.Fatalf("modifiersFromFlags(%#x) = %v, want %v", tc.flags, got, tc.want)
		}
	}
}
