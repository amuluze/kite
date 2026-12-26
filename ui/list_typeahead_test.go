package ui

import (
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestListTypeaheadOptInPrefixCycleTimeoutAndReset(t *testing.T) {
	options := []string{"Apple", "Apricot", "Avocado", "Banana", "Blueberry", "Blackberry", "樱桃"}

	// Default must be OFF: typing letters on a plain List changes nothing.
	plainSel := NewSignal(0)
	var plain *Node
	t0 := NewTester(func() {
		plain = List(options, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).Height(120).Width(200).Selection(plainSel)
	}, 240, 160)
	defer t0.Engine().Close()
	t0.Scene()
	plain.RequestFocus()
	t0.PressWithMods("b", 0)
	if plainSel.Peek() != 0 {
		t.Fatalf("typeahead must be off by default, selection became %d", plainSel.Peek())
	}

	sel := NewSignal(3) // Banana
	var ln *Node
	tt := NewTester(func() {
		ln = List(options, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).Height(120).Width(200).Selection(sel).Typeahead(true)
	}, 240, 160)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(1000, 0))
	tt.Scene()
	ln.RequestFocus()

	// Single character cycles starting from next after current selection.
	tt.PressWithMods("b", 0)
	if sel.Peek() != 4 {
		t.Fatalf("first 'b' from Banana index 3 = %d, want 4 (Blueberry)", sel.Peek())
	}
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("B", ModShift)
	if sel.Peek() != 5 {
		t.Fatalf("Shift+B cycle = %d, want 5 (Blackberry)", sel.Peek())
	}
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("b", 0)
	if sel.Peek() != 3 {
		t.Fatalf("third 'b' should wrap to Banana (3), got %d", sel.Peek())
	}

	// Exact 700ms boundary starts fresh multi-character buffer ("a" then "p" -> Apricot).
	tt.Advance(selectTypeaheadTimeout)
	tt.PressWithMods("a", 0)
	if sel.Peek() != 0 {
		t.Fatalf("fresh 'a' = %d, want 0 (Apple)", sel.Peek())
	}
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("p", 0)
	if sel.Peek() != 1 {
		t.Fatalf("'ap' prefix = %d, want 1 (Apricot)", sel.Peek())
	}

	// Miss keeps selection and clears buffer so next key starts fresh.
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("q", 0)
	if sel.Peek() != 1 {
		t.Fatalf("miss 'apq' should keep Apricot (1), got %d", sel.Peek())
	}
	tt.Advance(50 * time.Millisecond)
	// Selection is still Apricot (index 1); first 'b'-prefixed item AFTER index 1
	// wrapping from index 2 is Banana (index 3). If stale "apqb" had leaked into
	// the buffer it would match nothing and stay on Apricot (1).
	tt.PressWithMods("b", 0)
	if sel.Peek() != 3 {
		t.Fatalf("after miss next 'b' must start fresh (Banana=3 after Apricot=1), got %d", sel.Peek())
	}

	// Navigation key clears buffer: 'b' then Up then 'l' must NOT match "bl".
	tt.Advance(selectTypeaheadTimeout)
	tt.PressWithMods("b", 0) // Blueberry
	tt.Press("Up")           // Banana and clear typeahead
	tt.Advance(20 * time.Millisecond)
	tt.PressWithMods("l", 0)
	if sel.Peek() != 3 {
		t.Fatalf("'l' after Up should not extend previous 'b' prefix, got index %d", sel.Peek())
	}

	// Modifier shortcuts ignored; Cmd+C copy still works.
	sel.Set(3)
	tt.Advance(selectTypeaheadTimeout)
	tt.PressWithMods("a", ModCmd)
	tt.PressWithMods("b", ModCtrl)
	tt.PressWithMods("a", ModAlt)
	if sel.Peek() != 3 {
		t.Fatalf("modified keys triggered typeahead: %d", sel.Peek())
	}
	cb := &testClipboard{}
	tt.Engine().SetClipboard(cb)
	tt.PressWithMods("c", ModCmd)
	if cb.text != "Banana" {
		t.Fatalf("Cmd+C copy broken with typeahead enabled: %q", cb.text)
	}
	if sel.Peek() != 3 {
		t.Fatalf("Cmd+C must not trigger typeahead, selection = %d", sel.Peek())
	}

	// CJK committed text (HandleText path) jumps case-insensitively by label.
	tt.Advance(selectTypeaheadTimeout)
	tt.Type("樱")
	if sel.Peek() != 6 {
		t.Fatalf("CJK typeahead '樱' selection = %d, want 6 (樱桃)", sel.Peek())
	}
}

