package iconc

import (
	"fmt"
	"math"
	"strconv"
)

// matrix is a 2x3 affine transform: x' = a*x + c*y + e, y' = b*x + d*y + f.
type matrix struct{ a, b, c, d, e, f float64 }

var identityMatrix = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) apply(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// mul returns the composition m o n: applying n to a point first, then m.
func (m matrix) mul(n matrix) matrix {
	return matrix{
		a: m.a*n.a + m.c*n.b,
		b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d,
		d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e,
		f: m.b*n.e + m.d*n.f + m.f,
	}
}

func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

func isSVGSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// scanNumber parses one SVG number starting at s[pos] (no leading separators).
func scanNumber(s string, pos int) (float64, int, error) {
	start := pos
	n := len(s)
	if pos < n && (s[pos] == '+' || s[pos] == '-') {
		pos++
	}
	digits := 0
	for pos < n && isASCIIDigit(s[pos]) {
		pos++
		digits++
	}
	if pos < n && s[pos] == '.' {
		pos++
		for pos < n && isASCIIDigit(s[pos]) {
			pos++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("expected number at byte %d (near %q)", start, s[start:min(n, start+16)])
	}
	if pos < n && (s[pos] == 'e' || s[pos] == 'E') {
		expPos := pos
		p := pos + 1
		if p < n && (s[p] == '+' || s[p] == '-') {
			p++
		}
		expDigits := 0
		for p < n && isASCIIDigit(s[p]) {
			p++
			expDigits++
		}
		if expDigits > 0 {
			pos = p
		} else {
			pos = expPos
		}
	}
	tok := s[start:pos]
	v, err := strconv.ParseFloat(tok, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, start, fmt.Errorf("invalid or non-finite number %q at byte %d", tok, start)
	}
	return v, pos, nil
}

func parseNumberList(s string) ([]float64, error) {
	var out []float64
	pos := 0
	for {
		for pos < len(s) && (isSVGSpace(s[pos]) || s[pos] == ',') {
			pos++
		}
		if pos >= len(s) {
			break
		}
		v, next, err := scanNumber(s, pos)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		pos = next
		// After a number, require separator, end, sign or '.' before the next token.
		if pos < len(s) {
			c := s[pos]
			if !isSVGSpace(c) && c != ',' && c != '+' && c != '-' && c != '.' {
				return nil, fmt.Errorf("unexpected character %q after number in %q", c, s)
			}
		}
	}
	return out, nil
}

func parseTransform(s string) (matrix, error) {
	m := identityMatrix
	i := 0
	for {
		for i < len(s) && (isSVGSpace(s[i]) || s[i] == ',') {
			i++
		}
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && ((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z')) {
			i++
		}
		name := s[start:i]
		if name == "" {
			return identityMatrix, fmt.Errorf("invalid transform syntax near byte %d in %q", i, s)
		}
		for i < len(s) && isSVGSpace(s[i]) {
			i++
		}
		if i >= len(s) || s[i] != '(' {
			return identityMatrix, fmt.Errorf("expected '(' after transform %s in %q", name, s)
		}
		i++
		argStart := i
		for i < len(s) && s[i] != ')' {
			if s[i] == '(' {
				return identityMatrix, fmt.Errorf("nested '(' inside transform %s in %q", name, s)
			}
			i++
		}
		if i >= len(s) {
			return identityMatrix, fmt.Errorf("missing ')' for transform %s in %q", name, s)
		}
		argStr := s[argStart:i]
		i++
		nums, err := parseNumberList(argStr)
		if err != nil {
			return identityMatrix, fmt.Errorf("transform %s arguments: %w", name, err)
		}
		var next matrix
		switch name {
		case "matrix":
			if len(nums) != 6 {
				return identityMatrix, fmt.Errorf("matrix() expects 6 arguments, got %d", len(nums))
			}
			next = matrix{nums[0], nums[1], nums[2], nums[3], nums[4], nums[5]}
		case "translate":
			if len(nums) != 1 && len(nums) != 2 {
				return identityMatrix, fmt.Errorf("translate() expects 1 or 2 arguments, got %d", len(nums))
			}
			ty := 0.0
			if len(nums) == 2 {
				ty = nums[1]
			}
			next = matrix{1, 0, 0, 1, nums[0], ty}
		case "scale":
			if len(nums) != 1 && len(nums) != 2 {
				return identityMatrix, fmt.Errorf("scale() expects 1 or 2 arguments, got %d", len(nums))
			}
			sy := nums[0]
			if len(nums) == 2 {
				sy = nums[1]
			}
			next = matrix{nums[0], 0, 0, sy, 0, 0}
		case "rotate":
			if len(nums) != 1 && len(nums) != 3 {
				return identityMatrix, fmt.Errorf("rotate() expects 1 or 3 arguments, got %d", len(nums))
			}
			rad := nums[0] * math.Pi / 180
			r := matrix{math.Cos(rad), math.Sin(rad), -math.Sin(rad), math.Cos(rad), 0, 0}
			if len(nums) == 3 {
				cx, cy := nums[1], nums[2]
				t1 := matrix{1, 0, 0, 1, cx, cy}
				t2 := matrix{1, 0, 0, 1, -cx, -cy}
				next = t1.mul(r).mul(t2)
			} else {
				next = r
			}
		case "skewX":
			if len(nums) != 1 {
				return identityMatrix, fmt.Errorf("skewX() expects 1 argument, got %d", len(nums))
			}
			next = matrix{1, 0, math.Tan(nums[0] * math.Pi / 180), 1, 0, 0}
		case "skewY":
			if len(nums) != 1 {
				return identityMatrix, fmt.Errorf("skewY() expects 1 argument, got %d", len(nums))
			}
			next = matrix{1, math.Tan(nums[0] * math.Pi / 180), 0, 1, 0, 0}
		default:
			return identityMatrix, fmt.Errorf("unsupported transform function %q", name)
		}
		if math.IsNaN(next.a) || math.IsNaN(next.b) || math.IsNaN(next.c) ||
			math.IsNaN(next.d) || math.IsNaN(next.e) || math.IsNaN(next.f) ||
			math.IsInf(next.a, 0) || math.IsInf(next.b, 0) || math.IsInf(next.c, 0) ||
			math.IsInf(next.d, 0) || math.IsInf(next.e, 0) || math.IsInf(next.f, 0) {
			return identityMatrix, fmt.Errorf("transform %s produced non-finite matrix coefficients", name)
		}
		m = m.mul(next)
	}
	return m, nil
}
