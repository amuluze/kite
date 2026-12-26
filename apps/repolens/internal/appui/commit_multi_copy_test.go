package appui

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestRepoLensCommitMultiSelectCopyDogfooding(t *testing.T) {
	repoA := makeRepoA(t)
	m := newTestModel(t, nil)
	if err := m.OpenRepoSync(context.Background(), repoA); err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	tr := ui.NewTester(m.MainView(), 1280, 800)
	defer tr.Engine().Close()
	cb := &fakeClipboard{}
	tr.Engine().SetClipboard(cb)

	waitUI(t, tr, func() bool {
		return len(m.CommitsSig.Peek()) >= 2 && tr.HasText(m.CommitsSig.Peek()[1].Subject)
	}, "at least two commit rows rendered")

	commits := m.CommitsSig.Peek()
	subj0, subj1 := commits[0].Subject, commits[1].Subject
	rowPoint := func(subj string) (float64, float64) {
		op, ok := sceneTextOp(tr.Scene(), subj)
		if !ok {
			t.Fatalf("subject text op not found in scene: %q", subj)
		}
		return float64(op.X) + 4, float64(op.Y) - 6
	}
	x0, y0 := rowPoint(subj0)
	x1, y1 := rowPoint(subj1)

	// Plain click selects single commit; SelectedHashesSig syncs to [h0].
	tr.Click(x0, y0)
	tr.Pump()
	if m.SelectedHashSig.Peek() != commits[0].Hash {
		t.Fatalf("plain click primary hash = %q, want %q", m.SelectedHashSig.Peek(), commits[0].Hash)
	}
	if got := m.SelectedHashesSig.Peek(); !slices.Equal(got, []string{commits[0].Hash}) {
		t.Fatalf("SelectedHashesSig after plain click = %v, want [%s]", got, commits[0].Hash)
	}

	// Cmd+Click second commit via TableMulti multi-select bridge.
	tr.ClickWithMods(x1, y1, ui.ModCmd)
	tr.Pump()
	multi := m.SelectedHashesSig.Peek()
	if len(multi) != 2 || !slices.Contains(multi, commits[0].Hash) || !slices.Contains(multi, commits[1].Hash) {
		t.Fatalf("after Cmd+Click SelectedHashesSig = %v, want two hashes {%s, %s}", multi, commits[0].Hash, commits[1].Hash)
	}
	if !slices.Contains(multi, m.SelectedHashSig.Peek()) {
		t.Fatalf("SelectedHashSig %q not in multi selection %v after sync", m.SelectedHashSig.Peek(), multi)
	}

	// Framework Cmd+C on focused inner List uses CopyText full-hash per-line output.
	cb.WriteText("")
	tr.PressWithMods("c", ui.ModCmd)
	wantMultiText := strings.Join(multi, "\n")
	if got := cb.ReadText(); got != wantMultiText {
		t.Fatalf("Cmd+C on TableMulti copied %q, want %q (full hashes joined by newline)", got, wantMultiText)
	}

	// RepoLens button/ContextMenu copy path preserves Toast feedback and multi-count message.
	m.detailTabSig.Set("概览")
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.FindKey("rl-copy-hash") != nil }, "overview copy button mounted")
	m.Toaster().Clear()
	if !tr.ClickKey("rl-copy-hash") {
		t.Fatal("rl-copy-hash not clickable")
	}
	if got := cb.ReadText(); got != wantMultiText {
		t.Fatalf("multi rl-copy-hash clipboard = %q, want %q", got, wantMultiText)
	}
	if m.Toaster().Count() != 1 || !tr.HasText("已复制 2 个提交哈希") {
		t.Fatalf("multi copy toast mismatch: count=%d texts=%v", m.Toaster().Count(), tr.Texts())
	}

	// Plain click collapses back to single selection and single-copy message unchanged.
	tr.Click(x1, y1)
	tr.Pump()
	m.detailTabSig.Set("概览")
	tr.Pump()
	waitUI(t, tr, func() bool { return tr.FindKey("rl-copy-hash") != nil }, "overview copy button remounted")
	m.Toaster().Clear()
	if !tr.ClickKey("rl-copy-hash") {
		t.Fatal("rl-copy-hash not clickable for single")
	}
	if got := cb.ReadText(); got != m.SelectedHashSig.Peek() || strings.Contains(got, "\n") {
		t.Fatalf("single rl-copy-hash clipboard = %q, want single hash %q", got, m.SelectedHashSig.Peek())
	}
	if m.Toaster().Count() != 1 || !tr.HasText("已复制提交哈希") {
		t.Fatalf("single copy toast message changed: count=%d texts=%v", m.Toaster().Count(), tr.Texts())
	}
	assertNoDiagnostics(t, tr)
}
