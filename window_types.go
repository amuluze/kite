package kite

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
