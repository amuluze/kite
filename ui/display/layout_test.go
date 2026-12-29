package display

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAspectRatio(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			AspectRatio(320, 16.0/9.0, func() {
				ui.Text("Video")
			}).Key("ar")
		})
	}, 400, 260)

	s := tt.Scene()
	if !tt.HasText("Video") {
		t.Fatalf("AspectRatio content missing: %v", tt.Texts())
	}
	node := tt.FindKey("ar")
	if node == nil {
		t.Fatalf("AspectRatio node missing")
	}
	b := node.Bounds()
	if !approx(b.W, 320) || !approx(b.H, 320/(16.0/9.0)) {
		t.Fatalf("AspectRatio bounds = %+v, want 320 x %v", b, 320/(16.0/9.0))
	}
	if !hasFillColorInRect(s, b, ui.DefaultTheme.SurfaceAlt) {
		t.Fatalf("AspectRatio missing surface-alt fill")
	}
	if len(strokesInRect(s, b)) == 0 {
		t.Fatalf("AspectRatio missing border")
	}

	edge := ui.NewTester(func() {
		ui.Column().Children(func() {
			AspectRatio(0, 0, nil).Key("default")
			AspectRatio(-10, math.NaN(), nil).Key("negative")
		})
	}, 240, 160)
	for _, key := range []string{"default", "negative"} {
		n := edge.FindKey(key)
		if n == nil {
			t.Fatalf("fallback AspectRatio %q missing", key)
		}
		b := n.Bounds()
		if b.W <= 0 || b.H <= 0 || !approx(b.W/b.H, 16.0/9.0) {
			t.Fatalf("fallback AspectRatio %q bounds = %+v, want 16:9", key, b)
		}
	}
}

func TestLabeledDivider(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(300).Gap(10).Children(func() {
			LabeledDivider("Section", LabeledDividerOptions{Key: "center"}).FillWidth()
			LabeledDivider("Start", LabeledDividerOptions{Key: "start", Position: LabeledDividerStart}).FillWidth()
			LabeledDivider("End", LabeledDividerOptions{Key: "end", Position: LabeledDividerEnd}).FillWidth()
			LabeledDivider("", LabeledDividerOptions{Key: "empty"}).FillWidth()
		})
	}, 340, 140)

	s := tt.Scene()
	for _, text := range []string{"Section", "Start", "End"} {
		if !tt.HasText(text) {
			t.Fatalf("LabeledDivider missing %q: %v", text, tt.Texts())
		}
	}
	centerNode := tt.FindKey("center")
	center := centerNode.Bounds()
	var centerLines []ui.Op
	for _, op := range fillsInRect(s, center) {
		if op.Color == ui.DefaultTheme.Border && op.Rect.H <= 1.5 {
			centerLines = append(centerLines, op)
		}
	}
	if len(centerLines) != 2 {
		t.Fatalf("center labeled divider lines = %d, want 2", len(centerLines))
	}
	if math.Abs(centerLines[0].Rect.W-centerLines[1].Rect.W) > 2 {
		t.Fatalf("center labeled divider line widths differ: %v vs %v", centerLines[0].Rect.W, centerLines[1].Rect.W)
	}

	startNode := tt.FindKey("start")
	startLabelOp := mustTextOp(t, s, "Start")
	startLineCount := 0
	for _, op := range fillsInRect(s, startNode.Bounds()) {
		if op.Color == ui.DefaultTheme.Border && op.Rect.H <= 1.5 {
			startLineCount++
			if op.Rect.X < startLabelOp.X {
				t.Fatalf("start divider has a line before the label: %+v labelX=%v", op.Rect, startLabelOp.X)
			}
		}
	}
	if startLineCount != 1 {
		t.Fatalf("start labeled divider line count = %d, want 1", startLineCount)
	}

	endNode := tt.FindKey("end")
	endLabelOp := mustTextOp(t, s, "End")
	endLineCount := 0
	for _, op := range fillsInRect(s, endNode.Bounds()) {
		if op.Color == ui.DefaultTheme.Border && op.Rect.H <= 1.5 {
			endLineCount++
			if op.Rect.X > endLabelOp.X {
				t.Fatalf("end divider has a line after the label: %+v labelX=%v", op.Rect, endLabelOp.X)
			}
		}
	}
	if endLineCount != 1 {
		t.Fatalf("end labeled divider line count = %d, want 1", endLineCount)
	}

	emptyNode := tt.FindKey("empty")
	emptyLines := 0
	for _, op := range fillsInRect(s, emptyNode.Bounds()) {
		if op.Color == ui.DefaultTheme.Border && op.Rect.H <= 1.5 {
			emptyLines++
		}
	}
	if emptyLines != 1 {
		t.Fatalf("empty labeled divider line count = %d, want 1", emptyLines)
	}
}

