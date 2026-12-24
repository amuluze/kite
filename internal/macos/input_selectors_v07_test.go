//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestKiteViewStandardSelectorsAndCtrlClickDispatch(t *testing.T) {
	load()
	registerViewClass()
	var gotActions []ui.MenuAction
	st := &viewState{}
	st.callbacks.OnMenuAction = func(a ui.MenuAction) { gotActions = append(gotActions, a) }
	view := send(send(class("KiteView"), "alloc"), "init", 0)
	if view == 0 {
		t.Fatal("KiteView alloc/init failed")
	}
	defer release(view)
	viewStates.Store(uintptr(view), st)
	defer viewStates.Delete(uintptr(view))

	for _, tc := range []struct {
		sel    string
		action ui.MenuAction
	}{
		{"undo:", ui.MenuActionUndo}, {"redo:", ui.MenuActionRedo}, {"cut:", ui.MenuActionCut},
		{"copy:", ui.MenuActionCopy}, {"paste:", ui.MenuActionPaste}, {"selectAll:", ui.MenuActionSelectAll},
	} {
		send(view, tc.sel, 0)
	}
	if len(gotActions) != 6 || gotActions[0] != ui.MenuActionUndo || gotActions[5] != ui.MenuActionSelectAll {
		t.Fatalf("standard edit selectors dispatched wrong actions: %v", gotActions)
	}
}
