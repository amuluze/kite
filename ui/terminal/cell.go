package terminal

// Experimental: Attr is a bitset of character-cell attributes reported by a Screen.
type Attr uint16

// Cell attributes. WideHead marks a glyph that occupies its own cell and the
// next one; WideTail marks the continuation cell, which the view never paints.
// Dim halves the foreground's distance to the background and Italic draws a
// synthesized oblique, because the Kite mono text batch has no lighter weight
// and no italic face; Blink is carried for completeness and not rendered.
const (
	Bold Attr = 1 << iota
	Dim
	Italic
	Underline
	Blink
	Inverse
	Hidden
	Strikethrough
	WideHead
	WideTail
)

// Experimental: ColorKind distinguishes the three cell color representations.
type ColorKind uint8

// Color kinds: the default color, a 256-color palette index or 24-bit RGB.
const (
	ColorDefault ColorKind = iota
	ColorPalette
	ColorTrue
)

// Experimental: Color is a cell color. The zero value is the default color,
// which the view resolves through Palette and the ui.Theme tokens.
type Color uint32

const (
	colorKindMask    Color = 0xFF000000
	colorKindPalette Color = 0x01000000
	colorKindTrue    Color = 0x02000000
)

// Experimental: PaletteColor returns the 256-color palette entry index.
func PaletteColor(index uint8) Color { return colorKindPalette | Color(index) }

// Experimental: TrueColor returns an sRGB cell color.
func TrueColor(r, g, b uint8) Color {
	return colorKindTrue | Color(r)<<16 | Color(g)<<8 | Color(b)
}

// Experimental: Kind reports how c is represented.
func (c Color) Kind() ColorKind {
	switch c & colorKindMask {
	case colorKindPalette:
		return ColorPalette
	case colorKindTrue:
		return ColorTrue
	}
	return ColorDefault
}

// Experimental: Index returns the palette index. Only meaningful when Kind
// reports ColorPalette.
func (c Color) Index() uint8 { return uint8(c) }

// Experimental: RGB returns the 8-bit components. Only meaningful when Kind
// reports ColorTrue.
func (c Color) RGB() (r, g, b uint8) {
	return uint8(c >> 16), uint8(c >> 8), uint8(c)
}

// Experimental: CursorStyle selects the shape the view draws for the cursor.
type CursorStyle uint8

// Cursor shapes.
const (
	CursorBlock CursorStyle = iota
	CursorUnderline
	CursorBar
)

// Experimental: Cursor is the cursor position in grid coordinates.
type Cursor struct {
	X, Y    int
	Visible bool
	Style   CursorStyle
}

// Experimental: Cell is one grid position. R == 0 paints as a blank.
type Cell struct {
	R    rune
	FG   Color
	BG   Color
	Attr Attr
}

// Experimental: Screen is a read-only view of a character grid that a View
// paints. The view calls a Screen only on the UI thread, while painting or
// answering accessibility queries, so implementations need no locking of their
// own.
type Screen interface {
	// Size returns the grid dimensions in cells.
	Size() (cols, rows int)
	// Cell returns the cell at row and col; the zero Cell paints as a blank.
	Cell(row, col int) Cell
	// Cursor returns the cursor position in grid coordinates.
	Cursor() Cursor
	// Ended reports that no further input or output is possible. The view keeps
	// showing the last frame, hides the cursor and stops forwarding input;
	// Meta chords and Escape still bubble to the embedder.
	Ended() bool
}
