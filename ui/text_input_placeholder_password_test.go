package ui

import (
	"slices"
	"testing"
)

func sceneHasTextWithColor(scene Scene, text string, c Color) bool {
	for _, op := range scene.Ops {
		if op.Kind == OpText && op.Text == text && op.Color == c {
			return true
		}
	}
	return false
}

func TestTextInputPlaceholder(t *testing.T) {
	text := NewSignal("")
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("in").Placeholder("Search…").Width(180).Height(36)
		})
	}, 240, 80)
	in := tt.FindKey("in")
	muted := in.resolvedTheme().Muted
	if !sceneHasTextWithColor(tt.Scene(), "Search…", muted) {
		t.Fatalf("empty input did not paint Muted placeholder: %v", tt.Texts())
	}
	tt.ClickKey("in")
	tt.Type("kite")
	if got := tt.Texts(); sceneHasTextWithColor(tt.Scene(), "Search…", muted) || !slices.Contains(got, "kite") {
		t.Fatalf("placeholder state after typing: texts=%v", got)
	}
	text.Set("")
	if !sceneHasTextWithColor(tt.Scene(), "Search…", muted) {
		t.Fatal("placeholder did not return after external empty Set")
	}
}

func TestTextInputPasswordMaskingHitTestAndClipboard(t *testing.T) {
	secret := "界界界界界界"
	text := NewSignal(secret)
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			TextInput(text).Key("pw").Password().Width(180).Height(36)
		})
	}, 240, 80)
	clip := &memoryClipboard{text: "keep"}
	tt.Engine().SetClipboard(clip)
	pw := tt.FindKey("pw")
	mask6 := "••••••"
	if !sceneHasTextWithColor(tt.Scene(), mask6, pw.resolvedTheme().Text) {
		t.Fatalf("password scene did not draw bullets: %v", tt.Texts())
	}

	// Click positioning uses bullet advances, not the underlying CJK widths.
	cr := pw.contentRect()
	bulletW := tt.e.measureText("•", pw.st.FontSize, pw.st.FontWeight).Width
	tt.Click(cr.X+bulletW*2.8, cr.Y+cr.H/2)
	if pw.caret != 3 {
		t.Fatalf("password click caret = %d, want 3 (masked advances)", pw.caret)
	}
	assertCaretInViewport(t, tt.Engine(), pw)

	// Copy and cut cannot leak a password to the clipboard; paste is allowed.
	tt.PressWithMods("a", ModCmd)
	tt.PressWithMods("c", ModCmd)
	if clip.text != "keep" {
		t.Fatalf("password copy changed clipboard to %q", clip.text)
	}
	tt.PressWithMods("x", ModCmd)
	if text.Peek() != secret || clip.text != "keep" {
		t.Fatalf("password cut changed text/clipboard: %q / %q", text.Peek(), clip.text)
	}
	clip.text = "ok"
	tt.PressWithMods("v", ModCmd)
	if text.Peek() != "ok" || !sceneHasTextWithColor(tt.Scene(), "••", pw.resolvedTheme().Text) {
		t.Fatalf("password paste failed: text=%q scene=%v", text.Peek(), tt.Texts())
	}

	// IME preedit is masked too and never leaks raw characters in the scene.
	tt.Engine().SetMarkedText("秘密")
	scene := tt.Scene()
	for _, op := range scene.Ops {
		if op.Kind == OpText && op.Text == "秘密" {
			t.Fatal("password preedit leaked raw characters into scene")
		}
	}
	if !sceneHasTextWithColor(scene, "••••", pw.resolvedTheme().Text) {
		t.Fatalf("masked preedit missing in scene: %v", scene.Ops)
	}
	if r, ok := tt.Engine().FocusedCaretRect(); !ok || r.X < cr.X-1e-6 || r.X > cr.X+cr.W+1e-6 {
		t.Fatalf("masked preedit caret rect outside viewport: %+v ok=%v", r, ok)
	}
	tt.Engine().UnmarkText()
	if text.Peek() != "ok" {
		t.Fatalf("UnmarkText changed password value: %q", text.Peek())
	}

	// Toggling masking off reveals the value again.
	pw.Password(false)
	if !sceneHasTextWithColor(tt.Scene(), "ok", pw.resolvedTheme().Text) {
		t.Fatalf("Password(false) did not reveal text: %v", tt.Texts())
	}
	pw.Password()
	if !sceneHasTextWithColor(tt.Scene(), "••", pw.resolvedTheme().Text) {
		t.Fatal("Password() zero-argument re-enable failed")
	}
}
