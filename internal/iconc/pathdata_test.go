package iconc

import (
	"math"
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func mustPath(t *testing.T, d string) ui.Path {
	t.Helper()
	p, err := CompileSVG(`<svg xmlns="http://www.w3.org/2000/svg"><path d="` + d + `"/></svg>`)
	if err != nil {
		t.Fatalf("CompileSVG(%q) error: %v", d, err)
	}
	return p
}

func closeTo(t *testing.T, got, want float64, msg string) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("%s: got %v, want %v", msg, got, want)
	}
}

func TestPathDataImplicitLineToAndCompactNumbers(t *testing.T) {
	cmds := mustPath(t, "M10-10 20-5L.5.25z").Commands()
	if len(cmds) != 4 {
		t.Fatalf("got %d commands (%+v), want 4", len(cmds), cmds)
	}
	if cmds[0].Kind != ui.PathCmdMove || cmds[0].X0 != 10 || cmds[0].Y0 != -10 {
		t.Fatalf("cmd0 = %+v", cmds[0])
	}
	if cmds[1].Kind != ui.PathCmdLine || cmds[1].X0 != 20 || cmds[1].Y0 != -5 {
		t.Fatalf("cmd1 implicit L = %+v", cmds[1])
	}
	if cmds[2].Kind != ui.PathCmdLine || cmds[2].X0 != 0.5 || cmds[2].Y0 != 0.25 {
		t.Fatalf("cmd2 .5.25 = %+v", cmds[2])
	}
	if cmds[3].Kind != ui.PathCmdClose {
		t.Fatalf("cmd3 = %+v, want Close", cmds[3])
	}

	// Relative m: first pair relative to (0,0), subsequent pair relative lineto.
	cmds = mustPath(t, "m 10 10 5 5").Commands()
	if len(cmds) != 2 || cmds[0].X0 != 10 || cmds[0].Y0 != 10 || cmds[1].Kind != ui.PathCmdLine || cmds[1].X0 != 15 || cmds[1].Y0 != 15 {
		t.Fatalf("relative m implicit l = %+v", cmds)
	}

	// Implicit repetition without repeating command letter for H, V, C, Q, A, L.
	cmds = mustPath(t, "M0 0 H5 10 V20 30").Commands()
	if len(cmds) != 5 || cmds[2].X0 != 10 || cmds[2].Y0 != 0 || cmds[3].Y0 != 20 || cmds[4].X0 != 10 || cmds[4].Y0 != 30 {
		t.Fatalf("implicit H/V repeat = %+v", cmds)
	}
}

func TestPathDataCloseResetsCurrentPointAndScientificNotation(t *testing.T) {
	cmds := mustPath(t, "M10 20 L30 40 Z m5 6 l1e-3 -2.5E+2 z").Commands()
	if len(cmds) != 6 {
		t.Fatalf("got %d commands: %+v", len(cmds), cmds)
	}
	// After Z current point returns to subpath start (10,20), so m5 6 -> (15,26).
	closeTo(t, cmds[3].X0, 15, "post-Z relative moveto x")
	closeTo(t, cmds[3].Y0, 26, "post-Z relative moveto y")
	closeTo(t, cmds[4].X0, 15.001, "scientific l dx")
	closeTo(t, cmds[4].Y0, 26-250, "scientific l dy")

	// Numbers after Z/z without a command letter are rejected.
	if _, err := CompileSVG(`<svg><path d="M0 0 L1 1 Z 5 5"/></svg>`); err == nil {
		t.Fatal("expected error for numbers after Z")
	}
}

