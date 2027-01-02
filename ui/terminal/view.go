package terminal

import (
	"strings"

	"github.com/amuluze/kite/ui"
)

// NodeKey is the stable lookup key of the grid node.
const NodeKey = "kite-terminal"

// Experimental: Driver is the embedder's side of the terminal. The view never
// touches a process or PTY; it only reports what the user did and what size
// fits. Every method runs on the UI thread.
type Driver interface {
	// WriteKey delivers a key press for the embedder to encode and send.
	WriteKey(ev KeyEvent)
	// WriteText delivers an input-method commit as text, not as keystrokes.
	WriteText(text string)
	// Paste delivers clipboard text; the embedder applies bracketed paste.
	Paste(text string)
	// SetPreedit reports that the input-method preedit changed; "" means cleared.
	SetPreedit(text string)
	// Resize reports that the content box now fits cols×rows cells.
	Resize(cols, rows int)
}

// Experimental: Options configures a View.
type Options struct {
	// Screen is what the grid shows; nil paints an empty grid.
	Screen Screen
	// Driver receives input; nil makes the view read-only and bubbles keys.
	Driver Driver
	// Palette is the content color space; zero fields fall back to Theme tokens.
	Palette Palette
	// Metrics is the cell geometry; zero fields derive from the Theme caption size.
	Metrics Metrics
	// MinCols and MinRows bound the smallest grid the view requests; defaults 20 and 5.
	MinCols, MinRows int
	// KeyFilter overrides the default key routing; nil uses Meta chords bubble
	// except Meta+V, which pastes.
	KeyFilter KeyFilter
}

// Experimental: View is a focusable, input-method-aware character-grid node.
// Create it inside the parent's Children closure and style the node returned
// by Node like any other node.
type View struct {
	opts    Options
	ctx     *ui.Context
	node    *ui.Node
	screen  Screen
	palette Palette
	preedit string
	axText  *ui.Signal[string]
	content ui.Rect // content rect of the last paint
	cellW   float64
	lineH   float64
	font    float64
	spans   []ui.MonoSpan
	batches []monoBatch

	// Resize protocol state: one request in flight at a time, and an identical
	// request is not repeated until the content box or the screen size changes.
	pending  bool
	reqCols  int // last requested grid
	reqRows  int
	seenCols int // screen size when that request was made or satisfied
	seenRows int
}

// Experimental: New builds the grid node inside the current container and
// returns its state handle. The node carries the key "kite-terminal", the
// AXTextArea role with the visible text as its value, and takes keyboard focus
// on pointer press.
func New(opts ...Options) *View {
	o := Options{MinCols: 20, MinRows: 5}
	if len(opts) > 0 {
		o = opts[0]
		if o.MinCols <= 0 {
			o.MinCols = 20
		}
		if o.MinRows <= 0 {
			o.MinRows = 5
		}
	}
	v := &View{opts: o, ctx: ui.CurrentContext(), screen: o.Screen, palette: o.Palette}
	v.axText = ui.NewSignal(v.visibleText()) // initial value; later writes only in SetScreen
	g := ui.Column().FillWidth().FillHeight().Key(NodeKey).Role(ui.AXRoleTextArea)
	g.AccessibilityValue(v.axText)
	g.Focusable(true).IMESurface(v).OnPointerDown(func(ui.PointerEvent) bool {
		g.Focus()
		return false
	})
	g.OnKey(v.onKey)
	g.Draw(v.draw)
	v.node = g
	return v
}

// Experimental: Node returns the grid node for styling (background, padding,
// context menu).
func (v *View) Node() *ui.Node { return v.node }

// Experimental: SetScreen replaces what the grid shows, refreshes the
// accessibility value and repaints.
func (v *View) SetScreen(s Screen) {
	v.screen = s
	v.axText.Set(v.visibleText())
	v.node.Repaint()
}

// Experimental: SetDriver replaces where input goes.
func (v *View) SetDriver(d Driver) { v.opts.Driver = d }

// Experimental: SetPalette replaces the content color space and repaints.
func (v *View) SetPalette(p Palette) {
	v.palette = p
	v.node.Repaint()
}

// Experimental: SetMetrics replaces the cell geometry and repaints; a grid
// that no longer fits is requested from the driver on the next paint.
func (v *View) SetMetrics(m Metrics) {
	v.opts.Metrics = m
	v.node.Repaint()
}

