package media

import (
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestBubbleSidesVariantsWrapAndResponse(t *testing.T) {
	replies := 0
	long := strings.Repeat("wrap ", 30)
	tt := ui.NewTester(func() {
		ui.Column().Width(400).Gap(8).Children(func() {
			Bubble(BubbleOptions{Text: "Left bubble", Key: "b-left"})
			Bubble(BubbleOptions{Text: "Right bubble", Side: BubbleRight, Variant: BubbleAccent, Key: "b-right"})
			Bubble(BubbleOptions{Text: "Muted bubble", Variant: BubbleMuted, Key: "b-muted"})
			Bubble(BubbleOptions{Text: long, Wrap: true, Key: "b-wrap"})
			Bubble(BubbleOptions{Text: "With response", Response: "Thanks", Key: "b-resp"})
			Bubble(BubbleOptions{
				Text: "With custom",
				ResponseContent: func() *ui.Node {
					return ui.Button("Reply").OnClick(func() { replies++ })
				},
				Key: "b-custom",
			})
			Bubble(BubbleOptions{Text: "Disabled bubble", Disabled: true, Key: "b-off"})
		})
	}, 500, 700)
	defer tt.Engine().Close()
	tt.Scene()

	for _, want := range []string{"Left bubble", "Right bubble", "Muted bubble", "With response", "Thanks", "Reply", "Disabled bubble"} {
		if !tt.HasText(want) {
			t.Fatalf("missing bubble text %q; texts=%v", want, tt.Texts())
		}
	}

	scene := tt.Scene()
	left := findTextOp(t, scene, "Left bubble")
	right := findTextOp(t, scene, "Right bubble")
	if right.X <= left.X {
		t.Fatalf("right bubble should align right: left.X=%v right.X=%v", left.X, right.X)
	}
	if left.Color != ui.DefaultTheme.Text {
		t.Fatalf("default bubble text color = %+v, want text token", left.Color)
	}
	if right.Color != ui.DefaultTheme.OnAccent {
		t.Fatalf("accent bubble text color = %+v, want on-accent token", right.Color)
	}
	muted := findTextOp(t, scene, "Muted bubble")
	if muted.Color != ui.DefaultTheme.Muted {
		t.Fatalf("muted bubble text color = %+v, want muted token", muted.Color)
	}
	// Accent and muted background rects exist with the large radius.
	m := ui.DefaultTheme.Metrics
	hasAccent, hasMuted, hasSurface := false, false, false
	for _, op := range scene.Ops {
		if op.Kind != ui.OpRect || op.Radius != m.RadiusLarge {
			continue
		}
		switch op.Color {
		case ui.DefaultTheme.Accent:
			hasAccent = true
		case ui.DefaultTheme.SurfaceAlt:
			hasMuted = true
		case ui.DefaultTheme.Surface:
			hasSurface = true
		}
	}
	if !hasAccent || !hasMuted || !hasSurface {
		t.Fatalf("bubble variant backgrounds missing: accent=%v muted=%v surface=%v", hasAccent, hasMuted, hasSurface)
	}

	// Wrap produces multiple lines and greater height than a single line.
	singleH := tt.FindKey("b-left").Bounds().H
	wrapH := tt.FindKey("b-wrap").Bounds().H
	if countTextOps(scene, "wrap") < 2 {
		t.Fatalf("wrapped bubble did not split long text: %v", tt.Texts())
	}
	if wrapH <= singleH {
		t.Fatalf("wrapped bubble height %v not larger than single line %v", wrapH, singleH)
	}

	// Custom response slot button is clickable.
	if !tt.ClickText("Reply") || replies != 1 {
		t.Fatalf("response content button click failed: replies=%d", replies)
	}

	// AX labels and disabled state.
	if ax := tt.FindAX(ui.AXRoleGroup, "Left bubble"); len(ax) != 1 || !ax[0].Enabled {
		t.Fatalf("enabled bubble AX = %+v", ax)
	}
	if ax := tt.FindAX(ui.AXRoleGroup, "Disabled bubble"); len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled bubble AX = %+v", ax)
	}
}

func TestBubbleWrapFalseSingleLine(t *testing.T) {
	long := strings.Repeat("word ", 20)
	tt := ui.NewTester(func() {
		ui.Column().Width(400).Children(func() {
			Bubble(BubbleOptions{Text: long, Wrap: false, Key: "single"})
		})
	}, 500, 300)
	defer tt.Engine().Close()
	scene := tt.Scene()
	if n := countTextOps(scene, "word"); n != 1 {
		t.Fatalf("non-wrapping bubble emitted %d text ops, want 1", n)
	}
}
