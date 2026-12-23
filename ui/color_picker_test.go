package ui

import (
	"math"
	"testing"
)

func pickerGeomFor(t *testing.T, tt *Tester, n *Node) colorPickerGeom {
	t.Helper()
	tt.Scene()
	return colorPickerGeometry(n, n.contentRect())
}

func TestColorPickerPointerDragHSVAndHuePreservation(t *testing.T) {
	sig := NewSignal(Hex("#0080FF")) // H ≈ 210, S ≈ 1, V = 1
	tt := NewTester(func() {
		Column().Pad(12).Children(func() {
			ColorPicker(sig).Key("cp").Width(200)
		})
	}, 300, 360)
	eng := tt.Engine()
	cp := tt.FindKey("cp")
	g := pickerGeomFor(t, tt, cp)

	// Click SV center: S ≈ 0.5, V ≈ 0.5.
	svx, svy := g.sv.X+g.sv.W/2, g.sv.Y+g.sv.H/2
	tt.Click(svx, svy)
	if got := sig.Peek(); math.Abs(got.A-1) > 1e-9 || got.A == 0 {
		t.Fatalf("opaque picker output alpha = %v, want 1", got.A)
	}
	_, s, v := rgbToHSV(sig.Peek().R, sig.Peek().G, sig.Peek().B)
	if math.Abs(s-0.5) > 0.03 || math.Abs(v-0.5) > 0.03 {
		t.Fatalf("SV center S,V = %.3f, %.3f, want ~0.5,0.5", s, v)
	}
	if eng.focused != cp {
		t.Fatal("clicking ColorPicker should focus it")
	}

	// Drag SV handle outside top-right clamps to S=1, V=1 (saturated pure hue).
	eng.HandleMouseDown(svx, svy, 0)
	eng.HandleMouseMove(cp.abs.X+cp.abs.W+100, cp.abs.Y-100)
	eng.HandleMouseUp(cp.abs.X+cp.abs.W+100, cp.abs.Y-100, 0)
	_, s2, v2 := rgbToHSV(sig.Peek().R, sig.Peek().G, sig.Peek().B)
	if math.Abs(s2-1) > 1e-6 || math.Abs(v2-1) > 1e-6 {
		t.Fatalf("clamped drag S,V = %.4f, %.4f, want 1,1", s2, v2)
	}

	// Drag saturation to 0 -> gray output, internal hue preserved.
	eng.HandleMouseDown(g.sv.X, svy, 0) // left edge = S 0
	eng.HandleMouseUp(g.sv.X, svy, 0)
	if sig.Peek().R != sig.Peek().G || sig.Peek().G != sig.Peek().B {
		t.Fatalf("S=0 should produce gray RGB, got %+v", sig.Peek())
	}
	hSaved := cp.pickerH
	if math.Abs(hSaved-210) > 3 {
		t.Fatalf("hue changed when S hit 0: %.2f, expected ~210 preserved", hSaved)
	}

	// External signal update while not syncing moves internal HSV.
	sig.Set(Hex("#FF0000"))
	if math.Abs(cp.pickerH) > 1e-6 || math.Abs(cp.pickerS-1) > 1e-6 || math.Abs(cp.pickerV-1) > 1e-6 {
		t.Fatalf("external Set did not sync HSV: H=%.2f S=%.2f V=%.2f", cp.pickerH, cp.pickerS, cp.pickerV)
	}

	// Hue bar right-end point = 360 (red) with handle at right edge, NOT wrapping back to left.
	hy := g.hueBar.Y + g.hueBar.H/2
	tt.Click(g.hueBar.X+g.hueBar.W-0.01, hy)
	if cp.pickerH < 359.9 || cp.pickerH > 360 {
		t.Fatalf("right edge hue = %.3f, want ~360 not wrapped to 0", cp.pickerH)
	}

	// Drag hue bar continuously from 0 to 360 updates signal without view rebuild.
	sig.Set(Hex("#0000FF"))
	eng.HandleMouseDown(g.hueBar.X+1, hy, 0)
	eng.HandleMouseMove(g.hueBar.X+g.hueBar.W*0.5, hy)
	midHue := cp.pickerH
	eng.HandleMouseMove(g.hueBar.X-50, hy) // outside left clamps to 0
	eng.HandleMouseUp(g.hueBar.X-50, hy, 0)
	if midHue < 170 || midHue > 190 || cp.pickerH != 0 {
		t.Fatalf("hue drag mid=%.2f final=%.2f, want ~180 then 0", midHue, cp.pickerH)
	}
}

