package display

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestLabel(t *testing.T) {
	name := ui.NewSignal("Name")
	tt := ui.NewTester(func() {
		ui.Column().Pad(12).Width(180).Children(func() {
			Label(name).Key("label")
		})
	}, 220, 80)

	s := tt.Scene()
	op := mustTextOp(t, s, "Name")
	m := ui.DefaultTheme.Metrics
	if op.FontSize != m.FontSizeBody {
		t.Fatalf("Label FontSize = %v, want %v", op.FontSize, m.FontSizeBody)
	}
	if op.Color != ui.DefaultTheme.Text {
		t.Fatalf("Label color = %+v, want theme text", op.Color)
	}
	if op.FontWeight != ui.WeightMedium {
		t.Fatalf("Label weight = %v, want medium", op.FontWeight)
	}
	if len(tt.FindAX(ui.AXRoleStaticText, "Name")) != 1 {
		t.Fatalf("Label AX static text count = %d, want 1", len(tt.FindAX(ui.AXRoleStaticText, "Name")))
	}

	name.Set("Email")
	tt.Scene()
	if !tt.HasText("Email") {
		t.Fatalf("Label did not follow signal change: %v", tt.Texts())
	}
	if tt.HasText("Name") {
		t.Fatalf("Label kept old text after signal change: %v", tt.Texts())
	}
}

func TestBadge(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Gap(6).Width(220).Children(func() {
			Badge("New", BadgeOptions{Key: "neutral"})
			Badge("Pro", BadgeOptions{Tone: BadgeAccent, Key: "accent"})
			Badge("Ok", BadgeOptions{Tone: BadgeSuccess, Key: "success"})
			Badge("Warn", BadgeOptions{Tone: BadgeWarning, Key: "warning"})
			Badge("Err", BadgeOptions{Tone: BadgeError, Key: "error"})
		})
	}, 260, 260)

	s := tt.Scene()
	for _, text := range []string{"New", "Pro", "Ok", "Warn", "Err"} {
		if !tt.HasText(text) {
			t.Fatalf("Badge missing text %q: %v", text, tt.Texts())
		}
	}
	neutral := tt.FindKey("neutral")
	if neutral == nil || neutral.Bounds().W <= 0 || neutral.Bounds().H <= 0 {
		t.Fatalf("neutral badge not laid out: %+v", neutral)
	}
	if !hasFillColorInRect(s, neutral.Bounds(), ui.DefaultTheme.SurfaceAlt) {
		t.Fatalf("neutral badge missing surface-alt fill")
	}
	accent := tt.FindKey("accent")
	if !hasFillColorInRect(s, accent.Bounds(), ui.DefaultTheme.Accent) {
		t.Fatalf("accent badge missing accent fill")
	}
	accentOp := mustTextOp(t, s, "Pro")
	if accentOp.Color != ui.DefaultTheme.OnAccent {
		t.Fatalf("accent badge foreground = %+v, want on-accent", accentOp.Color)
	}
	if accentOp.FontSize != ui.DefaultTheme.Metrics.FontSizeCaption {
		t.Fatalf("badge font size = %v, want caption", accentOp.FontSize)
	}
	if len(tt.FindAX(ui.AXRoleStaticText, "Pro")) != 1 {
		t.Fatalf("badge AX label missing")
	}
	neutralOp := mustTextOp(t, s, "New")
	if neutralOp.Color != ui.DefaultTheme.Text {
		t.Fatalf("neutral badge foreground = %+v, want theme text", neutralOp.Color)
	}

	// Empty label is legal and still occupies a padded box.
	empty := ui.NewTester(func() {
		Badge("", BadgeOptions{Key: "empty"})
	}, 120, 60)
	if n := empty.FindKey("empty"); n == nil || n.Bounds().W <= 0 {
		t.Fatalf("empty badge not laid out: %+v", n)
	}
}

