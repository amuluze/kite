package ui

import (
	"fmt"
	"slices"
	"testing"
)

func TestEnsureBuiltRootViewPanicRollbackAndRetry(t *testing.T) {
	s := NewSignal(0)
	builds := 0
	cleanupsRun := 0
	eng := NewEngine(func() {
		builds++
		if builds == 1 {
			Text(func() string { return fmt.Sprintf("partial-%d", s.Get()) })
			OnCleanup(func() { cleanupsRun++ })
			panic("boom")
		}
		Text(func() string { return fmt.Sprintf("ready-%d", s.Get()) })
	}, 200, 100)

	before := eng.Diagnostics()

	func() {
		defer func() {
			if r := recover(); r != "boom" {
				t.Fatalf("recovered %v, want \"boom\"", r)
			}
		}()
		eng.Build()
	}()

	if builds != 1 {
		t.Fatalf("builds after panic = %d, want 1", builds)
	}
	if eng.built {
		t.Fatal("engine marked built after root view panic")
	}
	if len(eng.root.children) != 0 {
		t.Fatalf("partial root children survived panic: %d", len(eng.root.children))
	}
	if cleanupsRun != 1 {
		t.Fatalf("cleanup callbacks run = %d, want 1", cleanupsRun)
	}
	if afterPanic := eng.Diagnostics(); afterPanic != before {
		t.Fatalf("diagnostics after panic = %+v, want baseline %+v", afterPanic, before)
	}

	// A signal write between failed and retried build must not hit leaked scopes.
	s.Set(1)
	if afterPanic := eng.Diagnostics(); afterPanic != before {
		t.Fatalf("leaked subscription reacted to signal: %+v vs %+v", afterPanic, before)
	}

	eng.Build()
	if !eng.built || builds != 2 {
		t.Fatalf("retry state: built=%v builds=%d", eng.built, builds)
	}
	postRetry := eng.Diagnostics()
	assertSceneTextsContain(t, eng.Scene(200, 100, 1), "ready-1")

	s.Set(2)
	assertSceneTextsContain(t, eng.Scene(200, 100, 1), "ready-2")
	if afterSet := eng.Diagnostics(); afterSet != postRetry {
		t.Fatalf("diagnostics changed after signal set: %+v vs %+v", afterSet, postRetry)
	}
	if cleanupsRun != 1 {
		t.Fatalf("first attempt cleanup ran again: %d", cleanupsRun)
	}
}

func assertSceneTextsContain(t *testing.T, scene Scene, want string) {
	t.Helper()
	var texts []string
	for _, op := range scene.Ops {
		if op.Kind == OpText {
			texts = append(texts, op.Text)
		}
	}
	if !slices.Contains(texts, want) {
		t.Fatalf("scene texts %v do not contain %q", texts, want)
	}
}