type testClipboard struct{ text string }

func (c *testClipboard) WriteText(s string) { c.text = s }
func (c *testClipboard) ReadText() string   { return c.text }

func TestListTypeaheadEnsureVisibleMultiSelectCustomLabelAndDisable(t *testing.T) {
	items := make([]string, 60)
	for i := range items {
		items[i] = "item-" + strconv.Itoa(i)
	}
	items[42] = "zebra-row"
	sel := NewSignal(0)
	var ln *Node
	tt := NewTester(func() {
		ln = List(items, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).Height(96).Width(220).Selection(sel).MultiSelect(true).Typeahead(true)
	}, 240, 120)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(2000, 0))
	tt.Scene()
	ln.RequestFocus()

	// Preselect range [0, 1] via Shift+Down, then typeahead jumps to row 42 and collapses to single.
	tt.PressWithMods("Down", ModShift)
	if got := ln.SelectedIndices(); !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("expected range [0 1] before typeahead, got %v", got)
	}
	tt.PressWithMods("z", 0)
	if sel.Peek() != 42 {
		t.Fatalf("typeahead 'z' cursor = %d, want 42", sel.Peek())
	}
	if got := ln.SelectedIndices(); !slices.Equal(got, []int{42}) {
		t.Fatalf("typeahead in MultiSelect should collapse to [42], got %v", got)
	}
	if !slices.Contains(tt.Texts(), "zebra-row") {
		t.Fatalf("jumped-to row 42 was not ensured visible; scene texts=%v", tt.Texts())
	}

	// Turning Typeahead off disables matching again.
	ln.Typeahead(false)
	sel.Set(0)
	tt.Scene()
	tt.Advance(selectTypeaheadTimeout)
	tt.PressWithMods("z", 0)
	if sel.Peek() != 0 {
		t.Fatalf("Typeahead(false) still matched: sel=%d", sel.Peek())
	}

	// Disabled list ignores typeahead even if previously focused.
	ln2Sel := NewSignal(0)
	var ln2 *Node
	dis := NewSignal(false)
	tt2 := NewTester(func() {
		ln2 = List([]string{"Alpha", "Beta", "Gamma"}, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).Height(90).Width(200).Selection(ln2Sel).Typeahead(true).Style(Disabled(dis))
	}, 240, 120)
	defer tt2.Engine().Close()
	tt2.Scene()
	ln2.RequestFocus()
	dis.Set(true)
	tt2.Scene()
	tt2.PressWithMods("b", 0)
	if ln2Sel.Peek() != 0 {
		t.Fatalf("disabled list responded to typeahead: %d", ln2Sel.Peek())
	}

	// Non-string List uses CopyText formatter as label source when provided.
	type person struct{ Name string }
	ps := []person{{"Ada"}, {"Bob"}, {"Cara"}}
	psel := NewSignal(0)
	var pl *Node
	tp := NewTester(func() {
		pl = List(ps, func(p person) string { return p.Name }, func(r ListRow[person]) {
			Text(r.Item().Name).Height(24)
		}).RowHeight(24).Height(90).Width(200).Selection(psel).CopyText(func(p person) string { return p.Name }).Typeahead(true)
	}, 240, 120)
	defer tp.Engine().Close()
	tp.Scene()
	pl.RequestFocus()
	tp.PressWithMods("c", 0)
	if psel.Peek() != 2 {
		t.Fatalf("struct List with CopyText label typeahead 'c' = %d, want 2", psel.Peek())
	}
}

