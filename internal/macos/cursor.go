//go:build darwin && !ios

package macos

import (
	"github.com/amuluze/kite/ui"
)

// cursorObjectForKind resolves an AppKit NSCursor instance without applying it.
func cursorObjectForKind(kind ui.CursorKind) id {
	cls := class("NSCursor")
	if cls == 0 {
		return 0
	}
	switch kind {
	case ui.CursorIBeam:
		return send(cls, "IBeamCursor")
	case ui.CursorPointingHand:
		return send(cls, "pointingHandCursor")
	case ui.CursorResizeLeftRight:
		return send(cls, "resizeLeftRightCursor")
	case ui.CursorResizeUpDown:
		return send(cls, "resizeUpDownCursor")
	default:
		return send(cls, "arrowCursor")
	}
}

// applyCursor sets the current AppKit cursor for this view. NSCursor singletons
// require NSApplication to be initialized (always true for Kite windows).
func applyCursor(kind ui.CursorKind) {
	cur := cursorObjectForKind(kind)
	if cur != 0 {
		send(cur, "set")
	}
}
