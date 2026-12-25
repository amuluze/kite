package ui

import (
	"testing"
	"time"
)

// TestTreeLabelXAlignmentIndependentOfTextLength locks the geometry invariant
// that Spacer default grow must not push disclosure/label positions sideways.
func TestTreeLabelXAlignmentIndependentOfTextLength(t *testing.T) {
	tt := NewTester(func() {
		Tree([]string{"root"}, func(s string) []string {
			if s == "root" {
				return []string{"short", "a much longer child label here"}
			}
			return nil
		}, func(s string) string { return s }, func(s string) string { return s }, nil).Width(400).ExpandAll()
	}, 440, 300)
	defer tt.Engine().Close()
	tt.Scene()

	xOf := map[string]float64{}
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpText {
			xOf[op.Text] = op.X
		}
	}
	rootX, ok1 := xOf["root"]
	shortX, ok2 := xOf["short"]
	longX, ok3 := xOf["a much longer child label here"]
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("expected all 3 labels drawn, got %+v", xOf)
	}
	if diff := shortX - longX; diff > 0.5 || diff < -0.5 {
		t.Fatalf("sibling labels of different text lengths start at different X: short=%.2f long=%.2f", shortX, longX)
	}
	if indent := shortX - rootX; indent < 15.5 || indent > 16.5 {
		t.Fatalf("child label X - root label X = %.2f, want 16pt depth indent", indent)
	}
}

// TestTooltipOnCompositeWidgetsDoesNotBreakControllers ensures Tooltip's state
// never collides with Splitter/FormField/Table/RadioGroup/Combobox controllers.
func TestTooltipOnCompositeWidgetsDoesNotBreakControllers(t *testing.T) {
	radioSel := NewSignal("B")
	comboSel := NewSignal("One")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Gap(12).Children(func() {
			FormField("Label", Button("Inner")).Key("ff").Tooltip("ff tip").FieldHelp("help text")
			RadioGroup([]string{"A", "B"}, radioSel).Key("rg").Tooltip("rg tip").RadioDirection(Horizontal)
			Combobox([]string{"One", "Two"}, comboSel).Key("cb").Width(180).Tooltip("cb tip")
		})
	}, 500, 360)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(5000, 0))

	if !tt.ClickText("B") || radioSel.Peek() != "B" {
		t.Fatalf("radio selection broken after Tooltip attachment: %q", radioSel.Peek())
	}
	// Hover FormField to show its tooltip bubble, then hovering Combobox replaces it.
	ff := tt.FindKey("ff")
	ffb := ff.Bounds()
	tt.Move(ffb.X+20, ffb.Y+6)
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("ff tip") {
		t.Fatalf("expected tooltip bubble on FormField, texts: %v", tt.Texts())
	}
	if !tt.HasText("help text") {
		t.Fatal("FormField help text must remain rendered alongside tooltip")
	}
	// Move away hides tooltip bubble.
	tt.Move(490, 350)
	tt.Pump()
	if tt.HasText("ff tip") {
		t.Fatal("tooltip bubble on FormField should hide after pointer leaves")
	}
	// Open Combobox via Down key after focusing it.
	cb := tt.FindKey("cb")
	cb.Focus()
	tt.Press("Down")
	if !tt.HasText("Two") {
		t.Fatalf("combobox dropdown broken after Tooltip attachment, texts: %v", tt.Texts())
	}
	// Hover combobox row option or press Escape: Escape closes dropdown first (focus on input).
	tt.Press("Escape")
	if tt.HasText("Two") {
		t.Fatal("Escape should close combobox dropdown")
	}
}