func TestPathDataSmoothCubicAndQuadReflection(t *testing.T) {
	cmds := mustPath(t, "M0 0 C1 2 3 4 5 6 S9 10 11 12").Commands()
	last := cmds[len(cmds)-1]
	closeTo(t, last.X0, 7, "S reflected ctrl1 x")
	closeTo(t, last.Y0, 8, "S reflected ctrl1 y")
	closeTo(t, last.X1, 9, "S ctrl2 x")
	closeTo(t, last.X2, 11, "S end x")

	// After a non-cubic command (L), S ctrl1 must equal current point.
	cmds = mustPath(t, "M0 0 C1 2 3 4 5 6 L6 7 S9 10 11 12").Commands()
	last = cmds[len(cmds)-1]
	closeTo(t, last.X0, 6, "S after L ctrl1 x = cur")
	closeTo(t, last.Y0, 7, "S after L ctrl1 y = cur")

	// S after S reflects the previous S's ctrl2.
	cmds = mustPath(t, "M0 0 S3 4 5 6 S9 10 11 12").Commands()
	last = cmds[len(cmds)-1]
	closeTo(t, last.X0, 7, "second S reflected ctrl1 x")
	closeTo(t, last.Y0, 8, "second S reflected ctrl1 y")

	// Q/T reflection: ctrl = 2*cur - prevCtrl.
	cmds = mustPath(t, "M0 0 Q2 4 6 8 T12 16 T20 24").Commands()
	if len(cmds) != 4 || cmds[1].Kind != ui.PathCmdQuad || cmds[2].Kind != ui.PathCmdQuad || cmds[3].Kind != ui.PathCmdQuad {
		t.Fatalf("expected 4 commands ending in 2 QuadTo, got %+v", cmds)
	}
	closeTo(t, cmds[2].X0, 10, "T1 reflected ctrl x") // 2*6 - 2 = 10
	closeTo(t, cmds[2].Y0, 12, "T1 reflected ctrl y") // 2*8 - 4 = 12
	// Previous T1 control was (10,12), cur is (12,16): reflected ctrl = (14, 20).
	closeTo(t, cmds[3].X0, 14, "T2 reflected ctrl x")
	closeTo(t, cmds[3].Y0, 20, "T2 reflected ctrl y")
	closeTo(t, cmds[3].X1, 20, "T2 end x")
	closeTo(t, cmds[3].Y1, 24, "T2 end y")

	// T after non-Q/T resets control to current point; also relative t after q.
	cmds = mustPath(t, "M5 5 Q6 7 10 10 l2 2 t4 6").Commands()
	last = cmds[len(cmds)-1]
	closeTo(t, last.X0, 12, "T after L ctrl x = cur (12)")
	closeTo(t, last.Y0, 12, "T after L ctrl y = cur (12)")
	closeTo(t, last.X1, 16, "relative t end x")
	closeTo(t, last.Y1, 18, "relative t end y")
}

func cubicAt(c ui.PathCommand, p0x, p0y, t float64) (float64, float64) {
	mt := 1 - t
	x := mt*mt*mt*p0x + 3*mt*mt*t*c.X0 + 3*mt*t*t*c.X1 + t*t*t*c.X2
	y := mt*mt*mt*p0y + 3*mt*mt*t*c.Y0 + 3*mt*t*t*c.Y1 + t*t*t*c.Y2
	return x, y
}

// refArc computes the SVG endpoint->center parameterization for testing arcs.
func refArc(x1, y1, rx, ry, phiDeg float64, fa, fs bool, x2, y2 float64) (cx, cy, t0, dt, rrx, rry float64) {
	phi := phiDeg * math.Pi / 180
	cosP, sinP := math.Cos(phi), math.Sin(phi)
	rx, ry = math.Abs(rx), math.Abs(ry)
	dx, dy := (x1-x2)/2, (y1-y2)/2
	xp := cosP*dx + sinP*dy
	yp := -sinP*dx + cosP*dy
	lam := xp*xp/(rx*rx) + yp*yp/(ry*ry)
	if lam > 1 {
		s := math.Sqrt(lam)
		rx *= s
		ry *= s
	}
	u := xp / rx
	v := yp / ry
	r2 := u*u + v*v
	coef := 0.0
	if d := 1 - r2; d > 1e-12 || d < -1e-12 {
		coef = math.Sqrt(math.Max(0, d/r2))
	}
	if fa == fs {
		coef = -coef
	}
	cxp := coef * rx * v
	cyp := -coef * ry * u
	cx = cosP*cxp - sinP*cyp + (x1+x2)/2
	cy = sinP*cxp + cosP*cyp + (y1+y2)/2
	u1x, u1y := (xp-cxp)/rx, (yp-cyp)/ry
	u2x, u2y := (-xp-cxp)/rx, (-yp-cyp)/ry
	t0 = math.Atan2(u1y, u1x)
	dt = math.Atan2(u1x*u2y-u1y*u2x, u1x*u2x+u1y*u2y)
	if !fs && dt > 0 {
		dt -= 2 * math.Pi
	} else if fs && dt < 0 {
		dt += 2 * math.Pi
	}
	return cx, cy, t0, dt, rx, ry
}

