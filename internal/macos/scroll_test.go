//go:build darwin && !ios

package macos

import (
	"math"
	"testing"
)

func TestNormalizeScrollDelta(t *testing.T) {
	tests := []struct {
		name    string
		dy      float64
		precise bool
		want    float64
	}{
		{name: "precise positive becomes later", dy: 12, precise: true, want: -12},
		{name: "precise negative becomes earlier", dy: -7.5, precise: true, want: 7.5},
		{name: "nonprecise line expands and reverses", dy: 3, precise: false, want: -96},
		{name: "nonprecise negative expands and reverses", dy: -2, precise: false, want: 64},
		{name: "zero stays zero", dy: 0, precise: false, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeScrollDelta(tc.dy, tc.precise); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("normalizeScrollDelta(%v, %v) = %v, want %v", tc.dy, tc.precise, got, tc.want)
			}
		})
	}
}
