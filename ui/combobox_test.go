package ui

import (
	"fmt"
	"testing"
)

func comboCtrlOf(n *Node) *comboController {
	return n.ensureInter().widgetState.(*comboController)
}

func openArrow(tt *Tester, input *Node) {
	b := input.Bounds()
	tt.Click(b.X+b.W-12, b.Y+b.H/2)
}

func TestComboboxInitialAndExternalSelected(t *testing.T) {
	sel := NewSignal("banana")
	var input *Node
	tt := NewTester(func() {
		input = Combobox([]string{"apple", "banana", "apricot"}, sel).Key("combo").Width(200)
	}, 400, 500)
	defer tt.Engine().Close()

	if input.kind != kindTextInput || input.value == nil {
		t.Fatalf("expected kindTextInput root with bound value")
	}
	if input.text != "banana" || sel.Peek() != "banana" {
		t.Fatalf("initial text=%q sel=%q", input.text, sel.Peek())
	}
	sel.Set("apricot")
	tt.Scene()
	if input.text != "apricot" {
		t.Fatalf("external sel.Set while closed should update input text, got %q", input.text)
	}
	if comboCtrlOf(input).open || len(tt.Engine().overlayLayer.children) != 0 {
		t.Fatalf("external sel.Set must not open dropdown")
	}

	// Unmatched initial and external values display verbatim and do not rewrite sel.
	sel2 := NewSignal("mystery")
	tt2 := NewTester(func() {
		Combobox([]string{"apple", "banana"}, sel2).Key("c2").Width(200)
	}, 400, 300)
	defer tt2.Engine().Close()
	in2 := tt2.FindKey("c2")
	if in2.text != "mystery" || sel2.Peek() != "mystery" {
		t.Fatalf("unmatched initial must display verbatim: text=%q sel=%q", in2.text, sel2.Peek())
	}
	sel2.Set("still-unmatched")
	tt2.Scene()
	if in2.text != "still-unmatched" || sel2.Peek() != "still-unmatched" {
		t.Fatalf("unmatched external update got text=%q sel=%q", in2.text, sel2.Peek())
	}

	// Nil selected uses an internal signal.
	ttNil := NewTester(func() {
		Combobox([]string{"a", "b"}, nil).Key("cn").Width(120)
	}, 300, 300)
	defer ttNil.Engine().Close()
	if got := ttNil.FindKey("cn"); got.text != "" {
		t.Fatalf("nil selected initial text=%q", got.text)
	}
}

func TestComboboxArrowToggleEscapeFocusAndRestore(t *testing.T) {
	sel := NewSignal("banana")
	var input *Node
	tt := NewTester(func() {
		input = Combobox([]string{"apple", "banana", "cherry"}, sel).Key("combo").Width(180)
	}, 400, 600)
	eng := tt.Engine()
	defer eng.Close()

	openArrow(tt, input)
	c := comboCtrlOf(input)
	if !c.open || len(eng.overlayLayer.children) != 1 {
		t.Fatalf("arrow click should open one overlay, open=%v children=%d", c.open, len(eng.overlayLayer.children))
	}
	pb := eng.overlayLayer.children[0].Bounds()
	ib := input.Bounds()
	if pb.Y < ib.Y+ib.H || pb.Y-(ib.Y+ib.H) > 5.5 {
		t.Fatalf("panel should sit just below input: input=%+v panel=%+v", ib, pb)
	}
	if pb.W < ib.W-0.5 || pb.X < ib.X-0.5 || pb.X+pb.W > 401 {
		t.Fatalf("panel width/pos unexpected: %+v anchor=%+v", pb, ib)
	}
	if !tt.HasText("apple") || !tt.HasText("cherry") {
		t.Fatalf("opening with unchanged selected text should show all options")
	}

	openArrow(tt, input)
	if c.open || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("second arrow click should close dropdown")
	}

	// Reopen, edit text, press Escape: closes, restores selected text, keeps focus.
	openArrow(tt, input)
	if eng.Focused() != input {
		t.Fatalf("expected input focused after opening via arrow")
	}
	tt.Type("xyz")
	if input.text == "banana" {
		t.Fatalf("typing should change input text")
	}
	tt.Press("Escape")
	if c.open || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("Escape should close dropdown")
	}
	if eng.Focused() != input {
		t.Fatalf("Escape should keep focus on input, got %v", eng.Focused())
	}
	if input.text != "banana" || c.filterSig.Peek() != "banana" || sel.Peek() != "banana" {
		t.Fatalf("Escape should restore selected text: input=%q filter=%q sel=%q", input.text, c.filterSig.Peek(), sel.Peek())
	}

	// Escape when closed blurs as default TextInput behavior.
	tt.Press("Escape")
	if eng.Focused() == input {
		t.Fatalf("Escape when closed should blur input")
	}
}

