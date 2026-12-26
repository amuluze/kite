package appui

import (
	"context"
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

func TestRepoLensBranchTreeTypeaheadDogfooding(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()

	waitUI(t, tr, func() bool {
		return tr.HasText("feature-a") && tr.HasText("main")
	}, "branch labels rendered in ref tree")

	// Click the visible feature-a row to focus the inner list and select it.
	op, ok := sceneTextOp(tr.Scene(), "feature-a")
	if !ok {
		t.Fatal("feature-a scene text op not found")
	}
	tr.Click(float64(op.X)+4, float64(op.Y)-6)
	tr.Pump()
	if m.treeSelectedSig.Peek() != "local:feature-a" {
		t.Fatalf("after clicking feature-a treeSelectedSig = %q, want local:feature-a", m.treeSelectedSig.Peek())
	}

	tr.SetClock(time.Unix(20000, 0))
	// Fresh multi-character prefix "ma" -> branch "main" (group labels are Chinese).
	tr.PressWithMods("m", 0)
	tr.Advance(50 * time.Millisecond)
	tr.PressWithMods("a", 0)
	if got := m.treeSelectedSig.Peek(); got != "local:main" {
		t.Fatalf("typeahead 'ma' on branch tree treeSelectedSig = %q, want local:main", got)
	}

	// Timeout then 'f' jumps back to feature-a branch via Tree typeahead.
	tr.Advance(700 * time.Millisecond)
	tr.PressWithMods("f", 0)
	if got := m.treeSelectedSig.Peek(); got != "local:feature-a" {
		t.Fatalf("typeahead 'f' after timeout treeSelectedSig = %q, want local:feature-a", got)
	}
}
