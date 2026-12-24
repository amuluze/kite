package ui

import (
	"slices"
	"testing"
)

func TestStyleWhenInnerBindingsDisposedOnDetach(t *testing.T) {
	orig := DefaultTheme
	defer SetTheme(orig)
	show := NewSignal(true)
	cond := NewSignal(false)
	colorSig := NewSignal(Hex("#112233"))
	reads := 0
	tt := NewTester(func() {
		Show(show, func() {
			Column().Key("wrap").Width(100).Height(40).
				Style(StyleWhen(cond, Background(func() Color { reads++; colorSig.Get(); return colorSig.Peek() })))
		})
	}, 200, 100)
	// Drain initial effect runs.
	_ = tt.Scene()
	cond.Set(true)
	tt.Scene()
	baseReads := reads
	if baseReads == 0 {
		t.Fatal("inner reactive Background binding did not run")
	}
	// Detach Show branch: inner bindings must be disposed and stop reading signals.
	show.Set(false)
	tt.Scene()
	afterDetach := reads
	colorSig.Set(Hex("#445566"))
	cond.Set(false)
	cond.Set(true)
	_ = tt.Scene()
	if reads != afterDetach {
		t.Fatalf("inner StyleWhen binding leaked after branch detach: reads %d -> %d", afterDetach, reads)
	}
	tt.Engine().Close()
	if cond != nil {
		// Closed engine must also remain safe on signal writes.
		cond.Set(false)
	}
}

func TestBaseStyleThenStyleOverrides(t *testing.T) {
	baseColor := NewSignal(Hex("#111111"))
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("s").Width(80).Height(30).
				BaseStyle(Background(baseColor), Radius(4), Padding(12)).
				Style(Background(Hex("#222222"))).
				Pad(5)
		})
	}, 200, 100)
	n := tt.FindKey("s")
	if n.st.Radius != 4 {
		t.Fatalf("BaseStyle Radius(4) missing: %v", n.st.Radius)
	}
	if n.st.Background != Hex("#222222") {
		t.Fatalf(".Style Background should override BaseStyle: %+v", n.st.Background)
	}
	if n.st.PaddingLeft != 5 {
		t.Fatalf("chain .Pad(5) should override BaseStyle Padding(12): %v", n.st.PaddingLeft)
	}
	// Later reactive BaseStyle updates must not overwrite later static .Style.
	baseColor.Set(Hex("#999999"))
	tt.Scene()
	if n.st.Background != Hex("#222222") {
		t.Fatalf("BaseStyle reactive update overwrote later .Style: %+v", n.st.Background)
	}
}

func TestStyleWhenPaintOnlyVsLayoutDirty(t *testing.T) {
	paintOn := NewSignal(false)
	sizeOn := NewSignal(false)
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("paint").Width(50).Height(20).
				Style(Background(Hex("#111111"))).
				Style(StyleWhen(paintOn, Background(Hex("#22aa22")), Radius(8)))
			Column().Key("size").Width(40).Height(20).
				Style(StyleWhen(sizeOn, Width(120), FontSize(20)))
		})
	}, 300, 200)
	eng := tt.Engine()
	eng.layout()
	gen := eng.layoutGen

	p := tt.FindKey("paint")
	paintOn.Set(true)
	tt.Scene()
	if p.st.Background != Hex("#22aa22") || p.st.Radius != 8 {
		t.Fatalf("paint StyleWhen true not applied: bg=%+v r=%v", p.st.Background, p.st.Radius)
	}
	if eng.layoutGen != gen || eng.layoutDirty {
		t.Fatalf("paint-only StyleWhen caused layout: gen %d -> %d dirty=%v", gen, eng.layoutGen, eng.layoutDirty)
	}
	paintOn.Set(false)
	tt.Scene()
	if p.st.Background != Hex("#111111") || p.st.Radius != 0 {
		t.Fatalf("paint StyleWhen false did not restore base: bg=%+v r=%v", p.st.Background, p.st.Radius)
	}
	if eng.layoutGen != gen {
		t.Fatalf("paint-only StyleWhen false caused layout: gen %d", eng.layoutGen)
	}

	s := tt.FindKey("size")
	sizeOn.Set(true)
	tt.Scene()
	if s.Bounds().W != 120 || eng.layoutGen <= gen {
		t.Fatalf("width StyleWhen should relayout to 120: W=%v gen=%d", s.Bounds().W, eng.layoutGen)
	}
	sizeOn.Set(false)
	tt.Scene()
	if s.Bounds().W != 40 {
		t.Fatalf("width StyleWhen off should restore 40, got %v", s.Bounds().W)
	}
}

