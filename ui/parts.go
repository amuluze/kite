package ui

// Part identifies a subregion of a composite widget for hit-testing or custom
// styling geometry (all returned in view points, same space as Bounds).
type Part string

const (
	PartTrack Part = "track"
	PartThumb Part = "thumb"
	PartFill  Part = "fill"
	PartBox   Part = "box"
	PartLabel Part = "label"
	PartArrow Part = "arrow"
)

// sliderGeometry computes the slider track, thumb and filled-portion rectangles
// shared by painting, PartRect and pointer-to-value hit testing.
func sliderGeometry(n *Node) (track, thumb, fill Rect, ok bool) {
	cr := n.contentRect()
	const thumbSize = 16.0
	frac := 0.0
	if n.sliderMax > n.sliderMin {
		frac = clamp((n.sliderValue-n.sliderMin)/(n.sliderMax-n.sliderMin), 0, 1)
	}
	if n.dir == Vertical {
		trackLen := cr.H - thumbSize
		if trackLen <= 0 || cr.W <= 0 {
			return Rect{}, Rect{}, Rect{}, false
		}
		cx := cr.X + cr.W/2
		track = Rect{X: cx - 2, Y: cr.Y + thumbSize/2, W: 4, H: trackLen}
		ty := track.Y + (1-frac)*trackLen // maximum at top, minimum at bottom
		thumb = Rect{X: cx - thumbSize/2, Y: ty - thumbSize/2, W: thumbSize, H: thumbSize}
		fill = Rect{X: track.X, Y: ty, W: 4, H: track.Y + trackLen - ty}
		return track, thumb, fill, true
	}
	trackLen := cr.W - thumbSize
	if trackLen <= 0 || cr.H <= 0 {
		return Rect{}, Rect{}, Rect{}, false
	}
	cy := cr.Y + cr.H/2
	track = Rect{X: cr.X + thumbSize/2, Y: cy - 2, W: trackLen, H: 4}
	tx := track.X + frac*trackLen
	thumb = Rect{X: tx - thumbSize/2, Y: cy - thumbSize/2, W: thumbSize, H: thumbSize}
	fill = Rect{X: track.X, Y: track.Y, W: tx - track.X, H: 4}
	return track, thumb, fill, true
}

func (e *Engine) setSliderFromPoint(n *Node, x, y float64) {
	track, _, _, ok := sliderGeometry(n)
	if !ok || e == nil {
		return
	}
	x, y = e.viewPointToLocal(n, x, y)
	frac := 0.0
	if n.dir == Vertical {
		if track.H > 0 {
			frac = (track.Y + track.H - y) / track.H
		}
	} else if track.W > 0 {
		frac = (x - track.X) / track.W
	}
	v := n.sliderMin + clamp(frac, 0, 1)*(n.sliderMax-n.sliderMin)
	e.setSliderValue(n, v)
}

// PartRect returns the current view-point rectangle of a widget subregion, if
// the node kind supports that part and it has non-empty layout. Supported pairs:
//   - Checkbox: PartBox (18x18 indicator), PartLabel (label text area)
//   - Switch: PartTrack (38x22 track), PartThumb (18x18 thumb), PartLabel
//   - Slider: PartTrack, PartThumb, PartFill (horizontal or Vertical())
//   - Progress: PartTrack, PartFill
//   - Select: PartLabel, PartArrow
func (n *Node) PartRect(p Part) (Rect, bool) {
	if n == nil || n.detached || n.engine == nil {
		return Rect{}, false
	}
	n.engine.ensureLayout()
	cr := n.contentRect()
	switch p {
	case PartBox:
		if n.kind != kindCheckbox {
			return Rect{}, false
		}
		const box = 18.0
		return Rect{X: cr.X, Y: cr.Y + (cr.H-box)/2, W: box, H: box}, true
	case PartLabel:
		switch n.kind {
		case kindCheckbox:
			gap := n.resolvedTheme().Metrics.SpaceSM
			const box = 18.0
			return Rect{X: cr.X + box + gap, Y: cr.Y, W: max(0, cr.W-box-gap), H: cr.H}, true
		case kindSwitch:
			gap := n.resolvedTheme().Metrics.SpaceSM
			const trackW, trackH = 38.0, 22.0
			return Rect{X: cr.X + trackW + gap, Y: cr.Y, W: max(0, cr.W-trackW-gap), H: max(0, cr.H)}, true
		case kindSelect:
			return Rect{X: cr.X, Y: cr.Y, W: max(0, cr.W-20), H: cr.H}, true
		}
	case PartTrack:
		switch n.kind {
		case kindSwitch:
			const trackW, trackH = 38.0, 22.0
			return Rect{X: cr.X, Y: cr.Y + (cr.H-trackH)/2, W: trackW, H: trackH}, true
		case kindSlider:
			track, _, _, ok := sliderGeometry(n)
			return track, ok
		case kindProgress:
			return cr, cr.W > 0 && cr.H > 0
		}
	case PartThumb:
		switch n.kind {
		case kindSwitch:
			const trackW, trackH, thumbSize = 38.0, 22.0, 18.0
			ty := cr.Y + (cr.H-trackH)/2
			thumbX := cr.X + 2
			if n.checkedFlag {
				thumbX = cr.X + trackW - 2 - thumbSize
			}
			return Rect{X: thumbX, Y: ty + (trackH-thumbSize)/2, W: thumbSize, H: thumbSize}, true
		case kindSlider:
			_, thumb, _, ok := sliderGeometry(n)
			return thumb, ok
		}
	case PartFill:
		switch n.kind {
		case kindSlider:
			_, _, fill, ok := sliderGeometry(n)
			return fill, ok
		case kindProgress:
			ratio := 0.0
			if n.progressMax > n.progressMin {
				ratio = clamp((n.progressVal-n.progressMin)/(n.progressMax-n.progressMin), 0, 1)
			}
			return Rect{X: cr.X, Y: cr.Y, W: cr.W * ratio, H: cr.H}, cr.H > 0
		}
	case PartArrow:
		if n.kind == kindSelect {
			return Rect{X: cr.X + cr.W - 20, Y: cr.Y, W: min(20, cr.W), H: cr.H}, cr.W > 0
		}
	}
	return Rect{}, false
}

// ItemRect returns the view-point rectangle of tab index i in a Tabs strip,
// matching item layout and tab hit testing. Returns false for other widget kinds
// or out-of-range indices.
func (n *Node) ItemRect(i int) (Rect, bool) {
	if n == nil || n.detached || n.kind != kindTabs || n.engine == nil {
		return Rect{}, false
	}
	n.engine.ensureLayout()
	if i < 0 || i >= len(n.options) {
		return Rect{}, false
	}
	rects := n.engine.tabItemRects(n)
	return rects[i], true
}
