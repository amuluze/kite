//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCursorObjectsResolveForAllKinds(t *testing.T) {
	// NSCursor singletons return nil until NSApplication sharedApplication exists.
	a := NewApp()
	defer send(a.app, "setDelegate:", 0)
	for _, kind := range []ui.CursorKind{ui.CursorArrow, ui.CursorIBeam, ui.CursorPointingHand, ui.CursorKind(99)} {
		cur := cursorObjectForKind(kind)
		if cur == 0 {
			t.Fatalf("cursorObjectForKind(%v) returned nil NSCursor", kind)
		}
		if !sendBool(cur, "respondsToSelector:", uintptr(sel("set"))) {
			t.Fatalf("NSCursor for kind %v does not respond to set", kind)
		}
	}
	// Distinct system cursors for distinct kinds.
	arrow := cursorObjectForKind(ui.CursorArrow)
	ibeam := cursorObjectForKind(ui.CursorIBeam)
	hand := cursorObjectForKind(ui.CursorPointingHand)
	if arrow == ibeam || arrow == hand || ibeam == hand {
		t.Fatal("expected distinct NSCursor objects for Arrow, IBeam, and PointingHand")
	}
}