func TestComboboxTypeFilterAndEnterCommit(t *testing.T) {
	sel := NewSignal("")
	var input *Node
	tt := NewTester(func() {
		input = Combobox([]string{"apple", "apricot", "banana"}, sel).Key("combo").Width(200)
	}, 400, 500)
	defer tt.Engine().Close()
	tt.Click(input.Bounds().X+20, input.Bounds().Y+input.Bounds().H/2)
	tt.Type("ap")

	c := comboCtrlOf(input)
	if !c.open {
		t.Fatalf("typing should open dropdown")
	}
	if tt.HasText("banana") {
		t.Fatalf("filtered list must not draw banana; texts=%v", tt.Texts())
	}
	if !tt.HasText("apple") || !tt.HasText("apricot") {
		t.Fatalf("expected apple and apricot visible, texts=%v", tt.Texts())
	}
	if len(c.filtered) != 2 || c.hi.Peek() != 0 {
		t.Fatalf("filtered=%v hi=%d", c.filtered, c.hi.Peek())
	}
	tt.Press("Enter")
	if sel.Peek() != "apple" || input.text != "apple" || c.filterSig.Peek() != "apple" {
		t.Fatalf("Enter commit got sel=%q text=%q", sel.Peek(), input.text)
	}
	if c.open || len(tt.Engine().overlayLayer.children) != 0 {
		t.Fatalf("Enter commit should close dropdown")
	}
	if tt.Engine().Focused() != input {
		t.Fatalf("focus should remain on input after commit")
	}
}

func TestComboboxArrowsHighlightAndEnsureVisibleCommit(t *testing.T) {
	opts := make([]string, 30)
	for i := range 30 {
		opts[i] = fmt.Sprintf("opt-%02d", i)
	}
	sel := NewSignal("opt-03")
	var input *Node
	tt := NewTester(func() {
		input = Combobox(opts, sel).Key("combo").Width(200)
	}, 400, 600)
	defer tt.Engine().Close()
	input.RequestFocus()

	// Closed Down opens and highlights selected item.
	tt.Press("Down")
	c := comboCtrlOf(input)
	if !c.open || c.hi.Peek() != 3 {
		t.Fatalf("Down open: open=%v hi=%d want 3", c.open, c.hi.Peek())
	}
	tt.Press("Down")
	tt.Press("Down")
	if c.hi.Peek() != 5 || sel.Peek() != "opt-03" {
		t.Fatalf("arrow navigation must move highlight only: hi=%d sel=%q", c.hi.Peek(), sel.Peek())
	}
	tt.Press("Enter")
	if sel.Peek() != "opt-05" || input.text != "opt-05" || c.open {
		t.Fatalf("Enter after arrows committed sel=%q text=%q open=%v", sel.Peek(), input.text, c.open)
	}

	// Long list: move past the 7 visible rows and EnsureVisible scrolls.
	openArrow(tt, input)
	if c.hi.Peek() != 5 {
		t.Fatalf("expected initial highlight at selected 5, got %d", c.hi.Peek())
	}
	for range 12 {
		tt.Press("Down")
	}
	if c.hi.Peek() != 17 {
		t.Fatalf("hi=%d want 17", c.hi.Peek())
	}
	if c.list.scrollY <= 0 {
		t.Fatalf("EnsureVisible should scroll list for far highlight, scrollY=%v", c.list.scrollY)
	}
	tt.Press("Enter")
	if sel.Peek() != "opt-17" {
		t.Fatalf("committed sel=%q want opt-17", sel.Peek())
	}

	// Up clamps at 0 and closed Up highlights last/selected.
	tt.Press("Up") // opens at selected 17
	if !c.open || c.hi.Peek() != 17 {
		t.Fatalf("Up closed should open at selected, hi=%d open=%v", c.hi.Peek(), c.open)
	}
	for range 30 {
		tt.Press("Up")
	}
	if c.hi.Peek() != 0 {
		t.Fatalf("Up should clamp at 0, got %d", c.hi.Peek())
	}
}

