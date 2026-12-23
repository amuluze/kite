package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// P0 regression points:
// 1. Nested Effect lifecycle follows outer run scope, Stop and Engine.Close.
// 2. Show/Each are layout-transparent fragments using parent axis and Gap.
// 3. Width/Height bind reactive sources and respect declaration order.
// 4. FontSize accepts int signals and invalid style types fail fast.
// 5. Indeterminate binding respects later plain declaration.
// 6. Explicit Engine.SetTheme is not overridden by global SetTheme.

func TestEffectNestedComputationsFollowRunScope(t *testing.T) {
	cond := NewSignal(true)
	input := NewSignal(0)
	outerRuns, innerRuns := 0, 0
	eng := NewEngine(func() {
		NewEffect(func() {
			outerRuns++
			if cond.Get() {
				NewEffect(func() {
					_ = input.Get()
					innerRuns++
				})
			}
		})
	}, 200, 100)
	defer eng.Close()
	eng.Build()
	if outerRuns != 1 || innerRuns != 1 {
		t.Fatalf("initial runs outer=%d inner=%d, want 1/1", outerRuns, innerRuns)
	}

	input.Set(1)
	if outerRuns != 1 || innerRuns != 2 {
		t.Fatalf("input.Set(1) runs outer=%d inner=%d, want 1/2", outerRuns, innerRuns)
	}

	cond.Set(false)
	input.Set(2)
	if outerRuns != 2 || innerRuns != 2 {
		t.Fatalf("after branch disabled old inner effect still ran: outer=%d inner=%d, want 2/2", outerRuns, innerRuns)
	}

	cond.Set(true)
	input.Set(3)
	if outerRuns != 3 || innerRuns != 4 {
		t.Fatalf("re-enabled branch should have exactly one inner effect: outer=%d inner=%d, want 3/4", outerRuns, innerRuns)
	}

	eng.Close()
	before := innerRuns
	input.Set(4)
	if innerRuns != before {
		t.Fatalf("inner effect survived Engine.Close: inner runs %d -> %d", before, innerRuns)
	}
}

func TestEffectStopDisposesOwnedInnerEffect(t *testing.T) {
	trigger := NewSignal(0)
	innerSrc := NewSignal(0)
	innerRuns := 0
	var outer *Effect
	eng := NewEngine(func() {
		outer = NewEffect(func() {
			_ = trigger.Get()
			NewEffect(func() {
				_ = innerSrc.Get()
				innerRuns++
			})
		})
	}, 200, 100)
	defer eng.Close()
	eng.Build()
	if innerRuns != 1 {
		t.Fatalf("initial innerRuns=%d, want 1", innerRuns)
	}
	outer.Stop()
	innerSrc.Set(1)
	trigger.Set(1)
	if innerRuns != 1 {
		t.Fatalf("outer.Stop left inner effect alive: innerRuns=%d, want 1", innerRuns)
	}
}

func TestShowFragmentsAreLayoutTransparentInRow(t *testing.T) {
	cond := NewSignal(true)
	tt := NewTester(func() {
		Row().Gap(10).Children(func() {
			Button("A").Key("a")
			Show(cond, func() {
				Button("B").Key("b")
				Button("C").Key("c")
			}).Key("frag")
			Button("D").Key("d")
		})
	}, 600, 100)
	tt.Scene()

	assertInlineRow := func(keys ...string) {
		t.Helper()
		tt.Scene()
		for i := 1; i < len(keys); i++ {
			prev := tt.FindKey(keys[i-1])
			cur := tt.FindKey(keys[i])
			if prev == nil || cur == nil {
				t.Fatalf("missing node in %v", keys)
			}
			p, c := prev.Bounds(), cur.Bounds()
			if absDiff(p.Y, c.Y) > 1e-6 {
				t.Fatalf("%s and %s not on parent row axis: y=%v vs %v", prev.key, cur.key, p.Y, c.Y)
			}
			wantX := p.X + p.W + 10
			if absDiff(c.X, wantX) > 1e-6 {
				t.Fatalf("%s.X = %v, want parent Gap spacing %v (prev %s right=%v)", cur.key, c.X, wantX, prev.key, p.X+p.W)
			}
		}
	}
	assertInlineRow("a", "b", "c", "d")
	frag := tt.FindKey("frag").Bounds()
	b, c := tt.FindKey("b").Bounds(), tt.FindKey("c").Bounds()
	if absDiff(frag.X, b.X) > 1e-6 || absDiff(frag.W, (c.X+c.W)-b.X) > 1e-6 {
		t.Fatalf("dynamic fragment Bounds should be union of visible children: frag=%+v children=%+v/%+v", frag, b, c)
	}

	cond.Set(false)
	tt.Scene()
	d := tt.FindKey("d").Bounds()
	a := tt.FindKey("a").Bounds()
	if absDiff(d.X, a.X+a.W+10) > 1e-6 {
		t.Fatalf("empty Show added an extra layout slot/gap: d.X=%v, want %v", d.X, a.X+a.W+10)
	}
	cond.Set(true)
	assertInlineRow("a", "b", "c", "d")
}

