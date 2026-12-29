package app

import "math"

// Point is an integer point in screen coordinates with a top-left origin.
type Point struct {
	X, Y int
}

// SwipeDirection identifies a trackpad swipe direction for Config.OnSwipe.
type SwipeDirection uint8

const (
	// SwipeLeft is a leftward trackpad swipe (deltaX < 0).
	SwipeLeft SwipeDirection = iota
	// SwipeRight is a rightward trackpad swipe (deltaX > 0).
	SwipeRight
	// SwipeUp is an upward trackpad swipe (deltaY > 0 in Cocoa delta convention
	// or screen-up gesture; native reports dominant axis sign).
	SwipeUp
	// SwipeDown is a downward trackpad swipe (deltaY < 0 in AppKit delta convention).
	SwipeDown
)

// swipeDirectionFromDelta maps AppKit NSEvent swipe deltaX/deltaY to dominant
// direction (dx < 0 Left, dx > 0 Right, dy > 0 Up, dy < 0 Down). Returns false
// for near-zero deltas.
func swipeDirectionFromDelta(dx, dy float64) (SwipeDirection, bool) {
	ax, ay := dx, dy
	if ax < 0 {
		ax = -ax
	}
	if ay < 0 {
		ay = -ay
	}
	if ax < 1e-6 && ay < 1e-6 {
		return SwipeLeft, false
	}
	if ax >= ay {
		if dx < 0 {
			return SwipeLeft, true
		}
		return SwipeRight, true
	}
	if dy > 0 {
		return SwipeUp, true
	}
	return SwipeDown, true
}

// String returns a human-readable direction name.
func (d SwipeDirection) String() string {
	switch d {
	case SwipeLeft:
		return "Left"
	case SwipeRight:
		return "Right"
	case SwipeUp:
		return "Up"
	case SwipeDown:
		return "Down"
	default:
		return "Unknown"
	}
}

// TitleBarStyle selects the macOS title bar and content layout mode of a Window.
type TitleBarStyle uint8

const (
	// TitleBarDefault uses a standard opaque macOS title bar (default).
	TitleBarDefault TitleBarStyle = iota
	// TitleBarHidden hides the title bar background and text and lets content
	// extend to the top of the window (NSFullSizeContentViewWindowMask plus
	// transparent title bar), while keeping the standard traffic-light buttons
	// visible. Custom headers should reserve top padding for the traffic lights.
	TitleBarHidden
)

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