func TestStyleWhenReactiveBaseUpdateDuringHoverAndLateStyleOverride(t *testing.T) {
	baseC := NewSignal(Hex("#101010"))
	hoverC := Hex("#303030")
	cond := NewSignal(false)
	tt := NewTester(func() {
		Column().Gap(10).Children(func() {
			Column().Key("reactiveBase").Width(100).Height(40).
				Style(Background(baseC)).
				Style(StyleWhen(Hovered(), Background(hoverC)))
			// Later user .Style declared AFTER StyleWhen must win over StyleWhen even when cond flips later.
			Column().Key("lateUser").Width(100).Height(40).
				Style(StyleWhen(cond, Background(Hex("#ff0000")), Padding(20))).
				Style(Background(Hex("#0000ff"))).
				Pad(4)
		})
	}, 300, 200)
	rb := tt.FindKey("reactiveBase")
	b := rb.Bounds()
	tt.Move(b.X+10, b.Y+10)
	if rb.st.Background != hoverC {
		t.Fatalf("hover StyleWhen did not apply: %+v", rb.st.Background)
	}
	// Outer base signal changes while hover overlay is active.
	baseC.Set(Hex("#505050"))
	tt.Scene()
	if rb.st.Background != hoverC {
		t.Fatalf("hover overlay must stay on top while base signal changes: %+v", rb.st.Background)
	}
	tt.Move(b.X+b.W+80, b.Y+10) // move outside node
	if rb.st.Background != Hex("#505050") {
		t.Fatalf("hover leave must restore latest base color #505050, got %+v", rb.st.Background)
	}

	// User late style declared after StyleWhen never gets clobbered by cond toggle.
	lu := tt.FindKey("lateUser")
	cond.Set(true)
	tt.Scene()
	if lu.st.Background != Hex("#0000ff") || lu.st.PaddingLeft != 4 {
		t.Fatalf("later user Style lost to StyleWhen: bg=%+v pad=%v", lu.st.Background, lu.st.PaddingLeft)
	}
	cond.Set(false)
	tt.Scene()
	if lu.st.Background != Hex("#0000ff") || lu.st.PaddingLeft != 4 {
		t.Fatal("late user Style lost after StyleWhen off")
	}
}

func TestStyleWhenNestedHoverAndPressedAndCustomCondition(t *testing.T) {
	extra := NewSignal(false)
	tt := NewTester(func() {
		Column().Key("n").Width(100).Height(50).
			Style(Background(Hex("#111111"))).
			Style(StyleWhen(Hovered(), Background(Hex("#222222")))).
			Style(StyleWhen(Pressed(), Background(Hex("#333333")))).
			Style(StyleWhen(Condition(func(n *Node) bool { return extra.Get() }), Foreground(Hex("#abcdef")))).
			OnPointerDown(func(ev PointerEvent) bool { return true })
	}, 300, 200)
	n := tt.FindKey("n")
	b := n.Bounds()
	tt.Move(b.X+10, b.Y+10)
	if n.st.Background != Hex("#222222") {
		t.Fatalf("hover bg expected, got %+v", n.st.Background)
	}
	tt.Engine().HandleMouseDown(b.X+10, b.Y+10, 0)
	if n.st.Background != Hex("#333333") {
		t.Fatalf("pressed bg should overlay hover bg, got %+v", n.st.Background)
	}
	// Extra condition toggles Foreground independently.
	extra.Set(true)
	tt.Scene()
	if n.st.Foreground != Hex("#abcdef") || n.st.Background != Hex("#333333") {
		t.Fatal("custom Condition StyleWhen did not apply Foreground or disturbed Background")
	}
	// Release and leave in reverse order -> returns base.
	tt.Engine().HandleMouseUp(b.X+10, b.Y+10, 0)
	tt.Move(b.X+b.W+50, b.Y+b.H+20)
	extra.Set(false)
	tt.Scene()
	if n.st.Background != Hex("#111111") || n.st.Foreground != n.resolvedTheme().Text {
		t.Fatalf("nested StyleWhen did not unwind to base: bg=%+v fg=%+v wantFg=%+v", n.st.Background, n.st.Foreground, n.resolvedTheme().Text)
	}
}