func TestComboboxRowClickAndOutsideNonModalDismiss(t *testing.T) {
	sel := NewSignal("alpha")
	clicks := 0
	var input *Node
	tt := NewTester(func() {
		Column().Height(600).Gap(12).Children(func() {
			input = Combobox([]string{"alpha", "beta", "gamma"}, sel).Key("combo").Width(220)
			Box().Height(380)
			Button("Outside").Key("outside").OnClick(func() { clicks++ })
		})
	}, 400, 600)
	eng := tt.Engine()
	defer eng.Close()

	// Row mouse commit via AX snapshot label lookup (also validates overlay AX).
	openArrow(tt, input)
	c := comboCtrlOf(input)
	ax := eng.AccessibilitySnapshot()
	var rowBounds Rect
	foundRow := false
	for _, a := range ax {
		if a.Label == "beta" {
			rowBounds = a.Bounds
			foundRow = true
			break
		}
	}
	if !foundRow {
		t.Fatalf("AX snapshot missing beta row: %+v", ax)
	}
	tt.Click(rowBounds.X+rowBounds.W/2, rowBounds.Y+rowBounds.H/2)
	if sel.Peek() != "beta" || input.text != "beta" || c.open {
		t.Fatalf("row click commit failed: sel=%q text=%q open=%v", sel.Peek(), input.text, c.open)
	}
	if eng.Focused() != input {
		t.Fatalf("focus should return/stay on input after row click")
	}

	// Outside button sits below the dropdown footprint so it cannot overlap popup.
	outBtn := tt.FindKey("outside")
	if outBtn == nil {
		t.Fatal("missing outside button")
	}

	openArrow(tt, input)
	tt.Type("xyz") // uncommitted edit
	ob := outBtn.Bounds()
	tt.Click(ob.X+ob.W/2, ob.Y+ob.H/2)
	if c.open || len(eng.overlayLayer.children) != 0 {
		t.Fatalf("outside click should dismiss dropdown")
	}
	if clicks != 1 {
		t.Fatalf("outside button OnClick should fire (non-modal click-through), clicks=%d", clicks)
	}
	if input.text != "beta" || sel.Peek() != "beta" {
		t.Fatalf("outside dismiss should restore committed selected text: %q sel=%q", input.text, sel.Peek())
	}
}

