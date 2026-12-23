package ui

import (
	"fmt"
	"strings"
	"testing"
)

func TestOnCleanupLifecycleAndContract(t *testing.T) {
	OnCleanup(nil) // nil cleanup is always a safe no-op

	show := NewSignal(true)
	var order []string
	eng := NewEngine(func() {
		Show(show, func() {
			OnCleanup(func() { order = append(order, "first-registered") })
			OnCleanup(func() { order = append(order, "second-registered") })
		})
	}, 200, 100)
	defer eng.Close()
	eng.Build()
	if len(order) != 0 {
		t.Fatalf("cleanups ran before disposal: %v", order)
	}
	show.Set(false)
	if len(order) != 2 || order[0] != "second-registered" || order[1] != "first-registered" {
		t.Fatalf("Show cleanup order = %v, want LIFO", order)
	}
	show.Set(true)
	show.Set(false)
	if len(order) != 4 {
		t.Fatalf("branch cleanups did not run exactly once per mount: %v", order)
	}

}

func TestEachRowOnCleanupRunsOnRemoveAndClose(t *testing.T) {
	items := NewSignalFunc([]int{1, 2}, nil)
	cleaned := map[int]int{}
	eng := NewEngine(func() {
		Column().Children(func() {
			Each(items, func(v int) int { return v }, func(v int) {
				OnCleanup(func() { cleaned[v]++ })
				Text(fmt.Sprint(v))
			})
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	items.Set([]int{1})
	if cleaned[2] != 1 || cleaned[1] != 0 {
		t.Fatalf("after removing row 2 cleaned = %v, want row2=1 row1=0", cleaned)
	}
	eng.Close()
	if cleaned[1] != 1 || cleaned[2] != 1 {
		t.Fatalf("after Engine.Close each surviving row must clean exactly once: %v", cleaned)
	}
}

func TestEffectStopCleanupSignalWriteDoesNotRerunSelf(t *testing.T) {
	s := NewSignal(0)
	runs := 0
	writeOnce := true
	var eff *Effect
	eng := NewEngine(func() {
		eff = NewEffect(func() {
			_ = s.Get()
			OnCleanup(func() {
				if writeOnce {
					writeOnce = false
					s.Set(s.Peek() + 1)
				}
			})
			runs++
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	eff.Stop()
	if runs != 1 {
		t.Fatalf("Effect.Stop re-ran effect because cleanup wrote signal: runs=%d, want 1", runs)
	}
	s.Set(100)
	if runs != 1 {
		t.Fatalf("stopped effect still subscribed after cleanup write: runs=%d, want 1", runs)
	}
}

func TestOwnerDisposeBatchesCleanupSignalWrites(t *testing.T) {
	s := NewSignal(0)
	bRuns := 0
	var outer *Effect
	eng := NewEngine(func() {
		outer = NewEffect(func() {
			// Outer does NOT read s; inner child B reads s.
			NewEffect(func() {
				_ = s.Get()
				bRuns++
			})
			// Registered after B so LIFO runs A's cleanup before B's lifetime teardown.
			OnCleanup(func() { s.Set(1) })
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	if bRuns != 1 {
		t.Fatalf("initial bRuns=%d, want 1", bRuns)
	}
	outer.Stop() // event/test context: computeDepth == 0 before dispose
	if bRuns != 1 {
		t.Fatalf("child B effect re-ran mid-Stop when earlier LIFO cleanup wrote s: bRuns=%d, want 1", bRuns)
	}
}

func TestShowCleanupPanicInvalidatesCachedScene(t *testing.T) {
	cond := NewSignal(true)
	panicOnce := true
	tt := NewTester(func() {
		Column().Children(func() {
			Show(cond, func() {
				OnCleanup(func() {
					if panicOnce {
						panicOnce = false
						panic("branch-cleanup-boom")
					}
				})
				Text("old-branch-label")
			})
		})
	}, 200, 100)
	if !tt.HasText("old-branch-label") {
		t.Fatal("initial branch text missing")
	}
	got := func() (r any) {
		defer func() { r = recover() }()
		cond.Set(false)
		return nil
	}()
	if got != "branch-cleanup-boom" {
		t.Fatalf("recovered panic = %v, want branch-cleanup-boom", got)
	}
	if tt.HasText("old-branch-label") {
		t.Fatalf("Scene after Show cleanup panic still draws cached old branch text: %v", tt.Texts())
	}
	// A subsequent toggle still renders cleanly and eventually unmounts cleanly.
	cond.Set(true)
	if !tt.HasText("old-branch-label") {
		t.Fatal("Show failed to render again after cleanup panic")
	}
	cond.Set(false)
}

func TestShowPartialBranchCleanupPanicPreservesOriginalAndResetsState(t *testing.T) {
	cond := NewSignal(true)
	tt := NewTester(func() {
		Show(cond, func() {
			Text("good-branch")
		}, func() {
			OnCleanup(func() { panic("partial-cleanup-panic") })
			panic("branch-body-panic")
		}).Key("frag")
	}, 200, 100)
	tt.Scene()

	recoverCall := func(fn func()) (r any) {
		defer func() { r = recover() }()
		fn()
		return nil
	}
	if got := recoverCall(func() { cond.Set(false) }); got != "branch-body-panic" {
		t.Fatalf("first switch panic = %v, want branch-body-panic (partial cleanup panic must not mask it)", got)
	}
	showNode := tt.FindKey("frag")
	// Direct retry with the same boolean (no Signal equality filter) proves
	// d.sets/d.active/d.dispose were reset and partial cleanup ran once.
	if got := recoverCall(func() { showNode.renderDynamic(false) }); got != "branch-body-panic" {
		t.Fatalf("retry after partial cleanup panic did not re-run branch (state flags stuck): got panic %v", got)
	}
	cond.Set(true)
	if !tt.HasText("good-branch") {
		t.Fatal("Show did not recover to true branch after partial branch panic")
	}
}

func TestSelfStopThenNestedEffectDoesNotRunBody(t *testing.T) {
	s := NewSignal(0)
	leaked := 0
	var eff *Effect
	eng := NewEngine(func() {
		eff = NewEffect(func() {
			if s.Get() == 1 {
				eff.Stop()
				NewEffect(func() { leaked++ })
			}
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	s.Set(1)
	s.Set(2)
	if leaked != 0 {
		t.Fatalf("effect created after self-Stop inside disposed runScope executed %d times, want 0", leaked)
	}
}

func TestMemoRerunDisposesRunCleanups(t *testing.T) {
	s := NewSignal(1)
	computes, cleanups := 0, 0
	eng := NewEngine(func() {
		m := NewMemo(func() int {
			v := s.Get()
			OnCleanup(func() { cleanups++ })
			computes++
			return v * 2
		})
		NewEffect(func() { _ = m.Get() })
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	if computes != 1 || cleanups != 0 {
		t.Fatalf("initial memo computes=%d cleanups=%d, want 1/0", computes, cleanups)
	}
	s.Set(2)
	s.Set(3)
	if computes != 3 || cleanups != 2 {
		t.Fatalf("after two changes computes=%d cleanups=%d, want 3/2", computes, cleanups)
	}
	eng.Close()
	if computes != 3 || cleanups != 3 {
		t.Fatalf("memo disposal must run active run cleanup once: computes=%d cleanups=%d, want 3/3", computes, cleanups)
	}
	s.Set(4)
	if computes != 3 {
		t.Fatalf("disposed memo recomputed after Close: computes=%d", computes)
	}
}

func TestOnCleanupOutsideOwnerPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "OnCleanup") {
			t.Fatalf("OnCleanup without owner panic = %v, want OnCleanup message", r)
		}
	}()
	OnCleanup(func() {})
}

func TestOnCleanupInsideEffectRunsBeforeRerunAndStop(t *testing.T) {
	s := NewSignal(0)
	runs, cleanups := 0, 0
	var eff *Effect
	eng := NewEngine(func() {
		eff = NewEffect(func() {
			_ = s.Get()
			OnCleanup(func() { cleanups++ })
			runs++
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()
	s.Set(1)
	s.Set(2)
	if runs != 3 || cleanups != 2 {
		t.Fatalf("effect runs=%d cleanups=%d, want 3/2 (cleanup before rerun, active run cleanup pending)", runs, cleanups)
	}
	eff.Stop()
	if cleanups != 3 {
		t.Fatalf("Effect.Stop did not run final cleanup: cleanups=%d, want 3", cleanups)
	}
	s.Set(3)
	eng.Close()
	if runs != 3 || cleanups != 3 {
		t.Fatalf("stopped effect re-ran or double-cleaned on Close: runs=%d cleanups=%d, want 3/3", runs, cleanups)
	}
}

func TestOwnerDisposeAttemptsAllCleanupsAfterOnePanics(t *testing.T) {
	show := NewSignal(true)
	blowUp := true
	ran := 0
	eng := NewEngine(func() {
		Show(show, func() {
			OnCleanup(func() { ran += 1 })
			OnCleanup(func() {
				if blowUp {
					blowUp = false
					panic("cleanup-boom")
				}
			})
			OnCleanup(func() { ran += 10 })
		})
	}, 100, 100)
	defer eng.Close()
	eng.Build()

	got := func() (r any) {
		defer func() { r = recover() }()
		show.Set(false)
		return nil
	}()
	if got != "cleanup-boom" {
		t.Fatalf("first panic after full disposal = %v, want cleanup-boom", got)
	}
	if ran != 11 {
		t.Fatalf("sibling cleanups skipped after panic: ran=%d, want 11", ran)
	}

	// Old branch was fully detached; the dynamic container can render and dispose again.
	show.Set(true)
	eng.Scene(100, 100, 1)
	show.Set(false)
	if ran != 22 {
		t.Fatalf("rebuilt branch cleanup after previous panic = %d, want 22", ran)
	}
}
