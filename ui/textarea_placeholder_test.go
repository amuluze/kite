package ui

import "testing"

func findTextOp(ops []Op, text string) (Op, bool) {
	for _, op := range ops {
		if op.Kind == OpText && op.Text == text {
			return op, true
		}
	}
	return Op{}, false
}

func TestTextAreaPlaceholderLifecycleAlignmentAndClipping(t *testing.T) {
	val := NewSignal("")
	tt := NewTester(func() {
		TextArea(val).Key("a").Placeholder("输入备注…").Width(200).Height(80)
	}, 260, 120)
	a := tt.FindKey("a")
	cr := a.contentRect()
	th := a.resolvedTheme()
	m := tt.Engine().measureText("x", a.st.FontSize, a.st.FontWeight)

	op, ok := findTextOp(tt.Scene().Ops, "输入备注…")
	if !ok || op.Color != th.Muted {
		t.Fatalf("placeholder not drawn in Muted: %+v ok=%v", op, ok)
	}
	if op.X != cr.X || op.Y != cr.Y+m.Ascent {
		t.Fatalf("placeholder origin = (%v, %v), want (%v, %v)", op.X, op.Y, cr.X, cr.Y+m.Ascent)
	}
	// Placeholder draws inside the TextArea's clip pair.
	clipped := false
	for i, sceneOp := range tt.Scene().Ops {
		if sceneOp.Kind == OpClip && sceneOp.Rect == cr {
			for j := i + 1; j < len(tt.Scene().Ops) && tt.Scene().Ops[j].Kind != OpUnclip; j++ {
				if tt.Scene().Ops[j].Kind == OpText && tt.Scene().Ops[j].Text == "输入备注…" {
					clipped = true
				}
			}
		}
	}
	if !clipped {
		t.Fatal("placeholder must be inside the TextArea clip pair")
	}

	// Typing hides placeholder; clearing restores it.
	val.Set("hello")
	if _, ok := findTextOp(tt.Scene().Ops, "输入备注…"); ok {
		t.Fatal("placeholder shown for non-empty text")
	}
	val.Set("")
	if _, ok := findTextOp(tt.Scene().Ops, "输入备注…"); !ok {
		t.Fatal("placeholder not restored after clearing text")
	}

	// IME preedit on focused empty TextArea hides placeholder until unmark.
	tt.ClickKey("a")
	tt.Engine().SetMarkedText("拼")
	if _, ok := findTextOp(tt.Scene().Ops, "输入备注…"); ok {
		t.Fatal("placeholder should be hidden during active IME preedit")
	}
	tt.Engine().UnmarkText()
	if _, ok := findTextOp(tt.Scene().Ops, "输入备注…"); !ok {
		t.Fatal("placeholder should reappear after clearing IME preedit")
	}

	// Multi-line placeholder and TextAlign respect width without changing layout bounds.
	before := a.Bounds()
	a.TextAlign(TextCenter).Placeholder("第一行提示\n第二行提示")
	op1, ok1 := findTextOp(tt.Scene().Ops, "第一行提示")
	op2, ok2 := findTextOp(tt.Scene().Ops, "第二行提示")
	if !ok1 || !ok2 {
		t.Fatal("expected both placeholder lines")
	}
	lm1 := tt.Engine().measureText("第一行提示", a.st.FontSize, a.st.FontWeight).Width
	if op1.X != cr.X+(cr.W-lm1)/2 {
		t.Fatalf("centered placeholder X = %v, want %v", op1.X, cr.X+(cr.W-lm1)/2)
	}
	if op2.Y <= op1.Y {
		t.Fatal("second placeholder line should be below first")
	}
	if a.Bounds() != before {
		t.Fatalf("placeholder changed TextArea layout bounds from %+v to %+v", before, a.Bounds())
	}

	// Manual scroll keeps empty-state placeholder pinned inside viewport.
	a.TextAlign(TextStart)
	a.ScrollTo(25)
	if op, ok := findTextOp(tt.Scene().Ops, "第一行提示"); !ok || op.Y != cr.Y+m.Ascent {
		t.Fatalf("placeholder moved with manual scroll: %+v ok=%v", op, ok)
	}
}

func TestTextAreaPlaceholderThemeAndNonInputGuard(t *testing.T) {
	tt := NewTester(func() {
		TextArea(NewSignal("")).Key("a").Placeholder("hint")
		Text("label").Placeholder("not-for-label")
	}, 200, 120)
	lightColor := thFindColor(tt.Scene().Ops, "hint")
	if lightColor != DefaultTheme.Muted {
		t.Fatalf("light placeholder color = %+v, want %+v", lightColor, DefaultTheme.Muted)
	}
	tt.Engine().SetTheme(DarkTheme)
	darkColor := thFindColor(tt.Scene().Ops, "hint")
	if darkColor != DarkTheme.Muted {
		t.Fatalf("placeholder color after theme switch = %+v, want %+v", darkColor, DarkTheme.Muted)
	}
	if op, ok := findTextOp(tt.Scene().Ops, "not-for-label"); ok {
		t.Fatalf("Placeholder on Text node leaked into scene: %+v", op)
	}
}

func thFindColor(ops []Op, text string) Color {
	for _, op := range ops {
		if op.Kind == OpText && op.Text == text {
			return op.Color
		}
	}
	return ColorClear
}
