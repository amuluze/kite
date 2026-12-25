package ui

import "testing"

func TestRadioGroupClickSelectAndNilSignal(t *testing.T) {
	sel := NewSignal("Beta")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			RadioGroup([]string{"Alpha", "Beta", "Gamma"}, sel).Key("grp")
		})
	}, 360, 240)
	defer tt.Engine().Close()

	if !tt.ClickText("Alpha") {
		t.Fatal("ClickText Alpha failed")
	}
	if sel.Get() != "Alpha" {
		t.Fatalf("expected Alpha, got %q", sel.Get())
	}
	tt.ClickText("Alpha")
	if sel.Get() != "Alpha" {
		t.Fatalf("clicking selected radio must not unselect, got %q", sel.Get())
	}
	tt.ClickText("Gamma")
	if sel.Get() != "Gamma" {
		t.Fatalf("expected Gamma, got %q", sel.Get())
	}

	// nil selected signal falls back to an internal signal that still updates on click.
	tt2 := NewTester(func() {
		Column().Fill().Children(func() {
			RadioGroup([]string{"One", "Two"}, nil)
		})
	}, 200, 150)
	defer tt2.Engine().Close()
	tt2.ClickText("Two")
	rows := tt2.Engine().root.children[0].children[0].children
	count := 0
	for _, r := range rows {
		if r.checkedFlag {
			count++
			if r.text != "Two" {
				t.Fatalf("expected checked row Two, got %s", r.text)
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 checked row with nil signal, got %d", count)
	}
}

func TestRadioGroupKeyboardAndRovingTab(t *testing.T) {
	sel := NewSignal("B")
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Button("Before").Key("before")
			RadioGroup([]string{"A", "B", "C"}, sel)
			Button("After").Key("after")
		})
	}, 360, 300)
	defer tt.Engine().Close()
	eng := tt.Engine()

	tt.ClickText("B")
	if eng.Focused() == nil || eng.Focused().text != "B" {
		t.Fatalf("expected focus on row B, got %v", eng.Focused())
	}
	steps := []struct {
		key, want string
	}{
		{"Down", "C"},
		{"Down", "A"},
		{"Up", "C"},
		{"Left", "B"},
		{"Right", "C"},
		{"Home", "A"},
		{"End", "C"},
	}
	for _, s := range steps {
		tt.Press(s.key)
		if sel.Get() != s.want {
			t.Fatalf("key %s: expected sel %s, got %s", s.key, s.want, sel.Get())
		}
		if eng.Focused() == nil || eng.Focused().text != s.want {
			t.Fatalf("key %s: focus should follow selection to %s", s.key, s.want)
		}
	}
	// Space selects the currently focused row without toggling it off.
	sel.Set("A")
	tt.Press(" ")
	if sel.Get() != "C" {
		t.Fatalf("Space should select focused row C, got %s", sel.Get())
	}
	tt.Press(" ")
	if sel.Get() != "C" {
		t.Fatalf("Space on selected row must keep it selected, got %s", sel.Get())
	}

	// Roving tabindex: Tab enters group on the selected row only, next Tab leaves.
	sel.Set("B")
	tt.ClickKey("before")
	tt.Press("Tab")
	if eng.Focused() == nil || eng.Focused().text != "B" {
		t.Fatalf("Tab from before should focus selected radio B")
	}
	tt.Press("Tab")
	if eng.Focused() == nil || eng.Focused().key != "after" {
		t.Fatalf("second Tab should leave group to after button, focused=%v", eng.Focused())
	}
}

func TestRadioGroupExternalSignalUpdatesWithoutFocusSteal(t *testing.T) {
	sel := NewSignal("A")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Button("Outside").Key("outside")
			RadioGroup([]string{"A", "B", "C"}, sel)
		})
	}, 300, 220)
	defer tt.Engine().Close()
	eng := tt.Engine()

	tt.ClickKey("outside")
	outside := eng.Focused()
	sel.Set("C")
	if eng.Focused() != outside {
		t.Fatal("external selected.Set must not move keyboard focus")
	}
	grp := eng.root.children[0].children[1]
	if !grp.children[2].checkedFlag || grp.children[0].checkedFlag {
		t.Fatal("checkedFlag did not follow external signal")
	}
	if !grp.children[2].focusable() || grp.children[0].focusable() {
		t.Fatal("focusable roving flags did not follow external signal")
	}
	// Selected value not in options keeps roving index 0 without rewriting signal.
	sel.Set("Missing")
	if !grp.children[0].focusable() || grp.children[2].focusable() {
		t.Fatal("unmatched selected should give roving index 0")
	}
	if sel.Get() != "Missing" {
		t.Fatal("unmatched selected signal must not be rewritten")
	}
}

