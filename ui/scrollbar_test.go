package ui

import (
	"math"
	"testing"
)

func TestVerticalOverlayScrollbarPaintAndThumbDrag(t *testing.T) {
	clicks := 0
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("s").Width(120).Height(100).Align(AlignStretch).Children(func() {
				Column().Key("row").Height(300).OnClick(func() { clicks++ })
			})
		})
	}, 200, 160)
	s := tt.FindKey("s")
	th := s.resolvedTheme()
	g, ok := scrollbarGeometryFor(s, Vertical)
	if !ok {
		t.Fatal("overflowing vertical Scroll has no scrollbar geometry")
	}
	wantThumbH := 100.0 * 100.0 / 300.0
	if math.Abs(g.thumb.H-wantThumbH) > 1e-6 || g.track.X != 110 {
		t.Fatalf("vertical thumb/track geometry = %+v / %+v", g.thumb, g.track)
	}
	if _, okH := scrollbarGeometryFor(s, Horizontal); okH {
		t.Fatal("vertical Scroll reported horizontal scrollbar")
	}

	scene := tt.Scene()
	lastUnclip := -1
	thumbIdx := -1
	hasTrack := false
	for i, op := range scene.Ops {
		if op.Kind == OpUnclip {
			lastUnclip = i
		}
		if op.Kind == OpRect && op.Rect == g.thumb && op.Color == th.Muted.WithAlpha(0.36) {
			thumbIdx = i
		}
		if op.Kind == OpRect && op.Rect == g.track && op.Color == th.Muted.WithAlpha(0.08) {
			hasTrack = true
		}
	}
	if thumbIdx <= lastUnclip || lastUnclip < 0 || !hasTrack {
		t.Fatalf("scrollbar not painted above content: thumbIdx=%d lastUnclip=%d track=%v", thumbIdx, lastUnclip, hasTrack)
	}

	// Dragging the thumb updates scroll proportionally without clicking content.
	startX := g.thumb.X + g.thumb.W/2
	startY := g.thumb.Y + g.thumb.H/2
	tt.e.HandleMouseDown(startX, startY, 0)
	if tt.e.scrollDrag != s {
		t.Fatal("pressing scrollbar thumb did not start scrollbar drag")
	}
	activeScene := tt.Scene()
	activeColorFound := false
	for _, op := range activeScene.Ops {
		if op.Kind == OpRect && op.Rect == g.thumb && op.Color == th.Muted.WithAlpha(0.62) {
			activeColorFound = true
		}
	}
	if !activeColorFound {
		t.Fatal("pressed scrollbar thumb did not switch to active color")
	}
	tt.e.HandleMouseMove(startX, startY+20)
	tt.Scene()
	travel := g.track.H - g.thumb.H
	wantOffset := 20 / travel * g.maxOffset
	if math.Abs(s.ScrollOffset()-wantOffset) > 1e-6 {
		t.Fatalf("drag scroll offset = %v, want %v", s.ScrollOffset(), wantOffset)
	}
	if clicks != 0 {
		t.Fatalf("scrollbar drag clicked underlying row %d times", clicks)
	}
	tt.e.HandleMouseUp(startX, startY+20, 0)
	if tt.e.scrollDrag != nil {
		t.Fatal("scrollbar drag not cleared on mouse up")
	}
	// Moving after release does not continue scrolling.
	afterUp := s.ScrollOffset()
	tt.e.HandleMouseMove(startX, startY+60)
	tt.Scene()
	if s.ScrollOffset() != afterUp {
		t.Fatal("scrollbar moved after mouse release")
	}

	// Clicking on the track below the thumb jumps toward that position and
	// still does not activate an underlying clickable child.
	s.ScrollTo(0)
	tt.Scene()
	tt.e.HandleMouseDown(g.track.X+5, g.track.Y+g.track.H-2, 0)
	tt.Scene()
	if s.ScrollOffset() <= wantOffset {
		t.Fatalf("track jump did not advance scroll: got %v", s.ScrollOffset())
	}
	tt.e.HandleMouseUp(g.track.X+5, g.track.Y+g.track.H-2, 0)
	if clicks != 0 {
		t.Fatalf("track click triggered underlying row %d times", clicks)
	}
}

