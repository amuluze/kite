package ui

import (
	"slices"
	"strconv"
	"testing"
)

func TestListPageUpDownNavigationClampsAndShiftRange(t *testing.T) {
	rows := make([]string, 50)
	for i := range rows {
		rows[i] = "row-" + strconv.Itoa(i)
	}
	var ln *Node
	tt := NewTester(func() {
		ln = List(rows, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).Height(120).Width(200)
	}, 240, 160)
	defer tt.Engine().Close()
	tt.Scene()
	// contentRect.H == 120, rowH == 24 -> pageStep = max(1, 120/24 - 1) = 4.
	ln.RequestFocus()
	// Click row 2 to set selection and anchor.
	r2 := ln.children[2].Bounds()
	tt.Click(r2.X+5, r2.Y+r2.H/2)
	tt.Scene()
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("initial click row 2 selected = %v", got)
	}
	tt.Press("PageDown")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 6 {
		t.Fatalf("PageDown from 2 selected = %v, want [6] (pageStep=4)", got)
	}
	tt.Press("PageDown")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 10 {
		t.Fatalf("second PageDown selected = %v, want [10]", got)
	}
	tt.Press("PageUp")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 6 {
		t.Fatalf("PageUp from 10 selected = %v, want [6]", got)
	}
	tt.Press("Home")
	tt.Press("PageUp")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("PageUp at top clamped = %v, want [0]", got)
	}
	tt.Press("End")
	tt.Press("PageDown")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 49 {
		t.Fatalf("PageDown at bottom clamped = %v, want [49]", got)
	}
	tt.Press("PageUp")
	if got := ln.SelectedIndices(); len(got) != 1 || got[0] != 45 {
		t.Fatalf("PageUp from 49 selected = %v, want [45]", got)
	}

	// MultiSelect Shift+PageDown extends contiguous range from anchor.
	var ml *Node
	tt2 := NewTester(func() {
		ml = List(rows, func(s string) string { return s }, func(r ListRow[string]) {
			Text(r.Item()).Height(24)
		}).RowHeight(24).MultiSelect(true).Height(120).Width(200)
	}, 240, 160)
	defer tt2.Engine().Close()
	tt2.Scene()
	ml.RequestFocus()
	mr3 := ml.children[3].Bounds()
	tt2.Click(mr3.X+5, mr3.Y+mr3.H/2)
	tt2.PressWithMods("PageDown", ModShift)
	wantRange := []int{3, 4, 5, 6, 7}
	if got := ml.SelectedIndices(); len(got) != len(wantRange) {
		t.Fatalf("Shift+PageDown range length = %v, want %v", got, wantRange)
	} else {
		for i := range wantRange {
			if got[i] != wantRange[i] {
				t.Fatalf("Shift+PageDown range = %v, want %v", got, wantRange)
			}
		}
	}
}

func TestTableAndTreeInnerListsSupportPageUpDown(t *testing.T) {
	cols := []TableColumn[tableRowItem]{{Title: "A", Weight: 1, Value: func(r tableRowItem) string { return strconv.Itoa(r.ID) }}}
	titems := make([]tableRowItem, 40)
	for i := range titems {
		titems[i] = tableRowItem{ID: i + 1, Name: "x", Score: i}
	}
	var tn *Node
	tt := NewTester(func() {
		tn = Table(cols, titems, func(r tableRowItem) int { return r.ID }, NewSignal(0)).RowHeight(24).Height(120).Width(240)
	}, 280, 160)
	defer tt.Engine().Close()
	tt.Scene()
	tList := innerListOf(tn)
	tList.RequestFocus()
	// Table header takes part of outer Height; compute step from actual inner viewport.
	step := max(1, int(tList.contentRect().H/24)-1)
	tt.Press("Home")
	tt.Pump()
	tt.Press("PageDown")
	tt.Pump()
	if si := tList.SelectedIndices(); len(si) != 1 || si[0] != step {
		t.Fatalf("Table inner List one PageDown selected = %v, want [%d]", si, step)
	}
	tt.Press("PageDown")
	tt.Pump()
	tt.Press("PageDown")
	tt.Pump()
	if si := tList.SelectedIndices(); len(si) != 1 || si[0] != min(39, 3*step) {
		t.Fatalf("Table inner List three PageDowns selected = %v, want [%d]", si, min(39, 3*step))
	}
	if tList.ScrollOffset() <= 0 {
		t.Fatalf("Table PageDown did not scroll inner list offset: %v", tList.ScrollOffset())
	}
	tt.Press("PageUp")
	tt.Pump()
	if si := tList.SelectedIndices(); len(si) != 1 || si[0] != max(0, min(39, 3*step)-step) {
		t.Fatalf("Table PageUp selected = %v, want [%d]", si, max(0, min(39, 3*step)-step))
	}

	// TreeMulti shares handleListKey on its inner List too.
	type tnItem struct{ K string }
	roots := make([]tnItem, 40)
	for i := range roots {
		roots[i] = tnItem{K: "k" + strconv.Itoa(i)}
	}
	var trn *Node
	tt2 := NewTester(func() {
		trn = TreeMulti(roots, nil, func(n tnItem) string { return n.K }, func(n tnItem) string { return n.K }, NewSignalFunc([]string(nil), slices.Equal)).RowHeight(24).Height(120).Width(200)
	}, 240, 160)
	defer tt2.Engine().Close()
	tt2.Scene()
	treeList := innerListOf(trn)
	treeList.RequestFocus()
	tt2.Press("Home")
	tt2.Press("PageDown")
	tt2.Pump()
	tt2.Press("PageDown")
	tt2.Pump()
	if si := treeList.SelectedIndices(); len(si) != 1 || si[0] != 8 {
		t.Fatalf("TreeMulti two PageDowns selected indices = %v, want [8]", si)
	}
}