func TestBaseControlsMeasurementBehaviorAndBareDrawing(t *testing.T) {
	tt := NewTester(func() {
		Column().Gap(8).Children(func() {
			Column().Key("refW").Children(func() { Text("Save").Key("refLbl") })
			ButtonBase().Key("bb").Pad(10).Gap(6).OnClick(func() {}).Children(func() {
				Column().Key("icon").Width(20).Height(20)
				Text("Save").Key("bl")
			})
			Button("Builtin").Key("builtinBtn").Children(func() { Column().Key("btnKid").Width(15).Height(15) })
			CheckboxBase(NewSignal(false)).Key("cb")
			SwitchBase(NewSignal(false)).Key("sw")
			SliderBase(NewSignal(5.0), 0, 10).Key("hslider")
			SliderBase(NewSignal(5.0), 0, 10).Vertical().Key("vslider")
			TextFieldBase(NewSignal("init")).Key("tf")
		})
	}, 500, 700)

	refLblW := tt.FindKey("refLbl").Bounds().W
	bb := tt.FindKey("bb")
	bbB, icB, blB := bb.Bounds(), tt.FindKey("icon").Bounds(), tt.FindKey("bl").Bounds()
	wantBBW := 20 + 6 + refLblW + 20
	if bbB.W < wantBBW-0.01 || bbB.W > wantBBW+0.01 {
		t.Fatalf("ButtonBase natural width with children = %v, want %v (20+6+%v+20)", bbB.W, wantBBW, refLblW)
	}
	assertNear(t, "ButtonBase icon X after left pad", icB.X-bbB.X, 10)
	assertNear(t, "ButtonBase label X after icon+Gap", blB.X-bbB.X, 10+20+6)
	if icB.W != 20 || icB.H != 20 {
		t.Fatalf("ButtonBase child lost layout: %+v", icB)
	}
	// Built-in kindButton child placement also fixed.
	btnKid := tt.FindKey("btnKid").Bounds()
	if btnKid.W != 15 || btnKid.H != 15 {
		t.Fatalf("kindButton with children did not place child: %+v", btnKid)
	}

	// Bare CheckboxBase toggles via click and Space; no forced 18x18 box when custom children given.
	cbSig := NewSignal(false)
	cbT := NewTester(func() {
		Column().Gap(8).Children(func() {
			CheckboxBase(cbSig).Key("c0").Width(80).Height(28)
			CheckboxBase(cbSig).Key("cCustom").Children(func() { Column().Width(24).Height(24).Background(Hex("#aa0000")) })
		})
	}, 200, 200)
	_ = tt.FindKey("cb").Bounds()
	cb0 := cbT.FindKey("c0")
	cbT.ClickKey("c0")
	if !cbSig.Peek() {
		t.Fatal("CheckboxBase click did not toggle signal")
	}
	cb0.RequestFocus()
	cbT.Press(" ")
	if cbSig.Peek() {
		t.Fatal("CheckboxBase Space did not toggle signal back")
	}
	customCB := cbT.FindKey("cCustom").Bounds()
	if customCB.H < 24 || customCB.W < 24 {
		t.Fatalf("CheckboxBase custom children natural size ignored: %+v", customCB)
	}

	// SwitchBase uses AXRoleSwitch and toggles.
	sw := tt.FindKey("sw")
	swFound := false
	for _, a := range tt.Engine().AccessibilitySnapshot() {
		if a.Target() == sw && a.Role == AXRoleSwitch {
			swFound = true
		}
	}
	if !swFound {
		t.Fatal("SwitchBase AX role should be AXSwitch")
	}
	tt.ClickKey("sw")
	_ = cbSig

	// SliderBase horizontal natural 180x22, vertical natural 22x180.
	hb, vb := tt.FindKey("hslider").Bounds(), tt.FindKey("vslider").Bounds()
	if hb.W != 180 || hb.H != 22 || vb.W != 22 || vb.H != 180 {
		t.Fatalf("SliderBase horizontal/vertical natural sizes = %v / %v, want 180x22 and 22x180", hb, vb)
	}
	// Vertical slider click near top sets value near max (10), keyboard Down decreases, Up increases.
	vs := tt.FindKey("vslider")
	tt.Engine().HandleMouseDown(vb.X+vb.W/2, vb.Y+8+1, 0)
	tt.Engine().HandleMouseUp(vb.X+vb.W/2, vb.Y+8+1, 0)
	if vs.sliderValue < 9 {
		t.Fatalf("vertical slider click near top should set high value (~10), got %v", vs.sliderValue)
	}
	vBefore := vs.sliderValue
	vs.RequestFocus()
	tt.Press("Down")
	if vs.sliderValue >= vBefore {
		t.Fatalf("vertical slider Down should decrease value: %v -> %v", vBefore, vs.sliderValue)
	}
	tt.Press("Up")
	if vs.sliderValue < vBefore-1e-6 {
		t.Fatal("vertical slider Up should increase value")
	}

	// TextFieldBase reuses full text editing state machine with minimal chrome.
	tfSig := NewSignal("init")
	tfT := NewTester(func() { TextFieldBase(tfSig).Key("tf") }, 300, 100)
	tfT.ClickKey("tf")
	if tfT.FocusedKey() != "tf" {
		t.Fatal("TextFieldBase click did not focus")
	}
	tfT.Type("!")
	if tfSig.Peek() != "init!" {
		t.Fatalf("TextFieldBase typing failed: %q", tfSig.Peek())
	}
	tfT.Press("Backspace")
	if tfSig.Peek() != "init" {
		t.Fatalf("TextFieldBase Backspace failed: %q", tfSig.Peek())
	}
	tfB := tfT.FindKey("tf").Bounds()
	tt0Bg, ok := rectColor(tfT.Scene(), tfB)
	if ok && tt0Bg.A != 0 {
		t.Fatalf("TextFieldBase should have clear background by default, got %+v", tt0Bg)
	}
}

