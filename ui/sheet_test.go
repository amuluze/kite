package ui

import "testing"

func TestSheetOpenPlacementEscapeAndScrim(t *testing.T) {
	open := NewSignal(false)
	closed := 0
	var lastReason DialogCloseReason
	view := func() {
		Column().FillWidth().FillHeight().Sheet(open, SheetOptions{
			Title:        "Details",
			Width:        280,
			CloseOnScrim: true,
			OnClose: func(reason DialogCloseReason) {
				closed++
				lastReason = reason
			},
		}, func() {
			Text("Sheet body")
		})
	}
	tr := NewTester(view, 600, 400)
	if tr.HasText("Sheet body") {
		t.Fatal("sheet content must not be visible while closed")
	}

	open.Set(true)
	tr.Pump()
	if !tr.HasText("Details") || !tr.HasText("Sheet body") {
		t.Fatalf("open sheet text missing: %v", tr.Texts())
	}
	card := tr.FindKey("ui-sheet-card")
	if card == nil {
		t.Fatal("sheet card not found")
	}
	b := card.Bounds()
	if b.W != 280 || b.X+b.W != 600 || b.H != 400 {
		t.Fatalf("right sheet bounds = %+v, want width 280 flush right full height", b)
	}

	tr.Press("Escape")
	if open.Get() || lastReason != DialogClosedEscape || closed != 1 {
		t.Fatalf("escape close: open=%v reason=%v count=%d", open.Get(), lastReason, closed)
	}
	if tr.HasText("Sheet body") {
		t.Fatal("sheet content remained after Escape")
	}

	open.Set(true)
	tr.Pump()
	tr.Click(5, 5)
	if open.Get() || lastReason != DialogClosedScrim || closed != 2 {
		t.Fatalf("scrim close: open=%v reason=%v count=%d", open.Get(), lastReason, closed)
	}

	open.Set(true)
	tr.Pump()
	tr.ClickKey("ui-sheet-close")
	if open.Get() || lastReason != DialogClosedProgrammatic || closed != 3 {
		t.Fatalf("close button: open=%v reason=%v count=%d", open.Get(), lastReason, closed)
	}
	tr.Engine().Close()
}

func TestDrawerDefaultsToBottomAndDisableEscape(t *testing.T) {
	open := NewSignal(false)
	view := func() {
		Column().Fill().Drawer(open, SheetOptions{
			Title:         "Drawer",
			Height:        180,
			DisableEscape: true,
		}, func() {
			Text("Drawer body")
		})
	}
	tr := NewTester(view, 500, 360)
	open.Set(true)
	tr.Pump()
	card := tr.FindKey("ui-sheet-card")
	if card == nil {
		t.Fatal("drawer card not found")
	}
	b := card.Bounds()
	if b.W != 500 || b.H != 180 || b.Y+b.H != 360 {
		t.Fatalf("bottom drawer bounds = %+v, want full width/height 180 flush bottom", b)
	}
	tr.Press("Escape")
	if !open.Get() {
		t.Fatal("DisableEscape must keep drawer open")
	}
	open.Set(false)
	tr.Pump()
	if tr.FindKey("ui-sheet-card") != nil {
		t.Fatal("drawer remained after close")
	}
	tr.Engine().Close()
}

func TestSheetModalBlocksBackgroundAndRestoresFocus(t *testing.T) {
	open := NewSignal(false)
	clicks := 0
	view := func() {
		Column().Fill().Gap(8).Children(func() {
			Button("Open").Key("open").OnClick(func() { open.Set(true) })
			Button("Background").Key("background").OnClick(func() { clicks++ })
			Column().Sheet(open, SheetOptions{Title: "Modal"}, func() {
				Button("Inside").Key("inside").OnClick(func() { clicks += 10 })
			})
		})
	}
	tr := NewTester(view, 400, 300)
	tr.ClickKey("open")
	tr.Pump()
	tr.Click(10, 250)
	if clicks != 0 {
		t.Fatalf("modal sheet allowed background click: %d", clicks)
	}
	tr.ClickKey("inside")
	if clicks != 10 {
		t.Fatalf("inside click count = %d, want 10", clicks)
	}
	tr.Press("Escape")
	if tr.FocusedKey() != "open" {
		t.Fatalf("focus after sheet close = %q, want open", tr.FocusedKey())
	}
	tr.Engine().Close()
}
