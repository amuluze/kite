package ui

const (
	scrollbarTrackSize = 10.0
	scrollbarThumbSize = 6.0
	scrollbarMinThumb  = 24.0
)

// scrollbarGeometry describes one overlay scrollbar inside a scroll
// container's content rectangle. Bars overlay content and do not change layout.
type scrollbarGeometry struct {
	axis      Direction
	track     Rect
	thumb     Rect
	maxOffset float64
}

func scrollbarGeometryFor(n *Node, axis Direction) (scrollbarGeometry, bool) {
	if n == nil || n.kind != kindScroll {
		return scrollbarGeometry{}, false
	}
	cr := n.contentRect()
	if cr.W <= 0 || cr.H <= 0 {
		return scrollbarGeometry{}, false
	}
	if axis == Vertical {
		if n.scrollMax <= 0 {
			return scrollbarGeometry{}, false
		}
		track := Rect{X: cr.X + cr.W - scrollbarTrackSize, Y: cr.Y, W: scrollbarTrackSize, H: cr.H}
		thumbLen := clamp(track.H*track.H/(track.H+n.scrollMax), min(scrollbarMinThumb, track.H), track.H)
		travel := max(0, track.H-thumbLen)
		thumbY := track.Y + travel*(clamp(n.scrollY, 0, n.scrollMax)/n.scrollMax)
		thumb := Rect{X: track.X + (track.W-scrollbarThumbSize)/2, Y: thumbY, W: scrollbarThumbSize, H: thumbLen}
		return scrollbarGeometry{axis: axis, track: track, thumb: thumb, maxOffset: n.scrollMax}, true
	}
	if n.scrollXMax <= 0 {
		return scrollbarGeometry{}, false
	}
	track := Rect{X: cr.X, Y: cr.Y + cr.H - scrollbarTrackSize, W: cr.W, H: scrollbarTrackSize}
	thumbLen := clamp(track.W*track.W/(track.W+n.scrollXMax), min(scrollbarMinThumb, track.W), track.W)
	travel := max(0, track.W-thumbLen)
	thumbX := track.X + travel*(clamp(n.scrollX, 0, n.scrollXMax)/n.scrollXMax)
	thumb := Rect{X: thumbX, Y: track.Y + (track.H-scrollbarThumbSize)/2, W: thumbLen, H: scrollbarThumbSize}
	return scrollbarGeometry{axis: axis, track: track, thumb: thumb, maxOffset: n.scrollXMax}, true
}

func (e *Engine) paintScrollbars(n *Node, th *Theme, s *Scene) {
	if scrollbarHidden(n) {
		return
	}
	for _, axis := range [2]Direction{Vertical, Horizontal} {
		g, ok := scrollbarGeometryFor(n, axis)
		if !ok {
			continue
		}
		thumbColor := th.Muted.WithAlpha(0.36)
		if e.scrollDrag == n && e.scrollDragAxis == axis {
			thumbColor = th.Muted.WithAlpha(0.62)
		}
		s.Ops = append(s.Ops,
			Op{Kind: OpRect, Rect: g.track, Radius: scrollbarTrackSize / 2, Color: th.Muted.WithAlpha(0.08)},
			Op{Kind: OpRect, Rect: g.thumb, Radius: scrollbarThumbSize / 2, Color: thumbColor},
		)
	}
}

func (e *Engine) beginScrollbarDrag(x, y float64) bool {
	chain := scrollChainAt(e.root, x, y)
	var target *Node
	var axis Direction
	var grab float64
	jump := false
	// Prefer grabbing a thumb before falling back to track-jump anywhere.
	for _, sc := range chain {
		if scrollbarHidden(sc) {
			continue
		}
		lx, ly := e.viewPointToLocal(sc, x, y)
		for _, ax := range [2]Direction{Vertical, Horizontal} {
			g, ok := scrollbarGeometryFor(sc, ax)
			if ok && g.thumb.Contains(lx, ly) {
				coord, thumbStart := ly, g.thumb.Y
				if ax == Horizontal {
					coord, thumbStart = lx, g.thumb.X
				}
				target, axis, grab = sc, ax, coord-thumbStart
				break
			}
		}
		if target != nil {
			break
		}
	}
	if target == nil {
		for _, sc := range chain {
			if scrollbarHidden(sc) {
				continue
			}
			lx, ly := e.viewPointToLocal(sc, x, y)
			for _, ax := range [2]Direction{Vertical, Horizontal} {
				g, ok := scrollbarGeometryFor(sc, ax)
				if ok && g.track.Contains(lx, ly) {
					thumbLen := g.thumb.W
					if ax == Vertical {
						thumbLen = g.thumb.H
					}
					target, axis, grab, jump = sc, ax, thumbLen/2, true
					break
				}
			}
			if target != nil {
				break
			}
		}
	}
	if target == nil {
		return false
	}
	e.cancelSmoothScrollForNode(target)
	scrollbarActivity(target, scrollbarIdleDelay)
	e.scrollDrag = target
	e.scrollDragAxis = axis
	e.scrollDragGrab = grab
	if jump {
		e.updateScrollbarDrag(x, y)
	} else {
		// Thumb keeps its grab point; repaint active state only.
		e.invalidateNow()
	}
	return true
}

func (e *Engine) updateScrollbarDrag(x, y float64) {
	s := e.scrollDrag
	if s == nil {
		return
	}
	g, ok := scrollbarGeometryFor(s, e.scrollDragAxis)
	if !ok {
		return
	}
	x, y = e.viewPointToLocal(s, x, y)
	coord, trackStart, trackLen := y, g.track.Y, g.track.H
	if e.scrollDragAxis == Horizontal {
		coord, trackStart, trackLen = x, g.track.X, g.track.W
	}
	thumbLen := g.thumb.H
	if e.scrollDragAxis == Horizontal {
		thumbLen = g.thumb.W
	}
	travel := trackLen - thumbLen
	if travel <= 0 {
		return
	}
	pos := clamp(coord-trackStart-e.scrollDragGrab, 0, travel)
	offset := pos / travel * g.maxOffset
	e.cancelSmoothScrollForNode(s)
	scrollbarActivity(s, scrollbarIdleDelay)
	if e.scrollDragAxis == Vertical {
		s.scrollY = offset
		s.scrollFollow = pos >= travel
	} else {
		s.scrollX = offset
	}
	e.markNodeLayout(s, false)
	e.invalidateNow()
}
