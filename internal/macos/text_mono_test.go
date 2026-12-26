//go:build darwin && !ios

package macos

import (
	"math"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestTextMeasurerMeasureMonospace(t *testing.T) {
	load()
	m := TextMeasurer{}
	const size = 14.0

	iOne := m.MeasureMonospace("i", size, ui.WeightRegular)
	wOne := m.MeasureMonospace("W", size, ui.WeightRegular)
	if iOne.Width <= 0 || wOne.Width <= 0 {
		t.Fatalf("single glyph monospace advances = %v/%v, want > 0", iOne.Width, wOne.Width)
	}
	if math.Abs(iOne.Width-wOne.Width) > 1e-9 {
		t.Fatalf("monospace single advances differ: i=%v W=%v", iOne.Width, wOne.Width)
	}

	iiii := m.MeasureMonospace("iiii", size, ui.WeightRegular)
	wwww := m.MeasureMonospace("WWWW", size, ui.WeightRegular)
	if math.Abs(iiii.Width-wwww.Width) > 1e-9 {
		t.Fatalf("MeasureMonospace widths differ: iiii=%v WWWW=%v", iiii.Width, wwww.Width)
	}
	if want := 4 * iOne.Width; math.Abs(iiii.Width-want) > 1e-6 {
		t.Fatalf("MeasureMonospace(\"iiii\") = %v, want 4*single = %v", iiii.Width, want)
	}
	if iiii.Ascent <= 0 || iiii.Descent <= 0 {
		t.Fatalf("MeasureMonospace ascent/descent = %v/%v, want > 0", iiii.Ascent, iiii.Descent)
	}

	propI := m.Measure("iiii", size, ui.WeightRegular)
	propW := m.Measure("WWWW", size, ui.WeightRegular)
	if math.Abs(propI.Width-propW.Width) < 0.5 {
		t.Fatalf("proportional widths for iiii and WWWW did not differ: %v vs %v", propI.Width, propW.Width)
	}
	if math.Abs(iiii.Width-propI.Width) < 0.5 {
		t.Fatalf("monospace and proportional widths for iiii did not differ: %v vs %v", iiii.Width, propI.Width)
	}
}
