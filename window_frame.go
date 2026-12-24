package kite

import "math"

// frameRect represents a window frame rectangle in Cocoa bottom-left screen
// coordinates (points) used for persistence.
type frameRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"width"`
	H float64 `json:"height"`
}

type framePt struct {
	X, Y float64
}

func finiteNum(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func rectsOverlapArea(a, b frameRect) bool {
	w := math.Min(a.X+a.W, b.X+b.W) - math.Max(a.X, b.X)
	h := math.Min(a.Y+a.H, b.Y+b.H) - math.Max(a.Y, b.Y)
	return w > 0 && h > 0
}

// restoreFramePlan computes a safe on-screen window frame from a previously
// saved frame and the current visible screen frames (Cocoa bottom-left coords).
// If saved overlaps no visible screen (disconnected/scaled display change), it
// centers on the first visible screen; size is clamped to [minW,minH]..visible
// dimensions; partially off-screen positions are nudged inside the visible
// frame. Non-finite values fall back to the primary visible screen center.
func restoreFramePlan(saved frameRect, visible []frameRect, minW, minH float64) frameRect {
	if minW < 1 {
		minW = 1
	}
	if minH < 1 {
		minH = 1
	}
	if len(visible) == 0 {
		w, h := saved.W, saved.H
		if !finiteNum(w) || w < minW {
			w = minW
		}
		if !finiteNum(h) || h < minH {
			h = minH
		}
		x, y := saved.X, saved.Y
		if !finiteNum(x) {
			x = 0
		}
		if !finiteNum(y) {
			y = 0
		}
		return frameRect{X: x, Y: y, W: w, H: h}
	}

	clampW := func(vis frameRect, w, h float64) (float64, float64) {
		if !finiteNum(w) || w < minW {
			w = minW
		}
		if !finiteNum(h) || h < minH {
			h = minH
		}
		if w > vis.W {
			w = vis.W
		}
		if h > vis.H {
			h = vis.H
		}
		return w, h
	}

	// Find the visible screen that contains (or overlaps most of) saved frame.
	host := -1
	for i, v := range visible {
		if rectsOverlapArea(saved, v) {
			host = i
			break
		}
	}
	if host >= 0 && finiteNum(saved.X) && finiteNum(saved.Y) {
		vis := visible[host]
		w, h := clampW(vis, saved.W, saved.H)
		x, y := saved.X, saved.Y
		// Nudge inside the visible frame so title bar and content remain reachable.
		if x < vis.X {
			x = vis.X
		}
		if y < vis.Y {
			y = vis.Y
		}
		if x+w > vis.X+vis.W {
			x = vis.X + vis.W - w
		}
		if y+h > vis.Y+vis.H {
			y = vis.Y + vis.H - h
		}
		if x < vis.X {
			x = vis.X
		}
		if y < vis.Y {
			y = vis.Y
		}
		return frameRect{X: x, Y: y, W: w, H: h}
	}

	// Disconnected display or non-finite origin: center on the first visible screen.
	vis := visible[0]
	w, h := clampW(vis, saved.W, saved.H)
	return frameRect{
		X: vis.X + (vis.W-w)/2,
		Y: vis.Y + (vis.H-h)/2,
		W: w,
		H: h,
	}
}

// topLeftToCocoa converts a top-left primary-screen point and window frame height
// into a Cocoa bottom-left frame origin (screenH is primary screen height).
func topLeftToCocoa(p framePt, winH, screenH float64) framePt {
	return framePt{X: p.X, Y: screenH - p.Y - winH}
}

// cocoaToTopLeft converts a Cocoa bottom-left frame origin back to top-left
// primary-screen coordinates.
func cocoaToTopLeft(p framePt, winH, screenH float64) framePt {
	return framePt{X: p.X, Y: screenH - p.Y - winH}
}
