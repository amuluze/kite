package ui

import (
	"testing"
	"time"
)

func TestDiagnosticsReturnsToBaselineAcross500ShowEachCycles(t *testing.T) {
	show := NewSignal(true)
	counts := NewSignalFunc([]string{"a", "b", "c"}, func(a, b []string) bool { return len(a) == len(b) })

	e := NewEngine(func() {
		Column().Pad(8).Gap(4).Children(func() {
			Text("Header")
			Show(show, func() {
				OnCleanup(func() {})
				NewEffect(func() {
					_ = counts.Get()
				})
				Each(counts, func(s string) string { return s }, func(s string) {
					Text(s)
				})
			}, func() {
				Text("Off")
			})
		})
	}, 400, 300)
	defer e.Close()
	e.Build()
	e.Scene(400, 300, 1)

	// Warmup cycles then freeze baseline with Show(true) and 3 items.
	for i := 0; i < 5; i++ {
		show.Set(i%2 == 0)
		e.Scene(400, 300, 1)
	}
	show.Set(true)
	e.Scene(400, 300, 1)
	base := e.Diagnostics()
	if base.Owners <= 0 || base.MountedNodes <= 0 || base.Cleanups == 0 {
		t.Fatalf("expected non-zero live baseline with cleanups, got %+v", base)
	}

	// 500 cycles alternating Show branch mount/unmount (which mounts/unmounts Effect
	// bindings and OnCleanup callbacks under the branch owner).
	for i := 0; i < 500; i++ {
		show.Set(i%2 == 0)
		e.Scene(400, 300, 1)
	}
	show.Set(true)
	e.Scene(400, 300, 1)
	after := e.Diagnostics()
	if after != base {
		t.Fatalf("diagnostics drifted after 500 cycles:\nbase=%+v\nafter=%+v", base, after)
	}
	t.Logf("500-cycle baseline stable: %+v", after)
}

func TestDiagnosticsOnCloseAndTransitionsCancel(t *testing.T) {
	eng := NewEngine(func() {
		Column().Children(func() {
			Text("x").Background(RGB(10, 20, 30)).Transition(2*time.Second, TransitionBackground)
		})
	}, 200, 100)
	eng.Build()
	eng.Scene(200, 100, 1)
	if d := eng.Diagnostics(); d.MountedNodes == 0 || d.Owners == 0 {
		t.Fatalf("expected mounted nodes and owners before Close, got %+v", d)
	}
	eng.Close()
	if d := eng.Diagnostics(); d.ActiveTransitions != 0 || d.Cleanups != 0 || d.Owners != 0 {
		t.Fatalf("expected zero live scopes and transitions after Engine.Close, got %+v", d)
	}
}
