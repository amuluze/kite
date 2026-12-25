package iconc

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/amuluze/kite/ui"
)

// kappa is the standard four-segment cubic Bezier approximation constant for a
// quarter circle/ellipse: 4*(sqrt(2)-1)/3.
const kappa = 0.5522847498307936

var skipSubtreeTags = map[string]bool{
	"defs":      true,
	"title":     true,
	"desc":      true,
	"metadata":  true,
	"style":     true,
	"symbol":    true,
	"clipPath":  true,
	"mask":      true,
	"pattern":   true,
	"marker":    true,
	"namedview": true,
}

func isDrawingTag(tag string) bool {
	switch tag {
	case "path", "rect", "circle", "ellipse", "line", "polyline", "polygon":
		return true
	}
	return false
}

type xmlFrame struct {
	m       matrix
	fill    string
	skipped bool
}

// CompileSVG parses an SVG document and compiles its fillable geometry into a
// single merged ui.Path in SVG user units. Pure stroke-only shapes (fill="none")
// and <line> elements are rejected because strokes are not converted to outlines.
func CompileSVG(svgText string) (ui.Path, error) {
	dec := xml.NewDecoder(strings.NewReader(svgText))
	var stack []xmlFrame
	var merged []ui.PathCommand
	rootSeen := false

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ui.Path{}, fmt.Errorf("SVG XML parse error: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) == 0 {
				if rootSeen {
					return ui.Path{}, fmt.Errorf("unexpected second root element <%s> after </svg>", t.Name.Local)
				}
				if t.Name.Local != "svg" {
					return ui.Path{}, fmt.Errorf("expected <svg> root element, got <%s>", t.Name.Local)
				}
				rootSeen = true
			}
			parentM := identityMatrix
			parentFill := "black"
			parentSkipped := false
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				parentM, parentFill, parentSkipped = top.m, top.fill, top.skipped
			}
			selfM := identityMatrix
			fill := parentFill
			for _, a := range t.Attr {
				switch a.Name.Local {
				case "transform":
					m, err := parseTransform(a.Value)
					if err != nil {
						return ui.Path{}, fmt.Errorf("<%s> transform: %w", t.Name.Local, err)
					}
					selfM = m
				case "fill":
					fill = strings.TrimSpace(a.Value)
				}
			}
			totalM := parentM.mul(selfM)
			skipped := parentSkipped || skipSubtreeTags[t.Name.Local]
			if !skipped && isDrawingTag(t.Name.Local) {
				localCmds, err := compileShape(t.Name.Local, t.Attr)
				if err != nil {
					return ui.Path{}, err
				}
				if len(localCmds) > 0 {
					if strings.EqualFold(strings.TrimSpace(fill), "none") {
						return ui.Path{}, fmt.Errorf("<%s> stroke-only path (fill=\"none\") is not supported; convert stroke to outline first", t.Name.Local)
					}
					merged, err = appendTransformed(merged, localCmds, totalM)
					if err != nil {
						return ui.Path{}, fmt.Errorf("<%s>: %w", t.Name.Local, err)
					}
				}
			}
			stack = append(stack, xmlFrame{m: totalM, fill: fill, skipped: skipped})
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if !rootSeen {
		return ui.Path{}, errors.New("SVG input has no <svg> root element")
	}
	if len(stack) != 0 {
		return ui.Path{}, errors.New("unclosed XML elements in SVG input")
	}

	var p ui.Path
	for _, c := range merged {
		switch c.Kind {
		case ui.PathCmdMove:
			p = p.MoveTo(c.X0, c.Y0)
		case ui.PathCmdLine:
			p = p.LineTo(c.X0, c.Y0)
		case ui.PathCmdQuad:
			p = p.QuadTo(c.X0, c.Y0, c.X1, c.Y1)
		case ui.PathCmdCubic:
			p = p.CubicTo(c.X0, c.Y0, c.X1, c.Y1, c.X2, c.Y2)
		case ui.PathCmdClose:
			p = p.Close()
		}
	}
	return p, nil
}

