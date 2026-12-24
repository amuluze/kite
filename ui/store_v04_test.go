package ui

import (
	"slices"
	"testing"
)

type storeProfile struct {
	Name string
	Age  int
	Tags []string
}

func TestStoreFieldOnlyWakesChangedFieldReaders(t *testing.T) {
	st := NewStore(storeProfile{Name: "Ada", Age: 30, Tags: []string{"x"}})
	nameField := Field(st, func(p storeProfile) string { return p.Name })
	ageField := Field(st, func(p storeProfile) int { return p.Age })
	tagsField := Field(st, func(p storeProfile) []string { return p.Tags }, func(a, b []string) bool { return slices.Equal(a, b) })

	nameRuns, ageRuns, tagsRuns := 0, 0, 0
	nameTxt, ageVal := "", 0
	e1 := NewEffect(func() { nameRuns++; nameTxt = nameField.Get() })
	defer e1.Stop()
	e2 := NewEffect(func() { ageRuns++; ageVal = ageField.Get() })
	defer e2.Stop()
	e3 := NewEffect(func() { tagsRuns++; _ = tagsField.Get() })
	defer e3.Stop()

	// Whole store Peek doesn't subscribe; Get does.
	peekRuns, getRuns := 0, 0
	ep := NewEffect(func() { peekRuns++; _ = st.Peek() })
	defer ep.Stop()
	eg := NewEffect(func() { getRuns++; _ = st.Get() })
	defer eg.Stop()

	st.Update(func(p *storeProfile) { p.Age = 31 })
	if nameRuns != 1 || ageRuns != 2 || ageVal != 31 {
		t.Fatalf("Age update: nameRuns=%d ageRuns=%d ageVal=%d, want 1,2,31", nameRuns, ageRuns, ageVal)
	}
	if tagsRuns != 1 {
		t.Fatalf("Age update woke unrelated tagsField: runs=%d", tagsRuns)
	}
	// Same Age again: root store non-comparable notifies root, Field memo filters equal E.
	st.Update(func(p *storeProfile) { p.Age = 31 })
	if ageRuns != 2 || nameRuns != 1 {
		t.Fatalf("unchanged Age woke readers: ageRuns=%d nameRuns=%d", ageRuns, nameRuns)
	}
	if getRuns != 3 || peekRuns != 1 {
		t.Fatalf("Get/Peek subscription counts wrong: getRuns=%d peekRuns=%d, want 3,1", getRuns, peekRuns)
	}
	// Equal Tags content should not wake tagsField.
	st.Update(func(p *storeProfile) { p.Tags = []string{"x"} })
	if tagsRuns != 1 {
		t.Fatalf("equal Tags slice content woke tagsField: runs=%d", tagsRuns)
	}
	st.Update(func(p *storeProfile) { p.Tags = []string{"y"} })
	if tagsRuns != 2 {
		t.Fatalf("changed Tags did not wake tagsField: runs=%d", tagsRuns)
	}

	// Text binding end-to-end via Text.
	tt := NewTester(func() {
		Column().Children(func() { Text(func() string { return "Name: " + nameField.Get() }) })
	}, 240, 100)
	defer tt.Engine().Close()
	st.Update(func(p *storeProfile) { p.Age = 99 })
	tt.Scene()
	if !tt.HasText("Name: Ada") {
		t.Fatalf("Text bound to name field shows wrong text: %v", tt.Texts())
	}
	st.Update(func(p *storeProfile) { p.Name = "Grace" })
	tt.Scene()
	if !tt.HasText("Name: Grace") {
		t.Fatalf("Text did not update on name change: %v", tt.Texts())
	}
	if nameTxt != "Grace" {
		t.Fatalf("captured name text = %q, want Grace", nameTxt)
	}

	// Comparable T Store.Set equal skip.
	cs := NewStore(10)
	cr := 0
	ce := NewEffect(func() { cr++; _ = cs.Get() })
	defer ce.Stop()
	cs.Set(10)
	if cr != 1 {
		t.Fatalf("Store.Set equal comparable value woke readers: cr=%d", cr)
	}
	cs.Set(11)
	if cr != 2 || cs.Peek() != 11 {
		t.Fatalf("Store.Set new value failed: cr=%d peek=%d", cr, cs.Peek())
	}
}

type rowItem struct {
	ID    int
	Label string
}

func TestReconcileKeyReuseAndFIFO(t *testing.T) {
	r1a := &rowItem{ID: 1, Label: "a1"}
	r1b := &rowItem{ID: 1, Label: "a2"}
	r2 := &rowItem{ID: 2, Label: "b"}
	prev := []*rowItem{r1a, r1b, r2}
	next := []*rowItem{{ID: 1, Label: "a1"}, {ID: 1, Label: "a2-new"}, {ID: 3, Label: "new3"}}

	got := Reconcile(prev, next, func(r *rowItem) int { return r.ID })
	if len(got) != 3 || got[0] != r1a || got[1] != r1b || got[2] != next[2] {
		t.Fatalf("Reconcile default key reuse/FIFO wrong: %p %p %p", got[0], got[1], got[2])
	}

	// With equal: unchanged content reuses old pointer, changed content uses new.
	gotEq := Reconcile(prev, next, func(r *rowItem) int { return r.ID }, func(a, b *rowItem) bool { return a.Label == b.Label })
	if gotEq[0] != r1a || gotEq[1] != next[1] || gotEq[2] != next[2] {
		t.Fatalf("Reconcile with equal reuse wrong: [0]old=%v [1]new=%v", gotEq[0] == r1a, gotEq[1] == next[1])
	}
	// Inputs not mutated.
	if prev[0] != r1a || prev[1] != r1b || next[0].Label != "a1" {
		t.Fatal("Reconcile mutated input slices")
	}
}

func TestReconcilePreservesEachRows(t *testing.T) {
	items := NewSignalFunc([]*rowItem{{ID: 1, Label: "a"}, {ID: 2, Label: "b"}}, nil)
	rowBuilds := 0
	tt := NewTester(func() {
		Column().Children(func() {
			Each(items, func(r *rowItem) int { return r.ID }, func(r *rowItem) {
				rowBuilds++
				Text("item").Key("row")
			})
		})
	}, 200, 100)
	defer tt.Engine().Close()
	if rowBuilds != 2 {
		t.Fatalf("initial rows built = %d, want 2", rowBuilds)
	}
	// New slice of freshly decoded pointers, reconciled against Peek.
	next := []*rowItem{{ID: 2, Label: "b"}, {ID: 1, Label: "a"}} // same content, reordered
	items.Set(Reconcile(items.Peek(), next, func(r *rowItem) int { return r.ID }, func(a, b *rowItem) bool { return a.Label == b.Label }))
	tt.Scene()
	if rowBuilds != 2 {
		t.Fatalf("Reconcile failed to preserve Each rows for identical content: builds=%d want 2", rowBuilds)
	}
}

func TestListValueFuncUsesSliceEquality(t *testing.T) {
	s := ListValueFunc([]string{"a", "b"})
	runs := 0
	e := NewEffect(func() { runs++; _ = s.Get() })
	defer e.Stop()
	s.Set([]string{"a", "b"})
	if runs != 1 {
		t.Fatalf("ListValueFunc Set equal slice woke readers: runs=%d", runs)
	}
	s.Set([]string{"a", "c"})
	if runs != 2 {
		t.Fatalf("ListValueFunc Set changed slice did not wake readers: runs=%d", runs)
	}
}