func TestScrollbarsOverflowVisibilityThemeAndHorizontalDrag(t *testing.T) {
	t.Run("non-overflow hides bars", func(t *testing.T) {
		tt := NewTester(func() {
			Column().Fill().Children(func() {
				Scroll().Key("s").Width(100).Height(100).Children(func() {
					Column().Height(30)
				})
			})
		}, 160, 140)
		s := tt.FindKey("s")
		if _, ok := scrollbarGeometryFor(s, Vertical); ok {
			t.Fatal("non-overflowing vertical Scroll has scrollbar")
		}
		thumbColor := s.resolvedTheme().Muted.WithAlpha(0.36)
		for _, op := range tt.Scene().Ops {
			if op.Kind == OpRect && op.Color == thumbColor {
				t.Fatalf("found unexpected scrollbar thumb op: %+v", op)
			}
		}
	})

	t.Run("theme updates bar colors", func(t *testing.T) {
		tt := NewTester(func() {
			Column().Fill().Children(func() {
				Scroll().Key("s").Width(100).Height(80).Children(func() {
					Column().Height(200)
				})
			})
		}, 160, 120)
		th2 := DefaultTheme
		th2.Muted = RGB(90, 120, 200)
		tt.Engine().SetTheme(th2)
		s := tt.FindKey("s")
		g, _ := scrollbarGeometryFor(s, Vertical)
		found := false
		for _, op := range tt.Scene().Ops {
			if op.Kind == OpRect && op.Rect == g.thumb && op.Color == th2.Muted.WithAlpha(0.36) {
				found = true
			}
		}
		if !found {
			t.Fatal("scrollbar thumb did not follow runtime theme Muted token")
		}
	})

	t.Run("horizontal thumb drag", func(t *testing.T) {
		tt := NewTester(func() {
			Column().Fill().Children(func() {
				HorizontalScroll().Key("h").Width(120).Height(50).Children(func() {
					Column().Width(360).Height(40)
				})
			})
		}, 200, 100)
		h := tt.FindKey("h")
		g, ok := scrollbarGeometryFor(h, Horizontal)
		if !ok || math.Abs(g.thumb.W-40) > 1e-6 {
			t.Fatalf("horizontal scrollbar geometry = %+v ok=%v, want thumb width 40", g, ok)
		}
		cx, cy := g.thumb.X+g.thumb.W/2, g.thumb.Y+g.thumb.H/2
		tt.e.HandleMouseDown(cx, cy, 0)
		tt.e.HandleMouseMove(cx+20, cy)
		tt.Scene()
		// travel = 120 - 40 = 80, max = 240 -> +20 thumb points gives +60 scroll.
		if math.Abs(h.ScrollXOffset()-60) > 1e-6 || math.Abs(h.ScrollOffset()) > 1e-6 {
			t.Fatalf("horizontal thumb drag offsets = X:%v Y:%v, want 60/0", h.ScrollXOffset(), h.ScrollOffset())
		}
		tt.e.HandleMouseUp(cx+20, cy, 0)
	})
}

func TestScrollbarDragCancelledWhenDisabled(t *testing.T) {
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Scroll().Key("s").Width(100).Height(100).Children(func() {
				Column().Height(300)
			})
		})
	}, 160, 140)
	s := tt.FindKey("s")
	g, _ := scrollbarGeometryFor(s, Vertical)
	x, y := g.thumb.X+g.thumb.W/2, g.thumb.Y+g.thumb.H/2
	tt.e.HandleMouseDown(x, y, 0)
	tt.e.HandleMouseMove(x, y+30)
	tt.Scene()
	s.Disabled(true)
	offsetAtDisable := s.ScrollOffset()
	if tt.e.scrollDrag != nil {
		t.Fatal("disabling Scroll did not clear active scrollbar drag")
	}
	tt.e.HandleMouseMove(x, y+80)
	tt.Scene()
	if s.ScrollOffset() != offsetAtDisable {
		t.Fatalf("disabled scrollbar continued moving: %v -> %v", offsetAtDisable, s.ScrollOffset())
	}
	tt.e.HandleMouseUp(x, y+80, 0)
}
