package ui

import (
	"math"
	"testing"
)

func TestRichTextInlineRunsBaselineColorsAndThemeTokens(t *testing.T) {
	accentExplicit := Color{R: 0.9, G: 0.2, B: 0.1, A: 1}
	tt := NewTester(func() {
		RichText(
			Span{Text: "Hello ", Color: ThemeMuted},
			Span{Text: "world", FontWeight: WeightBold, Color: accentExplicit},
			Span{Text: "!", FontSize: 24, Color: ThemeAccent},
		).Key("r").Width(400).Pad(0)
	}, 440, 80)
	r := tt.FindKey("r")
	tops := sceneTextOps(tt.Scene().Ops)
	if len(tops) != 3 {
		t.Fatalf("expected 3 merged span runs on one line, got %d: %+v", len(tops), tops)
	}
	if tops[0].Text != "Hello " || tops[1].Text != "world" || tops[2].Text != "!" {
		t.Fatalf("unexpected run texts: %q, %q, %q", tops[0].Text, tops[1].Text, tops[2].Text)
	}
	th := r.resolvedTheme()
	if tops[0].Color != th.Muted || tops[1].Color != accentExplicit || tops[2].Color != th.Accent {
		t.Fatalf("run colors mismatch: %+v, %+v, %+v", tops[0].Color, tops[1].Color, tops[2].Color)
	}
	if tops[0].FontSize != 14 || tops[1].FontWeight != WeightBold || tops[2].FontSize != 24 {
		t.Fatalf("run font attributes mismatch: %+v", tops)
	}
	// Shared baseline and advancing X positions.
	x := r.contentRect().X
	for _, op := range tops {
		if math.Abs(op.Y-tops[0].Y) > 1e-9 {
			t.Fatalf("runs on same line have different baselines: %v vs %v", op.Y, tops[0].Y)
		}
		if math.Abs(op.X-x) > 1e-6 {
			t.Fatalf("run X = %v, want %v", op.X, x)
		}
		x += tt.Engine().measureText(op.Text, op.FontSize, op.FontWeight).Width
	}
	// Height reflects the 24 pt run's line height, larger than plain 14 pt text.
	if r.Bounds().H <= 20 {
		t.Fatalf("expected tall 24pt line height, got bounds H=%v", r.Bounds().H)
	}

	// Theme token spans recolor on theme change; explicit Color stays fixed.
	tt.Engine().SetTheme(DarkTheme)
	tops2 := sceneTextOps(tt.Scene().Ops)
	if tops2[0].Color != DarkTheme.Muted || tops2[2].Color != DarkTheme.Accent || tops2[1].Color != accentExplicit {
		t.Fatalf("theme switch span colors = %+v", tops2)
	}

}

func TestRichTextDisabledDefaultVsExplicitColorAndAlignment(t *testing.T) {
	custom := Color{R: 0.5, G: 0, B: 0, A: 1}
	tt := NewTester(func() {
		RichText(
			Span{Text: "plain "},
			Span{Text: "custom", Color: custom},
		).Key("r").Width(200).Height(30).Pad(0).TextAlign(TextEnd)
	}, 240, 60)
	r := tt.FindKey("r")
	r.Disabled(true)
	tops := sceneTextOps(tt.Scene().Ops)
	if len(tops) != 2 {
		t.Fatalf("expected 2 runs, got %d", len(tops))
	}
	if tops[0].Color != r.resolvedTheme().Muted || tops[1].Color != custom {
		t.Fatalf("disabled colors = %+v, %+v", tops[0].Color, tops[1].Color)
	}
	// TextEnd right-aligns total run width to content right edge.
	lastW := tt.Engine().measureText(tops[1].Text, tops[1].FontSize, tops[1].FontWeight).Width
	cr := r.contentRect()
	if math.Abs(tops[1].X+lastW-(cr.X+cr.W)) > 1e-5 {
		t.Fatalf("TextEnd did not align last run to content right: end=%v want %v", tops[1].X+lastW, cr.X+cr.W)
	}
}