func TestTag(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			Tag("beta", TagOptions{Key: "tag"})
			Tag("v1", TagOptions{Key: "v1", Closable: true, OnClose: func() {}})
		})
	}, 240, 140)

	s := tt.Scene()
	if !tt.HasText("beta") || !tt.HasText("v1") {
		t.Fatalf("Tag labels missing: %v", tt.Texts())
	}
	tag := tt.FindKey("tag")
	if tag == nil || tag.Bounds().H <= 0 {
		t.Fatalf("tag not laid out")
	}
	if !hasFillColorInRect(s, tag.Bounds(), ui.DefaultTheme.SurfaceAlt) {
		t.Fatalf("tag missing surface-alt fill")
	}
	if len(tt.FindAX(ui.AXRoleButton, "Remove beta")) != 0 {
		t.Fatalf("non-closable tag rendered a close button")
	}

	closes := 0
	tt2 := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			Tag("v1", TagOptions{Key: "tag", Closable: true, OnClose: func() { closes++ }})
		})
	}, 240, 100)
	if len(tt2.FindAX(ui.AXRoleButton, "Remove v1")) != 1 {
		t.Fatalf("closable tag missing AX close button")
	}
	closeNode := tt2.FindKey("tag:close")
	if closeNode == nil || closeNode.Bounds().W <= 0 {
		t.Fatalf("close button not found by key")
	}
	if !tt2.ClickKey("tag:close") || closes != 1 {
		t.Fatalf("click close failed: closes=%d", closes)
	}
	if tt2.FocusedKey() != "tag:close" {
		t.Fatalf("close button not focusable by click: %q", tt2.FocusedKey())
	}
	tt2.Press("Enter")
	if closes != 2 {
		t.Fatalf("Enter on close button failed: closes=%d", closes)
	}
	if !tt2.PressAX(ui.AXRoleButton, "Remove v1") || closes != 3 {
		t.Fatalf("AX press on close failed: closes=%d", closes)
	}

	disabledCloses := 0
	tt3 := ui.NewTester(func() {
		Tag("locked", TagOptions{Key: "lock", Closable: true, Disabled: true, OnClose: func() { disabledCloses++ }})
	}, 240, 100)
	tt3.ClickKey("lock:close")
	if disabledCloses != 0 {
		t.Fatalf("disabled tag closed on click: %d", disabledCloses)
	}
	ax := tt3.FindAX(ui.AXRoleButton, "Remove locked")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled close AX = %+v, want disabled entry", ax)
	}
	if tt3.PressAX(ui.AXRoleButton, "Remove locked") || disabledCloses != 0 {
		t.Fatalf("disabled tag closed via AX")
	}
	tt3.Press("Tab")
	if tt3.FocusedKey() != "" {
		t.Fatalf("disabled close button entered focus chain: %q", tt3.FocusedKey())
	}
}

func TestKbd(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Children(func() {
			Kbd("Ctrl", "Shift", "K").Key("kbd")
		})
	}, 240, 80)

	s := tt.Scene()
	for _, key := range []string{"Ctrl", "Shift", "K"} {
		op := mustTextOp(t, s, key)
		if op.Kind != ui.OpTextMono {
			t.Fatalf("Kbd key %q kind = %v, want monospace text", key, op.Kind)
		}
	}
	node := tt.FindKey("kbd")
	if node == nil || node.Bounds().W <= 0 || node.Bounds().H <= 0 {
		t.Fatalf("Kbd not laid out")
	}
	fills := fillsInRect(s, node.Bounds())
	surfaceKeys := 0
	for _, op := range fills {
		if op.Color == ui.DefaultTheme.Surface {
			surfaceKeys++
		}
	}
	if surfaceKeys < 3 {
		t.Fatalf("Kbd surface fills = %d, want >= 3", surfaceKeys)
	}
	strokes := strokesInRect(s, node.Bounds())
	borderKeys := 0
	for _, op := range strokes {
		if op.Color == ui.DefaultTheme.Border {
			borderKeys++
		}
	}
	if borderKeys < 3 {
		t.Fatalf("Kbd border strokes = %d, want >= 3", borderKeys)
	}
	ax := tt.FindAX(ui.AXRoleGroup, "Ctrl+Shift+K")
	if len(ax) != 1 {
		t.Fatalf("Kbd AX group = %+v, want one labeled group", ax)
	}

	empty := ui.NewTester(func() {
		ui.Column().Children(func() { Kbd().Key("empty") })
	}, 120, 50)
	if n := empty.FindKey("empty"); n == nil {
		t.Fatalf("empty Kbd missing")
	}
	if len(empty.Texts()) != 0 {
		t.Fatalf("empty Kbd rendered text: %v", empty.Texts())
	}
}