func appendTransformed(dst, local []ui.PathCommand, m matrix) ([]ui.PathCommand, error) {
	for _, c := range local {
		switch c.Kind {
		case ui.PathCmdMove, ui.PathCmdLine:
			x, y := m.apply(c.X0, c.Y0)
			c.X0, c.Y0 = roundCoord(x), roundCoord(y)
		case ui.PathCmdQuad:
			cx, cy := m.apply(c.X0, c.Y0)
			x, y := m.apply(c.X1, c.Y1)
			c.X0, c.Y0, c.X1, c.Y1 = roundCoord(cx), roundCoord(cy), roundCoord(x), roundCoord(y)
		case ui.PathCmdCubic:
			x0, y0 := m.apply(c.X0, c.Y0)
			x1, y1 := m.apply(c.X1, c.Y1)
			x2, y2 := m.apply(c.X2, c.Y2)
			c.X0, c.Y0 = roundCoord(x0), roundCoord(y0)
			c.X1, c.Y1 = roundCoord(x1), roundCoord(y1)
			c.X2, c.Y2 = roundCoord(x2), roundCoord(y2)
		}
		if !finiteAll(c.X0, c.Y0, c.X1, c.Y1, c.X2, c.Y2) {
			return nil, errors.New("transform produced non-finite coordinates")
		}
		dst = append(dst, c)
	}
	return dst, nil
}

func roundCoord(v float64) float64 {
	r := math.Round(v*1e4) / 1e4
	if r == 0 {
		return 0 // normalize negative zero
	}
	return r
}

func attrString(attrs []xml.Attr, name string) (string, bool) {
	for _, a := range attrs {
		if a.Name.Local == name {
			return a.Value, true
		}
	}
	return "", false
}

func shapeNumber(attrs []xml.Attr, name string, def float64) (float64, bool, error) {
	raw, ok := attrString(attrs, name)
	if !ok {
		return def, false, nil
	}
	s := strings.TrimSpace(raw)
	v, next, err := scanNumber(s, 0)
	if err != nil || next != len(s) {
		return 0, true, fmt.Errorf("attribute %s=%q is not a valid SVG number", name, raw)
	}
	return v, true, nil
}

