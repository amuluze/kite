package ui

import "math"

// AffineTransform is a 2D affine transform mapping a point (x, y) to
// (A*x + C*y + Tx, B*x + D*y + Ty). In screen coordinates with a top-left
// origin, positive rotation angles rotate clockwise. The zero value is a
// singular matrix; use IdentityTransform for the identity transform.
type AffineTransform struct {
	A, B, C, D float64
	Tx, Ty     float64
}

// IdentityTransform returns the identity transform.
func IdentityTransform() AffineTransform {
	return AffineTransform{A: 1, D: 1}
}

// Translate returns a translation by (dx, dy) in points.
func Translate(dx, dy float64) AffineTransform {
	return AffineTransform{A: 1, D: 1, Tx: dx, Ty: dy}
}

// Scale returns a scaling by (sx, sy) about the coordinate origin (0, 0).
func Scale(sx, sy float64) AffineTransform {
	return AffineTransform{A: sx, D: sy}
}

// ScaleAround returns a scaling by (sx, sy) about point (cx, cy).
func ScaleAround(sx, sy, cx, cy float64) AffineTransform {
	return Translate(cx, cy).Mul(Scale(sx, sy)).Mul(Translate(-cx, -cy))
}

// Rotate returns a clockwise rotation by radians about the origin (0, 0)
// in screen top-left coordinates.
func Rotate(radians float64) AffineTransform {
	s, c := math.Sincos(radians)
	return AffineTransform{A: c, B: s, C: -s, D: c}
}

// RotateAround returns a clockwise rotation by radians about point (cx, cy).
func RotateAround(radians, cx, cy float64) AffineTransform {
	return Translate(cx, cy).Mul(Rotate(radians)).Mul(Translate(-cx, -cy))
}

// IsIdentity reports whether t is within 1e-12 of the identity transform.
func (t AffineTransform) IsIdentity() bool {
	const eps = 1e-12
	return math.Abs(t.A-1) < eps && math.Abs(t.B) < eps &&
		math.Abs(t.C) < eps && math.Abs(t.D-1) < eps &&
		math.Abs(t.Tx) < eps && math.Abs(t.Ty) < eps
}

// Mul composes t with u, returning the transform that applies u first and
// then t (mathematical t∘u).
func (t AffineTransform) Mul(u AffineTransform) AffineTransform {
	return AffineTransform{
		A:  t.A*u.A + t.C*u.B,
		B:  t.B*u.A + t.D*u.B,
		C:  t.A*u.C + t.C*u.D,
		D:  t.B*u.C + t.D*u.D,
		Tx: t.A*u.Tx + t.C*u.Ty + t.Tx,
		Ty: t.B*u.Tx + t.D*u.Ty + t.Ty,
	}
}

// Inverse returns the inverse transform, or false when t is singular or
// contains non-finite values (|determinant| < 1e-12).
func (t AffineTransform) Inverse() (AffineTransform, bool) {
	if !finite6(t.A, t.B, t.C, t.D, t.Tx, t.Ty) {
		return AffineTransform{}, false
	}
	det := t.A*t.D - t.B*t.C
	if math.Abs(det) < 1e-12 {
		return AffineTransform{}, false
	}
	invDet := 1 / det
	return AffineTransform{
		A:  t.D * invDet,
		B:  -t.B * invDet,
		C:  -t.C * invDet,
		D:  t.A * invDet,
		Tx: (t.C*t.Ty - t.D*t.Tx) * invDet,
		Ty: (t.B*t.Tx - t.A*t.Ty) * invDet,
	}, true
}

// Apply transforms point (x, y) by t.
func (t AffineTransform) Apply(x, y float64) (float64, float64) {
	return t.A*x + t.C*y + t.Tx, t.B*x + t.D*y + t.Ty
}

// ApplyRect transforms the four corners of r and returns their axis-aligned
// bounding box in the target coordinate space.
func (t AffineTransform) ApplyRect(r Rect) Rect {
	x1, y1 := t.Apply(r.X, r.Y)
	x2, y2 := t.Apply(r.X+r.W, r.Y)
	x3, y3 := t.Apply(r.X, r.Y+r.H)
	x4, y4 := t.Apply(r.X+r.W, r.Y+r.H)
	minX := math.Min(math.Min(x1, x2), math.Min(x3, x4))
	maxX := math.Max(math.Max(x1, x2), math.Max(x3, x4))
	minY := math.Min(math.Min(y1, y2), math.Min(y3, y4))
	maxY := math.Max(math.Max(y1, y2), math.Max(y3, y4))
	return Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

// finite reports whether t has finite components and non-singular linear part.
func (t AffineTransform) finite() bool {
	return finite6(t.A, t.B, t.C, t.D, t.Tx, t.Ty)
}

func (t AffineTransform) invertible() bool {
	if !t.finite() {
		return false
	}
	return math.Abs(t.A*t.D-t.B*t.C) >= 1e-12
}

func finite6(vals ...float64) bool {
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func clampAlpha(v float64) float64 {
	if v < 0 || math.IsNaN(v) {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
