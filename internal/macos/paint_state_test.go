//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestPaintStateDedupesAndRestores(t *testing.T) {
	b := newNativeBitmap(t, 64, 64)
	defer b.release()

	ps := &paintState{}
	c1 := ui.Color{R: 1, G: 0, B: 0, A: 1}
	c2 := ui.Color{R: 0, G: 1, B: 0, A: 1}
	c3 := ui.Color{R: 0, G: 0, B: 1, A: 1}

	// First set emits once; identical consecutive sets are skipped.
	for range 10 {
		ps.setFill(b.ctx, c1)
	}
	if ps.fillCalls != 1 {
		t.Fatalf("expected 1 fill setter call for 10 identical sets, got %d", ps.fillCalls)
	}

	// Save c1, set c2, restore -> context and tracker must both hold c1 again so setting c1 is skipped.
	ps.save(b.ctx)
	ps.setFill(b.ctx, c2)
	if ps.fillCalls != 2 {
		t.Fatalf("expected fill call for c2, got %d", ps.fillCalls)
	}
	ps.restore(b.ctx)
	ps.setFill(b.ctx, c1)
	if ps.fillCalls != 2 {
		t.Fatalf("expected no extra fill call after restoring c1, got %d", ps.fillCalls)
	}

	// Without save/restore, setting c3 does emit.
	ps.setFill(b.ctx, c3)
	if ps.fillCalls != 3 {
		t.Fatalf("expected new fill call for c3, got %d", ps.fillCalls)
	}

	// Stroke and line width dedupe independently.
	ps.setStroke(b.ctx, c1)
	ps.setStroke(b.ctx, c1)
	if ps.strokeCalls != 1 {
		t.Fatalf("expected 1 stroke call, got %d", ps.strokeCalls)
	}
	ps.setLineWidth(b.ctx, 2)
	ps.setLineWidth(b.ctx, 2)
	if ps.widthCalls != 1 {
		t.Fatalf("expected 1 line width call, got %d", ps.widthCalls)
	}
}
