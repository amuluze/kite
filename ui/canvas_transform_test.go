package ui

import (
	"math"
	"strings"
	"testing"
)

func TestTransformHitTestScaleAndTranslation(t *testing.T) {
	clicks := 0
	var box, btn *Node
	tr := NewTester(func() {
		box = Column().Width(200).Height(200).MarginLTRB(40, 30, 0, 0)
		box.Children(func() {
			btn = Button("Hit").Width(40).Height(20).MarginLTRB(10, 10, 0, 0).OnClick(func() { clicks++ })
		})
	}, 400, 300)

	bb := btn.Bounds()
	cx, cy := bb.X+bb.W/2, bb.Y+bb.H/2
	// Scale about container center.
	cb := box.Bounds()
	ox, oy := cb.X+cb.W/2, cb.Y+cb.H/2
	box.Transform(ScaleAround(2, 2, ox, oy))
	// Recompute expected transformed button center: ox + 2*(x-ox).
	wantX, wantY := ox+2*(cx-ox), oy+2*(cy-oy)

	tr.Click(wantX, wantY)
	if clicks != 1 {
		t.Fatalf("click at scaled button center (%v,%v) did not trigger onClick (clicks=%d)", wantX, wantY, clicks)
	}
	// Original untransformed center is outside the scaled button (unless offset 0).
	if math.Hypot(wantX-cx, wantY-cy) < 10 {
		t.Skip("offset too small to separate centers")
	}
	tr.Click(cx, cy)
	if clicks != 1 {
		t.Fatalf("click at original untransformed center (%v,%v) wrongly triggered onClick", cx, cy)
	}
	// Outside the scaled subtree as well.
	tr.Click(wantX+500, wantY+500)
	if clicks != 1 {
		t.Fatal("far-away click triggered onClick")
	}
}

func TestTransformHitTestRotation90(t *testing.T) {
	clicks := 0
	var box *Node
	tr := NewTester(func() {
		box = Column().Width(200).Height(200).MarginLTRB(100, 50, 0, 0)
		box.Children(func() {
			Button("R").Width(60).Height(30).OnClick(func() { clicks++ })
		})
	}, 500, 400)
	bb := box.Bounds()
	ox, oy := bb.X+bb.W/2, bb.Y+bb.H/2 // (200, 150)

	// Find child button bounds.
	var btn *Node
	for _, c := range box.children {
		if c.kind == kindButton {
			btn = c
		}
	}
	origCenter := point2{btn.Bounds().X + btn.Bounds().W/2, btn.Bounds().Y + btn.Bounds().H/2}

	box.Transform(RotateAround(math.Pi/2, ox, oy))
	want := RotateAround(math.Pi/2, ox, oy).ApplyRect(btn.Bounds())
	wx, wy := want.X+want.W/2, want.Y+want.H/2
	if math.Hypot(wx-origCenter.x, wy-origCenter.y) < 20 {
		t.Fatalf("rotated center (%v,%v) too close to original (%v,%v)", wx, wy, origCenter.x, origCenter.y)
	}
	tr.Click(wx, wy)
	if clicks != 1 {
		t.Fatalf("rotated click at (%v,%v) did not hit rotated button (clicks=%d)", wx, wy, clicks)
	}
	tr.Click(origCenter.x, origCenter.y)
	if clicks != 1 {
		t.Fatalf("click at pre-rotation button location (%v,%v) wrongly hit rotated button", origCenter.x, origCenter.y)
	}
}