func arcPoint(cx, cy, rx, ry, phi, ang float64) (float64, float64) {
	cosP, sinP := math.Cos(phi), math.Sin(phi)
	ux, uy := math.Cos(ang), math.Sin(ang)
	return cx + rx*cosP*ux - ry*sinP*uy, cy + rx*sinP*ux + ry*cosP*uy
}

func distToRefArc(x, y, cx, cy, rx, ry, phi, t0, t1 float64) float64 {
	best := math.Inf(1)
	const steps = 8000
	for i := 0; i <= steps; i++ {
		ang := t0 + (t1-t0)*float64(i)/steps
		px, py := arcPoint(cx, cy, rx, ry, phi, ang)
		d := math.Hypot(x-px, y-py)
		if d < best {
			best = d
		}
	}
	return best
}

func assertArcNearReference(t *testing.T, d string, sx, sy, rx, ry, phiDeg float64, fa, fs bool, ex, ey float64) {
	t.Helper()
	cmds := mustPath(t, d).Commands()
	if len(cmds) < 2 || cmds[0].Kind != ui.PathCmdMove {
		t.Fatalf("expected move followed by arc commands for %q, got %+v", d, cmds)
	}
	cx, cy, t0, dt, rrx, rry := refArc(sx, sy, rx, ry, phiDeg, fa, fs, ex, ey)
	var cubics []ui.PathCommand
	for _, c := range cmds[1:] {
		if c.Kind != ui.PathCmdCubic {
			t.Fatalf("%q: unexpected non-cubic command %+v in arc", d, c)
		}
		cubics = append(cubics, c)
	}
	wantSegs := int(math.Ceil(math.Abs(dt)/(math.Pi/2) - 1e-9))
	if len(cubics) < wantSegs {
		t.Fatalf("%q: got %d cubic segments, fewer than %d needed for <=90 deg split of sweep %.3f rad", d, len(cubics), wantSegs, dt)
	}
	if math.Abs(dt) > math.Pi/2 && len(cubics) < 2 {
		t.Fatalf("%q: sweep >90 deg must split into multiple segments", d)
	}
	phi := phiDeg * math.Pi / 180
	angOf := func(x, y float64) float64 {
		dx, dy := x-cx, y-cy
		ux := (math.Cos(phi)*dx + math.Sin(phi)*dy) / rrx
		uy := (-math.Sin(phi)*dx + math.Cos(phi)*dy) / rry
		return math.Atan2(uy, ux)
	}
	segSpan := func(a, b float64) float64 {
		// Signed minimal angular delta in (-pi, pi].
		return math.Atan2(math.Sin(b-a), math.Cos(b-a))
	}
	px, py := sx, sy
	maxErr := 0.0
	for i, c := range cubics {
		a0, a1 := angOf(px, py), angOf(c.X2, c.Y2)
		span := segSpan(a0, a1)
		if math.Abs(span) > math.Pi/2+1e-4 {
			t.Fatalf("%q segment %d angular span = %.4f rad, exceeds pi/2", d, i, span)
		}
		if span*dt <= 0 {
			t.Fatalf("%q segment %d goes wrong sweep direction: span=%v dt=%v", d, i, span, dt)
		}
		for k := 0; k <= 8; k++ {
			frac := float64(k) / 8
			qx, qy := cubicAt(c, px, py, frac)
			dist := distToRefArc(qx, qy, cx, cy, rrx, rry, phi, t0, t0+dt)
			if dist > maxErr {
				maxErr = dist
			}
			if dist >= 0.05 {
				t.Fatalf("%q segment %d t=%.3f point (%v,%v) distance to reference arc = %.5f >= 0.05", d, i, frac, qx, qy, dist)
			}
		}
		px, py = c.X2, c.Y2
	}
	last := cubics[len(cubics)-1]
	closeTo(t, last.X2, ex, "arc final x")
	closeTo(t, last.Y2, ey, "arc final y")
	t.Logf("arc %q max sample deviation = %.6f user units (limit 0.05)", d, maxErr)
}

