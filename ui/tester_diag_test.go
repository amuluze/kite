package ui

import (
	"slices"
	"strings"
	"testing"
)

type diagTableRow struct {
	ID   int
	Name string
}

func assertNoBuiltinDiag(t *testing.T, tt *Tester, stage string) {
	t.Helper()
	if u := tt.Untracked(); len(u) != 0 {
		t.Errorf("stage %s: Untracked() = %q (len %d), want 0 entries", stage, u, len(u))
	}
	if w := tt.OwnedWrites(); len(w) != 0 {
		t.Errorf("stage %s: OwnedWrites() = %q (len %d), want 0 entries", stage, w, len(w))
	}
	if s := tt.StaticEffects(); len(s) != 0 {
		t.Errorf("stage %s: StaticEffects() = %q (len %d), want 0 entries", stage, s, len(s))
	}
}

func TestDiagBuiltinBaseline(t *testing.T) {
	text := NewSignal("hello")
	check := NewSignal(true)
	sw := NewSignal(false)
	sel := NewSignal("s2")
	slider := NewSignal(0.3)
	tab := NewSignal("Tab1")
	radio := NewSignal("R1")
	combo := NewSignal("Alpha")
	showSig := NewSignal(true)
	help := NewSignal("initial help")
	errMsg := NewSignal("initial error")
	rowSel := NewSignal(0)
	treeSel := NewSignal("")
	ratio := NewSignal(0.5)

	rows := []diagTableRow{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
	tt := NewTester(func() {
		Column().Gap(8).Pad(8).Children(func() {
			Button("Click Me").Key("btn").OnClick(func() { text.Update(func(s string) string { return s + "!" }) })
			TextInput(text).Key("input").Width(200)
			Checkbox(check, "Check").Key("check")
			Switch(sw, "Switch").Key("switch")
			Select([]string{"s1", "s2", "s3"}, sel).Key("select").Width(160)
			Slider(slider, 0, 1).Key("slider").Width(200)
			Tabs([]string{"Tab1", "Tab2", "Tab3"}, tab).Key("tabs").Width(300)
			RadioGroup([]string{"R1", "R2", "R3"}, radio).Key("radio")
			Combobox([]string{"Alpha", "Beta", "Gamma"}, combo).Key("combo").Width(200)
			Table([]TableColumn[diagTableRow]{
				{Title: "Name", Weight: 1, Value: func(r diagTableRow) string { return r.Name }, Sortable: true},
			}, rows, func(r diagTableRow) int { return r.ID }, rowSel).Key("table").Width(300).Height(100)
			Tree([]string{"root"}, func(s string) []string {
				if s == "root" {
					return []string{"leaf"}
				}
				return nil
			}, func(s string) string { return s }, func(s string) string { return s }, treeSel).Key("tree").Width(300).Height(100)
			FormField("User", TextInput(NewSignal(""))).FieldHelp(help).FieldError(errMsg)
			FormField("Static", Button("Inner")).FieldHelp("static help").FieldError("")
			Splitter(Horizontal, Text("left"), Text("right"), ratio).Width(300).Height(60)
			Grid(2).Children(func() {
				Text("g1")
				Text("g2")
			})
			List([]string{"r1", "r2", "r3"}, func(s string) string { return s }, func(r ListRow[string]) {
				Text(r.Item())
			}).Width(200).Height(80)
			Progress(slider, 0, 1).Width(200)
			Show(showSig, func() {
				Text("shown")
			}, func() {
				Text("hidden")
			})
		})
	}, 1000, 1800)
	defer tt.Engine().Close()

	assertNoBuiltinDiag(t, tt, "initial build")

	tt.Engine().SetSelectPopupHandler(func(Rect, int, []string) (int, bool) { return 2, true })

	if !tt.ClickText("Click Me") {
		t.Fatal("ClickText(Click Me) failed")
	}
	if !tt.ClickText("Check") {
		t.Fatal("ClickText(Check) failed")
	}
	if !tt.ClickText("Switch") {
		t.Fatal("ClickText(Switch) failed")
	}
	if !tt.ClickKey("slider") {
		t.Fatal("ClickKey(slider) failed")
	}
	if !tt.ClickKey("tabs") {
		t.Fatal("ClickKey(tabs) failed")
	}
	assertNoBuiltinDiag(t, tt, "pointer clicks")

	tt.FindKey("input").RequestFocus()
	tt.Type(" world")
	tt.Press("Backspace")
	tt.Press("Tab")

	if !tt.ClickText("R1") {
		t.Fatal("ClickText(R1) failed")
	}
	tt.Press("Down")
	tt.Press("Down")
	tt.Press("Up")

	tt.FindKey("select").RequestFocus()
	tt.Press("Down")
	tt.Press("Up")
	if !tt.ClickKey("select") {
		t.Fatal("ClickKey(select) with popup handler failed")
	}
	assertNoBuiltinDiag(t, tt, "keyboard radio/select")

	tt.FindKey("combo").RequestFocus()
	tt.Press("Down")
	tt.Press("Down")
	tt.Press("Enter")
	tt.Press("Escape")
	assertNoBuiltinDiag(t, tt, "combobox keyboard")

	help.Set("updated help")
	errMsg.Set("updated error")
	showSig.Set(false)
	tt.Scene()
	showSig.Set(true)
	tt.Scene()
	ratio.Set(0.7)
	text.Set("external update")
	tt.Scene()
	assertNoBuiltinDiag(t, tt, "signal and Show updates")
}

func TestDiagPositiveCapture(t *testing.T) {
	t.Run("view build Set", func(t *testing.T) {
		trigger := NewSignal(false)
		ext := NewSignal(0)
		tt := NewTester(func() {
			Dynamic(func() {
				if trigger.Get() {
					ext.Set(2)
				}
				Text("d")
			})
		}, 200, 100)
		defer tt.Engine().Close()
		before := len(tt.OwnedWrites())
		trigger.Set(true)
		ow := tt.OwnedWrites()
		if len(ow) != before+1 {
			t.Fatalf("OwnedWrites after view build Set = %q (before %d), want +1", ow, before)
		}
		if !strings.Contains(ow[len(ow)-1], "tester_diag_test.go:") {
			t.Fatalf("OwnedWrites entry missing _test.go site: %q", ow[len(ow)-1])
		}
	})

	t.Run("effect Set and untracked Peek", func(t *testing.T) {
		inSig := NewSignal(3)
		outSig := NewSignal(0)
		tt := NewTester(func() {
			NewEffect(func() { outSig.Set(inSig.Get()) })
			Text("base")
		}, 200, 100)
		defer tt.Engine().Close()

		beforeWrites := len(tt.OwnedWrites())
		if beforeWrites == 0 {
			t.Fatal("expected Effect Set during view to be recorded in OwnedWrites")
		}
		if len(tt.Untracked()) != 0 {
			t.Fatalf("unexpected Untracked from tracked Get: %v", tt.Untracked())
		}
		inSig.Set(4)
		ow := tt.OwnedWrites()
		if len(ow) != beforeWrites+1 || !strings.Contains(ow[len(ow)-1], "_test.go:") {
			t.Fatalf("OwnedWrites after Effect re-run Set = %q (before %d), want +1 with _test.go site", ow, beforeWrites)
		}
		if outSig.Peek() != 4 {
			t.Fatalf("outSig = %d, want 4", outSig.Peek())
		}

		peekSig := NewSignal(7)
		tt2 := NewTester(func() {
			NewEffect(func() {
				untracked(func() { _ = peekSig.Peek() })
				_ = peekSig.Peek()
			})
			Text("u")
		}, 200, 100)
		defer tt2.Engine().Close()
		u := tt2.Untracked()
		if len(u) != 1 {
			t.Fatalf("Untracked() = %q, want exactly 1 (untracked Peek must not be reported)", u)
		}
		if !strings.Contains(u[0], "_test.go:") {
			t.Fatalf("Untracked entry missing _test.go site: %q", u[0])
		}
	})

	t.Run("memo Set", func(t *testing.T) {
		src := NewSignal(4)
		dst := NewSignal(0)
		var m *Memo[int]
		tt := NewTester(func() {
			m = NewMemo(func() int {
				v := src.Get()
				dst.Set(v * 2)
				return v * 2
			})
			Text("base")
		}, 200, 100)
		defer tt.Engine().Close()
		before := len(tt.OwnedWrites())
		if got := m.Get(); got != 8 {
			t.Fatalf("m.Get() = %d, want 8", got)
		}
		ow := tt.OwnedWrites()
		if len(ow) != before+1 || !strings.Contains(ow[len(ow)-1], "tester_diag_test.go:") {
			t.Fatalf("Memo fn Signal.Set not captured in OwnedWrites: before=%d after=%q", before, ow)
		}
		if dst.Peek() != 8 {
			t.Fatalf("memo Set did not update dst: %d", dst.Peek())
		}
	})

	t.Run("static Effect", func(t *testing.T) {
		dep := NewSignal(1)
		local := 0
		tt := NewTester(func() {
			NewEffect(func() { local++ })
			NewEffect(func() { _ = dep.Get() })
		}, 200, 100)
		defer tt.Engine().Close()
		se := tt.StaticEffects()
		if len(se) != 1 || !strings.Contains(se[0], "_test.go:") {
			t.Fatalf("StaticEffects() = %q, want 1 entry with _test.go site", se)
		}
		if local != 1 {
			t.Fatalf("static effect body ran %d times, want 1", local)
		}
	})

	t.Run("returned slices are copies", func(t *testing.T) {
		// Controlled tester so every diagnostic slice is non-empty.
		trig := NewSignal(0)
		out := NewSignal(0)
		tt2 := NewTester(func() {
			trig.Set(1)
			NewEffect(func() { out.Set(trig.Get()) })
			NewEffect(func() { _ = trig.Peek() })
			NewEffect(func() {})
			Show(NewSignal(true), func() { Text("x") })
		}, 200, 100)
		defer tt2.Engine().Close()

		u := tt2.Untracked()
		w := tt2.OwnedWrites()
		st := tt2.StaticEffects()
		r := tt2.Remakes()
		if len(u) == 0 || len(w) == 0 || len(st) == 0 || len(r) == 0 {
			t.Fatalf("expected non-empty diagnostics: u=%v w=%v st=%v r=%v", u, w, st, r)
		}
		uCopy := append([]string(nil), u...)
		wCopy := append([]string(nil), w...)
		stCopy := append([]string(nil), st...)
		rCopy := append([]Remake(nil), r...)

		u[0] = "mutated"
		u = append(u, "extra")
		w[0] = "mutated"
		st[0] = "mutated"
		r[0].Kind = "mutated"
		r[0].Nodes = -1

		if got := tt2.Untracked(); !slices.Equal(got, uCopy) {
			t.Fatalf("Untracked backing array leaked: got %v, want %v", got, uCopy)
		}
		if got := tt2.OwnedWrites(); !slices.Equal(got, wCopy) {
			t.Fatalf("OwnedWrites backing array leaked: got %v, want %v", got, wCopy)
		}
		if got := tt2.StaticEffects(); !slices.Equal(got, stCopy) {
			t.Fatalf("StaticEffects backing array leaked: got %v, want %v", got, stCopy)
		}
		if got := tt2.Remakes(); !slices.Equal(got, rCopy) {
			t.Fatalf("Remakes backing array leaked: got %v, want %v", got, rCopy)
		}
	})
}

func TestDiagRemakesSemantics(t *testing.T) {
	t.Run("Show", func(t *testing.T) {
		cond := NewSignal(true)
		tt := NewTester(func() {
			Show(cond, func() {
				Text("t1")
				Text("t2")
			}, func() {
				Text("f1")
			})
		}, 300, 100)
		defer tt.Engine().Close()

		r := tt.Remakes()
		want := []Remake{{Kind: "Show", Initial: true, Nodes: 2}}
		if !slices.Equal(r, want) {
			t.Fatalf("initial Show Remakes = %+v, want %+v", r, want)
		}
		cond.Set(false)
		cond.Set(true)
		r = tt.Remakes()
		want = []Remake{
			{Kind: "Show", Initial: true, Nodes: 2},
			{Kind: "Show", Initial: false, Nodes: 1},
			{Kind: "Show", Initial: false, Nodes: 2},
		}
		if !slices.Equal(r, want) {
			t.Fatalf("after toggles Show Remakes = %+v, want %+v", r, want)
		}
	})

	t.Run("Dynamic", func(t *testing.T) {
		v := NewSignal(0)
		tt := NewTester(func() {
			Dynamic(func() {
				if v.Get() == 0 {
					Text("only")
					return
				}
				Text("a")
				Text("b")
			})
		}, 300, 100)
		defer tt.Engine().Close()
		v.Set(1)
		r := tt.Remakes()
		want := []Remake{
			{Kind: "Dynamic", Initial: true, Nodes: 1},
			{Kind: "Dynamic", Initial: false, Nodes: 2},
		}
		if !slices.Equal(r, want) {
			t.Fatalf("Dynamic Remakes = %+v, want %+v", r, want)
		}
	})

	t.Run("DynamicOn", func(t *testing.T) {
		key := NewSignal("a")
		ver := NewSignal(0)
		tt := NewTester(func() {
			DynamicOn(func() string { ver.Get(); return key.Get() }, func(k string) {
				Text("k:" + k)
			})
		}, 300, 100)
		defer tt.Engine().Close()

		ver.Set(1) // re-runs key() but key string is unchanged -> no remake
		r := tt.Remakes()
		want := []Remake{{Kind: "DynamicOn", Initial: true, Nodes: 1}}
		if !slices.Equal(r, want) {
			t.Fatalf("DynamicOn after same-key change Remakes = %+v, want %+v", r, want)
		}
		key.Set("b")
		r = tt.Remakes()
		want = append(want, Remake{Kind: "DynamicOn", Initial: false, Nodes: 1})
		if !slices.Equal(r, want) {
			t.Fatalf("DynamicOn after key change Remakes = %+v, want %+v", r, want)
		}
	})

	t.Run("panic rollback records no remake", func(t *testing.T) {
		cond := NewSignal(true)
		fail := false
		tt := NewTester(func() {
			Show(cond, func() {
				Text("show-true")
			}, func() {
				Text("show-false-partial")
				if fail {
					panic("show branch boom")
				}
			})
		}, 300, 100)
		defer tt.Engine().Close()
		if len(tt.Remakes()) != 1 {
			t.Fatalf("initial Remakes = %+v", tt.Remakes())
		}
		fail = true
		panicked := false
		func() {
			defer func() {
				if recover() != nil {
					panicked = true
				}
			}()
			cond.Set(false)
		}()
		if !panicked {
			t.Fatal("expected Show rebuild panic to propagate through Signal.Set")
		}
		if got := tt.Remakes(); len(got) != 1 {
			t.Fatalf("Show panic added remake records: %+v", got)
		}
		if tt.HasText("show-false-partial") {
			t.Fatalf("Show failed branch partial text still in scene: %v", tt.Texts())
		}

		// Dynamic rolls back by keeping its previous branch mounted.
		d := NewSignal(0)
		tt2 := NewTester(func() {
			Dynamic(func() {
				if d.Get() == 0 {
					Text("dynamic-old")
					return
				}
				Text("dynamic-partial")
				panic("dynamic branch boom")
			})
		}, 300, 100)
		defer tt2.Engine().Close()
		before := tt2.Remakes()
		panicked2 := false
		func() {
			defer func() {
				if recover() != nil {
					panicked2 = true
				}
			}()
			d.Set(1)
		}()
		if !panicked2 {
			t.Fatal("expected Dynamic rebuild panic to propagate through Signal.Set")
		}
		if got := tt2.Remakes(); !slices.Equal(got, before) {
			t.Fatalf("Dynamic panic added remake records: got %+v, want %+v", got, before)
		}
		if !tt2.HasText("dynamic-old") || tt2.HasText("dynamic-partial") {
			t.Fatalf("Dynamic panic did not preserve old branch in scene: %v", tt2.Texts())
		}
	})
}

func TestDiagViewRuns(t *testing.T) {
	show := NewSignal(true)
	name := NewSignal("")
	tt := NewTester(func() {
		Column().Children(func() {
			Button("Bump").Key("bump").OnClick(func() { name.Update(func(s string) string { return s + "x" }) })
			TextInput(name).Key("ti")
			Show(show, func() { Text("on") }, func() { Text("off") })
		})
	}, 300, 200)
	defer tt.Engine().Close()

	if tt.ViewRuns() != 1 {
		t.Fatalf("initial ViewRuns = %d, want 1", tt.ViewRuns())
	}
	tt.ClickKey("bump")
	tt.FindKey("ti").RequestFocus()
	tt.Type("abc")
	show.Set(false)
	show.Set(true)
	tt.Resize(400, 240)
	tt.Scene()
	if tt.ViewRuns() != 1 {
		t.Fatalf("ViewRuns after interactions = %d, want 1", tt.ViewRuns())
	}
}

func TestDiagFindAXPressAXAndNil(t *testing.T) {
	sel := NewSignal("Alpha")
	tt := NewTester(func() {
		Column().Children(func() {
			Button("Save")
			Button("Delete")
			RadioGroup([]string{"Alpha", "Beta", "Gamma"}, sel)
		})
	}, 300, 300)
	defer tt.Engine().Close()

	if got := tt.FindAX(AXRoleButton, ""); len(got) != 2 {
		t.Fatalf("FindAX(AXButton, \"\") len = %d, want 2 (%+v)", len(got), got)
	}
	if got := tt.FindAX(AXRoleRadioButton, ""); len(got) != 3 {
		t.Fatalf("FindAX(AXRadioButton, \"\") len = %d, want 3", len(got))
	}
	byBoth := tt.FindAX(AXRoleButton, "Save")
	if len(byBoth) != 1 || byBoth[0].Label != "Save" || byBoth[0].Role != AXRoleButton {
		t.Fatalf("FindAX(AXButton, Save) = %+v, want 1 matching node", byBoth)
	}
	byLabel := tt.FindAX("", "Beta")
	if len(byLabel) == 0 {
		t.Fatal("FindAX(\"\", Beta) found nothing")
	}
	for _, n := range byLabel {
		if n.Label != "Beta" {
			t.Fatalf("FindAX(\"\", Beta) returned Label=%q", n.Label)
		}
	}

	none := tt.FindAX(AXRoleButton, "NoSuchButton")
	if none == nil || len(none) != 0 {
		t.Fatalf("non-matching FindAX = %#v, want non-nil empty slice", none)
	}
	if none2 := tt.FindAX("AXNoSuchRole", ""); none2 == nil || len(none2) != 0 {
		t.Fatalf("non-matching role FindAX = %#v, want non-nil empty slice", none2)
	}

	radios := tt.FindAX(AXRoleRadioButton, "")
	radios[0].Label = "MutatedLabel"
	radios = append(radios, AXNode{Label: "Extra"})
	if again := tt.FindAX(AXRoleRadioButton, ""); len(again) != 3 || again[0].Label == "MutatedLabel" {
		t.Fatalf("FindAX result mutation polluted later query: %+v", again)
	}

	if !tt.PressAX(AXRoleRadioButton, "Beta") {
		t.Fatal("PressAX radio Beta returned false")
	}
	if sel.Peek() != "Beta" {
		t.Fatalf("after PressAX Beta, selected = %q, want Beta", sel.Peek())
	}
	// First match in snapshot order is Alpha.
	if !tt.PressAX(AXRoleRadioButton, "") {
		t.Fatal("PressAX first radio returned false")
	}
	if sel.Peek() != "Alpha" {
		t.Fatalf("after PressAX first radio, selected = %q, want Alpha", sel.Peek())
	}
	if !tt.PressAX(AXRoleButton, "Save") {
		t.Fatal("PressAX Save button returned false")
	}
	if tt.PressAX(AXRoleButton, "MissingButton") {
		t.Fatal("PressAX nonexistent label returned true")
	}
	if tt.PressAX(AXRoleRadioButton, "Alpha") != true {
		t.Fatal("PressAX Alpha after Save press returned false")
	}

	var nilT *Tester
	if nilT.Remakes() != nil {
		t.Fatalf("nil Tester Remakes = %v, want nil", nilT.Remakes())
	}
	if nilT.ViewRuns() != 0 {
		t.Fatalf("nil Tester ViewRuns = %d, want 0", nilT.ViewRuns())
	}
	if len(nilT.Untracked()) != 0 || len(nilT.OwnedWrites()) != 0 || len(nilT.StaticEffects()) != 0 {
		t.Fatal("nil Tester diagnostic slices should be empty")
	}
	if len(nilT.FindAX("", "")) != 0 {
		t.Fatal("nil Tester FindAX should be empty")
	}
	if nilT.PressAX("", "") {
		t.Fatal("nil Tester PressAX should be false")
	}
}
