package ui

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestSceneFrozenLayout(t *testing.T) {
	wantKinds := []struct {
		k OpKind
		v int
	}{
		{OpRect, 0}, {OpStrokeRect, 1}, {OpText, 2}, {OpLine, 3}, {OpClip, 4}, {OpUnclip, 5},
		{OpPath, 6}, {OpImage, 7}, {OpShadow, 8}, {OpLinearGradient, 9},
		{OpPushLayer, 10}, {OpPopLayer, 11}, {OpPushTransform, 12}, {OpPopTransform, 13},
	}
	for _, w := range wantKinds {
		if int(w.k) != w.v {
			t.Fatalf("OpKind value = %d, want %d", w.k, w.v)
		}
	}
	rt := reflect.TypeOf(Op{})
	wantFields := []string{"Kind", "Rect", "Radius", "Color", "Width", "X", "Y", "X2", "Y2", "Text", "FontSize", "FontWeight", "Ref", "Value", "LetterSpacing"}
	if rt.NumField() != len(wantFields) {
		t.Fatalf("Op field count = %d, want %d (frozen layout)", rt.NumField(), len(wantFields))
	}
	for i, name := range wantFields {
		if rt.Field(i).Name != name {
			t.Fatalf("Op field %d = %s, want %s", i, rt.Field(i).Name, name)
		}
	}
	// Every field in the frozen Op layout must be a pure Go value type (no pointers to C or Go heap side tables).
	for i := 0; i < rt.NumField(); i++ {
		if rt.Field(i).Type.Kind() == reflect.Pointer || rt.Field(i).Type.Kind() == reflect.UnsafePointer {
			t.Fatalf("Op field %s must not be a pointer", rt.Field(i).Name)
		}
	}
	s := Scene{}
	if s.Paths == nil && len(s.Paths) != 0 || s.PathStyles != nil && len(s.PathStyles) != 0 || len(s.Images) != 0 || len(s.Gradients) != 0 || len(s.Shadows) != 0 || len(s.Transforms) != 0 {
		t.Fatal("zero Scene table slices should be empty")
	}
}

func TestAffineTransformCompositionAndInverse(t *testing.T) {
	tr := Translate(10, 0).Mul(Scale(2, 3))
	x, y := tr.Apply(1, 1)
	if math.Abs(x-12) > 1e-12 || math.Abs(y-3) > 1e-12 {
		t.Fatalf("Translate.Mul(Scale) applied to (1,1) = (%v,%v), want (12,3)", x, y)
	}

	cx, cy := 120.0, 80.0
	m := Translate(15, -7).Mul(RotateAround(0.7, cx, cy)).Mul(ScaleAround(1.5, 0.75, cx, cy))
	inv, ok := m.Inverse()
	if !ok {
		t.Fatal("invertible matrix Inverse returned false")
	}
	for _, pt := range [][2]float64{{0, 0}, {cx, cy}, {cx + 37, cy - 22}, {-11, 90}} {
		tx, ty := m.Apply(pt[0], pt[1])
		bx, by := inv.Apply(tx, ty)
		if math.Abs(bx-pt[0]) > 1e-9 || math.Abs(by-pt[1]) > 1e-9 {
			t.Fatalf("round trip for (%v,%v) = (%v,%v)", pt[0], pt[1], bx, by)
		}
	}

	// Rotating (10,0) around origin by 90 degrees (pi/2) in screen top-left space goes to (0,10).
	rx, ry := Rotate(math.Pi/2).Apply(10, 0)
	if math.Abs(rx) > 1e-12 || math.Abs(ry-10) > 1e-12 {
		t.Fatalf("Rotate(pi/2) of (10,0) = (%v,%v), want (0,10)", rx, ry)
	}

	// Rotating around (100,100) by 90 degrees maps (110,100) -> (100,110).
	rax, ray := RotateAround(math.Pi/2, 100, 100).Apply(110, 100)
	if math.Abs(rax-100) > 1e-9 || math.Abs(ray-110) > 1e-9 {
		t.Fatalf("RotateAround maps (110,100) to (%v,%v), want (100,110)", rax, ray)
	}

	b := Rotate(math.Pi / 2).ApplyRect(Rect{X: 10, Y: 20, W: 30, H: 40})
	if math.Abs(b.X+60) > 1e-9 || math.Abs(b.Y-10) > 1e-9 || math.Abs(b.W-40) > 1e-9 || math.Abs(b.H-30) > 1e-9 {
		t.Fatalf("rotated ApplyRect = %+v, want X=-60 Y=10 W=40 H=30", b)
	}

	for _, bad := range []AffineTransform{
		Scale(0, 1), Scale(1, 0), {A: 1, B: 2, C: 2, D: 4}, {}, {A: math.NaN(), D: 1}, {A: 1, D: math.Inf(1)},
	} {
		if _, ok := bad.Inverse(); ok {
			t.Fatalf("singular/non-finite matrix %+v Inverse should fail", bad)
		}
	}
	id := IdentityTransform()
	if !id.IsIdentity() || !Translate(0, 0).IsIdentity() || Scale(2, 2).IsIdentity() {
		t.Fatal("IsIdentity mismatch")
	}
}