func TestButtonGroup(t *testing.T) {
	clicks := []string{}
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			ButtonGroup(func() {
				ui.Button("One").Key("one").OnClick(func() { clicks = append(clicks, "one") })
				ui.Button("Two").Key("two").OnClick(func() { clicks = append(clicks, "two") })
			}, ButtonGroupOptions{Key: "group", Label: "Actions"})
		})
	}, 300, 160)

	s := tt.Scene()
	if !tt.HasText("One") || !tt.HasText("Two") {
		t.Fatalf("ButtonGroup buttons missing: %v", tt.Texts())
	}
	one := tt.FindKey("one")
	two := tt.FindKey("two")
	if one == nil || two == nil || one.Bounds().X >= two.Bounds().X {
		t.Fatalf("horizontal ButtonGroup order wrong: one=%+v two=%+v", one, two)
	}
	if math.Abs((one.Bounds().Y+one.Bounds().H/2)-(two.Bounds().Y+two.Bounds().H/2)) > 1 {
		t.Fatalf("horizontal ButtonGroup buttons not aligned")
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Actions")
	if len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("ButtonGroup AX = %+v", ax)
	}
	tt.ClickKey("one")
	tt.ClickKey("two")
	if len(clicks) != 2 || clicks[0] != "one" || clicks[1] != "two" {
		t.Fatalf("ButtonGroup clicks = %v", clicks)
	}
	if len(tt.FindAX(ui.AXRoleButton, "One")) != 1 {
		t.Fatalf("button AX inside group missing")
	}
	_ = s

	vertical := ui.NewTester(func() {
		ButtonGroup(func() {
			ui.Button("Top").Key("top")
			ui.Button("Bottom").Key("bottom")
		}, ButtonGroupOptions{Key: "vgroup", Vertical: true})
	}, 200, 160)
	top := vertical.FindKey("top")
	bottom := vertical.FindKey("bottom")
	if top == nil || bottom == nil || top.Bounds().Y >= bottom.Bounds().Y {
		t.Fatalf("vertical ButtonGroup order wrong: top=%+v bottom=%+v", top, bottom)
	}

	disabledClicks := 0
	disabled := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			ButtonGroup(func() {
				ui.Button("Locked").Key("locked").OnClick(func() { disabledClicks++ })
			}, ButtonGroupOptions{Key: "disabled", Label: "Locked group", Disabled: true})
		})
	}, 240, 140)
	disabled.ClickKey("locked")
	if disabledClicks != 0 {
		t.Fatalf("disabled group button clicked: %d", disabledClicks)
	}
	disabled.Press("Tab")
	if disabled.FocusedKey() != "" {
		t.Fatalf("disabled group entered tab chain: %q", disabled.FocusedKey())
	}
	axBtn := disabled.FindAX(ui.AXRoleButton, "Locked")
	if len(axBtn) != 1 || axBtn[0].Enabled {
		t.Fatalf("disabled group button AX = %+v", axBtn)
	}
	if disabled.PressAX(ui.AXRoleButton, "Locked") || disabledClicks != 0 {
		t.Fatalf("disabled group button activated by AX")
	}
	groupAX := disabled.FindAX(ui.AXRoleGroup, "Locked group")
	if len(groupAX) != 1 || groupAX[0].Enabled {
		t.Fatalf("disabled group AX = %+v", groupAX)
	}

	empty := ui.NewTester(func() {
		ButtonGroup(nil, ButtonGroupOptions{Key: "empty"})
	}, 160, 80)
	if n := empty.FindKey("empty"); n == nil {
		t.Fatalf("empty ButtonGroup missing")
	}
}