func TestColorPickerKeyboardPartsTabFlowAndAlpha(t *testing.T) {
	sig := NewSignal(RGBA(0, 128, 255, 128))
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			Button("Prev").Key("prev")
			ColorPicker(sig).Alpha(true).Key("cp").Width(210).Swatches(
				RGB(255, 0, 0), RGB(0, 255, 0), RGB(0, 0, 255),
			)
			Button("Next").Key("next")
		})
	}, 300, 420)
	eng := tt.Engine()
	cp := tt.FindKey("cp")

	// Focus cp directly and verify SV part active.
	eng.setFocused(cp)
	if cp.pickerPart != pickerPartSV {
		t.Fatalf("initial focused pickerPart = %v, want pickerPartSV", cp.pickerPart)
	}
	h0 := cp.pickerH

	// Arrow on SV changes S by 0.01 without altering H.
	eng.HandleKey(KeyEvent{Key: "Right"})
	if math.Abs((cp.pickerH - h0)) > 1e-9 {
		t.Fatalf("SV Right changed H: %v -> %v", h0, cp.pickerH)
	}

	// Tab sequence: SV -> Hue -> Alpha -> Swatches -> Next button; Shift+Tab reverses.
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if cp.pickerPart != pickerPartHue || eng.focused != cp {
		t.Fatalf("Tab 1 expected Hue part inside ColorPicker, part=%v focus=%v", cp.pickerPart, eng.focused)
	}
	eng.HandleKey(KeyEvent{Key: "Home"})
	hAfterHome := cp.pickerH
	eng.HandleKey(KeyEvent{Key: "Right"})
	if math.Abs(cp.pickerH-(hAfterHome+2)) > 1e-9 {
		t.Fatalf("Hue Right expected +2 deg: %v -> %v", hAfterHome, cp.pickerH)
	}
	eng.HandleKey(KeyEvent{Key: "Tab", Mods: ModShift}) // back to SV
	eng.HandleKey(KeyEvent{Key: "Tab"})                 // Hue again
	eng.HandleKey(KeyEvent{Key: "Tab"})                 // Alpha
	if cp.pickerPart != pickerPartAlpha {
		t.Fatalf("Tab to Alpha expected, got %v", cp.pickerPart)
	}
	a0 := sig.Peek().A
	eng.HandleKey(KeyEvent{Key: "Left"})
	if got := sig.Peek().A; math.Abs(got-(a0-0.01)) > 1e-6 {
		t.Fatalf("Alpha Left: A %v -> %v, want %v", a0, got, a0-0.01)
	}

	// Hex readout includes alpha (8 hex digits after #).
	foundHex := false
	for _, txt := range tt.Texts() {
		if len(txt) == 9 && txt[0] == '#' {
			foundHex = true
		}
	}
	if !foundHex {
		t.Fatalf("expected #RRGGBBAA text in scene, got %v", tt.Texts())
	}

	eng.HandleKey(KeyEvent{Key: "Tab"}) // Swatches
	if cp.pickerPart != pickerPartSwatches {
		t.Fatalf("expected Swatches part, got %v", cp.pickerPart)
	}
	eng.HandleKey(KeyEvent{Key: "Home"})
	eng.HandleKey(KeyEvent{Key: "Right"}) // selects green swatch RGB(0,255,0), note A preserved or from swatch
	c := sig.Peek()
	if math.Abs(c.G-1) > 0.01 || math.Abs(c.R) > 0.01 {
		t.Fatalf("Right on swatches expected green swatch, got %+v", c)
	}
	// Enter/Space on swatches applies again without error and does not leak to Button click.
	eng.HandleKey(KeyEvent{Key: "Enter", Repeat: true})
	eng.HandleKey(KeyEvent{Key: " "})
	if got := sig.Peek(); math.Abs(got.G-1) > 0.01 {
		t.Fatalf("Space on swatch changed color: %+v", got)
	}

	// Tab past last sub-part moves focus to "Next" button.
	eng.HandleKey(KeyEvent{Key: "Tab"})
	if tt.FocusedKey() != "next" {
		t.Fatalf("Tab from last sub-part should focus Next button, got key %q", tt.FocusedKey())
	}
	// Shift+Tab back enters ColorPicker at first part (SV).
	eng.HandleKey(KeyEvent{Key: "Tab", Mods: ModShift})
	if eng.focused != cp || cp.pickerPart != pickerPartSV {
		t.Fatalf("Shift+Tab back should focus ColorPicker at SV, got focus=%v part=%v", eng.focused != cp, cp.pickerPart)
	}
}