func TestRichTextWrapsAcrossSpansAndExplicitNewlines(t *testing.T) {
	tt := NewTester(func() {
		RichText(
			Span{Text: "hello "},
			Span{Text: "beautiful world", FontWeight: WeightBold},
			Span{Text: "\n\nlast", Color: ThemeAccent},
		).Key("r").Width(100).Pad(0)
	}, 200, 200)
	r := tt.FindKey("r")
	tops := sceneTextOps(tt.Scene().Ops)
	if len(tops) < 4 {
		t.Fatalf("expected wrapped lines across spans plus final line, got %d runs: %+v", len(tops), tops)
	}
	// Collect distinct baselines in increasing order.
	var baselines []float64
	for _, op := range tops {
		if len(baselines) == 0 || op.Y != baselines[len(baselines)-1] {
			baselines = append(baselines, op.Y)
		}
	}
	// "hello beautiful world" wraps into >=2 lines, then "\n\n" adds blank + "last" -> >=4 baselines.
	if len(baselines) < 4 {
		t.Fatalf("expected at least 4 line baselines, got %v (%d text ops)", baselines, len(tops))
	}
	for i := 1; i < len(baselines); i++ {
		if baselines[i] <= baselines[i-1] {
			t.Fatalf("baselines not increasing: %v", baselines)
		}
	}
	// Natural height equals sum of rich line heights.
	lines := tt.Engine().richLines(r, r.contentRect().W)
	var wantH float64
	for _, l := range lines {
		wantH += l.ascent + l.descent
	}
	if math.Abs(r.Bounds().H-wantH) > 1e-6 {
		t.Fatalf("natural height = %v, want sum of line heights %v", r.Bounds().H, wantH)
	}
}

func TestRichTextSetSpansAndInputCopy(t *testing.T) {
	spans := []Span{{Text: "first"}}
	tt := NewTester(func() {
		RichText(spans...).Key("r").Width(200).Pad(0)
	}, 240, 80)
	spans[0].Text = "MUTATED"
	if ops := sceneTextOps(tt.Scene().Ops); len(ops) != 1 || ops[0].Text != "first" {
		t.Fatalf("RichText did not copy caller slice: %+v", ops)
	}
	r := tt.FindKey("r")
	h1 := r.Bounds().H
	r.SetSpans(Span{Text: "line 1\nline 2\nline 3", FontWeight: WeightSemibold, Color: ThemeAccent})
	tt.Scene()
	h2 := r.Bounds().H
	if h2 <= h1*2 {
		t.Fatalf("SetSpans with 3 lines did not grow layout height: %v -> %v", h1, h2)
	}
	if ops := sceneTextOps(tt.Scene().Ops); len(ops) != 3 || ops[2].Text != "line 3" {
		t.Fatalf("SetSpans scene text mismatch: %+v", ops)
	}
	// Non-RichText ignores SetSpans.
	Text("x").SetSpans(Span{Text: "y"})
}

func TestRichTextMaxLinesEllipsisAndHardClip(t *testing.T) {
	tt := NewTester(func() {
		RichText(
			Span{Text: "alpha ", Color: ThemeMuted},
			Span{Text: "beta gamma delta epsilon", FontWeight: WeightBold},
		).Key("r").Width(110).Pad(0)
	}, 200, 100)
	r := tt.FindKey("r")
	fullH := r.Bounds().H

	r.MaxLines(1, true)
	cr := r.contentRect()
	tt.Scene()
	tops := sceneTextOps(tt.Scene().Ops)
	var totalW float64
	ellipsisFound := false
	for _, op := range tops {
		totalW += tt.Engine().measureText(op.Text, op.FontSize, op.FontWeight).Width
		if op.Text == "…" {
			ellipsisFound = true
		}
	}
	if !ellipsisFound {
		t.Fatalf("expected ellipsis run in capped RichText, got %+v", tops)
	}
	if totalW > cr.W+1e-6 {
		t.Fatalf("capped ellipsis line width %v exceeds content width %v", totalW, cr.W)
	}
	// Natural height respects MaxLines(1) and is smaller than full height.
	if r.Bounds().H >= fullH || r.Bounds().H <= 10 {
		t.Fatalf("MaxLines(1) natural height = %v, fullH = %v", r.Bounds().H, fullH)
	}

	r.MaxLines(1, false)
	tops = sceneTextOps(tt.Scene().Ops)
	for _, op := range tops {
		if op.Text == "…" {
			t.Fatal("MaxLines(1, false) should not emit ellipsis")
		}
	}
	r.MaxLines(0)
	tt.Scene()
	if math.Abs(r.Bounds().H-fullH) > 1e-6 {
		t.Fatalf("MaxLines(0) should restore full height: got %v want %v", r.Bounds().H, fullH)
	}
}