func TestMarker(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Gap(6).Children(func() {
			Marker("Online", MarkerOptions{Tone: BadgeAccent, Key: "online"})
			Marker("Plain", MarkerOptions{Key: "plain"})
		})
	}, 200, 100)

	s := tt.Scene()
	if !tt.HasText("Online") || !tt.HasText("Plain") {
		t.Fatalf("Marker labels missing: %v", tt.Texts())
	}
	if countTextOp(s, "●") != 2 {
		t.Fatalf("Marker dot count = %d, want 2", countTextOp(s, "●"))
	}
	dotOps := make([]ui.Op, 0)
	for _, op := range textOpsOf(s) {
		if op.Text == "●" {
			dotOps = append(dotOps, op)
		}
	}
	if dotOps[0].Color != ui.DefaultTheme.Accent {
		t.Fatalf("accent marker dot color = %+v, want accent", dotOps[0].Color)
	}
	if dotOps[1].Color != ui.DefaultTheme.Muted {
		t.Fatalf("neutral marker dot color = %+v, want muted", dotOps[1].Color)
	}
	if len(tt.FindAX(ui.AXRoleStaticText, "Online")) != 1 {
		t.Fatalf("Marker AX label missing")
	}

	empty := ui.NewTester(func() {
		Marker("", MarkerOptions{Key: "onlydot"})
	}, 100, 60)
	if n := empty.FindKey("onlydot"); n == nil || n.Bounds().W <= 0 {
		t.Fatalf("marker with empty label not laid out")
	}
}

func TestTypography(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Pad(10).Width(200).Gap(6).Children(func() {
			Typography("Body", TypographyOptions{Variant: TypographyBody, Key: "body"})
			Typography("Caption", TypographyOptions{Variant: TypographyCaption, Key: "caption"})
			Typography("Title", TypographyOptions{Variant: TypographyTitle, Key: "title"})
			Typography("code()", TypographyOptions{Variant: TypographyCode, Key: "code"})
			Typography("Muted", TypographyOptions{Variant: TypographyBody, Muted: true})
			Typography("Centered", TypographyOptions{Variant: TypographyBody, Align: ui.TextCenter, Key: "center"})
		})
	}, 240, 320)

	s := tt.Scene()
	m := ui.DefaultTheme.Metrics
	body := mustTextOp(t, s, "Body")
	if body.FontSize != m.FontSizeBody || body.Color != ui.DefaultTheme.Text || body.FontWeight != ui.WeightRegular {
		t.Fatalf("body typography = %+v", body)
	}
	caption := mustTextOp(t, s, "Caption")
	if caption.FontSize != m.FontSizeCaption || caption.Color != ui.DefaultTheme.Muted {
		t.Fatalf("caption typography = %+v", caption)
	}
	title := mustTextOp(t, s, "Title")
	if title.FontSize != m.FontSizeTitle || title.FontWeight != ui.WeightBold {
		t.Fatalf("title typography = %+v", title)
	}
	code := mustTextOp(t, s, "code()")
	if code.Kind != ui.OpTextMono || code.FontSize != m.FontSizeBody {
		t.Fatalf("code typography = %+v", code)
	}
	muted := mustTextOp(t, s, "Muted")
	if muted.Color != ui.DefaultTheme.Muted {
		t.Fatalf("muted typography color = %+v", muted.Color)
	}
	centerNode := tt.FindKey("center")
	centerOp := mustTextOp(t, s, "Centered")
	if centerNode == nil || centerOp.X <= centerNode.Bounds().X+20 {
		t.Fatalf("centered typography x = %v, bounds = %+v", centerOp.X, centerNode.Bounds())
	}
	if len(tt.FindAX(ui.AXRoleStaticText, "Body")) != 1 {
		t.Fatalf("Typography AX static text missing")
	}

	long := "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu"
	tt2 := ui.NewTester(func() {
		ui.Column().Width(120).Children(func() {
			Typography(long, TypographyOptions{Variant: TypographyBody, MaxLines: 1, Key: "ml"})
		})
	}, 140, 80)
	if !tt2.HasTextContaining("…") {
		t.Fatalf("Typography MaxLines did not truncate: %v", tt2.Texts())
	}
}
