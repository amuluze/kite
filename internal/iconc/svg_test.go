package iconc

import (
	"math"
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestShapeConversions(t *testing.T) {
	t.Run("rect basic and zero and negative", func(t *testing.T) {
		p, err := CompileSVG(`<svg><rect width="10" height="20"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		cmds := p.Commands()
		if len(cmds) != 5 || cmds[0].Kind != ui.PathCmdMove || cmds[4].Kind != ui.PathCmdClose {
			t.Fatalf("rect commands = %+v", cmds)
		}
		b := p.Bounds()
		if b.X != 0 || b.Y != 0 || b.W != 10 || b.H != 20 {
			t.Fatalf("rect bounds = %+v", b)
		}
		for _, s := range []string{`<rect width="0" height="20"/>`, `<rect width="10" height="0"/>`} {
			p, err := CompileSVG(`<svg>` + s + `</svg>`)
			if err != nil || !p.Empty() {
				t.Fatalf("%s should be ignored empty path: err=%v empty=%v", s, err, p.Empty())
			}
		}
		for _, s := range []string{`<rect width="-1" height="20"/>`, `<rect width="10" height="-2"/>`} {
			if _, err := CompileSVG(`<svg>` + s + `</svg>`); err == nil {
				t.Fatalf("expected error for negative dimension in %s", s)
			}
		}
	})

	t.Run("rounded rect", func(t *testing.T) {
		p, err := CompileSVG(`<svg><rect x="1" y="2" width="20" height="10" rx="3"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		cmds := p.Commands()
		// Move + 4 Lines + 4 Cubics + Close = 10
		if len(cmds) != 10 || cmds[len(cmds)-1].Kind != ui.PathCmdClose {
			t.Fatalf("rounded rect command count/kinds wrong: %d %+v", len(cmds), cmds)
		}
		// rx=100 clamped to width/2=10, ry omitted -> ry=rx -> clamped ry to height/2=5.
		p2, err := CompileSVG(`<svg><rect width="20" height="10" rx="100"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		// First cubic starts after LineTo(x1=20-10=10, y=0) -> c1x = x1 + rx*k.
		var firstCubic ui.PathCommand
		for _, c := range p2.Commands() {
			if c.Kind == ui.PathCmdCubic {
				firstCubic = c
				break
			}
		}
		wantC1X := 10 + 10*0.5522847498307936
		if math.Abs(firstCubic.X0-wantC1X) > 1e-3 {
			t.Fatalf("clamped rx control x = %v, want ~%v", firstCubic.X0, wantC1X)
		}
		if _, err := CompileSVG(`<svg><rect width="20" height="10" rx="-1"/></svg>`); err == nil {
			t.Fatal("negative rx must error")
		}
	})

	t.Run("circle and ellipse", func(t *testing.T) {
		p, err := CompileSVG(`<svg><circle cx="10" cy="20" r="5"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		cmds := p.Commands()
		if len(cmds) != 6 || cmds[0].Kind != ui.PathCmdMove || cmds[5].Kind != ui.PathCmdClose {
			t.Fatalf("circle commands = %+v", cmds)
		}
		b := p.Bounds()
		closeTo(t, b.X, 5, "circle min x")
		closeTo(t, b.Y, 15, "circle min y")
		closeTo(t, b.W, 10, "circle w")
		closeTo(t, b.H, 10, "circle h")

		pe, err := CompileSVG(`<svg><ellipse cx="10" cy="20" rx="6" ry="4"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		be := pe.Bounds()
		closeTo(t, be.X, 4, "ellipse min x")
		closeTo(t, be.Y, 16, "ellipse min y")
		closeTo(t, be.W, 12, "ellipse w")
		closeTo(t, be.H, 8, "ellipse h")
		if pe.Commands()[len(pe.Commands())-1].Kind != ui.PathCmdClose {
			t.Fatal("ellipse must Close")
		}
		for _, bad := range []string{`<circle cx="1" cy="1" r="-2"/>`, `<ellipse cx="1" cy="1" rx="-1" ry="2"/>`, `<ellipse cx="1" cy="1" rx="2" ry="-1"/>`} {
			if _, err := CompileSVG(`<svg>` + bad + `</svg>`); err == nil {
				t.Fatalf("negative radius must error: %s", bad)
			}
		}
		// r=0 and rx=0 are empty -> ignored.
		for _, s := range []string{`<circle cx="1" cy="1" r="0"/>`, `<ellipse cx="1" cy="1" rx="0" ry="5"/>`} {
			p, err := CompileSVG(`<svg>` + s + `</svg>`)
			if err != nil || !p.Empty() {
				t.Fatalf("%s should produce empty path, err=%v", s, err)
			}
		}
	})

	t.Run("line and polyline and polygon", func(t *testing.T) {
		_, err := CompileSVG(`<svg><line x1="0" y1="0" x2="10" y2="10" stroke="black"/></svg>`)
		if err == nil || !strings.Contains(err.Error(), "<line>") {
			t.Fatalf("line must error with <line> description, got %v", err)
		}
		p, err := CompileSVG(`<svg><polyline points="0,0 10,0 10,10"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		cmds := p.Commands()
		if len(cmds) != 3 || cmds[2].Kind != ui.PathCmdLine {
			t.Fatalf("polyline must not close and have 3 commands: %+v", cmds)
		}
		pp, err := CompileSVG(`<svg><polygon points="0 0, 10 0, 5 8"/></svg>`)
		if err != nil {
			t.Fatal(err)
		}
		cmds = pp.Commands()
		if len(cmds) != 4 || cmds[len(cmds)-1].Kind != ui.PathCmdClose {
			t.Fatalf("polygon must close: %+v", cmds)
		}
		// Sign-separated points without commas/spaces are valid SVG number lists.
		p2, err := CompileSVG(`<svg><polygon points="0 0 10-5 5 8"/></svg>`)
		if err != nil || len(p2.Commands()) != 4 || p2.Commands()[1].Y0 != -5 {
			t.Fatalf("compact points parsing failed: %+v err=%v", p2.Commands(), err)
		}
		for _, bad := range []string{`<polyline points="1,2"/>`, `<polygon points="1,2 3,4"/>`, `<polygon points="1,2 3"/>`} {
			if _, err := CompileSVG(`<svg>` + bad + `</svg>`); err == nil {
				t.Fatalf("expected error for %s", bad)
			}
		}
	})
}

func TestFillRulesInheritanceAndIgnoredNodes(t *testing.T) {
	// stroke-only fill="none" must fail with element description.
	_, err := CompileSVG(`<svg><g fill="none"><path stroke="#000" d="M0 0L10 0L0 10Z"/></g></svg>`)
	if err == nil || !strings.Contains(err.Error(), "stroke") || !strings.Contains(err.Error(), "<path>") {
		t.Fatalf("expected stroke-only <path> error, got %v", err)
	}
	// fill="none" without stroke attribute also cannot be filled -> error.
	if _, err := CompileSVG(`<svg><rect fill="none" width="5" height="5"/></svg>`); err == nil || !strings.Contains(err.Error(), "<rect>") {
		t.Fatalf("expected fill=none <rect> error, got %v", err)
	}
	// Descendant non-none fill overrides ancestor fill="none"; currentColor is valid fill.
	p, err := CompileSVG(`<svg><g fill="none"><path fill="currentColor" d="M0 0L10 0L0 10Z"/><g fill="#ff0000"><rect width="4" height="4"/></g></g></svg>`)
	if err != nil {
		t.Fatalf("non-none fill override should succeed: %v", err)
	}
	if len(p.Commands()) == 0 {
		t.Fatal("expected non-empty merged path")
	}
	// Ordinary filled shape ignores stroke color.
	if _, err := CompileSVG(`<svg><path stroke="red" d="M0 0L10 0L0 10Z"/></svg>`); err != nil {
		t.Fatalf("filled path with stroke attr should succeed: %v", err)
	}
	// defs / title / desc / metadata and comments are ignored.
	p, err = CompileSVG(`<svg><!-- comment --><defs><rect width="100" height="100"/><g><circle r="50"/></g></defs><title>T</title><desc>D</desc><metadata><rect width="50" height="50"/></metadata><rect width="10" height="10"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	b := p.Bounds()
	if b.W != 10 || b.H != 10 {
		t.Fatalf("ignored nodes leaked geometry: bounds=%+v", b)
	}
	// Root must be <svg> and unique; XML syntax errors rejected.
	for _, bad := range []string{
		`<div><rect width="5" height="5"/></div>`,
		`<svg><path d="M0 0"`,
		`<svg></svg><svg></svg>`,
		``,
		`<svg><g></svg>`,
	} {
		if _, err := CompileSVG(bad); err == nil {
			t.Errorf("expected error for bad svg %q", bad)
		}
	}
}

func TestTransformsCompositionAndOrder(t *testing.T) {
	// Nested <g> with asymmetric scale and translate + element transform.
	// Point (1,1): element translate(10,0) -> (11,1); g scale(2,3) -> (22,3); outer translate(100,50) -> (122,53).
	p, err := CompileSVG(`<svg><g transform="translate(100, 50)"><g transform="scale(2, 3)"><path transform="translate(10, 0)" d="M1 1L2 1"/></g></g></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	cmds := p.Commands()
	closeTo(t, cmds[0].X0, 122, "nested transform point1 x")
	closeTo(t, cmds[0].Y0, 53, "nested transform point1 y")
	closeTo(t, cmds[1].X0, 124, "nested transform point2 x")
	closeTo(t, cmds[1].Y0, 53, "nested transform point2 y")

	// Transform list order must equal nested <g> order: translate(10,0) scale(2) == g translate > g scale.
	pList, err := CompileSVG(`<svg><path transform="translate(10, 0) scale(2)" d="M1 0"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	pNest, err := CompileSVG(`<svg><g transform="translate(10, 0)"><g transform="scale(2)"><path d="M1 0"/></g></g></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, pList.Commands()[0].X0, 12, "transform list order x")
	if pList.Commands()[0] != pNest.Commands()[0] {
		t.Fatalf("list vs nested transform mismatch: %+v vs %+v", pList.Commands()[0], pNest.Commands()[0])
	}

	// rotate(90 cx cy): (12, 10) around (10,10) by +90deg (screen y-down) -> (10, 12).
	p, err = CompileSVG(`<svg><path transform="rotate(90 10 10)" d="M12 10"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, p.Commands()[0].X0, 10, "rotate 90 x")
	closeTo(t, p.Commands()[0].Y0, 12, "rotate 90 y")

	// matrix(1 0 0 1 5 7) == translate(5, 7).
	p, err = CompileSVG(`<svg><path transform="matrix(1,0,0,1,5,7)" d="M1 1"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, p.Commands()[0].X0, 6, "matrix e")
	closeTo(t, p.Commands()[0].Y0, 8, "matrix f")

	// skewX(45) and skewY(45).
	p, err = CompileSVG(`<svg><path transform="skewX(45)" d="M0 10"/><path transform="skewY(45)" d="M10 0"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, p.Commands()[0].X0, 10, "skewX x")
	closeTo(t, p.Commands()[0].Y0, 10, "skewX y")
	closeTo(t, p.Commands()[1].X0, 10, "skewY x")
	closeTo(t, p.Commands()[1].Y0, 10, "skewY y")

	// Transform on non-path shapes and curves applies to control points too.
	p, err = CompileSVG(`<svg><g transform="scale(2, 1)"><circle cx="5" cy="5" r="2"/></g></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	b := p.Bounds()
	closeTo(t, b.X, 6, "scaled circle min x")
	closeTo(t, b.W, 8, "scaled circle width")
	closeTo(t, b.H, 4, "scaled circle height")

	// Invalid transforms must error.
	for _, tr := range []string{`translate(1, 2, 3)`, `scale()`, `bogus(1)`, `rotate(abc)`, `matrix(1 2 3)`, `translate(10`} {
		if _, err := CompileSVG(`<svg><path transform="` + tr + `" d="M0 0L1 1"/></svg>`); err == nil {
			t.Errorf("expected transform error for %q", tr)
		}
	}
}

func TestMultipleShapesMergeIntoOnePath(t *testing.T) {
	p, err := CompileSVG(`<svg><rect width="4" height="4"/><path d="M10 0L14 0L10 4Z"/><circle cx="20" cy="2" r="2"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	moves := 0
	for _, c := range p.Commands() {
		if c.Kind == ui.PathCmdMove {
			moves++
		}
	}
	if moves != 3 {
		t.Fatalf("expected 3 MoveTo subpaths in merged path, got %d (%+v)", moves, p.Commands())
	}
}
