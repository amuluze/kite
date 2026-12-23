package ui

import "testing"

func TestContextMenuResolutionInheritanceCopyAndClear(t *testing.T) {
	parentItem := MenuItem{Title: "Parent", Shortcut: "p", Items: []MenuItem{{Title: "Sub"}}}
	childItem := MenuItem{Title: "Child"}
	tt := NewTester(func() {
		Column().Key("parent").Width(200).Height(160).ContextMenu(parentItem).Children(func() {
			Column().Key("plain").Width(80).Height(60)
			Column().Key("childBox").Width(80).Height(60).ContextMenu(childItem).Children(func() {
				Column().Key("deep").Width(40).Height(30)
			})
		})
	}, 240, 200)

	parent := tt.FindKey("parent")
	plain := tt.FindKey("plain")
	deep := tt.FindKey("deep")
	pr, plr, dr := parent.Bounds(), plain.Bounds(), deep.Bounds()

	// A plain descendant inherits the nearest ancestor's context menu.
	got := tt.Engine().ContextMenuAt(plr.X+5, plr.Y+5)
	if len(got) != 1 || got[0].Title != "Parent" || got[0].Shortcut != "p" || len(got[0].Items) != 1 {
		t.Fatalf("plain child context menu = %+v, want Parent with submenu", got)
	}
	// Returned slices and nested slices are defensive copies.
	got[0].Title = "Mutated"
	got[0].Items[0].Title = "MutatedSub"
	again := tt.Engine().ContextMenuAt(plr.X+5, plr.Y+5)
	if again[0].Title != "Parent" || again[0].Items[0].Title != "Sub" {
		t.Fatal("ContextMenuAt caller mutation affected stored menu")
	}

	// Own context menu wins for the node and its descendants.
	got = tt.Engine().ContextMenuAt(dr.X+2, dr.Y+2)
	if len(got) != 1 || got[0].Title != "Child" {
		t.Fatalf("descendant context menu = %+v, want Child", got)
	}
	// Parent padding/background outside children still uses parent menu.
	got = tt.Engine().ContextMenuAt(pr.X+pr.W-5, pr.Y+pr.H-5)
	if len(got) != 1 || got[0].Title != "Parent" {
		t.Fatalf("parent point menu = %+v, want Parent", got)
	}
	// No ContextMenu on root/empty background returns nil.
	if items := tt.Engine().ContextMenuAt(pr.X+pr.W+20, pr.Y+10); items != nil {
		t.Fatalf("background outside parent returned menu: %+v", items)
	}

	// Empty ContextMenu call clears and falls back to ancestor (then nil).
	tt.FindKey("childBox").ContextMenu()
	if got := tt.Engine().ContextMenuAt(dr.X+2, dr.Y+2); len(got) != 1 || got[0].Title != "Parent" {
		t.Fatalf("after clearing child menu expected Parent fallback, got %+v", got)
	}
	parent.ContextMenu()
	if got := tt.Engine().ContextMenuAt(plr.X+5, plr.Y+5); got != nil {
		t.Fatalf("clearing all menus still returned %+v", got)
	}
}

func TestContextMenuRespectsDisabledAndScrollClipping(t *testing.T) {
	item := MenuItem{Title: "Inside"}
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("scroll").Width(120).Height(60).Children(func() {
				Column().Width(100).Height(90)
				Column().Key("clippedItem").Width(100).Height(40).ContextMenu(item)
			})
			Column().Key("disabledMenu").Width(80).Height(40).Disabled(true).ContextMenu(item)
		})
	}, 200, 160)
	clipped := tt.FindKey("clippedItem")
	disabled := tt.FindKey("disabledMenu")
	// Ensure layout places clippedItem below the 60 pt viewport.
	r := clipped.Bounds()
	scrollCR := tt.FindKey("scroll").contentRect()
	if r.Y < scrollCR.Y+scrollCR.H {
		t.Fatalf("test setup expected clipped item below viewport, item Y=%v scroll=%+v", r.Y, scrollCR)
	}
	// Point lies inside item bounds in theory only if outside; query below scroll bottom.
	if got := tt.Engine().ContextMenuAt(r.X+5, scrollCR.Y+scrollCR.H+10); got != nil {
		t.Fatalf("clipped-away context menu item leaked at %v: %+v", scrollCR.Y+scrollCR.H+10, got)
	}
	dr := disabled.Bounds()
	if got := tt.Engine().ContextMenuAt(dr.X+5, dr.Y+5); got != nil {
		t.Fatalf("disabled node exposed context menu: %+v", got)
	}
}
