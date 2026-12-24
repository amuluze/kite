package ui

import (
	"math"
	"testing"
)

func assertNear(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func TestV02PercentBoundedAndUnboundedAxes(t *testing.T) {
	tt := NewTester(func() {
		Column().Width(200).Height(400).Children(func() {
			Column().Key("mainPct").Width(Percent(50)).Height(Percent(50))
		})
		Stack().Width(200).Height(100).Children(func() {
			Box().Key("stackPct").Width(Percent(50)).Height(Percent(50))
		})
		Scroll().Width(200).Height(120).Children(func() {
			Column().Key("scrollMainPct").Height(Percent(50)).Children(func() {
				Box().Height(60)
			})
			Box().Key("scrollCrossPct").Width(Percent(50)).Height(20)
		})
		HorizontalScroll().Width(200).Height(100).Children(func() {
			Column().Key("hscrollMainPct").Width(Percent(50)).Children(func() {
				Box().Width(80).Height(20)
			})
			Box().Key("hscrollCrossPct").Height(Percent(50)).Width(20)
		})
	}, 400, 700)

	assertNear(t, "bounded column main Percent(50) H", tt.FindKey("mainPct").Bounds().H, 200)
	assertNear(t, "bounded column cross Percent(50) W", tt.FindKey("mainPct").Bounds().W, 100)
	st := tt.FindKey("stackPct").Bounds()
	assertNear(t, "Stack Percent(50) W", st.W, 100)
	assertNear(t, "Stack Percent(50) H", st.H, 50)
	// Unbounded scroll main axis: Percent degrades to natural content size, not 50% of viewport.
	assertNear(t, "vertical scroll main Percent natural H", tt.FindKey("scrollMainPct").Bounds().H, 60)
	assertNear(t, "vertical scroll cross Percent(50) W", tt.FindKey("scrollCrossPct").Bounds().W, 100)
	assertNear(t, "horizontal scroll main Percent natural W", tt.FindKey("hscrollMainPct").Bounds().W, 80)
	assertNear(t, "horizontal scroll cross Percent(50) H", tt.FindKey("hscrollCrossPct").Bounds().H, 50)

	defer func() {
		if recover() == nil {
			t.Fatal("Width(\"50%\") must panic; use ui.Percent(50)")
		}
	}()
	Box().Width("50%")
}

func TestV02FlexGrowWeightsAndBasis(t *testing.T) {
	tt := NewTester(func() {
		Row().Width(600).Height(50).Children(func() {
			Box().Key("g1").Style(Grow(1))
			Box().Key("g2").Style(Grow(2))
			Box().Key("g3").Style(Grow(3))
		})
	}, 700, 100)
	g1, g2, g3 := tt.FindKey("g1").Bounds(), tt.FindKey("g2").Bounds(), tt.FindKey("g3").Bounds()
	assertNear(t, "g1 W (1:2:3)", g1.W, 100)
	assertNear(t, "g2 W (1:2:3)", g2.W, 200)
	assertNear(t, "g3 W (1:2:3)", g3.W, 300)
	assertNear(t, "g2 X", g2.X, 100)
	assertNear(t, "g3 X", g3.X, 300)

	tt2 := NewTester(func() {
		Row().Width(400).Height(50).Children(func() {
			Box().Key("a").Style(Basis(Px(60)), Grow(1))
			Box().Key("b").Style(Basis(Px(120)), Grow(1))
		})
	}, 500, 100)
	// bases 60 + 120 = 180, free = 220; equal Grow(1) adds 110 to each basis.
	assertNear(t, "basis 60 grow share W", tt2.FindKey("a").Bounds().W, 170)
	assertNear(t, "basis 120 grow share W", tt2.FindKey("b").Bounds().W, 230)
}

func TestV02FlexShrinkWeightsMinFreezeAndNoShrink(t *testing.T) {
	tt := NewTester(func() {
		Row().Width(180).Height(50).Children(func() {
			Box().Key("m").Style(Basis(Px(100)), MinWidth(80))
			Box().Key("n").Style(Basis(Px(100)), MinWidth(0))
			Box().Key("o").Style(Basis(Px(100)), MinWidth(0))
		})
	}, 300, 100)
	// Equal base 100, initial shrink 40 hits first item min 80 -> freeze 80, other two share remaining 100 -> 50 each.
	assertNear(t, "clamped first shrink min W", tt.FindKey("m").Bounds().W, 80)
	assertNear(t, "frozen sibling 1 W", tt.FindKey("n").Bounds().W, 50)
	assertNear(t, "frozen sibling 2 W", tt.FindKey("o").Bounds().W, 50)

	tt2 := NewTester(func() {
		Row().Width(150).Height(50).Children(func() {
			Box().Key("s1").Style(Basis(Px(100)), Shrink(1), MinWidth(0))
			Box().Key("s2").Style(Basis(Px(100)), Shrink(2), MinWidth(0))
		})
	}, 300, 100)
	assertNear(t, "shrink weight 1 W", tt2.FindKey("s1").Bounds().W, 250.0/3.0)
	assertNear(t, "shrink weight 2 W", tt2.FindKey("s2").Bounds().W, 200.0/3.0)

	tt3 := NewTester(func() {
		Row().Width(150).Height(50).Children(func() {
			Box().Key("ns").Style(Basis(Px(100)), NoShrink(), MinWidth(0))
			Box().Key("sh").Style(Basis(Px(100)), Shrink(1), MinWidth(0))
		})
	}, 300, 100)
	assertNear(t, "NoShrink item stays 100", tt3.FindKey("ns").Bounds().W, 100)
	assertNear(t, "shrink sibling absorbs deficit to 50", tt3.FindKey("sh").Bounds().W, 50)
}

func TestV02AutomaticMinWidthByWidgetKind(t *testing.T) {
	t.Run("button label floor", func(t *testing.T) {
		tt := NewTester(func() {
			Row().Width(20).Height(60).Children(func() {
				Button("Save").Key("b").Style(Shrink(1))
			})
		}, 200, 100)
		b := tt.FindKey("b")
		wantMin := tt.Engine().measureText("Save", b.st.FontSize, b.st.FontWeight).Width + b.padX()
		assertNear(t, "Button auto min-content width", b.Bounds().W, wantMin)
		if b.Bounds().W <= 20 {
			t.Fatalf("button shrunk below label width: %v", b.Bounds().W)
		}
	})
	t.Run("single line Text floor overridden by explicit MinWidth(0)", func(t *testing.T) {
		tt := NewTester(func() {
			Row().Width(10).Height(50).Children(func() { Text("abcdef").Key("t") })
		}, 200, 100)
		tn := tt.FindKey("t")
		wantMin := tt.Engine().measureText("abcdef", tn.st.FontSize, tn.st.FontWeight).Width
		assertNear(t, "Text auto min-content width", tn.Bounds().W, wantMin)

		tt2 := NewTester(func() {
			Row().Width(10).Height(50).Children(func() { Text("abcdef").Key("t").Style(MinWidth(0)) })
		}, 200, 100)
		assertNear(t, "Text with MinWidth(0) shrinks to container", tt2.FindKey("t").Bounds().W, 10)
	})
	t.Run("Wrap longest word floor", func(t *testing.T) {
		tt := NewTester(func() {
			Row().Width(20).Height(200).Children(func() { Wrap("alpha beta gamma").Key("w") })
		}, 300, 250)
		w := tt.FindKey("w")
		// Longest words alpha/gamma are 5 ASCII chars -> equal measured word width in heuristic measurer.
		wordW := tt.Engine().measureText("alpha", w.st.FontSize, w.st.FontWeight).Width
		assertNear(t, "Wrap longest word min width", w.Bounds().W, wordW)
		if !tt.HasText("alpha") {
			t.Fatal("expected Wrap to wrap words into lines containing alpha")
		}
	})
	t.Run("Scroll auto min is 0", func(t *testing.T) {
		tt := NewTester(func() {
			Row().Width(60).Height(80).Children(func() {
				Scroll().Key("sc").Style(Basis(Px(200)))
				Box().Key("fixed").Style(Basis(Px(40)), NoShrink())
			})
		}, 300, 100)
		assertNear(t, "Scroll shrunk below natural width to 20", tt.FindKey("sc").Bounds().W, 20)
		assertNear(t, "NoShrink fixed sibling W", tt.FindKey("fixed").Bounds().W, 40)
	})
}

func TestV02ExplicitContainerWidthNotInflated(t *testing.T) {
	tt := NewTester(func() {
		Column().Width(120).Children(func() {
			Text("a very very long label that must not widen its fixed width container")
		})
		Row().Width(110).Children(func() {
			Text("another long label")
			Text("plus another label")
		})
	}, 400, 200)
	rootKids := tt.Engine().Root().children
	if rootKids[0].Bounds().W != 120 || rootKids[1].Bounds().W != 110 {
		t.Fatalf("explicit container Width inflated by content: %v, %v", rootKids[0].Bounds(), rootKids[1].Bounds())
	}
}

func TestV02MinMaxOrderPercentAndOwnership(t *testing.T) {
	tt := NewTester(func() {
		Row().Width(300).Height(60).Children(func() {
			Box().Key("order").Style(Width(40), MinWidth(150), MaxWidth(120))
			Box().Key("pctMin").Style(Width(10), MinWidth(Percent(25)))
		})
	}, 400, 100)
	assertNear(t, "min > max resolves to min", tt.FindKey("order").Bounds().W, 150)
	assertNear(t, "Percent MinWidth(25%) of 300", tt.FindKey("pctMin").Bounds().W, 75)

	mw := NewSignal[float64](60)
	tt2 := NewTester(func() {
		Box().Key("box").Style(Width(40), MinWidth(mw), MinWidth(70))
	}, 300, 100)
	mw.Set(90)
	tt2.Scene()
	assertNear(t, "later static MinWidth owns prop over earlier signal", tt2.FindKey("box").Bounds().W, 70)

	tt3 := NewTester(func() {
		Box().Key("box").Style(Width(40), MinWidth(70), MinWidth(mw))
	}, 300, 100)
	mw.Set(95)
	tt3.Scene()
	assertNear(t, "later signal MinWidth updates geometry", tt3.FindKey("box").Bounds().W, 95)
	mw.Set(20)
	tt3.Scene()
	assertNear(t, "signal MinWidth lowered reverts to Width", tt3.FindKey("box").Bounds().W, 40)

	defer func() {
		if recover() == nil {
			t.Fatal("MinWidth(\"fill\") should panic")
		}
	}()
	Box().Style(MinWidth("fill"))
}

func TestV02MarginNonOverlapNaturalSizeAndStack(t *testing.T) {
	tt := NewTester(func() {
		Row().Width(300).Height(80).Gap(5).Children(func() {
			Box().Key("a").Style(Width(50), Height(20), Margin(10))
			Box().Key("b").Style(Width(50), Height(20), MarginXY(6, 4), AlignSelf(AlignEnd))
		})
		Column().Key("col").Style(Gap(4)).Children(func() {
			Box().Style(Height(30), Margin(5))
			Box().Style(Height(20), Margin(2))
		})
		Stack().Key("stk").Width(200).Height(100).Children(func() {
			Box().Key("st").Style(Width(40), Height(20), MarginLTRB(12, 8, 4, 6))
		})
	}, 400, 300)
	a, b := tt.FindKey("a").Bounds(), tt.FindKey("b").Bounds()
	assertNear(t, "A X includes MarginLeft 10", a.X, 10)
	assertNear(t, "A Y includes MarginTop 10", a.Y, 10)
	assertNear(t, "B X non-overlapping with A margin and Gap", b.X, 81)
	assertNear(t, "B Y aligned to cross end inside margins", b.Y, 56)
	if b.X < a.X+a.W {
		t.Fatalf("margins overlapped: a=%+v b=%+v", a, b)
	}
	assertNear(t, "auto Column height includes child margins and Gap", tt.FindKey("col").Bounds().H, 40+4+24)
	stk, st := tt.FindKey("stk").Bounds(), tt.FindKey("st").Bounds()
	assertNear(t, "Stack child X includes left margin", st.X-stk.X, 12)
	assertNear(t, "Stack child Y includes top margin", st.Y-stk.Y, 8)
}

func TestV02ReactivePaddingGapAndLocalRelayout(t *testing.T) {
	pad := NewSignal[float64](4)
	gap := NewSignal[float64](6)
	left := NewSignal[int](5)
	tt := NewTester(func() {
		Column().Fill().Style(Padding(pad), Gap(gap)).Children(func() {
			Column().Key("inner").Children(func() {
				Box().Key("a").Height(20)
				Box().Key("b").Height(20)
			})
			Column().Key("c").Style(PaddingLTRB(left, 2, 8, 4)).Children(func() {
				Text("label").Key("ct")
			})
		})
	}, 300, 200)
	assertNear(t, "initial a X = outer pad 4", tt.FindKey("a").Bounds().X, 4)
	assertNear(t, "initial b Y = outer pad4 + a height20 (inner gap 0)", tt.FindKey("b").Bounds().Y, 24)
	assertNear(t, "initial inner Y = outer pad4", tt.FindKey("inner").Bounds().Y, 4)
	assertNear(t, "initial c frame Y = inner bottom (4+40) + outer gap6", tt.FindKey("c").Bounds().Y, 50)
	assertNear(t, "initial ct X = c frame X(4) + left padding 5", tt.FindKey("ct").Bounds().X, 9)

	fullVisits := tt.Engine().layoutVisits
	genBefore := tt.Engine().layoutGen
	pad.Set(12)
	gap.Set(18)
	left.Set(9)
	tt.Scene()
	if tt.Engine().layoutGen <= genBefore {
		t.Fatal("reactive Padding/Gap did not trigger layout pass")
	}
	if tt.Engine().layoutVisits >= fullVisits {
		t.Fatalf("reactive spacing relayout visited %d nodes >= full %d (clean subtree not skipped)", tt.Engine().layoutVisits, fullVisits)
	}
	assertNear(t, "reactive a X follows new outer pad 12", tt.FindKey("a").Bounds().X, 12)
	assertNear(t, "reactive inner Y = 12", tt.FindKey("inner").Bounds().Y, 12)
	assertNear(t, "reactive c frame Y = inner bottom (12+40) + outer gap 18", tt.FindKey("c").Bounds().Y, 70)
	assertNear(t, "reactive ct X = c frame X(12) + new left padding 9", tt.FindKey("ct").Bounds().X, 21)

	// Later static Gap overrides earlier reactive Gap binding.
	gs := NewSignal[float64](6)
	tt2 := NewTester(func() {
		Row().Gap(6).Children(func() {
			Box().Key("x").Width(20).Height(20)
			Box().Key("y").Width(20).Height(20)
		})
		Row().Style(Gap(gs), Gap(12)).Children(func() {
			Box().Key("p").Width(20).Height(20)
			Box().Key("q").Width(20).Height(20)
		})
	}, 300, 120)
	p0, q0 := tt2.FindKey("p").Bounds(), tt2.FindKey("q").Bounds()
	assertNear(t, "static later Gap(12) distance initially", q0.X-p0.X, 32)
	gs.Set(30)
	tt2.Scene()
	q1 := tt2.FindKey("q").Bounds()
	assertNear(t, "earlier Gap signal cannot override later static Gap(12)", q1.X, q0.X)
}

func TestV02JustifyAroundEvenlyAndAlignSelf(t *testing.T) {
	tt := NewTester(func() {
		Row().Key("rAround").Width(300).Height(60).Justify(JustifyAround).Children(func() {
			Box().Key("a1").Width(20).Height(20)
			Box().Key("a2").Width(20).Height(20)
			Box().Key("a3").Width(20).Height(20)
		})
		Row().Key("rEvenly").Width(300).Height(60).Justify(JustifyEvenly).Children(func() {
			Box().Key("e1").Width(20).Height(20)
			Box().Key("e2").Width(20).Height(20)
			Box().Key("e3").Width(20).Height(20)
		})
		Row().Key("rSelf").Width(200).Height(80).Children(func() {
			Box().Key("stEnd").Width(20).Height(20).Style(AlignSelf(AlignEnd))
			Box().Key("stCenter").Width(20).Height(20).Style(AlignSelf(AlignCenter))
		})
	}, 400, 250)
	ra, re, rs := tt.FindKey("rAround").Bounds(), tt.FindKey("rEvenly").Bounds(), tt.FindKey("rSelf").Bounds()
	assertNear(t, "JustifyAround a1 X", tt.FindKey("a1").Bounds().X-ra.X, 40)
	assertNear(t, "JustifyAround a2 X", tt.FindKey("a2").Bounds().X-ra.X, 140)
	assertNear(t, "JustifyAround a3 X", tt.FindKey("a3").Bounds().X-ra.X, 240)
	assertNear(t, "JustifyEvenly e1 X", tt.FindKey("e1").Bounds().X-re.X, 60)
	assertNear(t, "JustifyEvenly e2 X", tt.FindKey("e2").Bounds().X-re.X, 140)
	assertNear(t, "JustifyEvenly e3 X", tt.FindKey("e3").Bounds().X-re.X, 220)
	assertNear(t, "AlignSelf End Y", tt.FindKey("stEnd").Bounds().Y-rs.Y, 60)
	assertNear(t, "AlignSelf Center Y", tt.FindKey("stCenter").Bounds().Y-rs.Y, 30)

	tt2 := NewTester(func() {
		Row().Width(200).Height(70).Align(AlignCenter).Children(func() {
			Box().Key("centered").Width(20)
			Box().Key("stretchSelf").Width(20).Style(AlignSelf(AlignStretch))
		})
	}, 300, 100)
	assertNear(t, "AlignSelf(AlignStretch) stretches auto child H", tt2.FindKey("stretchSelf").Bounds().H, 70)
}

func TestV02FlowWrapContainer(t *testing.T) {
	tt := NewTester(func() {
		Flow().Key("flow").Width(200).Gap(10).Children(func() {
			Box().Key("f1").Width(60).Height(20)
			Box().Key("f2").Width(60).Height(20)
			Box().Key("f3").Width(60).Height(20)
			Box().Key("f4").Width(60).Height(20)
			Box().Key("f5").Width(60).Height(20)
		})
		Row().Width(100).Children(func() {
			Box().Key("r1").Width(60).Height(20).Style(NoShrink())
			Box().Key("r2").Width(60).Height(20).Style(NoShrink())
		})
	}, 300, 300)
	f := tt.FindKey("flow").Bounds()
	assertNear(t, "Flow natural wrapped height = 2 lines * 20 + Gap 10", f.H, 50)
	keys := []string{"f1", "f2", "f3", "f4", "f5"}
	wantXs := []float64{0, 70, 140, 0, 70}
	wantYs := []float64{0, 0, 0, 30, 30}
	for i, k := range keys {
		r := tt.FindKey(k).Bounds()
		assertNear(t, k+" X", r.X-f.X, wantXs[i])
		assertNear(t, k+" Y", r.Y-f.Y, wantYs[i])
	}
	r1, r2 := tt.FindKey("r1").Bounds(), tt.FindKey("r2").Bounds()
	assertNear(t, "Row children stay on one line (same Y)", r1.Y, r2.Y)
	assertNear(t, "Row second item advances horizontally without wrapping", r2.X-r1.X, 60)

	tt2 := NewTester(func() {
		Flow().Key("flow").Width(150).Gap(10).Align(AlignCenter).Children(func() {
			Box().Key("short").Width(60).Height(20)
			Box().Key("tall").Width(60).Height(30)
		})
	}, 300, 100)
	fl := tt2.FindKey("flow").Bounds()
	assertNear(t, "two items fit on one 130pt line", tt2.FindKey("tall").Bounds().Y-fl.Y, 0)
	assertNear(t, "AlignCenter line offset of 20pt item in 30pt line", tt2.FindKey("short").Bounds().Y-fl.Y, 5)
}

func TestV02ChainLayoutHelpers(t *testing.T) {
	tt := NewTester(func() {
		Row().Width(240).Height(60).Children(func() {
			Box().Key("c1").Grow(1).Basis(Px(20)).Margin(5)
			Box().Key("c2").Grow(1).Basis(Px(20)).Margin(5).Shrink(0)
			Box().Key("c3").Width(40).MinWidth(50).MaxWidth(60).MarginXY(2, 3)
		})
	}, 300, 100)
	c1, c2, c3 := tt.FindKey("c1").Bounds(), tt.FindKey("c2").Bounds(), tt.FindKey("c3").Bounds()
	// chain Width(40).MinWidth(50): min constraint clamps fixed width up to 50.
	assertNear(t, "chain MinWidth overrides Width(40) to 50", c3.W, 50)
	// Outer footprints: c1 (5+?+5), c2, c3(2+50+2). Grow only on c1 and c2 (both Grow(1)); free distributed equally from bases 20+20.
	// Sum margins/gaps: c1 mX=10, c2 mX=10, c3 mX=4 -> extra non-main = 24; c3 main = 50 -> remaining for c1+c2 main = 240 - 24 - 50 = 166.
	// c1 and c2 initial main = basis 20 each (40 sum) -> free above bases = 126 -> share 63 each -> main = 20 + 63 = 83 (c2 Shrink(0) still grows).
	assertNear(t, "chain Grow from Basis with equal weights c1", c1.W, 83)
	assertNear(t, "chain Grow from Basis with equal weights c2", c2.W, 83)
	assertNear(t, "Margin(5) applied on chain c1 X offset", c1.X, 5)
	if !(c2.X > c1.X+c1.W && c3.X > c2.X+c2.W) {
		t.Fatalf("chain margins caused overlap: c1=%+v c2=%+v c3=%+v", c1, c2, c3)
	}

	// .Flow(false) disables wrapping on a Flow box back to single row.
	tt2 := NewTester(func() {
		Flow().Key("f").Flow(false).Width(100).Children(func() {
			Box().Width(60).Height(20)
			Box().Width(60).Height(20)
		})
	}, 300, 100)
	f := tt2.FindKey("f")
	a, b := f.children[0].Bounds(), f.children[1].Bounds()
	assertNear(t, ".Flow(false) second item stays on same Y", a.Y, b.Y)
}

func TestV02PercentConstraintUnboundedScrollAndInvalidInput(t *testing.T) {
	tt := NewTester(func() {
		HorizontalScroll().Width(150).Height(80).Children(func() {
			Column().Key("hitem").Style(MinWidth(Percent(50))).Children(func() {
				Box().Width(90).Height(20)
			})
		})
		Row().Width(200).Height(40).Children(func() {
			Box().Key("negPct").Width(Percent(-25))
			Box().Key("nanPct").Width(Percent(math.NaN()))
		})
	}, 400, 200)
	// Horizontal scroll main axis is unbounded: Percent MinWidth must not multiply the huge unconstrained sentinel.
	// Natural width is 90 (not 50% of viewport and not astronomically wide).
	// Note: applyDims measurement uses unconstrained sentinel so Percent MinWidth is ignored there.
	assertNear(t, "unbounded horizontal scroll main ignores Percent MinWidth explosion", tt.FindKey("hitem").Bounds().W, 90)
	assertNear(t, "negative Percent clamps to 0", tt.FindKey("negPct").Bounds().W, 0)
	assertNear(t, "NaN Percent clamps to 0", tt.FindKey("nanPct").Bounds().W, 0)
}
