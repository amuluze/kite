//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCursorObjectsResolveForAllKinds(t *testing.T) {
	runMainThreadUnitChild(t, "cursor")
}

func checkCursorObjects(a *App) error {
	// NSCursor singletons return nil until NSApplication sharedApplication exists.
	for _, kind := range []ui.CursorKind{ui.CursorArrow, ui.CursorIBeam, ui.CursorPointingHand, ui.CursorKind(99)} {
		cur := cursorObjectForKind(kind)
		if cur == 0 {
			return fmt.Errorf("cursorObjectForKind(%v) returned nil NSCursor", kind)
		}
		if !sendBool(cur, "respondsToSelector:", uintptr(sel("set"))) {
			return fmt.Errorf("NSCursor for kind %v does not respond to set", kind)
		}
	}
	// Distinct system cursors for distinct kinds.
	arrow := cursorObjectForKind(ui.CursorArrow)
	ibeam := cursorObjectForKind(ui.CursorIBeam)
	hand := cursorObjectForKind(ui.CursorPointingHand)
	if arrow == ibeam || arrow == hand || ibeam == hand {
		return fmt.Errorf("expected distinct NSCursor objects for Arrow, IBeam, and PointingHand")
	}
	return nil
}
