package media

import (
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

// CropRect is a source-pixel crop region computed by
// AvatarEditor. X and Y are the top-left source pixel coordinates, W and H are
// the crop dimensions in source pixels.
type CropRect struct {
	X, Y, W, H float64
}

// Empty reports whether the crop rectangle has no positive area
// or contains non-finite coordinates.
func (c CropRect) Empty() bool {
	for _, v := range []float64{c.X, c.Y, c.W, c.H} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return true
		}
	}
	return c.W <= 0 || c.H <= 0
}

// AvatarEditorOptions configures an AvatarEditor.
type AvatarEditorOptions struct {
	// Image is the source image being cropped; nil renders an inert viewport.
	Image *ui.Image
	// Size is the square viewport side in points (<= 0 defaults to 200).
	Size float64
	// Zoom is an optional zoom-factor signal (1 covers the viewport, higher
	// values crop a smaller source region). A private signal is used when nil.
	Zoom *ui.Signal[float64]
	// MinZoom and MaxZoom clamp the zoom factor. MinZoom is at least 1;
	// defaults are 1 and 4.
	MinZoom, MaxZoom float64
	// Crop receives each user-driven source crop update when non-nil.
	Crop *ui.Signal[CropRect]
	// OnCrop runs after each user-driven crop change when non-nil.
	OnCrop func(CropRect)
	// Disabled disables pointer, keyboard and slider editing.
	Disabled bool
	// Key prefixes the stable lookup keys for the viewport ("<key>-viewport")
	// and zoom slider ("<key>-zoom").
	Key string
	// Label overrides the accessible label ("Avatar crop" by default).
	Label string
}

