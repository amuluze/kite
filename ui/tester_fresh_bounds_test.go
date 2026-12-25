package ui_test

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestClickKeyUsesFreshLayoutAfterDirtyResize(t *testing.T) {
	cols := ui.NewSignal(40.0)
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Row().Children(func() {
			ui.Button("A").Key("btn-a").Width(cols).OnClick(func() { clicks += 1 })
			ui.Button("B").Key("btn-b").OnClick(func() { clicks += 10 })
		})
	}, 300, 80)
	tr.Pump()
	if !tr.ClickKey("btn-b") || clicks != 10 {
		t.Fatalf("initial click on btn-b failed, clicks=%d", clicks)
	}
	// Dirty layout without pumping: widen btn-a so btn-b shifts far right.
	cols.Set(220)
	if !tr.ClickKey("btn-b") {
		t.Fatal("ClickKey returned false on dirty layout")
	}
	if clicks != 20 {
		t.Fatalf("ClickKey used stale bounds before ensureLayout: clicks=%d, want 20", clicks)
	}
}

func TestClickKeyFindsNewlyMountedOverlayOrWidgetBeforeFirstLayout(t *testing.T) {
	visible := ui.NewSignal(false)
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Button("toggle").Key("toggle").OnClick(func() { visible.Set(true) })
			ui.Show(visible, func() {
				ui.Button("child").Key("new-btn").OnClick(func() { clicks++ })
			})
		})
	}, 300, 120)
	// Trigger Show without calling tr.Pump() so bounds have not been laid out yet.
	tr.Engine().Post(func() { visible.Set(true) })
	tr.Pump() // apply posted Set; now dirty Show branch with zero Bounds until layout
	if tr.FindKey("new-btn") == nil {
		t.Fatal("expected newly shown node in tree")
	}
	if !tr.ClickKey("new-btn") || clicks != 1 {
		t.Fatalf("ClickKey on newly mounted unpumped widget failed: clicks=%d", clicks)
	}
}