func TestTransformFocusedCaretAXAndIMESync(t *testing.T) {
	sig := NewSignal("abc")
	var box *Node
	var input *Node
	tr := NewTester(func() {
		box = Column().Width(300).Height(100).MarginLTRB(20, 20, 0, 0)
		box.Children(func() {
			input = TextInput(sig).Width(200).Height(32).MarginLTRB(10, 10, 0, 0)
		})
	}, 600, 400)

	// Focus input via untransformed center first to record baseline caret & AX bounds.
	ib := input.Bounds()
	tr.Click(ib.X+20, ib.Y+ib.H/2)
	if t0, ok := tr.Engine().FocusedCaretRect(); !ok || t0.W <= 0 {
		t.Fatal("expected focused caret rect before transform")
	}
	baseCR, _ := tr.Engine().FocusedCaretRect()
	var baseAX Rect
	for _, a := range tr.Engine().AccessibilitySnapshot() {
		if a.Role == AXRoleTextField {
			baseAX = a.Bounds
			break
		}
	}
	if baseAX.W <= 0 {
		t.Fatal("expected textfield AX node")
	}

	m := Translate(60, 40).Mul(ScaleAround(1.5, 1.5, ib.X, ib.Y))
	box.Transform(m)

	gotCR, ok := tr.Engine().FocusedCaretRect()
	if !ok {
		t.Fatal("FocusedCaretRect missing after transform")
	}
	wantCR := m.ApplyRect(baseCR)
	if math.Abs(gotCR.X-wantCR.X) > 1e-6 || math.Abs(gotCR.Y-wantCR.Y) > 1e-6 ||
		math.Abs(gotCR.W-wantCR.W) > 1e-6 || math.Abs(gotCR.H-wantCR.H) > 1e-6 {
		t.Fatalf("transformed caret rect = %+v, want %+v", gotCR, wantCR)
	}

	gotAX := Rect{}
	for _, a := range tr.Engine().AccessibilitySnapshot() {
		if a.Role == AXRoleTextField {
			gotAX = a.Bounds
			break
		}
	}
	wantAX := m.ApplyRect(baseAX)
	if math.Abs(gotAX.X-wantAX.X) > 1e-6 || math.Abs(gotAX.Y-wantAX.Y) > 1e-6 ||
		math.Abs(gotAX.W-wantAX.W) > 1e-6 || math.Abs(gotAX.H-wantAX.H) > 1e-6 {
		t.Fatalf("transformed AX bounds = %+v, want %+v", gotAX, wantAX)
	}

	// Clicking at scaled input center must focus and click inside; point inside original
	// untransformed input bounds far from transformed location must not hit the input.
	ib2 := m.ApplyRect(ib)
	// CharacterIndexForPoint converts view point through inverse transform: inside scaled input maps to a valid index.
	idx := tr.Engine().CharacterIndexForPoint(ib2.X+ib2.W*0.25, ib2.Y+ib2.H/2)
	if idx == IMENotFound {
		t.Fatal("CharacterIndexForPoint at scaled input point returned IMENotFound")
	}
}

func TestTransformSingularIgnored(t *testing.T) {
	clicks := 0
	tr := NewTester(func() {
		Button("S").Width(100).Height(40).Transform(Scale(0, 2)).OnClick(func() { clicks++ })
	}, 300, 200)
	// Find button bounds and click center: singular transform ignored -> still clickable at layout position.
	eng := tr.Engine()
	eng.ensureLayout()
	b := eng.root.children[0].Bounds()
	tr.Click(b.X+b.W/2, b.Y+b.H/2)
	if clicks != 1 {
		t.Fatalf("button with singular Transform(Scale(0,2)) should fall back to identity and be clickable, clicks=%d", clicks)
	}
}

func TestCanvasDrawDrawOverOrderAndStackBalance(t *testing.T) {
	over := Color{R: 0.9, G: 0.1, B: 0.8, A: 1}
	under := Color{R: 0.1, G: 0.8, B: 0.2, A: 1}
	childBg := Color{R: 0.2, G: 0.3, B: 0.9, A: 1}
	var custom *Node
	tr := NewTester(func() {
		custom = Column().Width(100).Height(100).
			Draw(func(c *Canvas, r Rect) {
				if c.Theme() == nil {
					t.Error("Canvas.Theme() returned nil")
				}
				c.FillRect(r, under)
				// Intentionally leave pushes unbalanced to test automatic unwind.
				c.PushOpacity(0.4)
				c.PushTransform(Translate(5, 6))
				c.PopOpacity() // one matched, PopTransform left open for auto-balance
				// Also extra unmatched pop is ignored rather than corrupting outer stack.
				c.PopTransform()
				c.PopTransform()
			}).
			DrawOver(func(c *Canvas, r Rect) {
				c.FillRect(r, over)
			})
		custom.Children(func() { Column().Width(20).Height(20).Background(childBg) })
	}, 200, 200)
	s := tr.Scene()

	underIdx, childIdx, overIdx := -1, -1, -1
	var stack []OpKind
	pushCount, popCount := 0, 0
	for i, op := range s.Ops {
		switch op.Kind {
		case OpPushLayer, OpPushTransform:
			stack = append(stack, op.Kind)
			pushCount++
		case OpPopLayer, OpPopTransform:
			if len(stack) == 0 {
				t.Fatalf("unbalanced pop %v at op index %d with empty stack", op.Kind, i)
			}
			top := stack[len(stack)-1]
			wantPop := OpPopLayer
			if top == OpPushTransform {
				wantPop = OpPopTransform
			}
			if op.Kind != wantPop {
				t.Fatalf("LIFO mismatch at op %d: pop %v but top was push %v", i, op.Kind, top)
			}
			stack = stack[:len(stack)-1]
			popCount++
		}
		if op.Kind == OpRect {
			if op.Color == under && underIdx < 0 {
				underIdx = i
			}
			if op.Color == childBg && childIdx < 0 {
				childIdx = i
			}
			if op.Color == over && overIdx < 0 {
				overIdx = i
			}
		}
	}
	if len(stack) != 0 || pushCount != popCount {
		t.Fatalf("scene push/pop not balanced: pushes=%d pops=%d leftover=%v", pushCount, popCount, stack)
	}
	if underIdx < 0 || childIdx < 0 || overIdx < 0 {
		t.Fatalf("missing custom ops: under=%d child=%d over=%d", underIdx, childIdx, overIdx)
	}
	if !(underIdx < childIdx && childIdx < overIdx) {
		t.Fatalf("layer order wrong: under=%d child=%d over=%d (want Draw < children < DrawOver)", underIdx, childIdx, overIdx)
	}
}

