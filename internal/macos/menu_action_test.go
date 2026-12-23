//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestNativeAppPerformMenuActionSelectsOpenWindowCallback(t *testing.T) {
	var got []ui.MenuAction
	w1 := &Window{state: &viewState{callbacks: Callbacks{OnMenuAction: func(a ui.MenuAction) { got = append(got, a+10) }}}}
	wClosed := &Window{state: &viewState{callbacks: Callbacks{OnMenuAction: func(a ui.MenuAction) { got = append(got, 99) }}}}
	wClosed.closed.Store(true)
	w2 := &Window{state: &viewState{callbacks: Callbacks{OnMenuAction: func(a ui.MenuAction) { got = append(got, a) }}}}

	// a.app == 0 skips AppKit keyWindow queries and exercises open-window order.
	a := &App{windows: []*Window{w1, wClosed, w2}}
	if !a.PerformMenuAction(ui.MenuActionCopy) {
		t.Fatal("PerformMenuAction reported no handler")
	}
	if len(got) != 1 || got[0] != ui.MenuActionCopy {
		t.Fatalf("got %v, want [MenuActionCopy] from most recent open window", got)
	}

	// Closed and nil-callback windows are skipped; nil App returns false.
	w2.state = &viewState{callbacks: Callbacks{OnMenuAction: nil}}
	if !a.PerformMenuAction(ui.MenuActionCut) {
		t.Fatal("expected fallback to older open window with a menu handler")
	}
	if len(got) != 2 || got[1] != ui.MenuActionCut+10 {
		t.Fatalf("fallback did not reach older open window with handler: %v", got)
	}
	var nilApp *App
	if nilApp.PerformMenuAction(ui.MenuActionCopy) {
		t.Fatal("nil App reported handled")
	}
	empty := &App{}
	if empty.PerformMenuAction(ui.MenuActionCopy) {
		t.Fatal("app without windows reported handled")
	}
}
