package ui

// Rect is a rectangle in points with a top-left origin.
type Rect struct {
	X, Y, W, H float64
}

// Contains reports whether (x, y) lies inside r.
func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Inset returns r shrunk by v on every side.
func (r Rect) Inset(v float64) Rect {
	return Rect{X: r.X + v, Y: r.Y + v, W: max(0, r.W-2*v), H: max(0, r.H-2*v)}
}