func TestEachFragmentsUseParentAxisGapAndScroll(t *testing.T) {
	items := NewSignalFunc([]string{"x", "y"}, slices.Equal)
	tt := NewTester(func() {
		Column().Gap(10).Children(func() {
			Row().Gap(7).Children(func() {
				Button("start").Key("start")
				Each(items, func(s string) string { return s }, func(item string) {
					Button(item).Key("item-" + item)
				})
				Button("end").Key("end")
			})
			HorizontalScroll().Key("hs").Width(60).Gap(8).Height(90).Children(func() {
				Show(NewSignal(true), func() {
					Column().Key("h1").Width(50).Height(40)
					Column().Key("h2").Width(50).Height(40)
				})
			})
		})
	}, 700, 220)
	tt.Scene()

	checkChain := func(keys ...string) {
		t.Helper()
		tt.Scene()
		for i := 1; i < len(keys); i++ {
			p, c := tt.FindKey(keys[i-1]).Bounds(), tt.FindKey(keys[i]).Bounds()
			if absDiff(p.Y, c.Y) > 1e-6 || absDiff(c.X, p.X+p.W+7) > 1e-6 {
				t.Fatalf("Each children not in parent Row with Gap 7: %s=%+v %s=%+v", keys[i-1], p, keys[i], c)
			}
		}
	}
	checkChain("start", "item-x", "item-y", "end")

	items.Set([]string{"x", "z"})
	if tt.FindKey("item-y") != nil {
		t.Fatal("removed Each row still in tree")
	}
	checkChain("start", "item-x", "item-z", "end")

	h1, h2 := tt.FindKey("h1").Bounds(), tt.FindKey("h2").Bounds()
	cr := tt.FindKey("hs").contentRect()
	if absDiff(h1.X, cr.X) > 1e-6 || absDiff(h2.X, h1.X+50+8) > 1e-6 || absDiff(h1.Y, h2.Y) > 1e-6 {
		t.Fatalf("Show fragment inside HorizontalScroll not spliced into parent axis: h1=%+v h2=%+v cr=%+v", h1, h2, cr)
	}
	tt.FindKey("hs").ScrollToX(15)
	tt.Scene()
	if got := tt.FindKey("h2").Bounds().X; absDiff(got, (h2.X-15)) > 1e-6 {
		t.Fatalf("horizontal scroll offset did not translate spliced child: h2.X=%v, want %v (h1now=%+v scrollX=%v scrollXMax=%v hsRect=%+v)", got, h2.X-15, tt.FindKey("h1").Bounds(), tt.FindKey("hs").scrollX, tt.FindKey("hs").scrollXMax, tt.FindKey("hs").contentRect())
	}
}

func TestWidthAndHeightReactiveAndOwnership(t *testing.T) {
	w := NewSignal(100.0)
	wi := NewSignal(60)
	tt := NewTester(func() {
		Column().Align(AlignStart).Children(func() {
			Column().Key("attr").Style(Width(w), Height(func() float64 { return w.Get() / 2 }))
			Column().Key("chain").Width(w)
			Column().Key("late-plain").Width(w).Width(80)
			Column().Key("late-attr").Width(80).Style(Width(w))
			Column().Key("int-signal").Style(Width(wi))
		})
	}, 500, 400)
	tt.Scene()

	checkW := func(key string, wantW, wantH float64) {
		t.Helper()
		tt.Scene()
		r := tt.FindKey(key).Bounds()
		if absDiff(r.W, wantW) > 1e-6 || (wantH > 0 && absDiff(r.H, wantH) > 1e-6) {
			t.Fatalf("%s bounds = %+v, want W=%v H=%v", key, r, wantW, wantH)
		}
	}
	checkW("attr", 100, 50)
	checkW("chain", 100, 0)
	checkW("late-plain", 80, 0)
	checkW("late-attr", 100, 0)
	checkW("int-signal", 60, 0)

	w.Set(200)
	wi.Set(90)
	checkW("attr", 200, 100)
	checkW("chain", 200, 0)
	checkW("late-plain", 80, 0)
	checkW("late-attr", 200, 0)
	checkW("int-signal", 90, 0)
}

