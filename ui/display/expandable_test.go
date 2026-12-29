package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

const expandableSample = "Kite renders native desktop interfaces from one Go scene graph with deterministic layout, focus, pointer and accessibility semantics. " +
	"Components compose from public primitives and remain testable without a window. " +
	"ENDMARK"

func TestExpandableText(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			ExpandableText(expandableSample, ExpandableTextOptions{
				Key:            "exp",
				CollapsedLines: 2,
				MoreLabel:      "More",
				LessLabel:      "Less",
			})
		})
	}, 240, 220)

	s := tt.Scene()
	if !tt.HasText("More") || tt.HasText("Less") {
		t.Fatalf("initial toggle label wrong: %v", tt.Texts())
	}
	if !hasTextContainingOp(s, "…") {
		t.Fatalf("collapsed ExpandableText should truncate with ellipsis")
	}
	if hasTextContainingOp(s, "ENDMARK") {
		t.Fatalf("collapsed ExpandableText leaked full tail")
	}
	node := tt.FindKey("exp")
	if node == nil || node.Bounds().H <= 0 {
		t.Fatalf("ExpandableText not laid out")
	}
	collapsedH := node.Bounds().H
	if len(tt.FindAX(ui.AXRoleButton, "More")) != 1 {
		t.Fatalf("toggle button AX missing")
	}

	if !tt.ClickKey("exp:toggle") {
		t.Fatalf("toggle button not found")
	}
	s = tt.Scene()
	if !tt.HasText("Less") || tt.HasText("More") {
		t.Fatalf("expanded toggle label wrong: %v", tt.Texts())
	}
	if !hasTextContainingOp(s, "ENDMARK") {
		t.Fatalf("expanded text missing tail: %v", textStrings(s))
	}
	if node.Bounds().H <= collapsedH {
		t.Fatalf("expanded height %v not greater than collapsed %v", node.Bounds().H, collapsedH)
	}
	if len(tt.FindAX(ui.AXRoleButton, "Less")) != 1 {
		t.Fatalf("expanded AX button missing")
	}

	if !tt.PressAX(ui.AXRoleButton, "Less") {
		t.Fatalf("AX press did not collapse")
	}
	if !tt.HasText("More") || tt.HasText("ENDMARK") {
		t.Fatalf("AX collapse failed: %v", tt.Texts())
	}

	// Keyboard: Tab focuses toggle, Enter expands.
	tt.Press("Tab")
	if tt.FocusedKey() != "exp:toggle" {
		t.Fatalf("Tab focus = %q, want exp:toggle", tt.FocusedKey())
	}
	tt.Press("Enter")
	if !tt.HasText("Less") || !tt.HasTextContaining("ENDMARK") {
		t.Fatalf("keyboard expand failed: %v", tt.Texts())
	}

	// Short text and zero options still render defaults.
	short := ui.NewTester(func() {
		ExpandableText("Short note", ExpandableTextOptions{Key: "short"})
	}, 200, 100)
	if !short.HasText("Show more") {
		t.Fatalf("default toggle label missing: %v", short.Texts())
	}
}

func TestExpandableTextDisabled(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			ExpandableText(expandableSample, ExpandableTextOptions{
				Key:      "locked",
				Disabled: true,
			})
		})
	}, 240, 180)
	if !tt.HasText("Show more") || tt.HasText("Show less") {
		t.Fatalf("disabled initial label wrong: %v", tt.Texts())
	}
	tt.ClickKey("locked:toggle")
	tt.Press("Tab")
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled toggle entered focus chain: %q", tt.FocusedKey())
	}
	tt.Press("Enter")
	if !tt.HasText("Show more") || hasTextContainingOp(tt.Scene(), "ENDMARK") {
		t.Fatalf("disabled ExpandableText expanded: %v", tt.Texts())
	}
	ax := tt.FindAX(ui.AXRoleButton, "Show more")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled toggle AX = %+v", ax)
	}
	if tt.PressAX(ui.AXRoleButton, "Show more") {
		t.Fatalf("disabled toggle activated via AX")
	}
}