func TestPathValueSemanticsAndContains(t *testing.T) {
	base := Path{}.MoveTo(0, 0).LineTo(10, 0)
	a := base.LineTo(10, 10).Close()
	b := base.LineTo(0, 10).Close()
	// Branching from base must not alias shared backing arrays.
	// a is right triangle (0,0)-(10,0)-(10,10); b is (0,0)-(10,0)-(0,10).
	// Point (8,3) is inside a and outside b.
	if !a.Contains(8, 3) || b.Contains(8, 3) {
		t.Fatalf("Path value branch aliased: a.Contains(8,3)=%v b.Contains(8,3)=%v", a.Contains(8, 3), b.Contains(8, 3))
	}
	if !a.Contains(5, 5) || a.Contains(15, 5) || a.Contains(-1, 0) {
		t.Fatal("triangle Contains wrong")
	}
	sq := Path{}.Rect(Rect{X: 10, Y: 20, W: 30, H: 40})
	if !sq.Contains(11, 21) || !sq.Contains(38, 58) || sq.Contains(41, 40) || sq.Contains(20, 61) {
		t.Fatal("Rect path Contains wrong")
	}
	if sq.Empty() || (Path{}).Empty() == false {
		t.Fatal("Path.Empty mismatch")
	}

	c := Path{}.Circle(50, 50, 20)
	if !c.Contains(50, 50) || !c.Contains(65, 50) || c.Contains(71, 50) || c.Contains(50, 29) {
		t.Fatal("Circle Contains wrong")
	}
	// Top-right quarter arc (0 -> -pi/2 in top-left screen coords means upward).
	centerPie := Path{}.MoveTo(0, 0).Arc(0, 0, 20, -math.Pi/2, 0).Close()
	if !centerPie.Contains(10, -10) || centerPie.Contains(-10, -10) || centerPie.Contains(10, 10) {
		t.Fatal("Arc quarter sector Contains wrong")
	}
	q := Path{}.MoveTo(0, 0).QuadTo(20, 0, 20, 20).Close()
	if !q.Contains(12, 6) {
		t.Fatal("QuadTo curve region Contains wrong")
	}
	cub := Path{}.MoveTo(0, 0).CubicTo(30, 0, 30, 30, 0, 30).Close()
	if !cub.Contains(12, 15) {
		t.Fatal("CubicTo curve region Contains wrong")
	}

	// Overlapping same-winding subpaths: NonZero fills overlap, EvenOdd makes a hole.
	over := Path{}.
		Rect(Rect{X: 0, Y: 0, W: 20, H: 20}).
		MoveTo(10, 5).LineTo(25, 5).LineTo(25, 25).LineTo(10, 25).Close()
	// Second subpath above uses clockwise too (Rect is CW in screen coords).
	if !over.Contains(15, 10, FillNonZero) || over.Contains(15, 10, FillEvenOdd) {
		t.Fatalf("overlap fill rule mismatch: NonZero=%v EvenOdd=%v", over.Contains(15, 10, FillNonZero), over.Contains(15, 10, FillEvenOdd))
	}
	if !over.Contains(15, 10) {
		t.Fatal("default FillRule should be FillNonZero")
	}
	// Bounds check helper.
	if b := c.Bounds(); math.Abs(b.X-30) > 1e-6 || math.Abs(b.Y-30) > 1e-6 || math.Abs(b.W-40) > 1e-6 || math.Abs(b.H-40) > 1e-6 {
		t.Fatalf("Circle Bounds = %+v, want (30,30,40,40)", b)
	}
}