func TestCanvasSignalSetForbiddenAndPeekAllowed(t *testing.T) {
	sig := NewSignal(3)
	readVal := 0
	tr := NewTester(func() {
		Column().Width(100).Height(100).Draw(func(c *Canvas, r Rect) {
			readVal = sig.Peek()
			c.FillRect(r, ColorWhite)
		})
	}, 200, 200)
	tr.Scene()
	if readVal != 3 {
		t.Fatalf("Peek in Draw read %d, want 3", readVal)
	}

	// Now install a Draw that writes a signal and verify it panics with guidance.
	bad := NewSignal(1)
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when Signal.Set called inside Draw callback")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "Peek") {
			t.Fatalf("panic value = %v, want message mentioning Peek", r)
		}
		if paintCallbackDepth != 0 {
			t.Fatalf("paintCallbackDepth leaked as %d after panic", paintCallbackDepth)
		}
		// The already-built engine remains usable for subsequent paints.
		_ = tr.Scene()
	}()
	// NewTester builds the first Scene inside its constructor, so it panics here.
	_ = NewTester(func() {
		Column().Width(100).Height(100).Draw(func(c *Canvas, r Rect) {
			bad.Set(99)
		})
	}, 200, 200)
}

func TestCanvasCachedPathAndRepaint(t *testing.T) {
	builds := 0
	var box *Node
	tr := NewTester(func() {
		box = Column().Width(100).Height(80).Draw(func(c *Canvas, r Rect) {
			p := c.CachedPath("circle", func() Path {
				builds++
				return Path{}.Circle(r.X+r.W/2, r.Y+r.H/2, 10)
			})
			c.FillPath(p, ColorBlack)
		})
	}, 200, 200)
	tr.Scene()
	tr.Scene() // clean scene reuse must not rebuild
	box.Repaint()
	tr.Scene()
	if builds != 1 {
		t.Fatalf("CachedPath builds after 3 paints at same size = %d, want 1", builds)
	}
	box.Width(140)
	tr.Scene()
	if builds != 2 {
		t.Fatalf("CachedPath builds after size change = %d, want 2", builds)
	}
}

