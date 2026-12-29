package media

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestAvatarEditorDragZoomClampAndEmit(t *testing.T) {
	img := makeTestImage(t, 40, 20)
	zoom := ui.NewSignal(1.0)
	crop := ui.NewSignal(CropRect{})
	var calls []CropRect
	tt := ui.NewTester(func() {
		AvatarEditor(AvatarEditorOptions{
			Image:   img,
			Size:    100,
			Zoom:    zoom,
			Crop:    crop,
			OnCrop:  func(c CropRect) { calls = append(calls, c) },
			Key:     "ed",
			MinZoom: 1,
			MaxZoom: 4,
		})
	}, 400, 300)
	defer tt.Engine().Close()

	tt.Scene()
	viewport := tt.FindKey("ed-viewport")
	if viewport == nil {
		t.Fatal("missing viewport key")
	}
	b := viewport.Bounds()
	if b.W != 100 || b.H != 100 {
		t.Fatalf("viewport bounds = %+v", b)
	}
	// Initial crop is centered square of 20x20 source pixels.
	if !crop.Peek().Empty() {
		t.Fatalf("crop signal should start zero, got %+v", crop.Peek())
	}
	// Need source centered via a first drag observation.
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	tt.Drag(cx, cy, cx+30, cy)
	if len(calls) == 0 {
		t.Fatal("drag produced no OnCrop callback")
	}
	c := crop.Peek()
	if !approxEq(c.W, 20, 0.01) || !approxEq(c.H, 20, 0.01) {
		t.Fatalf("crop size = %+v, want 20x20", c)
	}
	if !approxEq(c.X, 4, 0.02) || !approxEq(c.Y, 0, 0.02) {
		t.Fatalf("crop origin after right drag = %+v, want x=4 y=0", c)
	}
	// Pan right far clamps to left edge; pan left far clamps to right edge.
	tt.Drag(cx, cy, cx+500, cy)
	c = crop.Peek()
	if !approxEq(c.X, 0, 0.01) {
		t.Fatalf("right clamp crop.X = %v, want 0", c.X)
	}
	tt.Drag(cx, cy, cx-500, cy)
	c = crop.Peek()
	if !approxEq(c.X, 20, 0.01) {
		t.Fatalf("left clamp crop.X = %v, want 20", c.X)
	}
	for _, r := range []CropRect{crop.Peek()} {
		if r.X < 0 || r.Y < 0 || r.X+r.W > 40.001 || r.Y+r.H > 20.001 {
			t.Fatalf("crop escaped source bounds: %+v", r)
		}
	}

	// Focus viewport, zoom with plus key, and verify crop shrinks.
	viewport.RequestFocus()
	if tt.FocusedKey() != "ed-viewport" {
		t.Fatalf("viewport not focused: %q", tt.FocusedKey())
	}
	tt.Press("+")
	if !approxEq(zoom.Peek(), 1.1, 0.001) {
		t.Fatalf("zoom after + = %v, want 1.1", zoom.Peek())
	}
	c = crop.Peek()
	if !approxEq(c.W, 20/1.1, 0.05) {
		t.Fatalf("crop W after zoom = %v, want %v", c.W, 20/1.1)
	}
	// Home resets zoom and centers.
	tt.Press("Home")
	if !approxEq(zoom.Peek(), 1, 0.001) {
		t.Fatalf("zoom after Home = %v, want 1", zoom.Peek())
	}
	c = crop.Peek()
	if !approxEq(c.X, 10, 0.02) || !approxEq(c.W, 20, 0.02) {
		t.Fatalf("crop after Home = %+v, want x=10 w=20", c)
	}
	// Arrow right pans view right: crop X increases by step/s = 10/5 = 2.
	tt.Press("Right")
	c = crop.Peek()
	if !approxEq(c.X, 12, 0.02) {
		t.Fatalf("crop X after ArrowRight = %v, want 12", c.X)
	}
	tt.Press("Left")
	c = crop.Peek()
	if !approxEq(c.X, 10, 0.02) {
		t.Fatalf("crop X after ArrowLeft = %v, want 10", c.X)
	}

	// External zoom signal drives crop updates through the binding, clamped.
	zoom.Set(2)
	tt.Pump()
	c = crop.Peek()
	if !approxEq(c.W, 10, 0.02) || !approxEq(c.X, 15, 0.05) {
		t.Fatalf("crop after zoom 2 = %+v, want x=15 w=10", c)
	}
	zoom.Set(100)
	tt.Pump()
	c = crop.Peek()
	if !approxEq(c.W, 5, 0.02) {
		t.Fatalf("crop W at max zoom clamp = %v, want 5", c.W)
	}
	zoom.Set(0)
	tt.Pump()
	c = crop.Peek()
	if !approxEq(c.W, 20, 0.02) {
		t.Fatalf("crop W at min zoom clamp = %v, want 20", c.W)
	}

	// Slider click changes zoom and updates crop.
	before := zoom.Peek()
	tt.ClickKey("ed-zoom")
	zNow := zoom.Peek()
	if !approxEq(zNow, before, 1e-9) && len(calls) == 0 {
		t.Fatal("slider change not tracked")
	}
	if zNow < 1 || zNow > 4 {
		t.Fatalf("slider zoom out of range: %v", zNow)
	}
	c = crop.Peek()
	if !approxEq(c.W, 20/zNow, 0.1) {
		t.Fatalf("crop W after slider = %v, want %v", c.W, 20/zNow)
	}

	// AX slider role and value are exposed.
	ax := tt.FindAX(ui.AXRoleSlider, "Avatar crop")
	if len(ax) != 1 || !ax[0].Enabled || ax[0].Value == "" {
		t.Fatalf("avatar editor AX = %+v", ax)
	}
	if calls[len(calls)-1] != crop.Peek() {
		t.Fatalf("last callback %+v != signal %+v", calls[len(calls)-1], crop.Peek())
	}

	// Pointer capture is released on pointer up.
	eng := tt.Engine()
	eng.HandleMouseDown(cx, cy, 0)
	if eng.PointerCapture() == nil {
		t.Fatal("expected pointer capture after mouse down")
	}
	eng.HandleMouseUp(cx, cy, 0)
	if eng.PointerCapture() != nil {
		t.Fatal("pointer capture not released on mouse up")
	}
	// Escape releases capture too.
	eng.HandleMouseDown(cx, cy, 0)
	if eng.PointerCapture() == nil {
		t.Fatal("expected pointer capture after second mouse down")
	}
	eng.HandleKey(ui.KeyEvent{Key: "Escape"})
	if eng.PointerCapture() != nil {
		t.Fatal("Escape did not release pointer capture")
	}
}