func TestColorPickerSwatchClickDisabledCloseAndAccessibility(t *testing.T) {
	sig := NewSignal(Hex("#112233"))
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			ColorPicker(sig).Key("cp").Width(190).AccessibilityLabel("Accent color").Swatches(
				Hex("#FF0000"), Hex("#00FF00"), Hex("#0000FF"),
			)
		})
	}, 300, 360)
	eng := tt.Engine()
	cp := tt.FindKey("cp")
	g := pickerGeomFor(t, tt, cp)

	// Click swatch index 2 (blue) via pointer.
	r2 := g.swatches[2]
	tt.Click(r2.X+r2.W/2, r2.Y+r2.H/2)
	if colorHexString(sig.Peek(), false) != "#0000FF" {
		t.Fatalf("swatch click sig = %s, want #0000FF", colorHexString(sig.Peek(), false))
	}

	// Accessibility snapshot: AXColorWell role, label, hex value.
	snap := eng.AccessibilitySnapshot()
	axIdx := -1
	for i, a := range snap {
		if a.Role == AXRoleColorWell {
			axIdx = i
			if a.Label != "Accent color" || a.Value != "#0000FF" || !a.Enabled {
				t.Fatalf("unexpected ColorPicker AXNode: %+v", a)
			}
		}
	}
	if axIdx < 0 {
		t.Fatal("ColorPicker missing from AccessibilitySnapshot")
	}
	hBefore := cp.pickerH
	if !eng.AccessibilityAction(axIdx, "increment") {
		t.Fatal("AX increment failed")
	}
	if math.Abs(cp.pickerH-(hBefore+2)) > 1e-9 {
		t.Fatalf("AX increment expected +2 hue: %v -> %v", hBefore, cp.pickerH)
	}
	if !eng.AccessibilityAction(axIdx, "press") || eng.focused != cp {
		t.Fatal("AX press should focus ColorPicker")
	}

	// Disabled ColorPicker: AX Enabled=false, AX actions rejected, Tab skips it, drag ignored.
	cp.Disabled(true)
	snap = eng.AccessibilitySnapshot()
	for _, a := range snap {
		if a.Role == AXRoleColorWell && a.Enabled {
			t.Fatal("disabled ColorPicker must report Enabled=false")
		}
	}
	beforeSig := sig.Peek()
	if eng.AccessibilityAction(axIdx, "increment") {
		t.Fatal("disabled ColorPicker AX increment must be rejected")
	}
	if eng.focused == cp {
		eng.HandleMouseMove(g.hueBar.X+5, g.hueBar.Y+2)
	}
	tt.Click(g.hueBar.X+g.hueBar.W/2, g.hueBar.Y+5)
	eng.HandleMouseMove(g.hueBar.X+10, g.hueBar.Y+5)
	if sig.Peek() != beforeSig {
		t.Fatalf("disabled ColorPicker mouse changed value to %+v", sig.Peek())
	}

	cp.Disabled(false)
}

