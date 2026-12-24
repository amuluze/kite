package ui

import "math"

// FillRule determines which regions of a path are inside for filling and
// hit-testing.
type FillRule uint8

const (
	// FillNonZero is the non-zero winding rule (default).
	FillNonZero FillRule = iota
	// FillEvenOdd is the even-odd parity rule.
	FillEvenOdd
)

// LineCap styles the ends of open stroked subpaths.
type LineCap uint8

const (
	// CapButt cuts stroke ends flat at the endpoint (default).
	CapButt LineCap = iota
	// CapRound extends stroke ends with a semicircle.
	CapRound
	// CapSquare extends stroke ends with a square.
	CapSquare
)

// LineJoin styles the corners between connected stroked segments.
type LineJoin uint8

const (
	// JoinMiter joins corners to a sharp point (default).
	JoinMiter LineJoin = iota
	// JoinRound joins corners with a circular arc.
	JoinRound
	// JoinBevel joins corners with a flat bevel.
	JoinBevel
)

// PathStyle describes how a path is filled and stroked by OpPath. FillColor
// fills the path when FillColor.A > 0; StrokeColor and StrokeWidth stroke it
// when StrokeWidth > 0 and StrokeColor.A > 0. Fill runs before stroke.
type PathStyle struct {
	FillColor   Color
	FillRule    FillRule
	StrokeColor Color
	StrokeWidth float64
	LineCap     LineCap
	LineJoin    LineJoin
	Dash        []float64
	DashPhase   float64
}

// Shadow is an outer drop shadow around a rounded rectangle of shape bounds.
// Spread expands the source shape outward before applying Blur and Offset.
type Shadow struct {
	Color           Color
	Blur, OffsetX   float64
	OffsetY, Spread float64
}

// GradientStop is a color stop in a LinearGradient at Position in [0, 1].
type GradientStop struct {
	Color    Color
	Position float64
}

// LinearGradient interpolates Stops along a line defined in normalized
// coordinates of the target Op.Rect: StartX/StartY and EndX/EndY are fractions
// of Op.Rect's width and height (so (0,0) to (1,0) runs left-to-right).
type LinearGradient struct {
	StartX, StartY float64
	EndX, EndY     float64
	Stops          []GradientStop
}

