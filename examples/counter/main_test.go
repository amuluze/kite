package main

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCounterViewWithTester(t *testing.T) {
	tt := ui.NewTester(counterView(), 480, 520)
	if !tt.HasText("Kite Counter") || !tt.HasText("Extra option is disabled.") {
		t.Fatalf("initial counter view missing expected texts: %v", tt.Texts())
	}

	// Increment twice via keyed button clicks, then Reset.
	if !tt.ClickKey("increment") || !tt.ClickKey("increment") {
		t.Fatal("expected to click keyed increment button")
	}
	if !tt.HasText("2") {
		t.Fatalf("after two increments expected count 2, texts: %v", tt.Texts())
	}
	if !tt.ClickKey("reset") || !tt.HasText("0") {
		t.Fatalf("after reset expected count 0, texts: %v", tt.Texts())
	}

	// Toggle checkbox Show branch via keyboard space on focused checkbox or click key.
	if !tt.ClickKey("option") {
		t.Fatal("expected to click keyed checkbox")
	}
	if !tt.HasText("Extra option is enabled.") || tt.HasText("Extra option is disabled.") {
		t.Fatalf("Show branch did not switch to enabled text: %v", tt.Texts())
	}
	if !tt.ClickKey("option") || !tt.HasText("Extra option is disabled.") {
		t.Fatalf("second Show toggle did not restore disabled text: %v", tt.Texts())
	}
}

func TestCounterTextInputAndSliderWithTester(t *testing.T) {
	tt := ui.NewTester(counterView(), 480, 520)
	nameNode := tt.FindKey("name")
	if nameNode == nil {
		t.Fatal("expected TextInput with key name")
	}
	tt.ClickKey("name")
	tt.Type("Kite!")
	tt.Press("Enter")
	// TextInput submit increments count once; name also updated via signal binding.
	if !tt.HasText("1") {
		t.Fatalf("expected Enter submit on TextInput to increment count, texts: %v", tt.Texts())
	}
}
