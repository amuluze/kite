package ui

import "testing"

func TestURLLinkSpanActivationAndOpenerOverride(t *testing.T) {
	var opened []string
	customClicks := 0
	tt := NewTester(func() {
		RichText(
			URLLinkSpan("docs", "https://example.com/docs"),
			Span{Text: "custom", URL: "https://example.com/ignored", OnClick: func() { customClicks++ }},
			URLLinkSpan("noOpener", "https://example.com/plain"),
		).Key("r").Width(400).Height(40).Pad(0)
	}, 440, 80)
	eng := tt.Engine()
	eng.SetURLOpener(func(u string) { opened = append(opened, u) })
	rt := tt.FindKey("r")

	l0 := linkRectForSpan(eng, rt, 0)
	tt.Click(l0.X+l0.W/2, l0.Y+l0.H/2)
	if len(opened) != 1 || opened[0] != "https://example.com/docs" {
		t.Fatalf("URL span opened = %v, want [https://example.com/docs]", opened)
	}

	// OnClick takes precedence over URL on the same span.
	l1 := linkRectForSpan(eng, rt, 1)
	tt.Click(l1.X+l1.W/2, l1.Y+l1.H/2)
	if customClicks != 1 || len(opened) != 1 {
		t.Fatalf("span with both OnClick and URL: custom=%d opened=%v, want 1 and no new URL", customClicks, opened)
	}

	// Unsetting opener leaves URL links clickable without panic and without side effects.
	eng.SetURLOpener(nil)
	l2 := linkRectForSpan(eng, rt, 2)
	tt.Click(l2.X+l2.W/2, l2.Y+l2.H/2)
	if len(opened) != 1 || customClicks != 1 {
		t.Fatalf("nil opener should no-op: opened=%v custom=%d", opened, customClicks)
	}

}