// EffectiveStops returns a copy of g.Stops clamped to Position [0, 1] and sorted
// in ascending Position order (stable for equal positions). An empty Stops list
// yields a single transparent stop at position 0.
func (g LinearGradient) EffectiveStops() []GradientStop {
	if len(g.Stops) == 0 {
		return []GradientStop{{Color: ColorClear, Position: 0}}
	}
	out := make([]GradientStop, len(g.Stops))
	for i, s := range g.Stops {
		p := s.Position
		if math.IsNaN(p) || p < 0 {
			p = 0
		}
		if p > 1 {
			p = 1
		}
		out[i] = GradientStop{Color: s.Color, Position: p}
	}
	// Insertion sort keeps equal positions in input order and is tiny for stops.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Position < out[j-1].Position; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// PathCommandKind identifies a vector command in Path.Commands.
type PathCommandKind uint8

const (
	// PathCmdMove starts a subpath at (X0, Y0).
	PathCmdMove PathCommandKind = iota
	// PathCmdLine draws a straight segment to (X0, Y0).
	PathCmdLine
	// PathCmdQuad adds a quadratic curve with control (X0, Y0) ending at (X1, Y1).
	PathCmdQuad
	// PathCmdCubic adds a cubic curve with controls (X0, Y0), (X1, Y1) ending at (X2, Y2).
	PathCmdCubic
	// PathCmdClose closes the current subpath.
	PathCmdClose
)

// PathCommand is one platform-independent path instruction. Coordinates use
// top-left screen units (points): PathCmdMove and PathCmdLine use X0, Y0;
// PathCmdQuad uses control (X0, Y0) and end (X1, Y1); PathCmdCubic uses
// controls (X0, Y0), (X1, Y1) and end (X2, Y2).
type PathCommand struct {
	Kind   PathCommandKind
	X0, Y0 float64
	X1, Y1 float64
	X2, Y2 float64
}

type pathCmd = PathCommand

// Path is an immutable-style, platform-independent vector path value type.
// Geometry methods have value receivers and copy the command list on write,
// so branching from a shared base Path never mutates previously built values.
// Storing a Path in a Scene copies only a small slice header; commands are
// never shared with CoreGraphics pointers.
type Path struct {
	cmds []pathCmd
	hash uint64
}

func (p Path) appended(c PathCommand) Path {
	next := make([]PathCommand, len(p.cmds), len(p.cmds)+1)
	copy(next, p.cmds)
	next = append(next, c)
	// Incremental FNV-1a over command kind and IEEE-754 coordinate bits keeps
	// Hash O(1) per builder call and O(1) per draw lookup.
	h := uint64(14695981039346656037)
	if len(p.cmds) > 0 {
		h = p.Hash()
	}
	h = hashOnePathCmd(h, c)
	return Path{cmds: next, hash: h}
}

// Hash returns a deterministic 64-bit content hash of the path's commands
// (an empty path hashes to 0). Backends may use it as a cache key for derived
// native path objects without inspecting commands every frame.
func (p Path) Hash() uint64 {
	if len(p.cmds) == 0 {
		return 0
	}
	if p.hash != 0 {
		return p.hash
	}
	return hashPathCmds(p.cmds)
}

func hashOnePathCmd(h uint64, c pathCmd) uint64 {
	h ^= uint64(c.Kind)
	h *= 1099511628211
	for _, v := range [6]float64{c.X0, c.Y0, c.X1, c.Y1, c.X2, c.Y2} {
		h ^= math.Float64bits(v)
		h *= 1099511628211
	}
	return h
}

func hashPathCmds(cmds []pathCmd) uint64 {
	h := uint64(14695981039346656037)
	for _, c := range cmds {
		h = hashOnePathCmd(h, c)
	}
	return h
}

// Commands returns a read-only view of p's command slice in insertion order.
// Callers (such as rendering backends) must not modify the returned slice.
// It allocates nothing and is safe to call per frame.
func (p Path) Commands() []PathCommand { return p.cmds }

// Empty reports whether p contains no drawing commands.
func (p Path) Empty() bool { return len(p.cmds) == 0 }

// MoveTo starts a new subpath at (x, y).
func (p Path) MoveTo(x, y float64) Path {
	return p.appended(PathCommand{Kind: PathCmdMove, X0: x, Y0: y})
}

// LineTo adds a straight line from the current point to (x, y).
func (p Path) LineTo(x, y float64) Path {
	return p.appended(PathCommand{Kind: PathCmdLine, X0: x, Y0: y})
}

// QuadTo adds a quadratic Bezier curve with control point (cx, cy) ending at (x, y).
func (p Path) QuadTo(cx, cy, x, y float64) Path {
	return p.appended(PathCommand{Kind: PathCmdQuad, X0: cx, Y0: cy, X1: x, Y1: y})
}

// CubicTo adds a cubic Bezier curve with control points (c1x, c1y) and (c2x, c2y)
// ending at (x, y).
func (p Path) CubicTo(c1x, c1y, c2x, c2y, x, y float64) Path {
	return p.appended(PathCommand{Kind: PathCmdCubic, X0: c1x, Y0: c1y, X1: c2x, Y1: c2y, X2: x, Y2: y})
}

// Close closes the current subpath with a straight line back to its start.
func (p Path) Close() Path {
	return p.appended(PathCommand{Kind: PathCmdClose})
}

// Rect appends an axis-aligned rectangle subpath.
func (p Path) Rect(r Rect) Path {
	return p.MoveTo(r.X, r.Y).
		LineTo(r.X+r.W, r.Y).
		LineTo(r.X+r.W, r.Y+r.H).
		LineTo(r.X, r.Y+r.H).
		Close()
}

// Circle appends a full circle centered at (cx, cy) with radius r using four
// cubic Bezier segments. Negative or zero radius appends nothing.
func (p Path) Circle(cx, cy, r float64) Path {
	if r <= 0 || math.IsNaN(r) {
		return p
	}
	const k = 0.5522847498307936
	kr := k * r
	return p.MoveTo(cx+r, cy).
		CubicTo(cx+r, cy+kr, cx+kr, cy+r, cx, cy+r).
		CubicTo(cx-kr, cy+r, cx-r, cy+kr, cx-r, cy).
		CubicTo(cx-r, cy-kr, cx-kr, cy-r, cx, cy-r).
		CubicTo(cx+kr, cy-r, cx+r, cy-kr, cx+r, cy).
		Close()
}

// Arc appends a circular arc centered at (cx, cy) with radius r, interpolating
// angles from startRad to endRad (radians; in screen top-left coordinates 0 is
// +X and positive angles point toward +Y). Angles may increase or decrease; if
// the arc span is zero a zero-length point is added. Connects to the arc start
// with LineTo when a subpath is open, or starts a new subpath when empty.
func (p Path) Arc(cx, cy, r, startRad, endRad float64) Path {
	if r < 0 || math.IsNaN(r) || math.IsNaN(startRad) || math.IsNaN(endRad) {
		return p
	}
	span := endRad - startRad
	segs := int(math.Ceil(math.Abs(span) / (math.Pi / 2)))
	if segs < 1 {
		segs = 1
	}
	if segs > 512 {
		segs = 512
	}
	sx, sy := cx+r*math.Cos(startRad), cy+r*math.Sin(startRad)
	if p.Empty() {
		p = p.MoveTo(sx, sy)
	} else {
		p = p.LineTo(sx, sy)
	}
	for i := 0; i < segs; i++ {
		a0 := startRad + span*float64(i)/float64(segs)
		a1 := startRad + span*float64(i+1)/float64(segs)
		d := a1 - a0
		alpha := 4.0 / 3.0 * math.Tan(d/4)
		c1x := cx + r*(math.Cos(a0)-alpha*math.Sin(a0))
		c1y := cy + r*(math.Sin(a0)+alpha*math.Cos(a0))
		c2x := cx + r*(math.Cos(a1)+alpha*math.Sin(a1))
		c2y := cy + r*(math.Sin(a1)-alpha*math.Cos(a1))
		ex := cx + r*math.Cos(a1)
		ey := cy + r*math.Sin(a1)
		p = p.CubicTo(c1x, c1y, c2x, c2y, ex, ey)
	}
	return p
}

// Bounds returns the axis-aligned bounds enclosing path endpoints and curve
// control points (a conservative hull bound that is exact for Circle).
func (p Path) Bounds() Rect {
	if len(p.cmds) == 0 {
		return Rect{}
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	add := func(x, y float64) {
		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x)
		maxY = math.Max(maxY, y)
	}
	for _, c := range p.cmds {
		switch c.Kind {
		case PathCmdMove, PathCmdLine:
			add(c.X0, c.Y0)
		case PathCmdQuad:
			add(c.X0, c.Y0)
			add(c.X1, c.Y1)
		case PathCmdCubic:
			add(c.X0, c.Y0)
			add(c.X1, c.Y1)
			add(c.X2, c.Y2)
		}
	}
	if math.IsInf(minX, 0) {
		return Rect{}
	}
	return Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

type flatPoly struct {
	pts    []point2
	closed bool
}

type point2 struct{ x, y float64 }

func (p Path) flatten() []flatPoly {
	if len(p.cmds) == 0 {
		return nil
	}
	var polys []flatPoly
	var cur []point2
	var startX, startY, lastX, lastY float64
	flush := func(closed bool) {
		if len(cur) >= 2 {
			polys = append(polys, flatPoly{pts: cur, closed: closed})
		}
		cur = nil
	}
	for _, c := range p.cmds {
		switch c.Kind {
		case PathCmdMove:
			flush(false)
			cur = append(cur, point2{c.X0, c.Y0})
			startX, startY = c.X0, c.Y0
			lastX, lastY = c.X0, c.Y0
		case PathCmdLine:
			if cur == nil {
				cur = append(cur, point2{lastX, lastY})
			}
			cur = append(cur, point2{c.X0, c.Y0})
			lastX, lastY = c.X0, c.Y0
		case PathCmdQuad:
			if cur == nil {
				cur = append(cur, point2{lastX, lastY})
			}
			for i := 1; i <= 24; i++ {
				t := float64(i) / 24
				mt := 1 - t
				x := mt*mt*lastX + 2*mt*t*c.X0 + t*t*c.X1
				y := mt*mt*lastY + 2*mt*t*c.Y0 + t*t*c.Y1
				cur = append(cur, point2{x, y})
			}
			lastX, lastY = c.X1, c.Y1
		case PathCmdCubic:
			if cur == nil {
				cur = append(cur, point2{lastX, lastY})
			}
			for i := 1; i <= 24; i++ {
				t := float64(i) / 24
				mt := 1 - t
				x := mt*mt*mt*lastX + 3*mt*mt*t*c.X0 + 3*mt*t*t*c.X1 + t*t*t*c.X2
				y := mt*mt*mt*lastY + 3*mt*mt*t*c.Y0 + 3*mt*t*t*c.Y1 + t*t*t*c.Y2
				cur = append(cur, point2{x, y})
			}
			lastX, lastY = c.X2, c.Y2
		case PathCmdClose:
			if len(cur) > 0 {
				cur = append(cur, point2{startX, startY})
			}
			flush(true)
			lastX, lastY = startX, startY
			if len(p.cmds) > 0 {
				// Prepare next implicit subpath anchor at start point.
				cur = nil
			}
		}
	}
	flush(false)
	return polys
}

// Contains reports whether point (x, y) is inside the filled region of p under
// rule (default FillNonZero). Open subpaths are implicitly closed for filling,
// matching standard vector fill semantics.
func (p Path) Contains(x, y float64, rule ...FillRule) bool {
	r := FillNonZero
	if len(rule) > 0 {
		r = rule[0]
	}
	polys := p.flatten()
	winding := 0
	crossings := 0
	for _, poly := range polys {
		pts := poly.pts
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			x1, y1 := pts[j].x, pts[j].y
			x2, y2 := pts[i].x, pts[i].y
			if (y1 > y) != (y2 > y) {
				xi := x1 + (y-y1)*(x2-x1)/(y2-y1)
				if x < xi {
					crossings++
				}
			}
			// Standard winding-number upward/downward crossings with left-of-edge test.
			if y1 <= y {
				if y2 > y {
					// Upward crossing (in screen y-down coordinates dy > 0).
					if (x2-x1)*(y-y1)-(x-x1)*(y2-y1) > 0 {
						winding++
					}
				}
			} else if y2 <= y {
				// Downward crossing.
				if (x2-x1)*(y-y1)-(x-x1)*(y2-y1) < 0 {
					winding--
				}
			}
		}
	}
	if r == FillEvenOdd {
		return crossings%2 == 1
	}
	return winding != 0
}