// AvatarEditor returns an interactive square image cropper built
// on public Image, Canvas and pointer capture APIs. Dragging pans the image,
// the zoom slider or +/- keys adjust zoom, arrow keys pan, Home resets, and
// pan/zoom are clamped so the crop window stays inside the source image.
// Pointer capture is released on pointer up, Escape, disable or detach through
// the core engine. CropRect values are reported in source pixels on each
// user-driven change.
func AvatarEditor(opts AvatarEditorOptions) *ui.Node {
	size := opts.Size
	if size <= 0 || math.IsNaN(size) || math.IsInf(size, 0) {
		size = 200
	}
	minZoom := opts.MinZoom
	if minZoom <= 0 || math.IsNaN(minZoom) || math.IsInf(minZoom, 0) {
		minZoom = 1
	}
	if minZoom < 1 {
		minZoom = 1
	}
	maxZoom := opts.MaxZoom
	if maxZoom <= 0 || math.IsNaN(maxZoom) || math.IsInf(maxZoom, 0) {
		maxZoom = 4
	}
	if maxZoom < minZoom {
		maxZoom = minZoom
	}

	img := opts.Image
	zoomSig := opts.Zoom
	if zoomSig == nil {
		zoomSig = ui.NewSignal(1.0)
	}
	cropSig := opts.Crop
	var iw, ih float64
	if img != nil {
		iw = float64(img.Width())
		ih = float64(img.Height())
	}

	clampZoom := func(z float64) float64 {
		if math.IsNaN(z) || math.IsInf(z, 0) {
			return minZoom
		}
		return clampFloat(z, minZoom, maxZoom)
	}
	scaleFor := func(z float64) float64 {
		if img == nil || iw <= 0 || ih <= 0 {
			return 0
		}
		base := math.Max(size/iw, size/ih)
		return base * z
	}
	zoom := clampZoom(zoomSig.Peek())
	panX, panY := 0.0, 0.0

	centeredPan := func(z float64) (float64, float64) {
		s := scaleFor(z)
		if s <= 0 {
			return 0, 0
		}
		return (size - iw*s) / 2, (size - ih*s) / 2
	}
	clampPan := func() {
		s := scaleFor(zoom)
		if s <= 0 {
			panX, panY = 0, 0
			return
		}
		sw, sh := iw*s, ih*s
		if sw > size {
			panX = clampFloat(panX, size-sw, 0)
		} else {
			panX = (size - sw) / 2
		}
		if sh > size {
			panY = clampFloat(panY, size-sh, 0)
		} else {
			panY = (size - sh) / 2
		}
	}
	cropOf := func() CropRect {
		s := scaleFor(zoom)
		if img == nil || s <= 0 || iw <= 0 || ih <= 0 {
			return CropRect{}
		}
		w := size / s
		h := size / s
		if w > iw {
			w = iw
		}
		if h > ih {
			h = ih
		}
		x := clampFloat(-panX/s, 0, math.Max(0, iw-w))
		y := clampFloat(-panY/s, 0, math.Max(0, ih-h))
		return CropRect{X: x, Y: y, W: w, H: h}
	}
	panX, panY = centeredPan(zoom)
	clampPan()

	var viewport *ui.Node
	stateRev := ui.NewSignal(0)
	lastCrop := CropRect{}
	emitted := false
	emit := func() {
		if viewport != nil {
			viewport.Repaint()
		}
		if img == nil {
			return
		}
		c := cropOf()
		if emitted && c == lastCrop {
			return
		}
		lastCrop = c
		emitted = true
		stateRev.Update(func(v int) int { return v + 1 })
		if cropSig != nil {
			cropSig.Set(c)
		}
		if opts.OnCrop != nil {
			opts.OnCrop(c)
		}
	}
	applyZoomState := func(target float64, preserveCenter bool) bool {
		target = clampZoom(target)
		if target == zoom {
			return false
		}
		oldScale := scaleFor(zoom)
		cx, cy := 0.0, 0.0
		if preserveCenter && oldScale > 0 {
			cx = (size/2 - panX) / oldScale
			cy = (size/2 - panY) / oldScale
		}
		zoom = target
		if preserveCenter && oldScale > 0 {
			s := scaleFor(zoom)
			panX = size/2 - cx*s
			panY = size/2 - cy*s
		} else {
			panX, panY = centeredPan(zoom)
		}
		clampPan()
		return true
	}
	applyZoomFromSignal := func(v float64) {
		if opts.Disabled || img == nil {
			return
		}
		if applyZoomState(v, true) {
			emit()
		}
	}
	setZoom := func(target float64) {
		if img == nil {
			return
		}
		nv := clampZoom(target)
		if nv != zoom {
			applyZoomState(nv, true)
			emit()
		}
		if zoomSig.Peek() != nv {
			zoomSig.Set(nv)
		}
	}
	reset := func() {
		if img == nil {
			return
		}
		applyZoomState(1, false)
		panX, panY = centeredPan(zoom)
		clampPan()
		emit()
		if zoomSig.Peek() != zoom {
			zoomSig.Set(zoom)
		}
	}

	dragging := false
	var lastX, lastY float64

	label := opts.Label
	if label == "" {
		label = "Avatar crop"
	}

	root := ui.Column().Width(size).Gap(ui.DefaultTheme.Metrics.SpaceSM).
		Style(ui.Disabled(opts.Disabled))
	withKey(root, opts.Key)
	root.Children(func() {
		viewport = ui.Scroll().
			Key(childKey(opts.Key, "viewport")).
			Width(size).Height(size).
			Background(ui.ThemeSurfaceAlt).
			Focusable(!opts.Disabled).
			Role(ui.AXRoleSlider).
			AccessibilityLabel(label).
			AccessibilityHint("Drag to pan, arrow keys to pan, plus or minus to zoom, Home to reset").
			AccessibilityValue(func() string {
				_ = stateRev.Get()
				c := cropOf()
				return fmt.Sprintf("Crop %.0f,%.0f %.0fx%.0f", math.Round(c.X), math.Round(c.Y), math.Round(c.W), math.Round(c.H))
			})
		viewport.DrawOver(func(c *ui.Canvas, r ui.Rect) {
			if viewport.IsFocused() && !opts.Disabled {
				c.StrokeRect(r.Inset(1), c.Theme().Focus, 2)
			}
		})
		viewport.OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled || img == nil {
				return false
			}
			step := size / 10
			switch ev.Key {
			case "Left":
				panX += step
				clampPan()
				emit()
				return true
			case "Right":
				panX -= step
				clampPan()
				emit()
				return true
			case "Up":
				panY += step
				clampPan()
				emit()
				return true
			case "Down":
				panY -= step
				clampPan()
				emit()
				return true
			case "+", "=", "Add", "Plus":
				setZoom(zoom * 1.1)
				return true
			case "-", "_", "Subtract", "Minus":
				setZoom(zoom / 1.1)
				return true
			case "Home":
				reset()
				return true
			}
			switch ev.Text {
			case "+", "=":
				setZoom(zoom * 1.1)
				return true
			case "-", "_":
				setZoom(zoom / 1.1)
				return true
			}
			return false
		})
		viewport.Children(func() {
			box := ui.Column().Width(size).Height(size)
			box.Draw(func(c *ui.Canvas, r ui.Rect) {
				if img == nil || iw <= 0 || ih <= 0 {
					return
				}
				s := scaleFor(zoom)
				if s <= 0 {
					return
				}
				c.DrawImage(img, ui.Rect{X: panX, Y: panY, W: iw * s, H: ih * s}, ui.FitStretch)
			})
			box.OnPointerDown(func(ev ui.PointerEvent) bool {
				if opts.Disabled || img == nil {
					return false
				}
				dragging = true
				lastX, lastY = ev.LocalX, ev.LocalY
				if viewport != nil {
					viewport.RequestFocus()
				}
				return true
			}).OnPointerMove(func(ev ui.PointerEvent) bool {
				if !dragging || opts.Disabled || img == nil {
					return false
				}
				dx := ev.LocalX - lastX
				dy := ev.LocalY - lastY
				lastX, lastY = ev.LocalX, ev.LocalY
				if dx == 0 && dy == 0 {
					return true
				}
				panX += dx
				panY += dy
				clampPan()
				emit()
				return true
			}).OnPointerUp(func(ev ui.PointerEvent) bool {
				if !dragging {
					return false
				}
				dragging = false
				return true
			})
		})

		slider := ui.Slider(zoomSig, minZoom, maxZoom).
			Key(childKey(opts.Key, "zoom")).
			Width(size).
			Step(0.05).
			AccessibilityLabel("Zoom")
		_ = slider

		ui.Bind(func() float64 { return zoomSig.Get() }, applyZoomFromSignal)
	})
	return root
}