func TestFontSizeIntSignalAndInvalidStylesFailFast(t *testing.T) {
	s := NewSignal(12)
	tt := NewTester(func() {
		Column().Children(func() {
			Text("chain-int").FontSize(s)
		})
	}, 300, 100)
	if got := opFontSize(t, tt.Scene(), "chain-int"); got != 12 {
		t.Fatalf("initial FontSize(Signal[int]) = %v, want 12", got)
	}
	s.Set(22)
	if got := opFontSize(t, tt.Scene(), "chain-int"); got != 22 {
		t.Fatalf("reactive FontSize(Signal[int]) = %v, want 22", got)
	}

	cases := []struct {
		name, wantProp string
		fn             func()
	}{
		{"top Width bad string", "Width", func() { Width("50%") }},
		{"chain Width wrong type", "Width", func() { Column().Width(true) }},
		{"chain Height wrong type", "Height", func() { Row().Height("wide") }},
		{"chain FontSize wrong type", "FontSize", func() { Text("x").FontSize("big") }},
		{"chain Background wrong type", "Background", func() { Column().Background("red") }},
		{"chain Foreground wrong type", "Foreground", func() { Text("x").Foreground(123) }},
		{"chain Border wrong color type", "Border", func() { Column().Border(1, false) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("expected panic mentioning %s, got none", tc.wantProp)
				}
				if msg := fmt.Sprint(r); !strings.Contains(msg, tc.wantProp) {
					t.Fatalf("panic %q does not mention %s", msg, tc.wantProp)
				}
			}()
			tc.fn()
		})
	}
}

func TestIndeterminateRespectsDeclarationOrder(t *testing.T) {
	ind := NewSignal(false)
	tt := NewTester(func() {
		Column().Children(func() {
			Checkbox(NewSignal(false), "plain last").Style(Indeterminate(ind)).Indeterminate(false).Key("c1")
			Checkbox(NewSignal(false), "attr last").Indeterminate(false).Style(Indeterminate(ind)).Key("c2")
		})
	}, 300, 100)
	ind.Set(true)
	tt.Scene()
	if got := tt.FindKey("c1").indeterminate; got {
		t.Fatal("earlier reactive Indeterminate overrode later plain .Indeterminate(false)")
	}
	if got := tt.FindKey("c2").indeterminate; !got {
		t.Fatal("later reactive Indeterminate attr did not apply")
	}
}

func TestGlobalSetThemePreservesExplicitEngineTheme(t *testing.T) {
	orig := DefaultTheme
	defer SetTheme(orig)
	customA := orig
	customA.Background = Hex("#112233")
	customB := orig
	customB.Background = Hex("#445566")

	e1 := NewEngine(func() {}, 100, 80)
	defer e1.Close()
	e1.SetTheme(customA)
	e2 := NewEngine(func() {}, 100, 80)
	defer e2.Close()

	SetTheme(customB)
	e1.Scene(100, 80, 1)
	e2.Scene(100, 80, 1)
	if !sceneHasRectColor(e1.LastScene(), 100, 80, customA.Background) {
		t.Fatalf("global SetTheme overrode explicit Engine.SetTheme on pinned engine: root=%+v", e1.root.st.Background)
	}
	if !sceneHasRectColor(e2.LastScene(), 100, 80, customB.Background) {
		t.Fatal("un-pinned engine did not follow global SetTheme")
	}
	e3 := NewEngine(func() {}, 100, 80)
	defer e3.Close()
	e3.Scene(100, 80, 1)
	if !sceneHasRectColor(e3.LastScene(), 100, 80, customB.Background) {
		t.Fatal("new engine after SetTheme did not inherit new global theme")
	}
}

func TestFillClaimsWidthAndHeightOwnership(t *testing.T) {
	w, h := NewSignal(50.0), NewSignal(40.0)
	tt := NewTester(func() {
		Column().Children(func() {
			Row().Width(300).Height(80).Children(func() {
				Column().Key("fw").Width(w).FillWidth()
				Column().Width(100).Height(20)
			})
			Column().Width(100).Height(200).Children(func() {
				Column().Key("fh").Style(Height(h)).FillHeight()
				Column().Height(50)
			})
		})
	}, 400, 400)
	tt.Scene()
	if got := tt.FindKey("fw").Bounds().W; absDiff(got, 200) > 1e-6 {
		t.Fatalf("initial FillWidth width = %v, want 200", got)
	}
	if got := tt.FindKey("fh").Bounds().H; absDiff(got, 150) > 1e-6 {
		t.Fatalf("initial FillHeight height = %v, want 150", got)
	}
	w.Set(20)
	h.Set(20)
	tt.Scene()
	if got := tt.FindKey("fw").Bounds().W; absDiff(got, 200) > 1e-6 {
		t.Fatalf("earlier Width signal overrode later FillWidth: got W=%v, want 200", got)
	}
	if got := tt.FindKey("fh").Bounds().H; absDiff(got, 150) > 1e-6 {
		t.Fatalf("earlier Height attr overrode later FillHeight: got H=%v, want 150", got)
	}
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

func opFontSize(t *testing.T, s Scene, text string) float64 {
	t.Helper()
	for _, op := range s.Ops {
		if op.Kind == OpText && op.Text == text {
			return op.FontSize
		}
	}
	t.Fatalf("OpText %q not found", text)
	return 0
}