func TestComboboxCaseInsensitiveExactAndFuzzyEscape(t *testing.T) {
	sel := NewSignal("apple")
	var input *Node
	tt := NewTester(func() {
		input = Combobox([]string{"apple", "banana", "cherry"}, sel).Key("combo").Width(200)
	}, 400, 500)
	defer tt.Engine().Close()
	c := comboCtrlOf(input)

	// Closed Enter with case-different exact match commits canonical label.
	c.setFilterText("BANANA")
	input.RequestFocus()
	tt.Press("Enter")
	if sel.Peek() != "banana" || input.text != "banana" {
		t.Fatalf("closed Enter exact fold got sel=%q text=%q", sel.Peek(), input.text)
	}

	// Open with invalid highlight and no valid filtered entry: EqualFold fallback.
	openArrow(tt, input)
	c.setFilterText("CHERRY")
	c.applyFilter(c.filterSig.Peek())
	c.hi.Set(-1)
	tt.Press("Enter")
	if sel.Peek() != "cherry" || c.open {
		t.Fatalf("open EqualFold fallback got sel=%q open=%v", sel.Peek(), c.open)
	}

	// Fuzzy text with no match then Escape restores original selected.
	openArrow(tt, input)
	tt.Type("zzz")
	tt.Press("Escape")
	if input.text != "cherry" || sel.Peek() != "cherry" || c.open {
		t.Fatalf("fuzzy Escape got text=%q sel=%q open=%v", input.text, sel.Peek(), c.open)
	}
}

func TestComboboxDuplicatesEmptyAndShowLifecycleLeak(t *testing.T) {
	sel := NewSignal("")
	vis := NewSignal(true)
	var lastInput *Node
	tt := NewTester(func() {
		Show(vis, func() {
			lastInput = Combobox([]string{"dup", "dup", "other"}, sel).Key("combo").Width(200)
		})
	}, 400, 500)
	eng := tt.Engine()
	defer eng.Close()

	// Duplicate labels keep distinct original-index keys; choose 2nd via Down+Enter.
	openArrow(tt, lastInput)
	c := comboCtrlOf(lastInput)
	tt.Press("Down") // highlight index 1 in filtered ("dup" second copy)
	tt.Press("Enter")
	if sel.Peek() != "dup" || len(c.filtered) != 3 {
		t.Fatalf("duplicate labels handling: sel=%q filtered=%+v", sel.Peek(), c.filtered)
	}
	// Reopen: still works without duplicate-key panic.
	openArrow(tt, lastInput)
	if !c.open || !tt.HasText("other") {
		t.Fatalf("reopen with duplicate labels failed")
	}
	c.closeDropdown()

	// Diagnostics baseline before open/filter/remove churn.
	base := eng.Diagnostics()
	for range 4 {
		openArrow(tt, lastInput)
		tt.Type("o")
		tt.Press("Escape")
	}
	afterCycles := eng.Diagnostics()
	if afterCycles.Owners != base.Owners || afterCycles.Computations != base.Computations || afterCycles.Cleanups != base.Cleanups {
		t.Fatalf("owner/computation leak across cycles: base=%+v after=%+v", base, afterCycles)
	}

	// Open then remove via Show: overlay layer emptied, controller closed, no leaks.
	openArrow(tt, lastInput)
	removedPanel := c.panel
	vis.Set(false)
	tt.Scene()
	if len(eng.overlayLayer.children) != 0 || c.open || c.panel != nil {
		t.Fatalf("Show removal must close overlay: children=%d open=%v panel=%v", len(eng.overlayLayer.children), c.open, c.panel != nil)
	}
	if eng.isOverlayOpen(removedPanel) {
		t.Fatalf("removed overlay panel must not be marked open")
	}
	unmounted := eng.Diagnostics()
	if unmounted.Cleanups >= base.Cleanups {
		t.Fatalf("expected Show removal to dispose branch cleanups: mounted=%+v unmounted=%+v", base, unmounted)
	}
	// Repeat mount/open/unmount and verify zero growth vs unmounted baseline.
	vis.Set(true)
	tt.Scene()
	in2 := tt.FindKey("combo")
	openArrow(tt, in2)
	tt.Type("p")
	vis.Set(false)
	tt.Scene()
	unmounted2 := eng.Diagnostics()
	if unmounted2.Owners != unmounted.Owners || unmounted2.Computations != unmounted.Computations || unmounted2.Cleanups != unmounted.Cleanups {
		t.Fatalf("leak across Show mount/remove cycles: first=%+v second=%+v", unmounted, unmounted2)
	}

	// Empty options opens without panic and renders No matches row.
	ttEmpty := NewTester(func() {
		Combobox([]string{}, NewSignal("")).Key("empty").Width(160)
	}, 300, 400)
	defer ttEmpty.Engine().Close()
	in := ttEmpty.FindKey("empty")
	openArrow(ttEmpty, in)
	if !comboCtrlOf(in).open || !ttEmpty.HasText("No matches") {
		t.Fatalf("empty options should open with No matches hint")
	}
	ttEmpty.Press("Down")
	ttEmpty.Press("Enter")
	ttEmpty.Press("Escape")
}