func TestNewImageAndLoadImage(t *testing.T) {
	// Straight-alpha red at half alpha -> internal premultiplied R ~ 127, A = 128.
	im, err := NewImage(2, 2, []byte{255, 0, 0, 128, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 0})
	if err != nil {
		t.Fatalf("NewImage valid: %v", err)
	}
	if im.Width() != 2 || im.Height() != 2 {
		t.Fatalf("Image size = %dx%d", im.Width(), im.Height())
	}
	if a := im.pix[3]; a != 128 {
		t.Fatalf("pixel alpha = %d, want 128", a)
	}
	if r := im.pix[0]; r < 126 || r > 128 {
		t.Fatalf("premultiplied R = %d, want ~128", r)
	}
	for _, tc := range [][2]any{{0, 2}, {2, 0}, {-2, 3}, {2, -1}} {
		if _, err := NewImage(tc[0].(int), tc[1].(int), make([]byte, 64)); err == nil {
			t.Fatalf("NewImage(%v,%v) should error", tc[0], tc[1])
		}
	}
	if _, err := NewImage(2, 2, make([]byte, 15)); err == nil {
		t.Fatal("NewImage with wrong buffer length should error")
	}

	src := image.NewNRGBA(image.Rect(0, 0, 7, 5))
	for i := range src.Pix {
		src.Pix[i] = uint8(i * 37)
	}
	for _, enc := range []struct {
		name string
		f    func(*bytes.Buffer) error
	}{{"png", func(b *bytes.Buffer) error { return png.Encode(b, src) }},
		{"gif", func(b *bytes.Buffer) error { return gif.Encode(b, src, nil) }},
		{"jpeg", func(b *bytes.Buffer) error { return jpeg.Encode(b, src, &jpeg.Options{Quality: 90}) }},
	} {
		t.Run(enc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := enc.f(&buf); err != nil {
				t.Fatal(err)
			}
			got, err := LoadImage(&buf)
			if err != nil {
				t.Fatalf("LoadImage %s: %v", enc.name, err)
			}
			if got.Width() != 7 || got.Height() != 5 {
				t.Fatalf("decoded size = %dx%d", got.Width(), got.Height())
			}
			if len(got.pix) != 7*5*4 {
				t.Fatalf("decoded pixel buffer size = %d", len(got.pix))
			}
		})
	}
	for _, bad := range [][]byte{nil, []byte("not an image at all"), {0x89, 'P', 'N', 'G'}} {
		if _, err := LoadImage(bytes.NewReader(bad)); err == nil {
			t.Fatal("LoadImage on corrupt bytes should return error")
		}
	}
	if _, err := LoadImage(nil); err == nil {
		t.Fatal("LoadImage(nil) should return error")
	}
	// Reading an error reader returns error, never panics.
	if _, err := LoadImage(&errReader{}); err == nil || strings.Contains(err.Error(), "nil") && false {
		t.Fatal("LoadImage on failing reader should return error")
	}
}

type errReader struct{}

func (*errReader) Read(p []byte) (int, error) { return 0, bytes.ErrTooLarge }

func TestGradientAndAlphaHelpers(t *testing.T) {
	if clampAlpha(-0.4) != 0 || clampAlpha(1.7) != 1 || clampAlpha(0.25) != 0.25 {
		t.Fatal("clampAlpha wrong")
	}
	g := LinearGradient{Stops: []GradientStop{
		{Color: ColorWhite, Position: 1.4},
		{Color: ColorBlack, Position: 0.2},
		{Color: RGB(255, 0, 0), Position: -0.3},
	}}
	stops := g.EffectiveStops()
	if len(stops) != 3 || stops[0].Position != 0 || stops[1].Position != 0.2 || stops[2].Position != 1 {
		t.Fatalf("EffectiveStops = %+v", stops)
	}
	empty := (LinearGradient{}).EffectiveStops()
	if len(empty) != 1 || empty[0].Position != 0 || empty[0].Color.A != 0 {
		t.Fatalf("empty gradient default stops = %+v", empty)
	}
}