func TestColorPickerGeometrySubRegionsNeverOverlap(t *testing.T) {
	for _, alpha := range []bool{false, true} {
		for _, nSw := range []int{0, 1, 8, 19} {
			swatches := make([]Color, nSw)
			for i := range swatches {
				swatches[i] = RGB(uint8(i*10), 100, 150)
			}
			sig := NewSignal(Hex("#336699"))
			n := ColorPicker(sig).Alpha(alpha).Swatches(swatches...)
			cr := Rect{X: 20, Y: 30, W: 176, H: 400}
			g := colorPickerGeometry(n, cr)
			if g.hueBar.Y < g.sv.Y+g.sv.H {
				t.Fatalf("alpha=%v nSw=%d: hueBar overlaps SV: %+v vs %+v", alpha, nSw, g.hueBar, g.sv)
			}
			prevBottom := g.hueBar.Y + g.hueBar.H
			if alpha {
				if g.alphaBar.Y < prevBottom {
					t.Fatalf("alphaBar overlaps hueBar")
				}
				prevBottom = g.alphaBar.Y + g.alphaBar.H
			}
			firstSwatchY := cr.Y + cr.H
			if len(g.swatches) > 0 {
				firstSwatchY = g.swatches[0].Y
			}
			if g.preview.Y < prevBottom || g.preview.Y+g.preview.H > firstSwatchY {
				t.Fatalf("alpha=%v nSw=%d: preview overlaps swatches: preview=%+v firstSwatchY=%.1f", alpha, nSw, g.preview, firstSwatchY)
			}
			for i := 1; i < len(g.swatches); i++ {
				if g.swatches[i].X < g.swatches[i-1].X+g.swatches[i-1].W && g.swatches[i].Y == g.swatches[i-1].Y {
					t.Fatalf("horizontal overlap between swatch %d and %d", i-1, i)
				}
			}
			// Natural content height must cover last drawn element.
			lastBottom := g.preview.Y + g.preview.H
			if len(g.swatches) > 0 {
				last := g.swatches[len(g.swatches)-1]
				lastBottom = last.Y + last.H
			}
			if math.Abs(g.lastBotY-lastBottom) > 1e-9 || math.Abs(n.pickerNaturalContentHeight(cr.W)-(lastBottom-cr.Y)) > 1e-9 {
				t.Fatalf("lastBotY=%.2f naturalH=%.2f, want relative lastBottom=%.2f", g.lastBotY, n.pickerNaturalContentHeight(cr.W), lastBottom-cr.Y)
			}
		}
	}
}

func TestColorPickerDragClearedOnShowDetachAndClose(t *testing.T) {
	showIt := NewSignal(true)
	sig := NewSignal(Hex("#336699"))
	tt := NewTester(func() {
		Column().Pad(10).Children(func() {
			Show(func() bool { return showIt.Get() }, func() {
				ColorPicker(sig).Key("cp").Width(190)
			})
		})
	}, 260, 340)
	eng := tt.Engine()
	g := pickerGeomFor(t, tt, tt.FindKey("cp"))
	hx, hy := g.hueBar.X+2, g.hueBar.Y+7

	// Start drag and move slightly.
	eng.HandleMouseDown(hx, hy, 0)
	if eng.dragPicker == nil {
		t.Fatal("hue press should start dragPicker")
	}
	eng.HandleMouseMove(hx+10, hy)

	// Remove Show branch while dragging: dragPicker must be cleared immediately or on next event.
	showIt.Set(false)
	tt.Scene()
	if eng.dragPicker != nil {
		t.Fatal("Show detach left dragPicker non-nil")
	}
	valAfterDetach := sig.Peek()
	eng.HandleMouseMove(hx+40, hy)
	if sig.Peek() != valAfterDetach {
		t.Fatal("mouse move after detach changed removed ColorPicker signal")
	}
	eng.HandleMouseUp(hx+40, hy, 0)
	if eng.dragPicker != nil {
		t.Fatal("HandleMouseUp should leave dragPicker nil")
	}

	// Close mid-drag cleans dragPicker and Close assertions include it.
	showIt.Set(true)
	g2 := pickerGeomFor(t, tt, tt.FindKey("cp"))
	eng.HandleMouseDown(g2.hueBar.X+3, g2.hueBar.Y+5, 0)
	if eng.dragPicker == nil {
		t.Fatal("second drag did not start")
	}
	eng.Close()
	if eng.dragPicker != nil {
		t.Fatal("Engine.Close left dragPicker non-nil")
	}
}