func TestComboboxDisabledAndThemeFollow(t *testing.T) {
	sel := NewSignal("apple")
	var input *Node
	tt := NewTester(func() {
		input = Combobox([]string{"apple", "banana"}, sel).Key("combo").Width(200).Disabled(true)
	}, 400, 500)
	eng := tt.Engine()
	defer eng.Close()
	input.RequestFocus()
	openArrow(tt, input)
	tt.Press("Down")
	tt.Press("Enter")
	c := comboCtrlOf(input)
	if c.open || len(eng.overlayLayer.children) != 0 || sel.Peek() != "apple" {
		t.Fatalf("disabled combobox must not open or commit: open=%v sel=%q", c.open, sel.Peek())
	}

	// Enabled node follows theme RowHeight and RadiusLarge on open popup.
	input.Disabled(false)
	openArrow(tt, input)
	if !c.open {
		t.Fatal("expected open after re-enabling")
	}
	p := eng.overlayLayer.children[0]
	th := DefaultTheme
	th.Metrics.RowHeight = 44
	th.Metrics.RadiusLarge = 19
	eng.SetTheme(th)
	tt.Scene()
	if c.list.listData().rowHeightValue() != 44 {
		t.Fatalf("list row height should follow theme, got %v", c.list.listData().rowHeightValue())
	}
	if p.st.Radius != 19 {
		t.Fatalf("panel radius should follow theme RadiusLarge, got %v", p.st.Radius)
	}
	if c.list.st.Height.Value < 2*44-0.01 {
		t.Fatalf("list viewport height should reflect new rowH, got %v", c.list.st.Height.Value)
	}
}

func TestComboboxOnSubmitOnceAndReactiveOptions(t *testing.T) {
	sel := NewSignal("banana")
	opts := NewSignalFunc[[]string]([]string{"apple", "banana"}, nil)
	submits := 0
	var input *Node
	tt := NewTester(func() {
		input = Combobox(opts, sel).Key("combo").Width(200).OnSubmit(func() { submits++ })
	}, 400, 500)
	defer tt.Engine().Close()
	c := comboCtrlOf(input)

	openArrow(tt, input)
	tt.Press("Down")
	tt.Press("Enter") // from selected banana (idx 1) Down clamps to last (idx 1) or moves; commit + submit once
	if submits != 1 {
		t.Fatalf("OnSubmit must fire exactly once on Enter, got %d", submits)
	}

	// Closed Enter also invokes OnSubmit once.
	tt.Press("Enter")
	if submits != 2 {
		t.Fatalf("closed Enter OnSubmit count=%d want 2", submits)
	}

	// Reactive options update refreshes open filtered list.
	sel.Set("")
	openArrow(tt, input)
	opts.Set([]string{"kiwi", "mango"})
	tt.Scene()
	if !tt.HasText("kiwi") || tt.HasText("banana") {
		t.Fatalf("reactive options update did not refresh open list; texts=%v", tt.Texts())
	}
	c.closeDropdown()

	// Unsupported options type panics with %T message style.
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for unsupported options type")
		}
	}()
	Combobox(42, nil)
}
