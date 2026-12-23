//go:build darwin && !ios

package kite

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestNativeMenuItemConversionPreservesSubmenuSemantics(t *testing.T) {
	called := false
	// Empty non-nil Items slice is an explicit (possibly empty) submenu, not a
	// leaf command, and must stay non-nil after conversion.
	items := []MenuItem{
		{Title: "Leaf", Shortcut: "s", Modifiers: ui.ModAlt, Checked: true, Disabled: true, OnClick: func() { called = true }},
		{Title: "Empty Sub", Items: []MenuItem{}},
	}
	got := nativeMenuItems(items, nil, nil)
	if got[0].Items != nil || got[0].OnClick == nil || got[0].Modifiers != ui.ModAlt || !got[0].Checked || !got[0].Disabled || got[0].Shortcut != "s" {
		t.Fatalf("leaf conversion mismatch: %+v", got[0])
	}
	if got[1].Items == nil {
		t.Fatal("non-nil empty submenu Items became nil during conversion")
	}
	got[0].OnClick()
	if !called {
		t.Fatal("callback was not preserved by conversion")
	}

	var nilApp *App
	if err := nilApp.SetMenu(); err == nil {
		t.Fatal("nil root App.SetMenu should return an error")
	}
	if err := (&App{}).SetMenu(); err == nil {
		t.Fatal("uninitialized root App.SetMenu should return an error")
	}
}
