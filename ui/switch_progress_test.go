package ui

import (
	"math"
	"testing"
)

func findTrackRect(scene Scene) (Rect, Color, bool) {
	for _, op := range scene.Ops {
		if op.Kind == OpRect && op.Rect.W == 38 && op.Rect.H == 22 {
			return op.Rect, op.Color, true
		}
	}
	return Rect{}, Color{}, false
}

func TestSwitchMouseKeyboardFocusBindingAndDisabled(t *testing.T) {
	v := NewSignal(false)
	dis := NewSignal(false)
	tt := NewTester(func() {
		Column().Fill().Pad(20).Gap(12).Children(func() {
			Switch(v, "Wi-Fi").Key("sw")
			Switch(dis, "Locked").Key("locked").Disabled(true)
			Button("Next").Key("btn")
		})
	}, 300, 200)
	sw := tt.FindKey("sw")
	locked := tt.FindKey("locked")
	_, trackCol, ok := findTrackRect(tt.Scene())
	if !ok || trackCol != DefaultTheme.Field {
		t.Fatalf("initial switch track color = %v ok=%v, want Field", trackCol, ok)
	}
	cr := sw.contentRect()
	tt.Click(cr.X+38+12, cr.Y+cr.H/2)
	if !v.Peek() || !sw.checkedFlag || tt.FocusedKey() != "sw" {
		t.Fatalf("switch label click: value=%v flag=%v focus=%q", v.Peek(), sw.checkedFlag, tt.FocusedKey())
	}
	tt.Move(2, 2) // clear hover for exact Accent color assertion
	if _, col, ok := findTrackRect(tt.Scene()); !ok || col != DefaultTheme.Accent {
		t.Fatalf("on switch track color = %v, want Accent", col)
	}

	tt.Press(" ")
	if v.Peek() {
		t.Fatal("Space did not toggle switch off")
	}
	tt.e.HandleKey(KeyEvent{Key: " ", Repeat: true})
	if v.Peek() {
		t.Fatal("repeated Space toggled switch")
	}

	tt.Press("Tab")
	if tt.FocusedKey() != "btn" {
		t.Fatalf("Tab after Switch focused %q, want btn (disabled switch skipped)", tt.FocusedKey())
	}
	lcr := locked.contentRect()
	tt.Click(lcr.X+5, lcr.Y+lcr.H/2)
	if dis.Peek() {
		t.Fatal("disabled Switch toggled on click")
	}

	v.Set(true)
	if !sw.checkedFlag {
		t.Fatal("external signal update did not sync Switch")
	}
}

func TestSwitchNaturalSizeAndThemeColors(t *testing.T) {
	v := NewSignal(true)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Switch(v).Key("plain")
			Switch(NewSignal(false), "Label").Key("labeled")
		})
	}, 260, 120)
	plain, labeled := tt.FindKey("plain"), tt.FindKey("labeled")
	if plain.Bounds().W != 38 || labeled.Bounds().W <= plain.Bounds().W {
		t.Fatalf("switch natural widths plain=%v labeled=%v", plain.Bounds().W, labeled.Bounds().W)
	}

	th := DefaultTheme
	th.Accent = RGB(12, 180, 120)
	tt.Engine().SetTheme(th)
	tt.Move(1, 1) // outside switches so hover does not override Accent
	_, col, ok := findTrackRect(tt.Scene())
	if !ok || col != th.Accent {
		t.Fatalf("themed switch track color = %v, want %v", col, th.Accent)
	}
}

func TestProgressBindingClampPaintAndNonInteractive(t *testing.T) {
	v := NewSignal(0.25)
	tt := NewTester(func() {
		Column().Fill().Pad(10).Children(func() {
			Progress(v, 0, 1).Key("p").Width(200)
			Button("After").Key("btn")
		})
	}, 260, 100)
	p := tt.FindKey("p")
	cr := p.contentRect()
	assertProgress := func(wantTrack, wantFill Color, wantFillW float64, fillExists bool) {
		t.Helper()
		scene := tt.Scene()
		trackFound, fillFound := false, false
		for _, op := range scene.Ops {
			if op.Kind != OpRect {
				continue
			}
			if op.Rect == cr && op.Color == wantTrack {
				trackFound = true
			}
			if fillExists && math.Abs(op.Rect.W-wantFillW) < 1e-6 && op.Rect.H == cr.H && op.Color == wantFill {
				fillFound = true
			}
		}
		if !trackFound || fillFound != fillExists {
			t.Fatalf("progress track/fill state track=%v fill=%v (want fillExists=%v, wantW=%v)", trackFound, fillFound, fillExists, wantFillW)
		}
	}

	th := DefaultTheme
	assertProgress(th.Track, th.Accent, 50, true)
	v.Set(0.5)
	assertProgress(th.Track, th.Accent, 100, true)
	v.Set(3)
	if p.progressVal != 1 {
		t.Fatalf("progress value did not clamp to max: %v", p.progressVal)
	}
	assertProgress(th.Track, th.Accent, 200, true)
	v.Set(-2)
	assertProgress(th.Track, th.Accent, 0, false)

	tt.Press("Tab")
	if tt.FocusedKey() != "btn" {
		t.Fatalf("Tab focused %q, want btn (Progress must not be focusable)", tt.FocusedKey())
	}

	v.Set(0.5)
	p.Disabled(true)
	ops := tt.Scene().Ops
	mutedFill := false
	for _, op := range ops {
		if op.Kind == OpRect && op.Rect.W == 100 && op.Color == th.Muted {
			mutedFill = true
		}
	}
	if !mutedFill {
		t.Fatal("disabled Progress did not draw Muted fill")
	}
}

func TestProgressSwappedAndDegenerateRange(t *testing.T) {
	p := Progress(15, 20, 10)
	if p.progressMin != 10 || p.progressMax != 20 || p.progressVal != 15 {
		t.Fatalf("swapped Progress bounds = %v/%v val=%v, want 10/20 val=15", p.progressMin, p.progressMax, p.progressVal)
	}
	tt := NewTester(func() {
		Column().Fill().Children(func() {
			Progress(5, 5, 5).Width(100).Height(10)
		})
	}, 120, 60)
	for _, op := range tt.Scene().Ops {
		if op.Kind == OpRect && op.Color == DefaultTheme.Accent {
			t.Fatalf("zero-range progress should not draw fill: %+v", op)
		}
	}
}