func TestAvatarEditorDisabledAndNilImage(t *testing.T) {
	img := makeTestImage(t, 40, 20)
	zoom := ui.NewSignal(1.0)
	crop := ui.NewSignal(CropRect{})
	calls := 0
	tt := ui.NewTester(func() {
		AvatarEditor(AvatarEditorOptions{
			Image:    img,
			Size:     100,
			Zoom:     zoom,
			Crop:     crop,
			OnCrop:   func(CropRect) { calls++ },
			Key:      "de",
			Disabled: true,
		})
	}, 400, 300)
	defer tt.Engine().Close()
	tt.Scene()
	viewport := tt.FindKey("de-viewport")
	b := viewport.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	tt.Drag(cx, cy, cx+40, cy+20)
	if calls != 0 || !crop.Peek().Empty() {
		t.Fatalf("disabled editor emitted crop: calls=%d crop=%+v", calls, crop.Peek())
	}
	if tt.Engine().PointerCapture() != nil {
		t.Fatal("disabled editor captured pointer")
	}
	viewport.RequestFocus()
	if tt.FocusedKey() != "" {
		t.Fatalf("disabled editor focused: %q", tt.FocusedKey())
	}
	tt.Press("+")
	if !approxEq(zoom.Peek(), 1, 1e-9) {
		t.Fatalf("disabled editor changed zoom: %v", zoom.Peek())
	}
	ax := tt.FindAX(ui.AXRoleSlider, "Avatar crop")
	if len(ax) != 1 || ax[0].Enabled {
		t.Fatalf("disabled editor AX = %+v", ax)
	}

	// Nil image is inert and does not panic on drag/key.
	zoom2 := ui.NewSignal(1.0)
	calls2 := 0
	ttNil := ui.NewTester(func() {
		AvatarEditor(AvatarEditorOptions{
			Size:   80,
			Zoom:   zoom2,
			OnCrop: func(CropRect) { calls2++ },
			Key:    "nil",
		})
	}, 300, 300)
	defer ttNil.Engine().Close()
	ttNil.Scene()
	v := ttNil.FindKey("nil-viewport")
	vb := v.Bounds()
	ttNil.Drag(vb.X+10, vb.Y+10, vb.X+50, vb.Y+30)
	ttNil.FindKey("nil-viewport").RequestFocus()
	ttNil.Press("Right")
	if calls2 != 0 || !approxEq(zoom2.Peek(), 1, 1e-9) {
		t.Fatalf("nil image editor interacted: calls=%d zoom=%v", calls2, zoom2.Peek())
	}
}