func (v *View) onKey(ev ui.KeyEvent) bool {
	d := v.opts.Driver
	if d == nil {
		return false
	}
	ke := convertKey(ev)
	if v.screen != nil && v.screen.Ended() {
		if ke.Mods&Meta != 0 || ke.Key == KeyEscape {
			return false
		}
		return true
	}
	dec := KeyForward
	switch {
	case v.opts.KeyFilter != nil:
		dec = v.opts.KeyFilter(ke)
	case ke.Mods&Meta != 0:
		if strings.EqualFold(ke.Text, "v") {
			dec = KeyPaste
		} else {
			dec = KeyBubble
		}
	}
	switch dec {
	case KeyBubble:
		return false
	case KeySwallow:
		return true
	case KeyPaste:
		if v.ctx != nil {
			if eng := v.ctx.Engine(); eng != nil {
				d.Paste(eng.ReadClipboardText())
			}
		}
		return true
	}
	d.WriteKey(ke)
	return true
}

// visibleText is the accessibility value: the painted rows joined with
// newlines, each row trimmed of trailing blanks.
func (v *View) visibleText() string {
	if v.screen == nil {
		return ""
	}
	cols, rows := v.screen.Size()
	lines := make([]string, 0, rows)
	for y := range rows {
		var b strings.Builder
		for x := range cols {
			c := v.screen.Cell(y, x)
			if c.Attr&WideTail != 0 {
				continue
			}
			if c.R == 0 || c.Attr&Hidden != 0 {
				b.WriteByte(' ')
				continue
			}
			b.WriteRune(c.R)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return strings.Join(lines, "\n")
}

// Experimental: IMESurfaceState reports the preedit and the caret at the grid cursor.
func (v *View) IMESurfaceState() ui.IMESurfaceState {
	var cur Cursor
	live := false
	if v.screen != nil {
		cur = v.screen.Cursor()
		live = !v.screen.Ended()
	}
	return ui.IMESurfaceState{
		Marked: v.preedit,
		Caret: ui.Rect{
			X: v.content.X + float64(cur.X)*v.cellW,
			Y: v.content.Y + float64(cur.Y)*v.lineH,
			W: v.cellW, H: v.lineH,
		},
		HasCaret: cur.Visible && live,
	}
}

// Experimental: SetMarkedText updates the input-method preedit. The range
// arguments are ignored because a grid has no text selection.
func (v *View) SetMarkedText(text string, _, _ ui.TextRange) { v.setPreedit(text) }

// Experimental: UnmarkText clears the preedit without committing.
func (v *View) UnmarkText() { v.setPreedit("") }

// Experimental: CommitText sends committed input-method text to the driver
// and clears the preedit.
func (v *View) CommitText(text string, _ ui.TextRange) {
	v.setPreedit("")
	if v.opts.Driver != nil {
		v.opts.Driver.WriteText(text)
	}
}

func (v *View) setPreedit(text string) {
	if v.preedit == text {
		return
	}
	v.preedit = text
	v.node.Repaint()
	if v.opts.Driver != nil {
		v.opts.Driver.SetPreedit(text)
	}
}

// metrics resolves the cell geometry against the theme. A cell holds one
// glyph of the mono font the grid is drawn with, so an unspecified CellWidth
// is that font's advance at the font size.
func (v *View) metrics(th *ui.Theme, c *ui.Canvas) (cellW, lineH, font float64) {
	font = v.opts.Metrics.FontSize
	if font <= 0 {
		font = th.Metrics.FontSizeCaption
	}
	cellW = v.opts.Metrics.CellWidth
	if cellW <= 0 {
		cellW = c.MonoAdvance(font)
	}
	lineH = v.opts.Metrics.LineHeight
	if lineH <= 0 {
		lineH = font * 1.6
	}
	return cellW, lineH, font
}

func (v *View) draw(c *ui.Canvas, r ui.Rect) {
	th := c.Theme()
	v.cellW, v.lineH, v.font = v.metrics(th, c)
	v.content = r
	v.scheduleResize(r)
	if v.screen == nil {
		return
	}
	cols, rows := v.screen.Size()
	cur := v.screen.Cursor()
	live := !v.screen.Ended()
	base := v.palette.resolve(th, 0, true)
	c.FillRect(r, base)
	cursorColor := v.palette.Cursor
	if cursorColor == (ui.Color{}) {
		cursorColor = th.Text
	}
	blockCursor := cur.Visible && live && cur.Style == CursorBlock
	if blockCursor {
		c.FillRect(ui.Rect{X: r.X + float64(cur.X)*v.cellW, Y: r.Y + float64(cur.Y)*v.lineH, W: v.cellW, H: v.lineH}, cursorColor)
	}
	// Batches alias into spans, so the buffer must never grow mid-row.
	if cap(v.spans) < cols {
		v.spans = make([]ui.MonoSpan, 0, cols)
	}
	for y := range rows {
		top := r.Y + float64(y)*v.lineH
		if top+v.lineH > r.Y+r.H {
			break
		}
		baseline := top + v.lineH*0.8
		spans := v.spans[:0]
		batches := v.batches[:0]
		start, batchItalic := 0, false
		lastWide := false
		background := cellRun{c: c, x0: r.X, cw: v.cellW, y: top, h: v.lineH}
		underline := cellRun{c: c, x0: r.X, cw: v.cellW, y: top + v.lineH - 1.5, h: 1.5}
		strike := cellRun{c: c, x0: r.X, cw: v.cellW, y: top + v.lineH*0.5, h: 1}
		for x := range cols {
			cell := v.screen.Cell(y, x)
			if cell.Attr&WideTail != 0 {
				continue
			}
			px := r.X + float64(x)*v.cellW
			if px+v.cellW > r.X+r.W {
				break
			}
			rn := cell.R
			if rn == 0 || cell.Attr&Hidden != 0 {
				rn = ' '
			}
			// Blank cells without background or decoration paint nothing, so a
			// row never ends in a span of spaces.
			if rn == ' ' && cell.BG.Kind() == ColorDefault && cell.Attr&(Inverse|Underline|Strikethrough) == 0 {
				continue
			}
			fg := v.palette.resolve(th, cell.FG, false)
			bg := v.palette.resolve(th, cell.BG, true)
			hasBG := cell.BG.Kind() != ColorDefault
			if cell.Attr&Inverse != 0 {
				fg, bg = bg, fg
				hasBG = true
			}
			if cell.Attr&Dim != 0 {
				fg = dimmed(fg, bg)
			}
			n := 1
			if cell.Attr&WideHead != 0 {
				n = 2
			}
			wide := n == 2
			if blockCursor && y == cur.Y && cur.X >= x && cur.X < x+n {
				fg = base // keep the glyph readable on the cursor block
				hasBG = false
			}
			if hasBG {
				background.add(x, n, bg)
			}
			bold := cell.Attr&Bold != 0
			italic := cell.Attr&Italic != 0
			if cell.Attr&Underline != 0 {
				underline.add(x, n, fg)
			}
			if cell.Attr&Strikethrough != 0 {
				strike.add(x, n, fg)
			}
			// Only narrow cells merge: a span is laid out from its own column
			// with natural advances, and the mono font's CJK fallback glyph is
			// 1em wide against 1.24em for two cells, so merged wide text drifts
			// off the grid. Every wide rune therefore starts its own span; one
			// whose fallback glyph is wider than its cells, a color emoji at
			// 1.46em, DrawMonoLine draws smaller to fit.
			if last := len(spans) - 1; last >= start {
				s := &spans[last]
				if s.Col+s.Cells == x && s.Color == fg && s.Bold == bold && italic == batchItalic && !wide && !lastWide {
					s.Text += string(rn)
					s.Cells += n
					continue
				}
			}
			if len(spans) > start && italic != batchItalic {
				batches = append(batches, monoBatch{spans: spans[start:], italic: batchItalic})
				start = len(spans)
			}
			batchItalic = italic
			lastWide = wide
			spans = append(spans, ui.MonoSpan{Col: x, Cells: n, Text: string(rn), Color: fg, Bold: bold})
		}
		if len(spans) > start {
			batches = append(batches, monoBatch{spans: spans[start:], italic: batchItalic})
		}
		background.close()
		underline.close()
		strike.close()
		for _, b := range batches {
			if b.italic {
				// Screen y grows downward, so a negative shear moves the glyph
				// tops to the right: a forward lean with the baseline fixed.
				c.PushTransform(ui.AffineTransform{A: 1, D: 1, C: -italicSlant, Tx: italicSlant * baseline})
			}
			c.DrawMonoLine(r.X, baseline, v.lineH, v.cellW, v.font, b.spans)
			if b.italic {
				c.PopTransform()
			}
		}
		v.batches = batches
	}
	if cur.Visible && live && !blockCursor {
		cx := r.X + float64(cur.X)*v.cellW
		cy := r.Y + float64(cur.Y)*v.lineH
		if cur.Style == CursorBar {
			c.FillRect(ui.Rect{X: cx, Y: cy, W: 2, H: v.lineH}, cursorColor)
		} else {
			c.FillRect(ui.Rect{X: cx, Y: cy + v.lineH - 2, W: v.cellW, H: 2}, cursorColor)
		}
	}
	if v.preedit != "" {
		n := float64(len([]rune(v.preedit)))
		cx := r.X + float64(cur.X)*v.cellW
		cy := r.Y + float64(cur.Y)*v.lineH
		c.FillRect(ui.Rect{X: cx, Y: cy, W: n * v.cellW, H: v.lineH}, th.Field)
		c.DrawText(v.preedit, cx, cy+v.lineH*0.8, v.font, th.Accent, true)
		c.FillRect(ui.Rect{X: cx, Y: cy + v.lineH - 1.5, W: n * v.cellW, H: 1.5}, th.Accent)
	}
}

// italicSlant is the horizontal shear of the synthesized oblique, in points per
// point of height above the baseline: the mono batch has no italic face, and
// Menlo Italic slants by about 11 degrees.
const italicSlant = 0.2

// monoBatch is one DrawMonoLine call: a stretch of spans that share the
// italic flag, since the synthesized oblique wraps the whole batch.
type monoBatch struct {
	spans  []ui.MonoSpan
	italic bool
}

// dimmed halves a foreground's distance to its background: VT "dim" is reduced
// intensity, and the mono batch has no lighter weight, so the view dims by
// color. Alpha is kept so a translucent foreground stays translucent.
func dimmed(fg, bg ui.Color) ui.Color {
	return ui.Color{R: (fg.R + bg.R) / 2, G: (fg.G + bg.G) / 2, B: (fg.B + bg.B) / 2, A: fg.A}
}

// cellRun is one rectangle stretched over consecutive cells of a row: a
// background, an underline or a strikethrough. Painting the stretch as a
// single rect avoids the anti-aliased seams that per-cell or per-span rects
// leave at fractional cell edges.
type cellRun struct {
	c                *ui.Canvas
	x0, cw, y, h     float64
	startCol, endCol int
	color            ui.Color
	on               bool
}

// add extends the run over n cells from column col; a gap or a color change
// paints the pending stretch first.
func (d *cellRun) add(col, n int, color ui.Color) {
	if d.on && (d.endCol != col || d.color != color) {
		d.close()
	}
	if !d.on {
		d.startCol, d.color, d.on = col, color, true
	}
	d.endCol = col + n
}

// close paints the pending stretch, if any.
func (d *cellRun) close() {
	if d.on {
		d.c.FillRect(ui.Rect{X: d.x0 + float64(d.startCol)*d.cw, Y: d.y, W: float64(d.endCol-d.startCol) * d.cw, H: d.h}, d.color)
		d.on = false
	}
}

// scheduleResize asks the driver for the grid that fits the painted content
// box. The request is deferred to the window queue so paint stays side-effect
// free, and a request the driver did not satisfy is not repeated until the
// content box or the screen size changes.
func (v *View) scheduleResize(r ui.Rect) {
	if v.screen == nil {
		return
	}
	cols := max(v.opts.MinCols, int(r.W/v.cellW))
	rows := max(v.opts.MinRows, int(r.H/v.lineH))
	scols, srows := v.screen.Size()
	if cols == scols && rows == srows {
		v.seenCols, v.seenRows = scols, srows // the screen is the one we asked for
		return
	}
	if v.opts.Driver == nil || v.ctx == nil || v.pending {
		return
	}
	if cols == v.reqCols && rows == v.reqRows && scols == v.seenCols && srows == v.seenRows {
		return // already asked; the driver answered with the same size
	}
	v.reqCols, v.reqRows, v.seenCols, v.seenRows = cols, rows, scols, srows
	v.pending = true
	if !v.ctx.Post(func() {
		v.pending = false
		v.opts.Driver.Resize(cols, rows)
	}) {
		v.pending = false
	}
}