func TestPathDataArcCompactFlagsAndMultiSegmentAccuracy(t *testing.T) {
	// Compact flags: large-arc=0, sweep=1 packed as "01", followed immediately by x=1 y=1.
	cmds := mustPath(t, "M0 0 a1 1 0 011 1").Commands()
	cx, cy, _, _, _, _ := refArc(0, 0, 1, 1, 0, false, true, 1, 1)
	closeTo(t, cx, 0, "compact arc center x")
	closeTo(t, cy, 1, "compact arc center y")
	last := cmds[len(cmds)-1]
	if last.Kind != ui.PathCmdCubic {
		t.Fatalf("expected CubicTo for arc, got %+v", last)
	}
	for i, c := range cmds[1:] {
		for k := 0; k <= 4; k++ {
			px, py := cubicAt(c, 0, 0, float64(k)/4)
			_ = i
			rad := math.Hypot(px-cx, py-cy)
			if math.Abs(rad-1) > 0.01 {
				t.Fatalf("sample point (%v,%v) radius from center (%v,%v) = %v, want ~1", px, py, cx, cy, rad)
			}
		}
	}

	// Sweep > 90 degrees, rotated ellipse, negative/large radii, negative sweep.
	assertArcNearReference(t, "M 10 10 A 40 20 30 1 1 80 60", 10, 10, 40, 20, 30, true, true, 80, 60)
	assertArcNearReference(t, "M 10 10 A 40 20 -25 1 0 75 55", 10, 10, 40, 20, -25, true, false, 75, 55)
	assertArcNearReference(t, "M0 0 a30 12 15 0 1 40 10", 0, 0, 30, 12, 15, false, true, 40, 10)
	assertArcNearReference(t, "M0 0 A2 2 0 1 1 20 0", 0, 0, 2, 2, 0, true, true, 20, 0)         // radii too small -> Lambda scaling
	assertArcNearReference(t, "M0 0 a-5 -8 60 0 0 12 -4", 0, 0, 5, 8, 60, false, false, 12, -4) // negative radii take abs

	// Sensitivity check on the reference metric: chord midpoint of a curved arc is far from arc.
	cx, cy, t0, dt, rrx, rry := refArc(10, 10, 40, 20, 30, true, true, 80, 60)
	midX, midY := (10.0+80)/2, (10.0+60)/2
	if distToRefArc(midX, midY, cx, cy, rrx, rry, 30*math.Pi/180, t0, t0+dt) < 1 {
		t.Fatal("reference metric failed to distinguish chord from arc")
	}
}

