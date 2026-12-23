package ui

import "testing"

func hasCheckboxDash(ops []Op, n *Node, th *Theme, wantColor bool) (fill, dash, checkShort bool) {
	by := n.contentRect().Y + (n.contentRect().H-18)/2
	bx := n.contentRect().X
	for _, op := range ops {
		if op.Kind == OpRect && op.Rect == (Rect{X: bx, Y: by, W: 18, H: 18}) {
			if op.Color == th.Accent {
				fill = true
			}
		}
		if op.Kind == OpLine && op.Y == by+9 && op.Y2 == op.Y && op.X2-op.X == 10 {
			wantCol := th.CheckMark
			if !wantColor {
				wantCol = th.Muted
			}
			if op.Color == wantCol {
				dash = true
			}
		}
		// Short checkmark segment is 4x4 (bx+4,by+9.5 -> bx+8,by+13.5).
		if op.Kind == OpLine && op.X2-op.X == 4 && op.Y2-op.Y == 4 {
			checkShort = true
		}
	}
	return
}

func TestCheckboxIndeterminateStaticAndToggle(t *testing.T) {
	checked := NewSignal(false)
	tt := NewTester(func() {
		Column().Gap(8).Children(func() {
			Checkbox(checked, "All").Key("all").Indeterminate().Width(120)
			Switch(NewSignal(false), "Switch").Key("sw").Indeterminate() // must ignore
		})
	}, 240, 100)

	all := tt.FindKey("all")
	th := all.resolvedTheme()
	fill, dash, checkShort := hasCheckboxDash(tt.Scene().Ops, all, th, true)
	if !fill || !dash || checkShort {
		t.Fatalf("indeterminate render mismatch: fill=%v dash=%v checkShort=%v", fill, dash, checkShort)
	}
	// Indeterminate takes visual precedence even if checked signal becomes true.
	checked.Set(true)
	fill, dash, checkShort = hasCheckboxDash(tt.Scene().Ops, all, th, true)
	if !fill || !dash || checkShort {
		t.Fatalf("indeterminate should take precedence over checked=true")
	}
	checked.Set(false)

	// Click clears indeterminate and checks the bound signal.
	tt.ClickKey("all")
	if all.indeterminate || !checked.Peek() {
		t.Fatalf("after click on indeterminate: indeterminate=%v checked=%v, want false/true", all.indeterminate, checked.Peek())
	}
	_, dash, _ = hasCheckboxDash(tt.Scene().Ops, all, th, true)
	if dash {
		t.Fatal("dash persisted after toggling out of indeterminate")
	}

	// Second click toggles normal checked -> unchecked.
	tt.ClickKey("all")
	if checked.Peek() {
		t.Fatal("normal second click should uncheck")
	}

	// Space toggles from indeterminate to checked too.
	checked.Set(false)
	all.Indeterminate(true)
	tt.Engine().setFocused(all)
	tt.Press(" ")
	if all.indeterminate || !checked.Peek() {
		t.Fatalf("space on indeterminate = indeterminate %v checked %v, want false/true", all.indeterminate, checked.Peek())
	}
}

func TestCheckboxIndeterminateReactiveAttrDisabledAndInternal(t *testing.T) {
	ind := NewSignal(true)
	checked := NewSignal(false)
	tt := NewTester(func() {
		Checkbox(checked, "Parent").Key("p").Style(Indeterminate(ind)).Width(140)
	}, 200, 50)
	p := tt.FindKey("p")
	if !p.indeterminate {
		t.Fatal("reactive Indeterminate(true) not applied")
	}
	ind.Set(false)
	tt.Scene()
	if p.indeterminate {
		t.Fatal("reactive Indeterminate(false) did not clear")
	}
	ind.Set(true)
	tt.Scene()

	// Disabled indeterminate draws dash with Muted color and ignores clicks/space.
	p.Disabled(true)
	tt.ClickKey("p")
	if checked.Peek() || !p.indeterminate {
		t.Fatal("disabled indeterminate checkbox should not change")
	}
	th := p.resolvedTheme()
	_, dashMuted, _ := hasCheckboxDash(tt.Scene().Ops, p, th, false)
	if !dashMuted {
		t.Fatal("disabled indeterminate dash should use Muted color")
	}

	// Internal state when bound value signal is nil.
	local := NewTester(func() {
		Checkbox(nil, "Local").Key("l").Indeterminate()
	}, 180, 40)
	lp := local.FindKey("l")
	local.ClickKey("l")
	if lp.indeterminate || !lp.checkedFlag {
		t.Fatalf("nil-signal indeterminate toggle failed: ind=%v flag=%v", lp.indeterminate, lp.checkedFlag)
	}

	// Indeterminate(false) clears static state and paint updates.
	p.Disabled(false)
	p.Indeterminate(false)
	if p.indeterminate {
		t.Fatal("Indeterminate(false) should clear flag")
	}
}
