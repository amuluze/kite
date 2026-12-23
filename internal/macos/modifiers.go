//go:build darwin && !ios

package macos

import "github.com/amuluze/kite/ui"

// modifiersFromFlags maps AppKit NSEventModifierFlags bits (device-independent
// masks 17-20) to ui.Modifiers.
func modifiersFromFlags(flags uintptr) ui.Modifiers {
	var mods ui.Modifiers
	if flags&(1<<17) != 0 {
		mods |= ui.ModShift
	}
	if flags&(1<<18) != 0 {
		mods |= ui.ModCtrl
	}
	if flags&(1<<19) != 0 {
		mods |= ui.ModAlt
	}
	if flags&(1<<20) != 0 {
		mods |= ui.ModCmd
	}
	return mods
}
