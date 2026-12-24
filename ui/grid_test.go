package ui

import (
	"math"
	"testing"
)

func assertGridNear(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func TestGridColumnsRowsGapAndPartialRow(t *testing.T) {
	tt := NewTester(func() {
		Grid(2).Key("grid").Width(300).Gap(10).Children(func() {
			Box().Key("a").Width(80).Height(20)
			Box().Key("b").Width(80).Height(40)
			Box().Key("c").Width(80).Height(30)
			Box().Key("d").Width(80).Height(10)
			Box().Key("e").Width(80).Height(25)
		})
	}, 400, 400)

	g := tt.FindKey("grid").Bounds()
	a, b, c, d, e := tt.FindKey("a").Bounds(), tt.FindKey("b").Bounds(), tt.FindKey("c").Bounds(), tt.FindKey("d").Bounds(), tt.FindKey("e").Bounds()
	assertGridNear(t, "grid W", g.W, 300)
	assertGridNear(t, "grid H (rows 40+30+25 plus two 10 gaps)", g.H, 115)
	assertGridNear(t, "row0 col0 X", a.X, g.X)
	assertGridNear(t, "row0 col0 Y", a.Y, g.Y)
	assertGridNear(t, "row0 col1 X (colW 145 + gap 10)", b.X, g.X+155)
	assertGridNear(t, "row0 col1 Y", b.Y, g.Y)
	assertGridNear(t, "row1 col0 Y (40+10)", c.Y, g.Y+50)
	assertGridNear(t, "row1 col1 Y", d.Y, g.Y+50)
	assertGridNear(t, "row2 col0 Y (40+10+30+10)", e.Y, g.Y+90)
	assertGridNear(t, "partial row height follows e only", g.H, 115)
}

func TestGridAlignmentStretchFillAndPercent(t *testing.T) {
	tt := NewTester(func() {
		Grid(2).Key("g1").Width(200).Gap(8).Align(AlignEnd).Children(func() {
			Box().Key("x").Width(40).Height(20)
			Box().Key("y").Width(40).Height(20).AlignSelf(AlignCenter)
		})
		Grid(2).Key("g2").Width(200).Gap(8).Align(AlignStretch).Children(func() {
			Box().Key("s").MinWidth(10).Height(0).FillHeight()
			Box().Key("t").Width(40).Height(40)
		})
		Grid(2).Key("g3").Width(200).Gap(8).Children(func() {
			Box().Key("p").Width(Percent(50)).Height(20)
			Box().Key("q").Width(40).Height(20)
		})
	}, 400, 400)

	g1 := tt.FindKey("g1").Bounds()
	x, y := tt.FindKey("x").Bounds(), tt.FindKey("y").Bounds()
	// colW=(200-8)/2=96; AlignEnd pushes x to the cell edge; AlignSelf Center overrides y.
	assertGridNear(t, "g1 colW-derived end X", x.X, g1.X+96-40)
	assertGridNear(t, "g1 center X", y.X, g1.X+104+(96-40)/2)

	g2 := tt.FindKey("g2").Bounds()
	s, rowT := tt.FindKey("s").Bounds(), tt.FindKey("t").Bounds()
	assertGridNear(t, "g2 stretch fills cell width", s.W, 96)
	assertGridNear(t, "g2 FillHeight resolves against row height 40", s.H, 40)
	assertGridNear(t, "g2 row height from tallest cell", g2.H, 40)
	assertGridNear(t, "g2 col1 X", rowT.X, g2.X+104)

	g3 := tt.FindKey("g3").Bounds()
	p, q := tt.FindKey("p").Bounds(), tt.FindKey("q").Bounds()
	// Percent(50) resolves against the cell inner width (96), not the full grid.
	assertGridNear(t, "g3 Percent(50) of cell width", p.W, 48)
	assertGridNear(t, "g3 fixed cell child X", q.X, g3.X+104)
}

func TestGridJustifyRowsAndHeightFillPercent(t *testing.T) {
	tt := NewTester(func() {
		Grid(2).Key("center").Width(200).Height(100).Gap(10).Justify(JustifyCenter).Children(func() {
			Box().Key("c0").Height(20)
			Box().Height(20)
			Box().Key("c2").Height(20)
			Box().Height(20)
		})
		Grid(2).Key("between").Width(200).Height(100).Gap(10).Justify(JustifySpaceBetween).Children(func() {
			Box().Height(20)
			Box().Height(20)
			Box().Key("b2").Height(20)
			Box().Height(20)
		})
		Grid(2).Key("heights").Width(200).Gap(10).Children(func() {
			Box().Key("base").Height(60)
			Box().Key("fill").FillHeight()
			Box().Key("pct").Height(Percent(50))
			Box().Key("base2").Height(30)
		})
	}, 400, 400)

	center := tt.FindKey("center").Bounds()
	c2 := tt.FindKey("c2").Bounds()
	// Two rows of 20 + one 10 gap = 50 content; 50 slack -> 25 lead.
	assertGridNear(t, "JustifyCenter row 0 lead Y", tt.FindKey("c0").Bounds().Y, center.Y+25)
	assertGridNear(t, "JustifyCenter row 1 Y", c2.Y, center.Y+25+20+10)

	between := tt.FindKey("between").Bounds()
	b2 := tt.FindKey("b2").Bounds()
	// SpaceBetween spreads the 50 slack between the two rows: gap 10+50=60.
	assertGridNear(t, "JustifySpaceBetween row 1 Y", b2.Y, between.Y+20+60)

	heights := tt.FindKey("heights").Bounds()
	fill, pct, base2 := tt.FindKey("fill").Bounds(), tt.FindKey("pct").Bounds(), tt.FindKey("base2").Bounds()
	assertGridNear(t, "FillHeight fills row 0 height 60", fill.H, 60)
	assertGridNear(t, "Percent(50) height resolves against row 1 height 30", pct.H, 15)
	assertGridNear(t, "row 1 fixed height", base2.H, 30)
	assertGridNear(t, "heights natural grid height 60+10+30", heights.H, 100)
}

func TestGridShowFragmentParticipatesInCells(t *testing.T) {
	cond := NewSignal(true)
	tt := NewTester(func() {
		Grid(2).Key("g").Width(200).Gap(10).Children(func() {
			Box().Key("a").Height(20)
			Show(cond, func() { Box().Key("b").Height(40) })
			Box().Key("c").Height(30)
		})
	}, 300, 300)

	g := tt.FindKey("g").Bounds()
	b, c := tt.FindKey("b").Bounds(), tt.FindKey("c").Bounds()
	assertGridNear(t, "visible Show child in col 1", b.X, g.X+105)
	assertGridNear(t, "third child moves to row 1", c.Y, g.Y+50)
	assertGridNear(t, "two rows height 40+10+30", g.H, 80)

	cond.Set(false)
	tt.Scene()
	g = tt.FindKey("g").Bounds()
	c = tt.FindKey("c").Bounds()
	assertGridNear(t, "hidden Show child lets c take col 1", c.X, g.X+105)
	assertGridNear(t, "single remaining row starts at top", c.Y, g.Y)
	assertGridNear(t, "single surviving row height 30", g.H, 30)
}

func TestGridFillsScrollContentWidth(t *testing.T) {
	tt := NewTester(func() {
		Scroll().Width(200).Height(100).Children(func() {
			Grid(2).Key("g").Gap(10).Children(func() {
				Box().Key("a").Height(20)
				Box().Key("b").Height(30)
				Box().Key("c").Height(40)
			})
		})
	}, 300, 300)

	g := tt.FindKey("g").Bounds()
	assertGridNear(t, "Grid inside vertical Scroll fills viewport content width", g.W, 200)
	assertGridNear(t, "Grid content height 30+10+40", g.H, 80)
	assertGridNear(t, "col1 child X", tt.FindKey("b").Bounds().X, g.X+105)
}

func TestGridUnboundedScrollPaddingAndCellMargins(t *testing.T) {
	tt := NewTester(func() {
		HorizontalScroll().Key("hs").Width(200).Height(100).Children(func() {
			Grid(2).Key("g").Gap(10).Pad(5).Children(func() {
				Box().Key("a").Width(60).Height(20).Margin(4)
				Box().Key("b").Width(40).Height(30)
			})
		})
	}, 400, 400)

	g := tt.FindKey("g").Bounds()
	a, b := tt.FindKey("a").Bounds(), tt.FindKey("b").Bounds()
	// Unbounded horizontal scroll axis: colW = widest outer child (60+8=68);
	// grid width = 2*68 + 10 gap + 10 padding = 156; height = row 30 + 10 padding = 40.
	assertGridNear(t, "unbounded Grid W", g.W, 156)
	assertGridNear(t, "unbounded Grid H", g.H, 40)
	assertGridNear(t, "margin inside cell X", a.X, g.X+5+4)
	assertGridNear(t, "margin inside cell Y", a.Y, g.Y+5+4)
	assertGridNear(t, "col1 X includes colW, gap and padding", b.X, g.X+5+68+10)
	assertGridNear(t, "col1 Y inside padding", b.Y, g.Y+5)
}

func TestGridRejectsNonPositiveColumns(t *testing.T) {
	for _, cols := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("Grid(%d) must panic", cols)
				}
			}()
			Grid(cols)
		}()
	}
}
