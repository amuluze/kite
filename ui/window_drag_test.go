package ui

import "testing"

func TestWindowDragSurfaceHitRules(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Row().Key("hdr").WindowDrag().Width(300).Height(40).Pad(0).Children(func() {
				Text("Custom Header").Key("lbl")
				Spacer()
				Button("Close").Key("btn")
			})
			Scroll().Key("sc").Width(200).Height(50).Children(func() {
				Column().WindowDrag().Height(150).Children(func() {
					Text("Scrollable drag region").FontSize(14)
				})
			})
		})
	}, 360, 200)
	eng := tt.Engine()
	tt.Scene()

	hdr := tt.FindKey("hdr")
	hb := hdr.Bounds()
	lb := tt.FindKey("lbl").Bounds()
	bb := tt.FindKey("btn").Bounds()

	// Pick explicit background point between label right and button left:
	bgX := (lb.X + lb.W + bb.X) / 2
	if !eng.WindowDragAt(bgX, hb.Y+hb.H/2) {
		t.Fatal("header background should start window drag")
	}
	// Clicking label text inside header also drags window (non-interactive child falls through).
	if !eng.WindowDragAt(lb.X+lb.W/2, lb.Y+lb.H/2) {
		t.Fatal("label text inside WindowDrag header should also drag window")
	}
	// Button inside header overrides drag -> normal click works.
	if eng.WindowDragAt(bb.X+bb.W/2, bb.Y+bb.H/2) {
		t.Fatal("interactive Button inside WindowDrag header must not start window drag")
	}
	// Outside header -> false.
	if eng.WindowDragAt(hb.X+hb.W+45, hb.Y+hb.H/2) {
		t.Fatal("point outside WindowDrag node should not start window drag")
	}
	// Disabled WindowDrag header -> false.
	hdr.Disabled(true)
	if eng.WindowDragAt(bgX, hb.Y+hb.H/2) {
		t.Fatal("disabled WindowDrag header should not start window drag")
	}
	hdr.Disabled(false).WindowDrag(false)
	if eng.WindowDragAt(bgX, hb.Y+hb.H/2) {
		t.Fatal("WindowDrag(false) did not disable window drag region")
	}
	hdr.WindowDrag() // default re-enable
	if !eng.WindowDragAt(bgX, hb.Y+hb.H/2) {
		t.Fatal("WindowDrag() default argument did not re-enable drag")
	}

	// Clipped Scroll content outside viewport doesn't trigger drag even if child is WindowDrag.
	sb := tt.FindKey("sc").Bounds()
	if eng.WindowDragAt(sb.X+10, sb.Y+sb.H+20) {
		t.Fatal("clipped scroll child below Scroll viewport should not start window drag")
	}

	// Closed engine returns false.
	eng.Close()
	if eng.WindowDragAt(bgX, hb.Y+hb.H/2) {
		t.Fatal("closed engine WindowDragAt should return false")
	}
}
