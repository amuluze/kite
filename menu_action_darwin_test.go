//go:build darwin && !ios

package kite

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestMenuItemActionConversionAndPrecedence(t *testing.T) {
	var dispatched []ui.MenuAction
	customCalled := 0
	items := []MenuItem{
		{Title: "Copy", Action: ui.MenuActionCopy, OnClick: func() { customCalled += 100 }},
		{Title: "Custom", OnClick: func() { customCalled++ }},
		{Title: "Sub", Items: []MenuItem{{Title: "Paste", Action: ui.MenuActionPaste}}},
	}
	specs := nativeMenuItems(items, func(a ui.MenuAction) { dispatched = append(dispatched, a) })
	specs[0].OnClick() // Action overrides explicit OnClick
	specs[1].OnClick() // Non-Action item keeps OnClick
	specs[2].Items[0].OnClick()

	if customCalled != 1 {
		t.Fatalf("custom callbacks count = %d, want 1", customCalled)
	}
	if len(dispatched) != 2 || dispatched[0] != ui.MenuActionCopy || dispatched[1] != ui.MenuActionPaste {
		t.Fatalf("dispatched actions = %v, want [Copy Paste]", dispatched)
	}
}
