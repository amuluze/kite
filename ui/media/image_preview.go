package media

import (
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

// ImagePreviewOptions configures an ImagePreview dialog.
type ImagePreviewOptions struct {
	// Image is the image to preview.
	Image *ui.Image
	// Open controls the preview dialog visibility; required for interactive
	// opening. When nil the preview cannot be opened.
	Open *ui.Signal[bool]
	// Title is the dialog title; non-empty titles also add a header close
	// button (key "ui-dialog-close").
	Title string
	// Zoom is an optional zoom signal; a private signal is used when nil.
	Zoom *ui.Signal[float64]
	// MinZoom and MaxZoom clamp the zoom factor (defaults 0.5 and 4).
	MinZoom, MaxZoom float64
	// Disabled prevents the dialog from opening and disables its controls.
	Disabled bool
	// Width is the dialog card width in points (defaults 560).
	Width float64
	// ViewportHeight is the image viewport height in points (defaults 320).
	ViewportHeight float64
	// OnClose runs when the preview closes (Escape, close button, scrim or
	// programmatic close) with the dialog close reason.
	OnClose func(ui.DialogCloseReason)
	// Key prefixes the keys of the viewport ("<key>-viewport"), zoom controls
	// ("<key>-zoom-out", "<key>-zoom", "<key>-zoom-in") and close button
	// ("<key>-close"), and assigns the root host key.
	Key string
	// Label overrides the accessible label ("Image preview" by default).
	Label string
}

// ImagePreview returns a host node that opens a modal image
// preview dialog bound to opts.Open. The dialog uses the core Dialog overlay
// (focus trap, Escape and scrim dismissal), shows the image with zoom controls
// (buttons, slider and percentage readout) and a close button. Button, slider
// and zoom values are bounded to [MinZoom, MaxZoom].
func ImagePreview(opts ImagePreviewOptions) *ui.Node {
	host := ui.Column()
	withKey(host, opts.Key)
	if opts.Disabled || opts.Open == nil {
		return host
	}

	m := ui.DefaultTheme.Metrics
	minZoom := opts.MinZoom
	if minZoom <= 0 || math.IsNaN(minZoom) || math.IsInf(minZoom, 0) {
		minZoom = 0.5
	}
	maxZoom := opts.MaxZoom
	if maxZoom <= 0 || math.IsNaN(maxZoom) || math.IsInf(maxZoom, 0) {
		maxZoom = 4
	}
	if maxZoom < minZoom {
		maxZoom = minZoom
	}
	zoomSig := opts.Zoom
	if zoomSig == nil {
		zoomSig = ui.NewSignal(1.0)
	}
	clampZoom := func(z float64) float64 {
		if math.IsNaN(z) || math.IsInf(z, 0) {
			return 1
		}
		return clampFloat(z, minZoom, maxZoom)
	}
	var viewport *ui.Node
	zoom := clampZoom(zoomSig.Peek())
	setZoom := func(target float64) {
		nv := clampZoom(target)
		if nv != zoom {
			zoom = nv
			if viewport != nil {
				viewport.Repaint()
			}
			if zoomSig.Peek() != nv {
				zoomSig.Set(nv)
			}
		}
	}

	cardWidth := opts.Width
	if cardWidth <= 0 {
		cardWidth = 560
	}
	viewportH := opts.ViewportHeight
	if viewportH <= 0 {
		viewportH = 320
	}
	contentW := cardWidth - 32 // Dialog card uses 16 pt horizontal padding per side.
	if contentW < 80 {
		contentW = 80
	}
	label := opts.Label
	if label == "" {
		label = "Image preview"
	}

	open := opts.Open
	host.Dialog(open, ui.DialogOptions{
		Title:   opts.Title,
		Width:   cardWidth,
		Height:  0,
		OnClose: opts.OnClose,
	}, func() {
		ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM).Children(func() {
			viewport = ui.Scroll().
				Key(childKey(opts.Key, "viewport")).
				Width(contentW).Height(viewportH).
				Background(ui.ThemeSurfaceAlt).
				Radius(m.RadiusControl).
				Role(ui.AXRoleGroup).
				AccessibilityLabel(label)
			viewport.Children(func() {
				box := ui.Column().Width(contentW).Height(viewportH)
				box.Draw(func(c *ui.Canvas, r ui.Rect) {
					if opts.Image == nil {
						return
					}
					iw := float64(opts.Image.Width())
					ih := float64(opts.Image.Height())
					if iw <= 0 || ih <= 0 {
						return
					}
					base := math.Min(contentW/iw, viewportH/ih)
					s := base * zoom
					if s <= 0 {
						return
					}
					w, h := iw*s, ih*s
					c.DrawImage(opts.Image, ui.Rect{
						X: (contentW - w) / 2,
						Y: (viewportH - h) / 2,
						W: w,
						H: h,
					}, ui.FitStretch)
				})
			})
			ui.Bind(func() float64 { return zoomSig.Get() }, func(v float64) {
				nv := clampZoom(v)
				if nv == zoom {
					return
				}
				zoom = nv
				if viewport != nil {
					viewport.Repaint()
				}
			})

			ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceSM).Children(func() {
				ui.Button("−").
					Key(childKey(opts.Key, "zoom-out")).
					AccessibilityLabel("Zoom out").
					OnClick(func() { setZoom(zoom - 0.25) })
				ui.Slider(zoomSig, minZoom, maxZoom).
					Key(childKey(opts.Key, "zoom")).
					Grow().
					Step(0.05).
					AccessibilityLabel("Zoom")
				ui.Button("+").
					Key(childKey(opts.Key, "zoom-in")).
					AccessibilityLabel("Zoom in").
					OnClick(func() { setZoom(zoom + 0.25) })
				ui.Text(func() string {
					z := clampZoom(zoomSig.Get())
					return fmt.Sprintf("%d%%", int(math.Round(z*100)))
				}).
					Width(56).
					TextAlign(ui.TextEnd).
					Foreground(ui.ThemeText)
				ui.Button("Close").
					Key(childKey(opts.Key, "close")).
					OnClick(func() {
						if open.Peek() {
							open.Set(false)
						}
					})
			})
		})
	})
	return host
}
