package navigation

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCollapsibleShowCleanupAndBindings(t *testing.T) {
	open := ui.NewSignal(false)
	label := ui.NewSignal("Body text")
	reads := 0
	cleanups := 0
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Collapsible(CollapsibleOptions{
				Title: "Advanced",
				Open:  open,
				Key:   "col",
			}, func() {
				ui.OnCleanup(func() { cleanups++ })
				ui.Text(func() string {
					reads++
					return label.Get()
				}).Key("col-body")
			})
		})
	}, 320, 240)
	defer tt.Engine().Close()

	if !tt.HasText("Advanced") || !tt.HasText("▸") {
		t.Fatalf("collapsed header texts = %v, want Advanced and ▸", tt.Texts())
	}
	if tt.FindKey("col-content") != nil || tt.HasText("Body text") || reads != 0 {
		t.Fatalf("collapsed content must not mount: key=%v reads=%d", tt.FindKey("col-content"), reads)
	}
	if open.Peek() {
		t.Fatal("initial open state should be false")
	}

	tt.ClickKey("col-toggle")
	if !open.Peek() {
		t.Fatal("click should toggle open signal to true")
	}
	if !tt.HasText("Body text") || !tt.HasText("▾") || tt.FindKey("col-body") == nil {
		t.Fatalf("expanded content not rendered: texts=%v", tt.Texts())
	}
	if cleanups != 0 {
		t.Fatalf("cleanup ran while open: %d", cleanups)
	}
	if reads == 0 {
		t.Fatal("content binding should read the label while mounted")
	}

	label.Set("Updated body")
	tt.Scene()
	if !tt.HasText("Updated body") {
		t.Fatalf("live binding did not update content: %v", tt.Texts())
	}

	tt.ClickKey("col-toggle")
	if open.Peek() {
		t.Fatal("second click should collapse")
	}
	if tt.FindKey("col-content") != nil || tt.HasText("Updated body") {
		t.Fatalf("collapsed content remained mounted: texts=%v", tt.Texts())
	}
	if cleanups != 1 {
		t.Fatalf("closing Show branch must dispose content owner once, got %d", cleanups)
	}
	before := reads
	label.Set("Ignored after detach")
	tt.Scene()
	if reads != before {
		t.Fatalf("content signal binding leaked after collapse: reads %d -> %d", before, reads)
	}

	tt.ClickKey("col-toggle")
	if !open.Peek() || !tt.HasText("Ignored after detach") {
		t.Fatalf("reopen should rebuild content from current signal value: %v", tt.Texts())
	}
	if cleanups != 1 {
		t.Fatalf("reopen must not double-run cleanup: %d", cleanups)
	}
	tt.ClickKey("col-toggle")
	if cleanups != 2 {
		t.Fatalf("second close should dispose content again: cleanup=%d", cleanups)
	}
}

func TestCollapsibleKeyboardFocusDisabledAndAX(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Gap(8).Children(func() {
			Collapsible(CollapsibleOptions{Title: "First", Open: open, Key: "col"}, func() {
				ui.Text("First body").Key("first-body")
			})
			Collapsible(CollapsibleOptions{Title: "Locked", Disabled: true, Key: "locked"}, func() {
				ui.Text("Locked body")
			})
			Collapsible(CollapsibleOptions{Title: "Internal", DefaultOpen: true, Key: "internal"}, func() {
				ui.Text("Internal body")
			})
		})
	}, 320, 240)
	defer tt.Engine().Close()

	tt.Press("Tab")
	if tt.FocusedKey() != "col-toggle" {
		t.Fatalf("Tab should focus first collapsible header, got %q", tt.FocusedKey())
	}
	header := tt.FindKey("col-toggle")
	focused := axByTarget(t, tt, header)
	if focused.Role != ui.AXRoleButton || focused.Label != "First" || focused.Value != "collapsed" || !focused.Enabled {
		t.Fatalf("collapsed header AX mismatch: %+v", focused)
	}

	tt.Press("Enter")
	if !open.Peek() {
		t.Fatal("Enter on focused header should expand")
	}
	if got := axByTarget(t, tt, header); got.Value != "expanded" {
		t.Fatalf("expanded header AX value = %q, want expanded", got.Value)
	}

	tt.Press(" ")
	if open.Peek() {
		t.Fatal("Space on focused header should collapse")
	}
	if got := axByTarget(t, tt, header); got.Value != "collapsed" {
		t.Fatalf("collapsed header AX value = %q, want collapsed", got.Value)
	}

	// Tab skips the disabled header and reaches the internal-state section.
	tt.Press("Tab")
	if tt.FocusedKey() != "internal-toggle" {
		t.Fatalf("Tab should skip disabled header and focus internal, got %q", tt.FocusedKey())
	}
	if !tt.HasText("Internal body") {
		t.Fatalf("DefaultOpen content missing: %v", tt.Texts())
	}
	tt.Press("Enter")
	if tt.HasText("Internal body") {
		t.Fatalf("internal signal should collapse content: %v", tt.Texts())
	}

	locked := tt.FindKey("locked-toggle")
	lockedAX := axByTarget(t, tt, locked)
	if lockedAX.Enabled || lockedAX.Label != "Locked" {
		t.Fatalf("disabled header AX = %+v, want Enabled=false Label=Locked", lockedAX)
	}
	tt.ClickKey("locked-toggle")
	if tt.HasText("Locked body") {
		t.Fatal("clicking disabled header must not expand content")
	}
	tt.Engine().AccessibilityNodeAction(locked, "press")
	if tt.HasText("Locked body") {
		t.Fatal("AX press on disabled header must not expand content")
	}

}
