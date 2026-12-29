package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestColorSwatch(t *testing.T) {
	red := ui.RGB(255, 0, 0)
	blue := ui.RGB(0, 0, 255)
	sel := ui.NewSignal(red)
	tt := ui.NewTester(func() {
		ui.Column().Pad(20).Gap(10).Children(func() {
			ColorSwatch(red, sel, ColorSwatchOptions{Key: "red", Label: "Red"})
			ColorSwatch(blue, sel, ColorSwatchOptions{Key: "blue", Label: "Blue"})
		})
	}, 200, 160)

	s := tt.Scene()
	redNode := tt.FindKey("red")
	blueNode := tt.FindKey("blue")
	if redNode == nil || blueNode == nil {
		t.Fatalf("swatches missing")
	}
	if !approx(redNode.Bounds().W, ui.DefaultTheme.Metrics.SpaceLG) ||
		!approx(redNode.Bounds().H, ui.DefaultTheme.Metrics.SpaceLG) {
		t.Fatalf("default swatch bounds = %+v", redNode.Bounds())
	}
	if countTextOp(s, "✓") != 1 {
		t.Fatalf("initially selected swatch check count = %d, want 1", countTextOp(s, "✓"))
	}
	if !hasStroke(s, redNode.Bounds(), 2, ui.DefaultTheme.Accent) {
		t.Fatalf("selected swatch missing accent ring: %+v", strokesInRect(s, redNode.Bounds()))
	}
	if hasStroke(s, blueNode.Bounds(), 2, ui.DefaultTheme.Accent) {
		t.Fatalf("unselected swatch has accent ring")
	}
	redAX := tt.FindAX(ui.AXRoleColorWell, "Red")
	if len(redAX) != 1 || redAX[0].Value != "#ff0000" || !redAX[0].Enabled {
		t.Fatalf("red swatch AX = %+v", redAX)
	}
	blueAX := tt.FindAX(ui.AXRoleColorWell, "Blue")
	if len(blueAX) != 1 || blueAX[0].Value != "#0000ff" {
		t.Fatalf("blue swatch AX = %+v", blueAX)
	}

	// Click selects blue and focuses it; Escape clears focus so the selected ring is visible again.
	if !tt.ClickKey("blue") {
		t.Fatalf("click blue swatch failed")
	}
	if sel.Peek() != blue {
		t.Fatalf("swatch click did not update signal: %+v", sel.Peek())
	}
	if tt.FocusedKey() != "blue" {
		t.Fatalf("click did not focus swatch: %q", tt.FocusedKey())
	}
	tt.Press("Escape")
	s = tt.Scene()
	if countTextOp(s, "✓") != 1 {
		t.Fatalf("after select check count = %d, want 1", countTextOp(s, "✓"))
	}
	if !hasStroke(s, blueNode.Bounds(), 2, ui.DefaultTheme.Accent) {
		t.Fatalf("newly selected swatch missing accent ring after blur")
	}
	if hasStroke(s, redNode.Bounds(), 2, ui.DefaultTheme.Accent) {
		t.Fatalf("deselected swatch kept accent ring")
	}

	// Keyboard: Tab to red, Space selects; Tab to blue, Enter selects.
	tt.Press("Tab")
	if tt.FocusedKey() != "red" {
		t.Fatalf("first Tab focus = %q, want red", tt.FocusedKey())
	}
	tt.PressWithMods(" ", 0)
	if sel.Peek() != red {
		t.Fatalf("Space on swatch did not select red: %+v", sel.Peek())
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "blue" {
		t.Fatalf("second Tab focus = %q, want blue", tt.FocusedKey())
	}
	tt.Press("Enter")
	if sel.Peek() != blue {
		t.Fatalf("Enter on swatch did not select blue: %+v", sel.Peek())
	}

	// AX press selects red.
	if !tt.PressAX(ui.AXRoleColorWell, "Red") || sel.Peek() != red {
		t.Fatalf("AX press did not select red: %+v", sel.Peek())
	}
}

func TestColorSwatchDisabledAndEdge(t *testing.T) {
	red := ui.RGB(255, 0, 0)
	blue := ui.RGB(0, 0, 255)
	sel := ui.NewSignal(red)
	tt := ui.NewTester(func() {
		ColorSwatch(blue, sel, ColorSwatchOptions{Key: "blue", Label: "Blue", Disabled: true})
	}, 160, 120)
	tt.ClickKey("blue")
	if sel.Peek() != red {
		t.Fatalf("disabled swatch changed selection: %+v", sel.Peek())
	}
	tt.Press("Tab")
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled swatch focused: %q", tt.FocusedKey())
	}
	ax := tt.FindAX(ui.AXRoleColorWell, "Blue")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled swatch AX = %+v", ax)
	}
	if tt.PressAX(ui.AXRoleColorWell, "Blue") || sel.Peek() != red {
		t.Fatalf("disabled swatch selected via AX")
	}

	// Nil signal uses an internal selection state.
	green := ui.RGB(0, 200, 0)
	internal := ui.NewTester(func() {
		ColorSwatch(green, nil, ColorSwatchOptions{Key: "green", Size: 40})
	}, 120, 100)
	node := internal.FindKey("green")
	if node == nil || !approx(node.Bounds().W, 40) || !approx(node.Bounds().H, 40) {
		t.Fatalf("custom size bounds = %+v", node.Bounds())
	}
	if internal.HasText("✓") {
		t.Fatalf("nil-signal swatch starts unselected")
	}
	internal.ClickKey("green")
	if !internal.HasText("✓") {
		t.Fatalf("nil-signal swatch did not select internally")
	}
	if ax := internal.FindAX(ui.AXRoleColorWell, "#00c800"); len(ax) != 1 {
		t.Fatalf("default swatch label should be hex: %+v", ax)
	}
}