func TestButtonBaseBuiltinFocusRingSuppressedButCustomWorks(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			ButtonBase().Key("plain").Width(80).Height(30)
			ButtonBase().Key("styled").Width(80).Height(30).Style(StyleWhen(Focused(), BorderWidth(2), BorderColor(Hex("#00ff00"))))
		})
	}, 200, 100)
	p := tt.FindKey("plain")
	p.RequestFocus()
	scene := tt.Scene()
	strokeCount := 0
	for _, op := range scene.Ops {
		if op.Kind == OpStrokeRect && op.Rect.X >= p.Bounds().X-1 && op.Rect.X+op.Rect.W <= p.Bounds().X+p.Bounds().W+1 {
			strokeCount++
		}
	}
	if strokeCount != 0 {
		t.Fatalf("bare ButtonBase without user focus style should not draw built-in focus ring, got %d strokes", strokeCount)
	}

	st := tt.FindKey("styled")
	st.RequestFocus()
	scene2 := tt.Scene()
	customStroke := false
	for _, op := range scene2.Ops {
		if op.Kind == OpStrokeRect && op.Color == Hex("#00ff00") {
			customStroke = true
		}
	}
	if !customStroke {
		t.Fatal("ButtonBase StyleWhen(Focused(), BorderWidth(2), BorderColor) did not draw custom border")
	}
}

