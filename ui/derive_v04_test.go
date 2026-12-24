package ui

import (
	"slices"
	"testing"
)

func TestWatchAndWatchOnSemantics(t *testing.T) {
	a := NewSignal(1)
	b := NewSignal(2)

	type pair struct{ v, prev int }
	var calls []pair
	w := Watch(func() int { return a.Get() }, func(v, prev int) { calls = append(calls, pair{v, prev}) })
	defer w.Stop()
	if len(calls) != 0 {
		t.Fatalf("Watch called apply on first run: %v", calls)
	}
	a.Set(1) // equal
	a.Set(5)
	a.Set(5) // equal
	if len(calls) != 1 || calls[0] != (pair{5, 1}) {
		t.Fatalf("Watch calls = %v, want [{5 1}]", calls)
	}

	// Equality is judged on read() result, so changing a+b back to same sum skips apply.
	sumCalls := 0
	ws := Watch(func() int { return a.Get() + b.Get() }, func(v, prev int) { sumCalls++ })
	defer ws.Stop()
	Batch(func() {
		a.Set(3)
		b.Set(4) // sum still 7
	})
	if sumCalls != 0 {
		t.Fatalf("Watch fired %d times for unchanged read result sum", sumCalls)
	}

	var initCalls []pair
	wi := WatchOn(true, a.Get, func(v, prev int) { initCalls = append(initCalls, pair{v, prev}) })
	defer wi.Stop()
	if len(initCalls) != 1 || initCalls[0].v != 3 {
		t.Fatalf("WatchOn(true) initial calls = %v, want first prev=0 v=3", initCalls)
	}
	a.Set(8)
	if len(initCalls) != 2 || initCalls[1] != (pair{8, 3}) {
		t.Fatalf("WatchOn(true) calls after Set(8) = %v", initCalls)
	}
}

func TestSelectorIsOnlyWakesFlippedReaders(t *testing.T) {
	key := NewSignal(1)
	sel := NewSelector(key.Get)
	defer sel.Stop()

	r1, r2, r3, rPeek := 0, 0, 0, 0
	got1, got2, got3 := false, false, false
	e1 := NewEffect(func() { r1++; got1 = sel.Is(1) })
	defer e1.Stop()
	e2 := NewEffect(func() { r2++; got2 = sel.Is(2) })
	defer e2.Stop()
	e3 := NewEffect(func() { r3++; got3 = sel.Is(3) })
	defer e3.Stop()
	eP := NewEffect(func() { rPeek++; _ = sel.Peek(1) })
	defer eP.Stop()

	if r1 != 1 || r2 != 1 || r3 != 1 || rPeek != 1 || !got1 || got2 || got3 {
		t.Fatalf("initial selector state wrong: runs=(%d,%d,%d,%d)", r1, r2, r3, rPeek)
	}
	key.Set(2) // 1->2: Is(1) and Is(2) flip, Is(3) stays false
	if r1 != 2 || r2 != 2 || r3 != 1 || rPeek != 1 {
		t.Fatalf("after 1->2 runs = (%d,%d,%d,%d), want (2,2,1,1)", r1, r2, r3, rPeek)
	}
	if got1 || !got2 || got3 {
		t.Fatalf("values after 1->2: %v %v %v", got1, got2, got3)
	}
	key.Set(3) // 2->3: Is(1) stays false -> must NOT re-run r1
	if r1 != 2 || r2 != 3 || r3 != 2 || rPeek != 1 {
		t.Fatalf("after 2->3 runs = (%d,%d,%d,%d), want (2,3,2,1)", r1, r2, r3, rPeek)
	}
}

func TestSelectorOwnedByScopeStopsOnDispose(t *testing.T) {
	show := NewSignal(true)
	key := NewSignal(1)
	baseSubs := len(key.dep.subs)
	tt := NewTester(func() {
		Column().Children(func() {
			Show(show, func() {
				sel := NewSelector(key.Get)
				_ = sel
				Text("in").Key("in")
			})
		})
	}, 200, 100)
	defer tt.Engine().Close()
	if len(key.dep.subs) <= baseSubs {
		t.Fatal("Selector did not subscribe to source inside Show")
	}
	show.Set(false)
	if len(key.dep.subs) != baseSubs {
		t.Fatalf("Selector leaked source subscription after Show branch removed: subs=%d want %d", len(key.dep.subs), baseSubs)
	}
}

func TestSetHasPerKeyAndCollectionMethods(t *testing.T) {
	s := NewSet[string]("a", "b")
	ra, rb, rc, rlen := 0, 0, 0, 0
	ha, hb, hc := false, false, false
	ea := NewEffect(func() { ra++; ha = s.Has("a") })
	defer ea.Stop()
	eb := NewEffect(func() { rb++; hb = s.Has("b") })
	defer eb.Stop()
	ec := NewEffect(func() { rc++; hc = s.Has("c") })
	defer ec.Stop()
	elen := NewEffect(func() { rlen++; _ = s.Len() })
	defer elen.Stop()

	if !ha || !hb || hc || s.Len() != 2 || !s.PeekHas("a") {
		t.Fatal("initial Set state wrong")
	}
	s.Add("c")
	if rc != 2 || hc != true || ra != 1 || rb != 1 {
		t.Fatalf("Add(c) runs Has=(%d,%d,%d), want (1,1,2)", ra, rb, rc)
	}
	if rlen != 2 {
		t.Fatalf("Add(c) should wake Len once, rlen=%d", rlen)
	}
	// No-op writes wake nobody.
	s.Add("a", "c")
	s.Delete("missing")
	s.Replace("a", "b", "c")
	if ra != 1 || rb != 1 || rc != 2 || rlen != 2 {
		t.Fatalf("no-op Set writes woke readers: (%d,%d,%d,%d)", ra, rb, rc, rlen)
	}
	s.Toggle("a")
	if ra != 2 || ha || rb != 1 || rc != 2 {
		t.Fatalf("Toggle(a) should only flip Has(a): (%d,%d,%d) ha=%v", ra, rb, rc, ha)
	}
	s.Delete("b")
	if rb != 2 || hb {
		t.Fatalf("Delete(b) should update Has(b): rb=%d hb=%v", rb, hb)
	}
	s.Replace("x", "y", "x") // duplicates ignored
	if !slices.Equal(s.Keys(), []string{"x", "y"}) || s.Len() != 2 || ha || hb || hc {
		t.Fatalf("Replace keys=%v len=%d", s.Keys(), s.Len())
	}
	raBefore := ra
	s.Clear()
	if s.Len() != 0 || len(s.Keys()) != 0 || s.PeekHas("x") || ra != raBefore {
		t.Fatalf("Clear state wrong: len=%d ra=%d", s.Len(), ra)
	}
	s.Clear() // already empty -> no-op
	if s.Len() != 0 {
		t.Fatal("second Clear changed Len")
	}
}