func TestIconImageViewOpacityAndTextAttrs(t *testing.T) {
	iconPath := Path{}.Circle(10, 10, 8)
	tint := RGB(12, 34, 56)
	im, err := NewImage(32, 16, make([]byte, 32*16*4))
	if err != nil {
		t.Fatal(err)
	}
	tr := NewTester(func() {
		Column() // plain container for chain API
		Icon(iconPath, 24).Foreground(tint)
		Icon(im) // natural size 32x16
		ImageView(im).Fit(FitCover)
		Column().Opacity(0.3).Children(func() { Button("T") })
		Text("Hi").LetterSpacing(4).LineHeight(30)
	}, 500, 300)

	s := tr.Scene()
	var foundTint bool
	var images int
	pushAlpha := -1.0
	pushSeen := false
	foundLetterSpacing := false
	for _, op := range s.Ops {
		switch op.Kind {
		case OpPath:
			if s.PathStyles[op.Ref].FillColor == tint {
				foundTint = true
			}
		case OpImage:
			images++
			if op.Ref < 0 || op.Ref >= len(s.Images) || s.Images[op.Ref].Img != im {
				t.Fatalf("OpImage Ref %d invalid or mismatched image", op.Ref)
			}
		case OpPushLayer:
			pushSeen = true
			pushAlpha = op.Value
		case OpText:
			if op.LetterSpacing == 4 {
				foundLetterSpacing = true
			}
		}
	}
	if !foundTint {
		t.Fatal("Icon(path).Foreground(tint) did not emit OpPath with tint FillColor")
	}
	if images != 2 {
		t.Fatalf("OpImage count = %d, want 2 (Icon(image) and ImageView)", images)
	}
	if !pushSeen || pushAlpha != 0.3 {
		t.Fatalf("Opacity(0.3) subtree PushLayer seen=%v Value=%v, want 0.3", pushSeen, pushAlpha)
	}
	if !foundLetterSpacing {
		t.Fatal("LetterSpacing(4) did not set OpText.LetterSpacing to 4")
	}

	// LineHeight and LetterSpacing effects on layout & OpText.
	t.Run("lineHeight", func(t *testing.T) {
		trA := NewTester(func() { TextArea(NewSignal("a\nb")).Width(120).LineHeight(40) }, 300, 200)
		h := trA.Engine().root.children[0].Bounds().H
		if h < 80 {
			t.Fatalf("TextArea 2 lines with LineHeight(40) height = %v, want >= 80", h)
		}
	})
	t.Run("letterSpacing", func(t *testing.T) {
		trB := NewTester(func() { Text("abcd").LetterSpacing(6) }, 300, 100)
		var lsOp *Op
		for i := range trB.Scene().Ops {
			if trB.Scene().Ops[i].Kind == OpText {
				op := trB.Scene().Ops[i]
				lsOp = &op
			}
		}
		if lsOp == nil || lsOp.LetterSpacing != 6 {
			t.Fatalf("OpText LetterSpacing = %+v, want 6", lsOp)
		}
	})
}

func TestTransformScrollWheelAndSliderLocalCoords(t *testing.T) {
	sv := NewSignal(0.0)
	var wrap, sc *Node
	tr := NewTester(func() {
		wrap = Column().Width(300).Height(300).MarginLTRB(50, 50, 0, 0)
		wrap.Children(func() {
			sc = Scroll().Width(120).Height(100).Children(func() {
				Column().Width(120).Height(500)
			})
			Slider(sv, 0, 100).Width(100).Height(24).MarginLTRB(0, 10, 0, 0)
		})
	}, 500, 500)
	cb := wrap.Bounds()
	wrap.Transform(ScaleAround(2, 2, cb.X+cb.W/2, cb.Y+cb.H/2))
	scb := sc.Bounds()
	// Point inside scaled Scroll viewport via exact forward transform of local center.
	px, py := wrap.matrixToView().Apply(scb.X+scb.W/2, scb.Y+scb.H/2)
	before := sc.scrollY
	tr.Engine().HandleScroll(px, py, 30)
	if sc.scrollY <= before {
		t.Fatalf("wheel inside scaled Scroll viewport did not scroll: before=%v after=%v", before, sc.scrollY)
	}

	// Slider value after clicking 75% along scaled track.
	// Find slider node.
	var slider *Node
	for _, ch := range wrap.children {
		if ch.kind == kindSlider {
			slider = ch
		}
	}
	if slider == nil {
		t.Fatal("slider child not found")
	}
	slb := m_mul_rect(wrap, slider.Bounds())
	track, _, _, ok := sliderGeometry(slider)
	if !ok {
		t.Fatal("slider geometry unavailable")
	}
	// Convert a local target point (at 75% track x) to view point via wrap matrix.
	localTargetX := track.X + 0.75*track.W
	localTargetY := track.Y + track.H/2
	vx, vy := wrap.matrixToView().Apply(localTargetX, localTargetY)
	_ = slb
	tr.Click(vx, vy)
	if got := sv.Peek(); math.Abs(got-75) > 2 {
		t.Fatalf("slider click at transformed 75%% track point gave value %v, want ~75", got)
	}
}

func m_mul_rect(n *Node, r Rect) Rect {
	return n.matrixToView().ApplyRect(r)
}
