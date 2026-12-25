package iconc

import (
	"fmt"
	"math"
	"strings"

	"github.com/amuluze/kite/ui"
)

type dParser struct {
	s              string
	pos            int
	curX, curY     float64
	subX, subY     float64
	lastCmd        byte // command letter to repeat when letter is omitted (M->L after pair)
	prev           byte // uppercase last command kind for S/T reflection ('C','S','Q','T', etc.)
	lastCX, lastCY float64
	out            []ui.PathCommand
}

func parsePathData(d string) ([]ui.PathCommand, error) {
	p := &dParser{s: d}
	for {
		p.skipSep()
		if p.pos >= len(p.s) {
			break
		}
		ch := p.s[p.pos]
		var cmd byte
		if isLetter(ch) {
			if strings.IndexByte("MmLlHhVvCcSsQqTtAaZz", ch) < 0 {
				return nil, fmt.Errorf("unsupported command %q at byte %d", ch, p.pos)
			}
			cmd = ch
			p.pos++
			if cmd == 'Z' || cmd == 'z' {
				p.closeSubpath()
				continue
			}
			p.lastCmd = cmd
		} else {
			if p.lastCmd == 0 {
				return nil, fmt.Errorf("expected command letter at byte %d (path data must start with M/m)", p.pos)
			}
			if p.prev == 'Z' {
				return nil, fmt.Errorf("unexpected number after closepath Z/z at byte %d", p.pos)
			}
			cmd = p.lastCmd
		}
		if err := p.group(cmd); err != nil {
			return nil, err
		}
	}
	return p.out, nil
}

func isLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func (p *dParser) skipSep() {
	for p.pos < len(p.s) && (isSVGSpace(p.s[p.pos]) || p.s[p.pos] == ',') {
		p.pos++
	}
}

func (p *dParser) closeSubpath() {
	p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdClose})
	p.curX, p.curY = p.subX, p.subY
	p.prev = 'Z'
}

func (p *dParser) num(cmd byte, label string) (float64, error) {
	p.skipSep()
	if p.pos >= len(p.s) {
		return 0, fmt.Errorf("command %c: not enough parameters for %s at byte %d (unexpected end of d)", cmd, label, p.pos)
	}
	if isLetter(p.s[p.pos]) {
		return 0, fmt.Errorf("command %c: not enough parameters for %s at byte %d (found command %q)", cmd, label, p.pos, p.s[p.pos])
	}
	v, next, err := scanNumber(p.s, p.pos)
	if err != nil {
		return 0, fmt.Errorf("command %c: %s: %w", cmd, label, err)
	}
	p.pos = next
	return v, nil
}

func (p *dParser) flag(cmd byte) (bool, error) {
	p.skipSep()
	if p.pos >= len(p.s) {
		return false, fmt.Errorf("command %c: missing arc flag at byte %d", cmd, p.pos)
	}
	c := p.s[p.pos]
	if c == '0' {
		p.pos++
		return false, nil
	}
	if c == '1' {
		p.pos++
		return true, nil
	}
	return false, fmt.Errorf("command %c: invalid arc flag %q at byte %d (must be 0 or 1)", cmd, c, p.pos)
}

func finiteAll(vals ...float64) bool {
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func (p *dParser) appendMove(x, y float64) error {
	if !finiteAll(x, y) {
		return fmt.Errorf("non-finite moveto coordinate")
	}
	p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdMove, X0: x, Y0: y})
	p.curX, p.curY = x, y
	p.subX, p.subY = x, y
	p.prev = 'M'
	return nil
}

func (p *dParser) appendLine(x, y float64) error {
	if !finiteAll(x, y) {
		return fmt.Errorf("non-finite lineto coordinate")
	}
	p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdLine, X0: x, Y0: y})
	p.curX, p.curY = x, y
	p.prev = 'L'
	return nil
}

func (p *dParser) appendCubic(x1, y1, x2, y2, x, y float64) error {
	if !finiteAll(x1, y1, x2, y2, x, y) {
		return fmt.Errorf("non-finite cubic control/end coordinate")
	}
	p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdCubic, X0: x1, Y0: y1, X1: x2, Y1: y2, X2: x, Y2: y})
	p.curX, p.curY = x, y
	p.lastCX, p.lastCY = x2, y2
	p.prev = 'C'
	return nil
}

