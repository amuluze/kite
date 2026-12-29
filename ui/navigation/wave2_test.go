package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestSidebarNavigationMenuAndDock(t *testing.T) {
	active := ui.NewSignal("home")
	changes := 0
	tt := ui.NewTester(func() {
		ui.Column().Width(220).Height(260).Children(func() {
			Sidebar([]SidebarItem{
				{ID: "home", Label: "Home"},
				{ID: "settings", Label: "Settings", Badge: "3"},
				{ID: "locked", Label: "Locked", Disabled: true, OnSelect: func() { changes += 100 }},
			}, active, SidebarOptions{Key: "sb", Title: "Nav", OnChange: func(string) { changes++ }})
		})
	}, 320, 260)
	if !tt.HasText("Home") || !tt.HasText("Settings") || !tt.HasText("3") {
		t.Fatalf("sidebar content missing: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleButton, "Settings") || active.Peek() != "settings" || changes != 1 {
		t.Fatalf("sidebar select: active=%q changes=%d", active.Peek(), changes)
	}
	if tt.PressAX(ui.AXRoleButton, "Locked") || active.Peek() != "settings" || changes != 1 {
		t.Fatalf("disabled sidebar item changed state: %q %d", active.Peek(), changes)
	}
	tt.Engine().Close()

	nav := ui.NewSignal("")
	navChanges := 0
	tt = ui.NewTester(func() {
		NavigationMenu([]NavigationMenuItem{
			{ID: "home", Label: "Home"},
			{ID: "docs", Label: "Docs"},
			{ID: "off", Label: "Off", Disabled: true},
		}, nav, NavigationMenuOptions{Key: "nm", Label: "Main", OnChange: func(string) { navChanges++ }}).Key("nm")
	}, 420, 160)
	if !tt.PressAX(ui.AXRoleButton, "Docs") || nav.Peek() != "docs" || navChanges != 1 {
		t.Fatalf("navigation menu select: %q %d", nav.Peek(), navChanges)
	}
	if tt.PressAX(ui.AXRoleButton, "Off") || nav.Peek() != "docs" {
		t.Fatalf("disabled nav item changed: %q", nav.Peek())
	}
	tt.Engine().Close()

	dock := ui.NewSignal("")
	dockCalls := 0
	tt = ui.NewTester(func() {
		Dock([]DockItem{
			{ID: "files", Label: "Files", Glyph: "F"},
			{ID: "search", Label: "Search", Glyph: "S"},
		}, dock, DockOptions{Key: "dk", OnChange: func(string) { dockCalls++ }}).Key("dk")
	}, 360, 160)
	if !tt.HasText("F") || !tt.HasText("S") {
		t.Fatalf("dock glyphs missing: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleButton, "Search") || dock.Peek() != "search" || dockCalls != 1 {
		t.Fatalf("dock select: %q %d", dock.Peek(), dockCalls)
	}
	tt.Engine().Close()
}

func TestMenubarMenusOpenSelectAndClose(t *testing.T) {
	picked := []string{}
	tt := ui.NewTester(func() {
		Menubar([]MenubarMenu{
			{Label: "File", Items: []MenubarItem{
				{Label: "New", OnSelect: func() { picked = append(picked, "new") }},
				{Separator: true},
				{Label: "Blocked", Disabled: true, OnSelect: func() { picked = append(picked, "blocked") }},
			}},
			{Label: "Edit", Disabled: true, Items: []MenubarItem{{Label: "Undo"}}},
		}, MenubarOptions{Key: "mb", Label: "Menu"}).Key("mb")
	}, 420, 240)
	if !tt.ClickKey("mb-menu-0") {
		t.Fatal("menubar trigger click failed")
	}
	tt.Scene()
	if !tt.HasText("New") {
		t.Fatalf("menubar menu items missing: %v", tt.Texts())
	}
	if !tt.ClickKey("mb-item-0-0") || len(picked) != 1 || picked[0] != "new" {
		t.Fatalf("menubar item click: %v", picked)
	}
	tt.Scene()
	if tt.FindKey("mb-item-0-0") != nil {
		t.Fatal("menubar popover stayed open after item click")
	}
	tt.ClickKey("mb-menu-1")
	tt.Scene()
	if tt.HasText("Undo") {
		t.Fatal("disabled menubar opened its menu")
	}
	tt.Engine().Close()
}

func TestEditableTabsSelectAddRenameAndClose(t *testing.T) {
	tabs := ui.NewSignalFunc([]string{"One", "Two"}, equalStringSliceNav)
	active := ui.NewSignal("One")
	changes := 0
	tt := ui.NewTester(func() {
		EditableTabs(tabs, active, EditableTabsOptions{Key: "et", OnChange: func([]string, string) { changes++ }})
	}, 480, 200)
	if !tt.HasText("One") || !tt.HasText("Two") {
		t.Fatalf("editable tabs labels missing: %v", tt.Texts())
	}
	if !tt.ClickKey("et-tab-1") || active.Peek() != "Two" {
		t.Fatalf("editable tab select: active=%q", active.Peek())
	}
	if !tt.ClickKey("et-add") || len(tabs.Peek()) != 3 || active.Peek() != "Tab 1" {
		t.Fatalf("editable tab add: tabs=%v active=%q", tabs.Peek(), active.Peek())
	}
	tt.Scene()
	if !tt.ClickKey("et-rename") {
		t.Fatal("editable tab rename click failed")
	}
	tt.Scene()
	edit := tt.FindKey("et-edit")
	if edit == nil {
		t.Fatal("editable tab rename input missing")
	}
	edit.RequestFocus()
	tt.Engine().AccessibilityNodeAction(edit, "setValue", "Renamed")
	tt.Press("Enter")
	tt.Scene()
	if len(tabs.Peek()) != 3 || tabs.Peek()[2] != "Renamed" || active.Peek() != "Renamed" {
		t.Fatalf("editable tab rename: tabs=%v active=%q", tabs.Peek(), active.Peek())
	}
	if !tt.ClickKey("et-close") || len(tabs.Peek()) != 2 || active.Peek() != "Two" {
		t.Fatalf("editable tab close: tabs=%v active=%q", tabs.Peek(), active.Peek())
	}
	if changes == 0 {
		t.Fatal("editable tabs OnChange never ran")
	}
	tt.Engine().Close()

	disabledTabs := ui.NewSignalFunc([]string{"A"}, equalStringSliceNav)
	disabledActive := ui.NewSignal("A")
	tt = ui.NewTester(func() {
		EditableTabs(disabledTabs, disabledActive, EditableTabsOptions{Key: "et", Disabled: true})
	}, 360, 160)
	tt.ClickKey("et-add")
	if len(disabledTabs.Peek()) != 1 {
		t.Fatalf("disabled editable tabs changed: %v", disabledTabs.Peek())
	}
	tt.Engine().Close()
}

func TestTreeNavigationExpandsAndSelects(t *testing.T) {
	selected := ui.NewSignal("")
	var picked string
	tt := ui.NewTester(func() {
		ui.Column().Width(260).Height(200).Children(func() {
			TreeNavigation([]TreeNavigationNode{
				{ID: "root", Label: "Root", Children: []TreeNavigationNode{
					{ID: "child", Label: "Child"},
				}},
			}, selected, TreeNavigationOptions{
				Key: "tn", Label: "Tree", Height: 160,
				OnSelect: func(id string) { picked = id },
			})
		})
	}, 320, 240)
	if !tt.HasText("Root") {
		t.Fatalf("tree root missing: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleRow, "Root") {
		t.Fatal("tree root row press failed")
	}
	if selected.Peek() != "root" || picked != "root" {
		t.Fatalf("tree root select: selected=%q picked=%q", selected.Peek(), picked)
	}
	if !tt.ClickKey("tn") {
		t.Fatal("tree focus click failed")
	}
	tt.Press("Right")
	tt.Scene()
	if !tt.HasText("Child") {
		t.Fatalf("tree expansion did not reveal child: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleRow, "Child") {
		t.Fatal("tree child row press failed")
	}
	if selected.Peek() != "child" || picked != "child" {
		t.Fatalf("tree child select: selected=%q picked=%q", selected.Peek(), picked)
	}
	tt.Engine().Close()
}