func TestTableAndTreeTypeaheadForwardingAndVisibility(t *testing.T) {
	type rowT struct {
		ID   int
		Name string
	}
	rows := []rowT{{1, "Apple"}, {2, "Apricot"}, {3, "Banana"}, {4, "Blueberry"}}
	tsel := NewSignal("")
	var tbl *Node
	tt := NewTester(func() {
		tbl = Table([]TableColumn[rowT]{
			{Title: "Name", Value: func(r rowT) string { return r.Name }},
		}, rows, func(r rowT) string { return r.Name }, tsel).Width(300).Height(160).Typeahead(true)
	}, 320, 200)
	defer tt.Engine().Close()
	tt.SetClock(time.Unix(3000, 0))
	tt.Scene()
	innerTbl := tbl.inter.innerList
	if innerTbl == nil {
		t.Fatal("Table missing inner list")
	}
	innerTbl.RequestFocus()
	tt.PressWithMods("b", 0)
	if tsel.Peek() != "Banana" {
		t.Fatalf("Table outer .Typeahead(true) 'b' selected = %q, want Banana", tsel.Peek())
	}
	tt.Advance(50 * time.Millisecond)
	tt.PressWithMods("l", 0)
	if tsel.Peek() != "Blueberry" {
		t.Fatalf("Table 'bl' prefix selected = %q, want Blueberry", tsel.Peek())
	}

	// Tree: only visible expanded nodes participate; Left/Right still expand/collapse.
	type tnode struct {
		Name string
		Kids []tnode
	}
	roots := []tnode{
		{Name: "Clementine"},
		{Name: "Bravo", Kids: []tnode{{Name: "CatChild"}}},
	}
	selTree := NewSignal("")
	var tn *Node
	tt2 := NewTester(func() {
		tn = Tree(roots, func(n tnode) []tnode { return n.Kids }, func(n tnode) string { return n.Name }, func(n tnode) string { return n.Name }, selTree).
			RowHeight(24).Width(240).Height(160).Typeahead(true)
	}, 260, 200)
	defer tt2.Engine().Close()
	tt2.SetClock(time.Unix(4000, 0))
	tt2.Scene()
	innerTree := tn.inter.innerList
	innerTree.RequestFocus()

	tt2.PressWithMods("c", 0) // Clementine visible
	if selTree.Peek() != "Clementine" {
		t.Fatalf("Tree 'c' selected = %q, want Clementine", selTree.Peek())
	}
	tt2.Advance(50 * time.Millisecond)
	tt2.PressWithMods("a", 0) // "ca": CatChild collapsed -> no visible match
	if selTree.Peek() != "Clementine" {
		t.Fatalf("collapsed hidden child matched typeahead, selected = %q", selTree.Peek())
	}

	// Expand Bravo by focusing its row index and pressing Right.
	innerTree.listData().handleRowClick(1, 0)
	tt2.Scene()
	tt2.Press("Right")
	if !slices.Contains(tt2.Texts(), "CatChild") {
		t.Fatalf("Tree Right key failed to expand with Typeahead(true): %v", tt2.Texts())
	}
	// Left collapses back and clears typeahead buffer.
	tt2.Press("Left")
	tt2.Scene()
	if slices.Contains(tt2.Texts(), "CatChild") {
		t.Fatalf("Tree Left key failed to collapse with Typeahead(true)")
	}

	// Expand again and now 'ca' matches visible child CatChild.
	tn.ExpandAll()
	tt2.Scene()
	tt2.Advance(selectTypeaheadTimeout)
	tt2.PressWithMods("c", 0)
	tt2.Advance(50 * time.Millisecond)
	tt2.PressWithMods("a", 0)
	if selTree.Peek() != "CatChild" {
		t.Fatalf("after expand, 'ca' should match CatChild, got %q", selTree.Peek())
	}
}
