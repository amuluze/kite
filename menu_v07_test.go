package kite

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestDefaultMainMenuStructureShortcutsAndActions(t *testing.T) {
	menus := DefaultMainMenu()
	if len(menus) != 3 {
		t.Fatalf("DefaultMainMenu top menus = %d, want 3 (App, Edit, Window)", len(menus))
	}
	appM, editM, winM := menus[0], menus[1], menus[2]
	if appM.Title == "" || editM.Title != "Edit" || winM.Title != "Window" {
		t.Fatalf("menu titles = %q %q %q", appM.Title, editM.Title, winM.Title)
	}
	findItem := func(m Menu, title string) MenuItem {
		for _, it := range m.Items {
			if it.Title == title {
				return it
			}
		}
		return MenuItem{}
	}
	quit := findItem(appM, "Quit Kite")
	if quit.Selector != "terminate:" || quit.Shortcut != "q" || quit.Modifiers != ui.ModCmd {
		t.Fatalf("Quit item wrong: %+v", quit)
	}
	if quit.Key == "" {
		t.Fatalf("menu items for AppHandle control should carry Key: %+v", quit)
	}
	hide := findItem(appM, "Hide Kite")
	if hide.Selector != "hide:" || hide.Shortcut != "h" {
		t.Fatalf("Hide item wrong: %+v", hide)
	}
	if findItem(appM, "About Kite").Selector != "orderFrontStandardAboutPanel:" {
		t.Fatal("About item missing standard about selector")
	}
	// Edit uses ui.MenuAction built-ins with standard key equivalents.
	edits := map[string]ui.MenuAction{"Undo": ui.MenuActionUndo, "Redo": ui.MenuActionRedo, "Cut": ui.MenuActionCut, "Copy": ui.MenuActionCopy, "Paste": ui.MenuActionPaste, "Select All": ui.MenuActionSelectAll}
	for title, wantAct := range edits {
		it := findItem(editM, title)
		if it.Action != wantAct || it.Shortcut == "" || it.Modifiers&ui.ModCmd == 0 {
			t.Fatalf("Edit item %q = %+v, want Action=%v and Cmd shortcut", title, it, wantAct)
		}
	}
	redo := findItem(editM, "Redo")
	if redo.Modifiers&ui.ModShift == 0 {
		t.Fatalf("Redo should include Shift modifier: %+v", redo)
	}
	// Window items.
	mini := findItem(winM, "Minimize")
	closeIt := findItem(winM, "Close")
	if mini.Selector != "performMiniaturize:" || mini.Shortcut != "m" {
		t.Fatalf("Minimize wrong: %+v", mini)
	}
	if closeIt.Selector != "performClose:" || closeIt.Shortcut != "w" {
		t.Fatalf("Close must use performClose: with Cmd+W so OnShouldClose runs: %+v", closeIt)
	}

	// nativeMenuItems passes Key and Selector through.
	specs := nativeMenuItems(menus[0].Items, nil, nil)
	foundQuit := false
	for _, sp := range specs {
		if sp.Key == quit.Key {
			foundQuit = sp.Selector == "terminate:" && sp.Shortcut == "q"
		}
	}
	if !foundQuit {
		t.Fatal("nativeMenuItems dropped Key or Selector")
	}
}

func TestMenuHandleNilAndDefaultClosuresSafe(t *testing.T) {
	var nilHandle *MenuHandle
	if nilHandle.SetChecked(true) || nilHandle.SetDisabled(true) || nilHandle.SetTitle("X") {
		t.Fatal("nil MenuHandle must return false")
	}
	empty := &MenuHandle{}
	if empty.SetChecked(true) || empty.SetDisabled(false) || empty.SetTitle("Y") {
		t.Fatal("zero MenuHandle without closures must return false")
	}
	if got := (&App{}).DefaultMenuEnabled(); got {
		t.Fatal("zero-value App DefaultMenuEnabled should be false")
	}
	var nilApp *App
	if nilApp.MenuHandle("k") != nil || nilApp.DefaultMenuEnabled() {
		t.Fatal("nil App MenuHandle/DefaultMenuEnabled must be inert")
	}
}