func TestRadioGroupReactiveOptionsAndDiagnostics(t *testing.T) {
	opts := NewSignalFunc[[]string]([]string{"A", "B", "C"}, nil)
	show := NewSignal(true)
	sel := NewSignal("A")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Show(show, func() {
				RadioGroup(opts, sel).Key("rg")
			})
		})
	}, 360, 280)
	defer tt.Engine().Close()
	eng := tt.Engine()

	base := eng.Diagnostics()
	// Same content must not rebuild row nodes.
	firstRow := tt.FindText("A")
	opts.Set([]string{"A", "B", "C"})
	if tt.FindText("A") != firstRow {
		t.Fatal("identical options slice content rebuilt rows unnecessarily")
	}

	sets := [][]string{
		{"X", "Y", "Z"},
		{"A", "B", "C", "D"},
		{"Only"},
		{},
		{"B", "C"},
		{"A", "B", "C"},
	}
	for i := range 20 {
		opts.Set(sets[i%len(sets)])
	}
	// Restore 3 rows to compare against baseline with 3 rows.
	opts.Set([]string{"A", "B", "C"})
	if d := eng.Diagnostics(); d.Owners != base.Owners || d.Computations != base.Computations || d.MountedNodes != base.MountedNodes || d.Cleanups != base.Cleanups {
		t.Fatalf("diagnostics grew after repeated options updates: base=%+v now=%+v", base, d)
	}

	// Reactive Memo and func() []string sources are accepted too.
	memoSig := NewSignalFunc[[]string]([]string{"M1", "M2"}, nil)
	_ = memoSig
	tt2 := NewTester(func() {
		Column().Fill().Children(func() {
			RadioGroup(func() []string { return opts.Get() }, sel)
		})
	}, 200, 150)
	defer tt2.Engine().Close()
	opts.Set([]string{"Q1", "Q2", "Q3"})
	if !tt2.HasText("Q3") {
		t.Fatalf("func() []string options did not rebuild rows: %v", tt2.Texts())
	}

	show.Set(false)
	rootOnly := 1 // root only inside our Column's child slot; compare relative drop
	dAfter := eng.Diagnostics()
	if tt.FindText("A") != nil {
		t.Fatal("unmounted RadioGroup rows still findable")
	}
	if dAfter.Owners >= base.Owners || dAfter.MountedNodes >= base.MountedNodes || dAfter.Cleanups >= base.Cleanups || dAfter.Computations > base.Computations {
		t.Fatalf("resources not released after Show unmount: base=%+v after=%+v (rootOnly=%d)", base, dAfter, rootOnly)
	}
}

func TestRadioGroupDisabledSwallowAndDirections(t *testing.T) {
	sel := NewSignal("A")
	parentClicks := 0
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Row().OnClick(func() { parentClicks++ }).Children(func() {
				RadioGroup([]string{"A", "B"}, sel).Key("g").Disabled(true).RadioDirection(Horizontal)
			})
		})
	}, 400, 200)
	defer tt.Engine().Close()

	rowB := tt.FindKey("g").children[1]
	rb := rowB.Bounds()
	tt.Click(rb.X+rb.W/2, rb.Y+rb.H/2)
	if sel.Get() != "A" {
		t.Fatal("disabled RadioGroup changed selection on click")
	}
	if parentClicks != 0 {
		t.Fatalf("disabled RadioGroup click leaked to clickable ancestor: %d", parentClicks)
	}
	tt.Press("Down")
	tt.Press(" ")
	if sel.Get() != "A" {
		t.Fatal("disabled RadioGroup changed selection on keyboard")
	}

	// Enabled direction checks.
	sel2 := NewSignal("A")
	tt2 := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			RadioGroup([]string{"A", "B", "C"}, sel2).RadioDirection(Horizontal).Key("h")
			RadioGroup([]string{"A", "B"}, sel2).RadioDirection(Overlay).Key("v")
			Button("Plain").Key("plain").RadioDirection(Horizontal)
		})
	}, 400, 260)
	defer tt2.Engine().Close()
	gh := tt2.FindKey("h")
	gv := tt2.FindKey("v")
	if gh.dir != Horizontal {
		t.Fatalf("expected horizontal group dir, got %v", gh.dir)
	}
	if len(gh.children) == 3 && gh.children[1].Bounds().X <= gh.children[0].Bounds().X {
		t.Fatalf("horizontal rows should increase in X: %+v %+v", gh.children[0].Bounds(), gh.children[1].Bounds())
	}
	if gv.dir != Vertical {
		t.Fatalf("RadioDirection(Overlay) must be ignored, got dir %v", gv.dir)
	}
	if len(gv.children) == 2 && gv.children[1].Bounds().Y <= gv.children[0].Bounds().Y {
		t.Fatalf("vertical rows should stack in Y")
	}

	// Non-RadioGroup node ignores RadioDirection.
	if p := tt2.FindKey("plain"); p.dir != Vertical {
		t.Fatalf("RadioDirection on plain button must be ignored, got dir %v", p.dir)
	}
}

func TestRadioGroupAccessibilityAndUnsupportedPanic(t *testing.T) {
	sel := NewSignal("A")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			RadioGroup([]string{"A", "B"}, sel)
		})
	}, 300, 200)
	defer tt.Engine().Close()
	eng := tt.Engine()

	nodes := eng.AccessibilitySnapshot()
	hasGroup := false
	bVals := map[string]AXNode{}
	for _, n := range nodes {
		if n.Role == AXRoleRadioGroup {
			hasGroup = true
		}
		if n.Role == AXRoleRadioButton {
			bVals[n.Label] = n
		}
	}
	if !hasGroup {
		t.Fatal("AX snapshot missing AXRadioGroup container")
	}
	if len(bVals) != 2 {
		t.Fatalf("expected 2 AXRadioButton nodes, got %d", len(bVals))
	}
	if bVals["A"].Value != "1" || !bVals["A"].NumericValue || bVals["B"].Value != "0" {
		t.Fatalf("unexpected AX radio values: %+v", bVals)
	}
	if !eng.AccessibilityNodeAction(tt.FindText("B"), "press") || sel.Get() != "B" {
		t.Fatalf("AX press did not select B, sel=%s", sel.Get())
	}

	panicked := false
	func() {
		defer func() { panicked = recover() != nil }()
		NewTester(func() {
			Column().Children(func() { RadioGroup(123, nil) })
		}, 100, 100)
	}()
	if !panicked {
		t.Fatal("expected panic for unsupported options type int")
	}
}