func (p *dParser) group(cmd byte) error {
	rel := cmd >= 'a' && cmd <= 'z'
	up := cmd
	if rel {
		up = cmd - ('a' - 'A')
	}
	switch up {
	case 'M':
		x, err := p.num(cmd, "moveto x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "moveto y")
		if err != nil {
			return err
		}
		if rel {
			x += p.curX
			y += p.curY
		}
		if err := p.appendMove(x, y); err != nil {
			return err
		}
		// Subsequent omitted-letter coordinate pairs after M/m are implicit L/l.
		if rel {
			p.lastCmd = 'l'
		} else {
			p.lastCmd = 'L'
		}
		return nil
	case 'L':
		x, err := p.num(cmd, "lineto x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "lineto y")
		if err != nil {
			return err
		}
		if rel {
			x += p.curX
			y += p.curY
		}
		return p.appendLine(x, y)
	case 'H':
		x, err := p.num(cmd, "horizontal lineto x")
		if err != nil {
			return err
		}
		if rel {
			x += p.curX
		}
		return p.appendLine(x, p.curY)
	case 'V':
		y, err := p.num(cmd, "vertical lineto y")
		if err != nil {
			return err
		}
		if rel {
			y += p.curY
		}
		return p.appendLine(p.curX, y)
	case 'C':
		x1, err := p.num(cmd, "cubic x1")
		if err != nil {
			return err
		}
		y1, err := p.num(cmd, "cubic y1")
		if err != nil {
			return err
		}
		x2, err := p.num(cmd, "cubic x2")
		if err != nil {
			return err
		}
		y2, err := p.num(cmd, "cubic y2")
		if err != nil {
			return err
		}
		x, err := p.num(cmd, "cubic x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "cubic y")
		if err != nil {
			return err
		}
		if rel {
			x1 += p.curX
			y1 += p.curY
			x2 += p.curX
			y2 += p.curY
			x += p.curX
			y += p.curY
		}
		if err := p.appendCubic(x1, y1, x2, y2, x, y); err != nil {
			return err
		}
		p.prev = 'C'
		return nil
	case 'S':
		x2, err := p.num(cmd, "smooth cubic x2")
		if err != nil {
			return err
		}
		y2, err := p.num(cmd, "smooth cubic y2")
		if err != nil {
			return err
		}
		x, err := p.num(cmd, "smooth cubic x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "smooth cubic y")
		if err != nil {
			return err
		}
		x1, y1 := p.curX, p.curY
		if p.prev == 'C' || p.prev == 'S' {
			x1 = 2*p.curX - p.lastCX
			y1 = 2*p.curY - p.lastCY
		}
		if rel {
			x2 += p.curX
			y2 += p.curY
			x += p.curX
			y += p.curY
		}
		if err := p.appendCubic(x1, y1, x2, y2, x, y); err != nil {
			return err
		}
		p.prev = 'S'
		return nil
	case 'Q':
		x1, err := p.num(cmd, "quadratic x1")
		if err != nil {
			return err
		}
		y1, err := p.num(cmd, "quadratic y1")
		if err != nil {
			return err
		}
		x, err := p.num(cmd, "quadratic x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "quadratic y")
		if err != nil {
			return err
		}
		if rel {
			x1 += p.curX
			y1 += p.curY
			x += p.curX
			y += p.curY
		}
		if !finiteAll(x1, y1, x, y) {
			return fmt.Errorf("command %c: non-finite quadratic coordinates", cmd)
		}
		p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdQuad, X0: x1, Y0: y1, X1: x, Y1: y})
		p.curX, p.curY = x, y
		p.lastCX, p.lastCY = x1, y1
		p.prev = 'Q'
		return nil
	case 'T':
		x, err := p.num(cmd, "smooth quadratic x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "smooth quadratic y")
		if err != nil {
			return err
		}
		cx, cy := p.curX, p.curY
		if p.prev == 'Q' || p.prev == 'T' {
			cx = 2*p.curX - p.lastCX
			cy = 2*p.curY - p.lastCY
		}
		if rel {
			x += p.curX
			y += p.curY
		}
		if !finiteAll(cx, cy, x, y) {
			return fmt.Errorf("command %c: non-finite smooth quadratic coordinates", cmd)
		}
		p.out = append(p.out, ui.PathCommand{Kind: ui.PathCmdQuad, X0: cx, Y0: cy, X1: x, Y1: y})
		p.curX, p.curY = x, y
		p.lastCX, p.lastCY = cx, cy
		p.prev = 'T'
		return nil
	case 'A':
		rx, err := p.num(cmd, "arc rx")
		if err != nil {
			return err
		}
		ry, err := p.num(cmd, "arc ry")
		if err != nil {
			return err
		}
		rot, err := p.num(cmd, "arc x-axis-rotation")
		if err != nil {
			return err
		}
		largeArc, err := p.flag(cmd)
		if err != nil {
			return err
		}
		sweep, err := p.flag(cmd)
		if err != nil {
			return err
		}
		x, err := p.num(cmd, "arc end x")
		if err != nil {
			return err
		}
		y, err := p.num(cmd, "arc end y")
		if err != nil {
			return err
		}
		if rel {
			x += p.curX
			y += p.curY
		}
		if !finiteAll(x, y) {
			return fmt.Errorf("command %c: non-finite arc endpoint", cmd)
		}
		if err := appendArc(p, x, y, rx, ry, rot, largeArc, sweep); err != nil {
			return err
		}
		p.prev = 'A'
		return nil
	default:
		return fmt.Errorf("unsupported command %c", cmd)
	}
}

// appendArc converts one SVG endpoint-parameterized elliptical arc to <=90 deg cubic segments.
func appendArc(p *dParser, x2, y2, rx, ry, phiDeg float64, largeArc, sweep bool) error {
	x1, y1 := p.curX, p.curY
	if x1 == x2 && y1 == y2 {
		return nil
	}
	if !finiteAll(rx, ry, phiDeg) {
		return fmt.Errorf("arc has non-finite radius or rotation")
	}
	if rx == 0 || ry == 0 {
		return p.appendLine(x2, y2)
	}
	rx = math.Abs(rx)
	ry = math.Abs(ry)
	phi := phiDeg * math.Pi / 180
	cosP, sinP := math.Cos(phi), math.Sin(phi)
	dx, dy := (x1-x2)/2, (y1-y2)/2
	xp := cosP*dx + sinP*dy
	yp := -sinP*dx + cosP*dy
	lambda := xp*xp/(rx*rx) + yp*yp/(ry*ry)
	if lambda > 1 {
		s := math.Sqrt(lambda)
		rx *= s
		ry *= s
	}
	// Work in radius-normalized coordinates (u, v) to avoid catastrophic
	// cancellation in rx²ry² - ... on long/diametral chords.
	u := xp / rx
	v := yp / ry
	r2 := u*u + v*v
	coef := 0.0
	// On near-exact diametral chords (r2≈1), 1e-15 FMA rounding residuals in 1-r2
	// amplify to ~1e-8 in sqrt (shifting atan2 by ~1e-8 rad and flipping nSeg
	// between e.g. 2 and 3 segments on arm64 vs amd64). Snap within 1e-12 to an
	// exact diametral chord whose center is the midpoint; and snap segment count
	// to an integer when dtheta is within 1e-9 of an exact quarter-turn multiple.
	if d := 1 - r2; d > 1e-12 || d < -1e-12 {
		coef = math.Sqrt(math.Max(0, d/r2))
	}
	if largeArc == sweep {
		coef = -coef
	}
	cxp := coef * rx * v
	cyp := -coef * ry * u
	cx := cosP*cxp - sinP*cyp + (x1+x2)/2
	cy := sinP*cxp + cosP*cyp + (y1+y2)/2
	u1x, u1y := (xp-cxp)/rx, (yp-cyp)/ry
	u2x, u2y := (-xp-cxp)/rx, (-yp-cyp)/ry
	theta1 := math.Atan2(u1y, u1x)
	dtheta := math.Atan2(u1x*u2y-u1y*u2x, u1x*u2x+u1y*u2y)
	if !sweep && dtheta > 0 {
		dtheta -= 2 * math.Pi
	} else if sweep && dtheta < 0 {
		dtheta += 2 * math.Pi
	}
	if !finiteAll(cx, cy, theta1, dtheta, rx, ry) {
		return fmt.Errorf("arc parameterization produced non-finite values")
	}
	segs := math.Abs(dtheta) / (math.Pi / 2)
	nSeg := int(math.Ceil(segs))
	if nearest := math.Round(segs); math.Abs(segs-nearest) < 1e-9 {
		nSeg = int(nearest)
	}
	if nSeg < 1 {
		nSeg = 1
	}
	delta := dtheta / float64(nSeg)
	alpha := 4.0 / 3.0 * math.Tan(delta/4)
	mapPt := func(ux, uy float64) (float64, float64) {
		return cx + rx*cosP*ux - ry*sinP*uy, cy + rx*sinP*ux + ry*cosP*uy
	}
	for i := range nSeg {
		t0 := theta1 + float64(i)*delta
		t1 := t0 + delta
		cos0, sin0 := math.Cos(t0), math.Sin(t0)
		cos1, sin1 := math.Cos(t1), math.Sin(t1)
		c1x, c1y := mapPt(cos0-alpha*sin0, sin0+alpha*cos0)
		c2x, c2y := mapPt(cos1+alpha*sin1, sin1-alpha*cos1)
		ex, ey := mapPt(cos1, sin1)
		if i == nSeg-1 {
			ex, ey = x2, y2
		}
		if err := p.appendCubic(c1x, c1y, c2x, c2y, ex, ey); err != nil {
			return err
		}
	}
	// Ensure current point is exact arc end even if num/den rounding perturbed segment 0 start.
	p.curX, p.curY = x2, y2
	return nil
}
