package main

import (
	"unicode"

	"github.com/amuluze/kite/ui/terminal"
)

// demoScreen is a static character grid so the gallery shows the terminal view
// without a process behind it. Han runes occupy two cells.
type demoScreen struct{}

var demoLines = []struct {
	text  string
	style terminal.Cell
}{
	{"$ kite demo --grid", terminal.Cell{FG: terminal.PaletteColor(10), Attr: terminal.Bold}},
	{"same-style cells merge; wide 文本 splits runs", terminal.Cell{}},
	{"STATUS  inverse badge · underline", terminal.Cell{}},
	{"dim line stays readable", terminal.Cell{Attr: terminal.Dim}},
	{"italic hint · 斜体提示", terminal.Cell{Attr: terminal.Italic}},
}

func (demoScreen) Size() (int, int) { return 44, 5 }

func (demoScreen) Cursor() terminal.Cursor {
	return terminal.Cursor{X: 2, Y: 4, Visible: true, Style: terminal.CursorBlock}
}

func (demoScreen) Ended() bool { return false }

func (demoScreen) Cell(row, col int) terminal.Cell {
	if row < 0 || row >= len(demoLines) {
		return terminal.Cell{}
	}
	line := demoLines[row]
	r, wide, tail, ok := demoRuneAt(line.text, col)
	if !ok {
		return terminal.Cell{}
	}
	if tail {
		return terminal.Cell{Attr: terminal.WideTail}
	}
	cell := line.style
	cell.R = r
	if wide {
		cell.Attr |= terminal.WideHead
	}
	if row == 2 {
		switch {
		case col < 8:
			cell.Attr |= terminal.Inverse
		case col >= 22:
			cell.Attr |= terminal.Underline
		}
	}
	return cell
}

// demoRuneAt returns the rune whose cell starts at col, or the tail position of
// a wide rune spanning col-1 and col.
func demoRuneAt(text string, col int) (r rune, wide, tail, ok bool) {
	x := 0
	for _, r := range text {
		w := 1
		if unicode.Is(unicode.Han, r) {
			w = 2
		}
		if x == col {
			return r, w == 2, false, true
		}
		if x+1 == col && w == 2 {
			return 0, false, true, true
		}
		x += w
	}
	return 0, false, false, false
}