func compileShape(tag string, attrs []xml.Attr) ([]ui.PathCommand, error) {
	switch tag {
	case "path":
		d, _ := attrString(attrs, "d")
		if strings.TrimSpace(d) == "" {
			return nil, nil
		}
		cmds, err := parsePathData(d)
		if err != nil {
			return nil, fmt.Errorf("<path> d attribute: %w", err)
		}
		return cmds, nil
	case "rect":
		x, _, err := shapeNumber(attrs, "x", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		y, _, err := shapeNumber(attrs, "y", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		w, _, err := shapeNumber(attrs, "width", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		h, _, err := shapeNumber(attrs, "height", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		if w < 0 || h < 0 {
			return nil, fmt.Errorf("<rect> has negative width/height (%g, %g)", w, h)
		}
		if w == 0 || h == 0 {
			return nil, nil
		}
		rx, rxSet, err := shapeNumber(attrs, "rx", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		ry, rySet, err := shapeNumber(attrs, "ry", 0)
		if err != nil {
			return nil, fmt.Errorf("<rect>: %w", err)
		}
		if rx < 0 || ry < 0 {
			return nil, fmt.Errorf("<rect> has negative rx/ry (%g, %g)", rx, ry)
		}
		if !rxSet && rySet {
			rx = ry
		} else if !rySet && rxSet {
			ry = rx
		}
		rx = math.Min(rx, w/2)
		ry = math.Min(ry, h/2)
		return rectCommands(x, y, w, h, rx, ry), nil
	case "circle":
		cx, _, err := shapeNumber(attrs, "cx", 0)
		if err != nil {
			return nil, fmt.Errorf("<circle>: %w", err)
		}
		cy, _, err := shapeNumber(attrs, "cy", 0)
		if err != nil {
			return nil, fmt.Errorf("<circle>: %w", err)
		}
		r, _, err := shapeNumber(attrs, "r", 0)
		if err != nil {
			return nil, fmt.Errorf("<circle>: %w", err)
		}
		if r < 0 {
			return nil, fmt.Errorf("<circle> has negative r=%g", r)
		}
		if r == 0 {
			return nil, nil
		}
		return ellipseCommands(cx, cy, r, r), nil
	case "ellipse":
		cx, _, err := shapeNumber(attrs, "cx", 0)
		if err != nil {
			return nil, fmt.Errorf("<ellipse>: %w", err)
		}
		cy, _, err := shapeNumber(attrs, "cy", 0)
		if err != nil {
			return nil, fmt.Errorf("<ellipse>: %w", err)
		}
		rx, _, err := shapeNumber(attrs, "rx", 0)
		if err != nil {
			return nil, fmt.Errorf("<ellipse>: %w", err)
		}
		ry, _, err := shapeNumber(attrs, "ry", 0)
		if err != nil {
			return nil, fmt.Errorf("<ellipse>: %w", err)
		}
		if rx < 0 || ry < 0 {
			return nil, fmt.Errorf("<ellipse> has negative rx/ry (%g, %g)", rx, ry)
		}
		if rx == 0 || ry == 0 {
			return nil, nil
		}
		return ellipseCommands(cx, cy, rx, ry), nil
	case "line":
		return nil, errors.New("<line> has no fill area; convert stroke to outline or use <path>")
	case "polyline", "polygon":
		raw, _ := attrString(attrs, "points")
		nums, err := parseNumberList(raw)
		if err != nil {
			return nil, fmt.Errorf("<%s> points: %w", tag, err)
		}
		if len(nums)%2 != 0 {
			return nil, fmt.Errorf("<%s> points has odd number of coordinates (%d)", tag, len(nums))
		}
		n := len(nums) / 2
		if tag == "polygon" && n < 3 {
			return nil, fmt.Errorf("<polygon> requires at least 3 points, got %d", n)
		}
		if tag == "polyline" && n < 2 {
			return nil, fmt.Errorf("<polyline> requires at least 2 points, got %d", n)
		}
		cmds := make([]ui.PathCommand, 0, n+2)
		cmds = append(cmds, ui.PathCommand{Kind: ui.PathCmdMove, X0: nums[0], Y0: nums[1]})
		for i := 1; i < n; i++ {
			cmds = append(cmds, ui.PathCommand{Kind: ui.PathCmdLine, X0: nums[2*i], Y0: nums[2*i+1]})
		}
		if tag == "polygon" {
			cmds = append(cmds, ui.PathCommand{Kind: ui.PathCmdClose})
		}
		return cmds, nil
	}
	return nil, fmt.Errorf("unsupported drawing element <%s>", tag)
}

func rectCommands(x, y, w, h, rx, ry float64) []ui.PathCommand {
	if rx == 0 || ry == 0 {
		return []ui.PathCommand{
			{Kind: ui.PathCmdMove, X0: x, Y0: y},
			{Kind: ui.PathCmdLine, X0: x + w, Y0: y},
			{Kind: ui.PathCmdLine, X0: x + w, Y0: y + h},
			{Kind: ui.PathCmdLine, X0: x, Y0: y + h},
			{Kind: ui.PathCmdClose},
		}
	}
	x0, x1 := x+rx, x+w-rx
	y0, y1 := y+ry, y+h-ry
	xr, yb := x+w, y+h
	kx, ky := rx*kappa, ry*kappa
	return []ui.PathCommand{
		{Kind: ui.PathCmdMove, X0: x0, Y0: y},
		{Kind: ui.PathCmdLine, X0: x1, Y0: y},
		{Kind: ui.PathCmdCubic, X0: x1 + kx, Y0: y, X1: xr, Y1: y0 - ky, X2: xr, Y2: y0},
		{Kind: ui.PathCmdLine, X0: xr, Y0: y1},
		{Kind: ui.PathCmdCubic, X0: xr, Y0: y1 + ky, X1: x1 + kx, Y1: yb, X2: x1, Y2: yb},
		{Kind: ui.PathCmdLine, X0: x0, Y0: yb},
		{Kind: ui.PathCmdCubic, X0: x0 - kx, Y0: yb, X1: x, Y1: y1 + ky, X2: x, Y2: y1},
		{Kind: ui.PathCmdLine, X0: x, Y0: y0},
		{Kind: ui.PathCmdCubic, X0: x, Y0: y0 - ky, X1: x0 - kx, Y1: y, X2: x0, Y2: y},
		{Kind: ui.PathCmdClose},
	}
}

func ellipseCommands(cx, cy, rx, ry float64) []ui.PathCommand {
	kx, ky := rx*kappa, ry*kappa
	xr, xl := cx+rx, cx-rx
	yb, yt := cy+ry, cy-ry
	return []ui.PathCommand{
		{Kind: ui.PathCmdMove, X0: xr, Y0: cy},
		{Kind: ui.PathCmdCubic, X0: xr, Y0: cy + ky, X1: cx + kx, Y1: yb, X2: cx, Y2: yb},
		{Kind: ui.PathCmdCubic, X0: cx - kx, Y0: yb, X1: xl, Y1: cy + ky, X2: xl, Y2: cy},
		{Kind: ui.PathCmdCubic, X0: xl, Y0: cy - ky, X1: cx - kx, Y1: yt, X2: cx, Y2: yt},
		{Kind: ui.PathCmdCubic, X0: cx + kx, Y0: yt, X1: xr, Y1: cy - ky, X2: xr, Y2: cy},
		{Kind: ui.PathCmdClose},
	}
}