func TestExplicitBackgroundWinsOverBuiltinHoverPaint(t *testing.T) {
	tt := NewTester(func() {
		Button("CustomBG").Key("b").Background(Hex("#ff8800")).OnClick(func() {})
	}, 200, 100)
	b := tt.FindKey("b")
	tt.Move(b.Bounds().X+10, b.Bounds().Y+10)
	c, ok := rectColor(tt.Scene(), b.Bounds())
	if !ok || c != Hex("#ff8800") {
		t.Fatalf("explicit Background on hover replaced by built-in hover color: %+v", c)
	}
}

func TestOptionsReactiveAndUnifiedSetOptions(t *testing.T) {
	eqStrs := func(a, b []string) bool { return slices.Equal(a, b) }
	tabsOpts := NewSignalFunc([]string{"One", "Two", "Three"}, eqStrs)
	selTab := NewSignal("Two")
	selOpts := NewSignalFunc([]string{"Red", "Green"}, eqStrs)
	selSig := NewSignal("Green")
	tt := NewTester(func() {
		Column().Gap(8).Children(func() {
			Tabs(tabsOpts, selTab).Key("tabs")
			Select(selOpts, selSig).Key("sel")
		})
	}, 500, 300)
	tabs, sel := tt.FindKey("tabs"), tt.FindKey("sel")
	if tabs.selectedIndex != 1 || sel.selectedIndex != 1 {
		t.Fatalf("initial selectedIndex mismatch: tabs=%d sel=%d", tabs.selectedIndex, sel.selectedIndex)
	}
	tw0, sw0 := tabs.Bounds().W, sel.Bounds().W

	tabsOpts.Set([]string{"One", "Two", "Three", "FourVeryLongLabel"})
	tt.Scene()
	if tabs.Bounds().W <= tw0 {
		t.Fatalf("reactive Tabs options did not widen Tabs: %v -> %v", tw0, tabs.Bounds().W)
	}
	tabsOpts.Set([]string{"Three", "One"})
	tt.Scene()
	if tabs.selectedIndex != 0 || selTab.Peek() != "Two" {
		t.Fatalf("removed selected tab label should fall back display to 0 without rewriting signal: idx=%d sig=%q", tabs.selectedIndex, selTab.Peek())
	}

	// Unified SetOptions works on Select too, and reacts to Select option signals.
	sel.SetOptions([]string{"Tiny", "ExtraWideOptionLabel12345"})
	tt.Scene()
	if sel.selectedIndex != 0 || selSig.Peek() != "Green" {
		t.Fatalf("Select.SetOptions selected sync wrong: idx=%d sig=%q", sel.selectedIndex, selSig.Peek())
	}
	selOpts.Set([]string{"Red", "Green", "AnotherSuperLongOptionName"})
	tt.Scene()
	if sel.Bounds().W <= sw0 || sel.selectedIndex != 1 {
		t.Fatalf("reactive Select options failed to resize/preserve selection: W %v->%v idx=%d", sw0, sel.Bounds().W, sel.selectedIndex)
	}
	sel.SetOptions(nil)
	tt.Scene()
	if sel.selectedIndex != -1 {
		t.Fatalf("SetOptions(nil) should set selectedIndex=-1, got %d", sel.selectedIndex)
	}
	tabs.SetOptions(nil)
	tt.Scene()
	if tabs.selectedIndex != -1 || tabs.focusable() {
		t.Fatal("Tabs.SetOptions(nil) should set selectedIndex=-1 and non-focusable")
	}
}