func TestPathDataArcDegenerateAndErrors(t *testing.T) {
	// rx=0 or ry=0 -> straight LineTo.
	cmds := mustPath(t, "M1 2 A 0 5 0 0 1 10 20").Commands()
	if len(cmds) != 2 || cmds[1].Kind != ui.PathCmdLine || cmds[1].X0 != 10 || cmds[1].Y0 != 20 {
		t.Fatalf("rx=0 arc should emit LineTo: %+v", cmds)
	}
	cmds = mustPath(t, "M1 2 A 5 0 0 0 1 10 20").Commands()
	if len(cmds) != 2 || cmds[1].Kind != ui.PathCmdLine {
		t.Fatalf("ry=0 arc should emit LineTo: %+v", cmds)
	}
	// Identical endpoints -> arc omitted.
	cmds = mustPath(t, "M5 5 A 10 10 0 0 1 5 5 L6 6").Commands()
	if len(cmds) != 2 || cmds[1].Kind != ui.PathCmdLine || cmds[1].X0 != 6 {
		t.Fatalf("zero-length arc should emit nothing: %+v", cmds)
	}

	badDs := []string{
		"M 10",                 // missing y
		"M0 0 L 10",            // short lineto
		"M0 0 C 1 2 3 4 5",     // short cubic
		"M0 0 B 1 2 3",         // unknown command
		"10 20 L 3 4",          // starts with number
		"M0 0 A 1 1 0 2 0 5 5", // flag 2 invalid
		"M0 0 A 1 1 0 0 2 5 5", // second flag 2 invalid
		"M0 0 A 1 1 0 x 1 5 5", // flag non-numeric
		"M0 0 L NaN 5",         // NaN literal -> unknown command N or bad number
		"M0 0 L 1e999 5",       // overflow to Inf
		"M0 0 L 5 5 trailing",  // trailing letters
		"M0 0 Q 1 2 3",         // short quad
		"M0 0 V",               // empty V
		"M0 0 Z Z 1",           // number after repeated Z
	}
	for _, d := range badDs {
		if _, err := CompileSVG(`<svg><path d="` + d + `"/></svg>`); err == nil {
			t.Errorf("expected error for d=%q, got nil", d)
		}
	}

	// NaN / Inf via non-d attribute and programmatic finite check.
	for _, attr := range []string{`width="NaN"`, `width="Inf"`, `width="+Inf"`} {
		_, err := CompileSVG(`<svg><rect ` + attr + ` height="10"/></svg>`)
		if err == nil || strings.Contains(err.Error(), "not implemented") {
			t.Errorf("expected finite error for rect %s, got %v", attr, err)
		}
	}
}

func TestArcDiametralHalfCircleSegmentsAndSubQuantumStability(t *testing.T) {
	// Half-circle (exact diameter chord) must always be 2 cubic segments of <=90°,
	// never 3 segments of 60°, and must be immune to ~1e-15 FMA residual noise in
	// the center/radius solver (arm64 vs amd64).
	cases := []string{
		`M10 5.4A4.6 4.6 0 1 0 10 14.6`,
		`M10 5.4A4.6 4.6 0 1 1 10 14.6`,
		`M10 14.6A4.6 4.6 0 1 0 10 5.4`,
		`M12 3.5A8.5 8.5 0 1 1 12 20.5`,
		`M10 3A7 7 0 1 1 10 17`,
	}
	for _, d := range cases {
		p, err := CompileSVG(`<svg><path d="` + d + `"/></svg>`)
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		cmds := p.Commands()
		if len(cmds) != 3 || cmds[1].Kind != ui.PathCmdCubic || cmds[2].Kind != ui.PathCmdCubic {
			t.Fatalf("%s: expected MoveTo + 2 CubicTo, got %d commands", d, len(cmds))
		}
	}
	// Two half-arcs forming a full circle must produce MoveTo + 4 CubicTo + Close.
	p, err := CompileSVG(`<svg><path d="M10 5.4A4.6 4.6 0 1 0 10 14.6A4.6 4.6 0 1 0 10 5.4Z"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	// MoveTo + 4 CubicTo + Close = 6 commands
	if got := len(p.Commands()); got != 6 {
		t.Fatalf("full circle from two diametral arcs: got %d commands, want 6 (MoveTo + 4 CubicTo + Close)", got)
	}
}
