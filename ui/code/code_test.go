package code

import (
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestComputeDiffAndCodeDiff(t *testing.T) {
	lines := ComputeDiff("a\nb\nc", "a\nc\nd")
	if len(lines) == 0 {
		t.Fatal("diff returned no lines")
	}
	var rendered strings.Builder
	for _, line := range lines {
		rendered.WriteString(line.Text)
		rendered.WriteString("|")
	}
	if !strings.Contains(rendered.String(), "b") || !strings.Contains(rendered.String(), "d") {
		t.Fatalf("diff missing changed lines: %s", rendered.String())
	}
	var del, ins bool
	for _, line := range lines {
		if line.Kind == DiffDelete && line.Text == "b" && line.OldLine == 2 && line.NewLine == 0 {
			del = true
		}
		if line.Kind == DiffInsert && line.Text == "d" && line.NewLine == 3 && line.OldLine == 0 {
			ins = true
		}
	}
	if !del || !ins {
		t.Fatalf("diff classification wrong: %+v", lines)
	}
	if got := ComputeDiff("", ""); len(got) != 0 {
		t.Fatalf("empty diff = %+v", got)
	}

	tt := ui.NewTester(func() {
		CodeDiff("alpha\nold", "alpha\nnew", DiffOptions{Height: 240})
	}, 460, 300)
	if !tt.HasText("No differences") && !tt.HasText("alpha") {
		t.Fatalf("diff view missing text: %v", tt.Texts())
	}
	tt.Engine().Close()

	empty := ui.NewTester(func() {
		CodeDiff("", "", DiffOptions{Height: 200})
	}, 420, 260)
	if !empty.HasText("No differences") {
		t.Fatalf("empty diff view missing message: %v", empty.Texts())
	}
	empty.Engine().Close()
}

func TestMergeTextAndCodeMergeAccept(t *testing.T) {
	clean := MergeText("a\nb\nc", "a\nB\nc", "a\nb\nC")
	if len(clean.Conflicts) != 0 {
		t.Fatalf("non-overlapping merge reported conflicts: %+v", clean.Conflicts)
	}
	if !strings.Contains(clean.Text, "B") || !strings.Contains(clean.Text, "C") {
		t.Fatalf("clean merge lost changes: %q", clean.Text)
	}
	conflict := MergeText("a\nbase\nc", "a\nours\nc", "a\ntheirs\nc")
	if len(conflict.Conflicts) != 1 {
		t.Fatalf("conflict count = %d, want 1", len(conflict.Conflicts))
	}
	if !strings.Contains(conflict.Text, "<<<<<<< current") || !strings.Contains(conflict.Text, ">>>>>>> incoming") {
		t.Fatalf("conflict markers missing: %q", conflict.Text)
	}
	same := MergeText("a\nb", "a\nx", "a\nx")
	if len(same.Conflicts) != 0 || same.Text != "a\nx" {
		t.Fatalf("identical sides merge: %+v", same)
	}

	var accepts []string
	tt := ui.NewTester(func() {
		CodeMerge("a\nbase\nc", "a\nours\nc", "a\ntheirs\nc", MergeOptions{
			Height:   320,
			OnAccept: func(conflict int, choice MergeChoice) { accepts = append(accepts, choiceName(conflict, choice)) },
		})
	}, 520, 380)
	if !tt.HasText("<<<<<<< current") && !tt.HasText("ours") {
		t.Fatalf("merge view missing conflict rows: %v", tt.Texts())
	}
	if !tt.ClickKey("kite-code-merge-0-incoming") {
		t.Fatal("merge accept button missing")
	}
	if len(accepts) != 1 || accepts[0] != "0:incoming" {
		t.Fatalf("merge accept callback = %v", accepts)
	}
	tt.Engine().Close()

	empty := ui.NewTester(func() {
		CodeMerge("", "", "", MergeOptions{Height: 180})
	}, 360, 240)
	if !empty.HasText("No differences") {
		t.Fatalf("empty merge view text: %v", empty.Texts())
	}
	empty.Engine().Close()
}

func choiceName(conflict int, choice MergeChoice) string {
	switch choice {
	case MergeCurrent:
		return itoa(conflict) + ":current"
	case MergeIncoming:
		return itoa(conflict) + ":incoming"
	case MergeBoth:
		return itoa(conflict) + ":both"
	}
	return itoa(conflict) + ":unknown"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestCodeEditorEditingReadOnlyAndDisabled(t *testing.T) {
	sig := ui.NewSignal("line one\nly two")
	tt := ui.NewTester(func() {
		CodeEditor(sig, EditorOptions{Height: 240, Label: "Editor"})
	}, 460, 320)
	if !tt.HasText("1") || !tt.HasText("2") || !tt.HasText("line one") && !tt.HasText("ly two") {
		t.Fatalf("editor content missing: %v", tt.Texts())
	}
	ax := tt.FindAX(ui.AXRoleTextArea, "Editor")
	if len(ax) == 0 {
		t.Fatalf("editor text area missing: %+v", tt.Engine().AccessibilitySnapshot())
	}
	eng := tt.Engine()
	if !eng.AccessibilityNodeAction(ax[0].Target(), "focus") {
		t.Fatal("could not focus code editor")
	}
	tt.PressWithMods("a", ui.ModCmd)
	tt.Type("Z")
	if !strings.Contains(sig.Peek(), "Z") {
		t.Fatalf("editor typing did not update signal: %q", sig.Peek())
	}
	tt.Engine().Close()

	roSig := ui.NewSignal("keep")
	tt = ui.NewTester(func() {
		CodeEditor(roSig, EditorOptions{Height: 200, Label: "Read-only", ReadOnly: true})
	}, 420, 280)
	ax = tt.FindAX(ui.AXRoleTextArea, "Read-only")
	if len(ax) == 0 {
		t.Fatal("read-only editor text area missing")
	}
	eng = tt.Engine()
	eng.AccessibilityNodeAction(ax[0].Target(), "focus")
	tt.Type("x")
	tt.Press("Backspace")
	if roSig.Peek() != "keep" {
		t.Fatalf("read-only editor changed value: %q", roSig.Peek())
	}
	if eng.AccessibilityNodeAction(ax[0].Target(), "setValue", "changed") {
		t.Fatal("read-only editor accepted AX setValue")
	}
	tt.Engine().Close()

	disSig := ui.NewSignal("locked")
	tt = ui.NewTester(func() {
		CodeEditor(disSig, EditorOptions{Height: 200, Label: "Disabled", Disabled: true})
	}, 420, 280)
	ax = tt.FindAX(ui.AXRoleTextArea, "Disabled")
	if len(ax) != 0 && ax[0].Enabled {
		t.Fatal("disabled editor exposed enabled text area")
	}
	tt.Engine().Close()
}