func TestPartRectAndItemRectGeometry(t *testing.T) {
	tt := NewTester(func() {
		Column().Gap(6).Children(func() {
			Checkbox(NewSignal(false), "opt").Key("cb").Width(200).Height(30)
			Switch(NewSignal(true), "").Key("sw").Width(80).Height(30)
			Slider(NewSignal(5.0), 0, 10).Key("sl").Width(200).Height(40)
			Slider(NewSignal(2.5), 0, 10).Vertical().Key("vsl").Width(40).Height(200)
			Progress(25.0, 0, 100).Key("pg").Width(200).Height(10)
			Select([]string{"Alpha", "Beta"}, nil).Key("sel").Width(160).Height(32)
			Tabs([]string{"One", "Two", "Three"}, nil).Key("tabs").Width(300).Height(30)
		})
	}, 400, 600)

	cb := tt.FindKey("cb")
	boxR, ok := cb.PartRect(PartBox)
	if !ok || boxR.W != 18 || boxR.H != 18 {
		t.Fatalf("checkbox PartBox = %+v ok=%v", boxR, ok)
	}
	lblR, ok := cb.PartRect(PartLabel)
	if !ok || lblR.X < boxR.X+boxR.W {
		t.Fatalf("checkbox PartLabel should sit after box: label=%+v box=%+v", lblR, boxR)
	}

	sw := tt.FindKey("sw")
	trk, ok1 := sw.PartRect(PartTrack)
	th1, ok2 := sw.PartRect(PartThumb)
	if !ok1 || !ok2 || trk.W != 38 || trk.H != 22 || th1.X <= trk.X {
		t.Fatalf("Switch PartTrack/PartThumb (checked=true): track=%+v thumb=%+v", trk, th1)
	}

	sl := tt.FindKey("sl")
	st, ok3 := sl.PartRect(PartTrack)
	sh, ok4 := sl.PartRect(PartThumb)
	sf, ok5 := sl.PartRect(PartFill)
	if !ok3 || !ok4 || !ok5 || st.W != sl.Bounds().W-16 {
		t.Fatalf("horizontal Slider track/thumb/fill parts: track=%+v thumb=%+v fill=%+v", st, sh, sf)
	}
	// Thumb center should match fraction 0.5 along track, fill should end at thumb center.
	assertNear(t, "Slider thumb center at 50% of track", (sh.X + sh.W/2 - st.X), st.W*0.5)
	assertNear(t, "Slider fill ends at thumb center", sf.X+sf.W, st.X+st.W*0.5)

	vsl := tt.FindKey("vsl")
	vst, _ := vsl.PartRect(PartTrack)
	vsh, _ := vsl.PartRect(PartThumb)
	assertNear(t, "Vertical slider thumb center at 25% value from bottom", (vsh.Y + vsh.H/2 - vst.Y), vst.H*0.75)

	pg := tt.FindKey("pg")
	pf, ok6 := pg.PartRect(PartFill)
	if !ok6 {
		t.Fatal("Progress PartFill missing")
	}
	assertNear(t, "Progress 25% PartFill width", pf.W, pg.Bounds().W*0.25)

	sel := tt.FindKey("sel")
	ar, ok7 := sel.PartRect(PartArrow)
	slLbl, ok8 := sel.PartRect(PartLabel)
	if !ok7 || !ok8 || ar.X <= slLbl.X || slLbl.W != sel.contentRect().W-20 {
		t.Fatalf("Select PartArrow/PartLabel mismatch: arrow=%+v label=%+v selBounds=%+v", ar, slLbl, sel.Bounds())
	}

	tabs := tt.FindKey("tabs")
	i0, ok9 := tabs.ItemRect(0)
	i1, ok10 := tabs.ItemRect(1)
	_, badNeg := tabs.ItemRect(-1)
	_, badBig := tabs.ItemRect(99)
	if !ok9 || !ok10 || badNeg || badBig || i0.W <= 0 || i1.X < i0.X+i0.W-0.01 {
		t.Fatalf("Tabs ItemRect invalid: i0=%+v i1=%+v ok=%v/%v bad=%v/%v", i0, i1, ok9, ok10, badNeg, badBig)
	}
}
