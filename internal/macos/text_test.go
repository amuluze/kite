//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestTextStringAcceptsAttributedString(t *testing.T) {
	load()
	if got := textString(0); got != "" {
		t.Fatalf("textString(nil) = %q, want empty", got)
	}
	plain := nsString("Kite")
	defer release(plain)
	if got := textString(plain); got != "Kite" {
		t.Fatalf("textString(NSString) = %q, want Kite", got)
	}
	attr := send(send(class("NSAttributedString"), "alloc"), "initWithString:", uintptr(plain))
	defer release(attr)
	if got := textString(attr); got != "Kite" {
		t.Fatalf("textString(NSAttributedString) = %q, want Kite", got)
	}
}

func TestTextMeasurerCoreText(t *testing.T) {
	load()
	m := TextMeasurer{}.Measure("Kite", 14, ui.WeightRegular)
	if m.Width <= 0 {
		t.Fatalf("width = %v, want > 0", m.Width)
	}
	if m.Ascent <= 0 || m.Descent <= 0 {
		t.Fatalf("ascent/descent = %v/%v, want > 0", m.Ascent, m.Descent)
	}
	bold := TextMeasurer{}.Measure("Kite", 14, ui.WeightBold)
	if bold.Width < m.Width {
		t.Fatalf("bold width %v < regular %v", bold.Width, m.Width)
	}
	cjk := TextMeasurer{}.Measure("风筝", 14, ui.WeightRegular)
	if cjk.Width <= 0 {
		t.Fatalf("CJK width = %v, want > 0", cjk.Width)
	}
}
