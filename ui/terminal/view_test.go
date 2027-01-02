package terminal

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/amuluze/kite/ui"
)

type fakeScreen struct {
	cols, rows int
	cur        Cursor
	ended      bool
	cells      map[[2]int]Cell
}

func (s *fakeScreen) Size() (int, int)       { return s.cols, s.rows }
func (s *fakeScreen) Cell(row, col int) Cell { return s.cells[[2]int{row, col}] }
func (s *fakeScreen) Cursor() Cursor         { return s.cur }
func (s *fakeScreen) Ended() bool            { return s.ended }

// put writes text starting at (row, col) with one style for every cell.
func (s *fakeScreen) put(row, col int, text string, c Cell) {
	for _, r := range text {
		s.cells[[2]int{row, col}] = Cell{R: r, FG: c.FG, BG: c.BG, Attr: c.Attr}
		col++
	}
}

type fakeDriver struct {
	keys     []KeyEvent
	texts    []string
	pastes   []string
	preedits []string
	resizes  [][2]int
}

func (d *fakeDriver) WriteKey(ev KeyEvent) { d.keys = append(d.keys, ev) }
func (d *fakeDriver) WriteText(t string)   { d.texts = append(d.texts, t) }
func (d *fakeDriver) Paste(t string)       { d.pastes = append(d.pastes, t) }
func (d *fakeDriver) SetPreedit(t string)  { d.preedits = append(d.preedits, t) }
func (d *fakeDriver) Resize(c, r int)      { d.resizes = append(d.resizes, [2]int{c, r}) }

type testClipboard struct{ text string }

func (c testClipboard) ReadText() string { return c.text }
func (testClipboard) WriteText(string)   {}

type harness struct {
	v       *View
	scr     *fakeScreen
	drv     *fakeDriver
	tester  *ui.Tester
	eng     *ui.Engine
	bubbled []ui.KeyEvent
}

// newHarness builds a focused 560×320 grid over an 80×24 screen whose root
// records every key that bubbles past the grid.
func newHarness(t *testing.T, mutate func(*Options)) *harness {
	t.Helper()
	scr := &fakeScreen{cols: 80, rows: 24, cur: Cursor{X: 5, Y: 0, Visible: true, Style: CursorBlock}, cells: map[[2]int]Cell{}}
	drv := &fakeDriver{}
	opts := Options{Screen: scr, Driver: drv}
	if mutate != nil {
		mutate(&opts)
	}
	h := &harness{scr: scr, drv: drv}
	var v *View
	h.tester = ui.NewTester(func() {
		root := ui.Column().Width(600).Height(400)
		root.OnKey(func(ev ui.KeyEvent) bool {
			h.bubbled = append(h.bubbled, ev)
			return true
		})
		root.Children(func() {
			v = New(opts)
			v.Node().Width(560).Height(320)
		})
	}, 600, 400)
	t.Cleanup(h.tester.Engine().Close)
	h.eng = h.tester.Engine()
	h.v = v
	v.Node().Focus()
	if h.eng.Focused() != v.Node() {
		t.Fatal("grid node did not take focus")
	}
	return h
}

func (h *harness) paint() { h.tester.Scene(); h.eng.DrainPosted() }

func opTexts(sc ui.Scene, kind ui.OpKind) []string {
	var out []string
	for _, op := range sc.Ops {
		if op.Kind == kind {
			out = append(out, op.Text)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// hasRect reports whether a filled rect equals r within float rounding; the
// mono batch derives rect tops from baselines (top = baseline - 0.8×line).
func hasRect(sc ui.Scene, r ui.Rect, c ui.Color) bool {
	for _, op := range sc.Ops {
		if op.Kind == ui.OpRect && op.Color == c &&
			near(op.Rect.X, r.X) && near(op.Rect.Y, r.Y) && near(op.Rect.W, r.W) && near(op.Rect.H, r.H) {
			return true
		}
	}
	return false
}

// TestViewBlockCursorPaintsBehindTextAndKeepsGlyphVisible guards the
// missing-character report: the cursor block is painted before the row's text
// and the glyph under it is recolored to the background, so moving the cursor
// never hides a character.
func TestViewBlockCursorPaintsBehindTextAndKeepsGlyphVisible(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Palette = Palette{Foreground: ui.RGB(10, 10, 10), Background: ui.RGB(20, 20, 20), Cursor: ui.RGB(200, 0, 0)}
	})
	h.scr.cur = Cursor{X: 1, Y: 0, Visible: true, Style: CursorBlock}
	h.scr.put(0, 0, "abc", Cell{})
	sc := h.tester.Scene()
	cursorIdx, firstTextIdx, glyphIdx := -1, -1, -1
	var text strings.Builder
	for i, op := range sc.Ops {
		switch op.Kind {
		case ui.OpRect:
			if op.Color == ui.RGB(200, 0, 0) && near(op.Rect.W, h.v.cellW) && near(op.Rect.H, h.v.lineH) {
				cursorIdx = i
			}
		case ui.OpTextMono:
			if firstTextIdx < 0 {
				firstTextIdx = i
			}
			text.WriteString(op.Text)
			if op.Text == "b" && op.Color == ui.RGB(20, 20, 20) {
				glyphIdx = i
			}
		}
	}
	if text.String() != "abc" {
		t.Fatalf("rendered text = %q, want all glyphs abc", text.String())
	}
	if cursorIdx < 0 || firstTextIdx < 0 || glyphIdx < 0 {
		t.Fatalf("missing ops: cursor=%d firstText=%d cursorGlyph=%d", cursorIdx, firstTextIdx, glyphIdx)
	}
	if cursorIdx > firstTextIdx {
		t.Fatalf("cursor rect op %d painted after text op %d, hiding the glyph", cursorIdx, firstTextIdx)
	}
}

func bubbledText(events []ui.KeyEvent) []string {
	var out []string
	for _, ev := range events {
		if ev.Key != "" {
			out = append(out, ev.Key)
		} else {
			out = append(out, ev.Text)
		}
	}
	return out
}

func TestViewForwardsKeysAndBubblesMetaChords(t *testing.T) {
	h := newHarness(t, nil)
	h.eng.HandleKey(ui.KeyEvent{Text: "l"})
	h.eng.HandleKey(ui.KeyEvent{Key: "Left", Mods: ui.ModShift})
	h.eng.HandleKey(ui.KeyEvent{Key: "Backspace"})
	h.eng.HandleKey(ui.KeyEvent{Text: "k", Mods: ui.ModCmd})
	h.eng.HandleKey(ui.KeyEvent{Text: "t", Mods: ui.ModCmd | ui.ModShift})
	want := []KeyEvent{{Text: "l", Typed: "l"}, {Key: KeyLeft, Mods: Shift}, {Key: KeyBackspace}}
	if !slices.Equal(h.drv.keys, want) {
		t.Fatalf("driver keys = %+v, want %+v", h.drv.keys, want)
	}
	if got := bubbledText(h.bubbled); !slices.Equal(got, []string{"k", "t"}) {
		t.Fatalf("bubbled to app = %q, want Meta chords only", got)
	}
}

func TestViewPasteChordReadsClipboardIntoDriver(t *testing.T) {
	h := newHarness(t, nil)
	h.eng.SetClipboard(testClipboard{text: "pasted 文本"})
	h.eng.HandleKey(ui.KeyEvent{Text: "v", Mods: ui.ModCmd})
	if !slices.Equal(h.drv.pastes, []string{"pasted 文本"}) || len(h.drv.keys) != 0 || len(h.bubbled) != 0 {
		t.Fatalf("pastes = %q keys = %+v bubbled = %q", h.drv.pastes, h.drv.keys, bubbledText(h.bubbled))
	}
}

func TestViewKeyFilterOverridesDefaultRouting(t *testing.T) {
	var seen []KeyEvent
	h := newHarness(t, func(o *Options) {
		o.KeyFilter = func(ev KeyEvent) KeyDecision {
			seen = append(seen, ev)
			switch {
			case ev.Mods&Ctrl != 0 && ev.Text == "c":
				return KeySwallow
			case ev.Mods&Meta != 0:
				return KeyForward
			}
			return KeyBubble
		}
	})
	h.eng.HandleKey(ui.KeyEvent{Text: "c", Mods: ui.ModCtrl})
	h.eng.HandleKey(ui.KeyEvent{Text: "k", Mods: ui.ModCmd})
	h.eng.HandleKey(ui.KeyEvent{Text: "l"})
	wantSeen := []KeyEvent{{Mods: Ctrl, Text: "c"}, {Mods: Meta, Text: "k"}, {Text: "l", Typed: "l"}}
	if !slices.Equal(seen, wantSeen) {
		t.Fatalf("filter saw %+v, want %+v", seen, wantSeen)
	}
	if !slices.Equal(h.drv.keys, []KeyEvent{{Mods: Meta, Text: "k"}}) {
		t.Fatalf("driver keys = %+v, want only the forwarded Meta chord", h.drv.keys)
	}
	if got := bubbledText(h.bubbled); !slices.Equal(got, []string{"l"}) {
		t.Fatalf("bubbled to app = %q, want only the plain key", got)
	}
}

func TestViewWithoutDriverBubblesKeys(t *testing.T) {
	h := newHarness(t, func(o *Options) { o.Driver = nil })
	h.eng.HandleKey(ui.KeyEvent{Text: "l"})
	h.eng.HandleKey(ui.KeyEvent{Text: "v", Mods: ui.ModCmd})
	if len(h.drv.keys) != 0 || len(h.drv.pastes) != 0 {
		t.Fatalf("read-only view sent input: keys=%+v pastes=%q", h.drv.keys, h.drv.pastes)
	}
	if got := bubbledText(h.bubbled); !slices.Equal(got, []string{"l", "v"}) {
		t.Fatalf("bubbled to app = %q, want every key", got)
	}
}

func TestViewEndedScreenSwallowsInputAndHidesCursor(t *testing.T) {
	h := newHarness(t, nil)
	if _, ok := h.eng.FocusedCaretRect(); !ok {
		t.Fatal("live screen must report a caret")
	}
	h.scr.ended = true
	h.eng.HandleKey(ui.KeyEvent{Text: "z"})
	h.eng.HandleKey(ui.KeyEvent{Key: "Escape"})
	h.eng.HandleKey(ui.KeyEvent{Text: "k", Mods: ui.ModCmd})
	if len(h.drv.keys) != 0 {
		t.Fatalf("ended screen forwarded keys: %+v", h.drv.keys)
	}
	if got := bubbledText(h.bubbled); !slices.Equal(got, []string{"Escape", "k"}) {
		t.Fatalf("bubbled to app = %q, want Escape and the Meta chord only", got)
	}
	if h.v.IMESurfaceState().HasCaret {
		t.Fatal("ended screen still reports a caret")
	}
}

func TestViewIMEMarkedCommitAndCaretAtCursor(t *testing.T) {
	h := newHarness(t, nil)
	h.paint()
	h.scr.cur = Cursor{X: 7, Y: 2, Visible: true}
	h.eng.SetMarkedText("nihao")
	if got, _ := h.eng.FocusedIMEText(); got != "nihao" {
		t.Fatalf("focused IME text = %q", got)
	}
	caret, ok := h.eng.FocusedCaretRect()
	wantX := h.v.content.X + 7*h.v.cellW
	wantY := h.v.content.Y + 2*h.v.lineH
	if !ok || math.Abs(caret.X-wantX) > 0.01 || math.Abs(caret.Y-wantY) > 0.01 {
		t.Fatalf("caret = %+v ok=%v, want origin (%.2f, %.2f)", caret, ok, wantX, wantY)
	}
	if !slices.Equal(h.drv.preedits, []string{"nihao"}) {
		t.Fatalf("driver preedits = %q", h.drv.preedits)
	}
	if texts := opTexts(h.tester.Scene(), ui.OpTextMono); !slices.Contains(texts, "nihao") {
		t.Fatalf("preedit overlay not painted: %q", texts)
	}
	h.eng.CommitText("你好")
	if !slices.Equal(h.drv.texts, []string{"你好"}) {
		t.Fatalf("IME commit routed as %q", h.drv.texts)
	}
	if !slices.Equal(h.drv.preedits, []string{"nihao", ""}) {
		t.Fatalf("commit must clear the preedit: %q", h.drv.preedits)
	}
	if got, _ := h.eng.FocusedIMEText(); got != "" {
		t.Fatalf("preedit survived commit: %q", got)
	}
}

func TestViewResizeRequestedOnceAndRearmedByScreenChange(t *testing.T) {
	h := newHarness(t, nil)
	h.paint()
	want := [2]int{max(20, int(560/h.v.cellW)), max(5, int(320/h.v.lineH))}
	if !slices.Equal(h.drv.resizes, []([2]int){want}) {
		t.Fatalf("first resize requests = %v, want %v", h.drv.resizes, want)
	}
	h.paint()
	h.paint()
	if len(h.drv.resizes) != 1 {
		t.Fatalf("ignored request repeated: %v", h.drv.resizes)
	}
	// A restarted session presents another default grid: exactly one new request.
	h.scr.cols, h.scr.rows = 100, 30
	h.v.SetScreen(h.scr)
	h.paint()
	if len(h.drv.resizes) != 2 || h.drv.resizes[1] != want {
		t.Fatalf("screen change did not re-request %v: %v", want, h.drv.resizes)
	}
	// Once the driver presents the requested grid, repaints stay quiet.
	h.scr.cols, h.scr.rows = want[0], want[1]
	h.v.SetScreen(h.scr)
	h.paint()
	h.paint()
	if len(h.drv.resizes) != 2 {
		t.Fatalf("satisfied grid still requests: %v", h.drv.resizes)
	}
	// A new default-size screen after satisfaction re-requests once.
	h.scr.cols, h.scr.rows = 80, 24
	h.v.SetScreen(h.scr)
	h.paint()
	if len(h.drv.resizes) != 3 {
		t.Fatalf("screen change after satisfaction not re-requested: %v", h.drv.resizes)
	}
}

func TestViewResizeFollowsMetricsChange(t *testing.T) {
	h := newHarness(t, nil)
	h.scr.cols, h.scr.rows = 80, 24
	h.paint()
	want := h.drv.resizes[len(h.drv.resizes)-1]
	h.scr.cols, h.scr.rows = want[0], want[1]
	h.v.SetScreen(h.scr)
	h.paint()
	if n := len(h.drv.resizes); n != 1 {
		t.Fatalf("satisfied grid requested %d times: %v", n, h.drv.resizes)
	}
	h.v.SetMetrics(Metrics{FontSize: 24})
	h.paint()
	cellW, lineH := 24*0.6, 24*1.6
	bigger := [2]int{max(20, int(560/cellW)), max(5, int(320/lineH))}
	if !slices.Equal(h.drv.resizes, []([2]int){want, bigger}) {
		t.Fatalf("metrics change requests = %v, want %v", h.drv.resizes, []([2]int){want, bigger})
	}
}

func TestViewDrawMergesRunsSplitsWideAndPaintsCursor(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Palette = Palette{Foreground: ui.RGB(10, 10, 10), Background: ui.RGB(20, 20, 20), Cursor: ui.RGB(200, 0, 0)}
	})
	h.scr.cols, h.scr.rows = 40, 4
	h.scr.cur = Cursor{X: 3, Y: 0, Visible: true, Style: CursorBlock}
	h.scr.put(0, 0, "abc", Cell{FG: PaletteColor(2)})
	h.scr.put(1, 0, "中", Cell{Attr: WideHead})
	h.scr.cells[[2]int{1, 1}] = Cell{Attr: WideTail}
	h.scr.put(1, 2, "文", Cell{Attr: WideHead})
	h.scr.cells[[2]int{3, 1}] = Cell{Attr: WideTail}
	h.scr.put(1, 4, "x", Cell{})
	h.scr.put(2, 0, "h", Cell{Attr: Hidden})
	h.scr.put(2, 1, "i", Cell{Attr: Inverse})
	h.scr.put(2, 2, "u", Cell{Attr: Underline})
	h.scr.put(3, 0, "b", Cell{Attr: Bold, BG: TrueColor(1, 2, 3)})
	sc := h.tester.Scene()

	if got := opTexts(sc, ui.OpTextMono); !slices.Equal(got, []string{"abc", "中", "文", "x", "i", "u", "b"}) {
		t.Fatalf("mono runs = %q, want merged abc, one span per wide rune 中|文, hidden h dropped", got)
	}
	ox, oy, cw, lh := h.v.content.X, h.v.content.Y, h.v.cellW, h.v.lineH
	cellRect := func(col, row int) ui.Rect {
		return ui.Rect{X: ox + float64(col)*cw, Y: oy + float64(row)*lh, W: cw, H: lh}
	}
	if !hasRect(sc, cellRect(3, 0), ui.RGB(200, 0, 0)) {
		t.Fatal("block cursor not painted in the cursor color at (3,0)")
	}
	if !hasRect(sc, cellRect(1, 2), ui.RGB(10, 10, 10)) {
		t.Fatal("inverse cell must paint its foreground as background")
	}
	if !hasRect(sc, cellRect(0, 3), ui.RGB(1, 2, 3)) {
		t.Fatal("true-color background not painted")
	}
	underline := ui.Rect{X: ox + 2*cw, Y: oy + 2*lh + lh - 1.5, W: cw, H: 1.5}
	if !hasRect(sc, underline, ui.RGB(10, 10, 10)) {
		t.Fatal("underline not painted under the decorated cell")
	}
	for _, op := range sc.Ops {
		if op.Kind == ui.OpTextMono {
			if op.Text == "b" && op.FontWeight != ui.WeightBold {
				t.Fatal("bold cell must use the bold weight")
			}
			if op.Text == "abc" && op.FontWeight != ui.WeightRegular {
				t.Fatal("regular cell must use the regular weight")
			}
		}
	}
}

// TestViewGridRectsPaintOncePerRun guards the pixel review of the standalone
// grid: an underline, a strikethrough or a background over consecutive cells
// is a single rect, so no anti-aliased seams appear at fractional cell edges
// where spans change color, weight or width, and a cell without the
// decoration splits the stretch.
func TestViewGridRectsPaintOncePerRun(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Palette = Palette{Foreground: ui.RGB(10, 10, 10), Background: ui.RGB(20, 20, 20)}
	})
	h.scr.cols, h.scr.rows = 40, 4
	h.scr.cur = Cursor{Visible: false}
	h.scr.put(0, 0, "abcde", Cell{Attr: Underline})
	h.scr.put(0, 5, "fg", Cell{})
	h.scr.put(0, 7, "hij", Cell{Attr: Underline})
	h.scr.put(0, 10, "中", Cell{Attr: Underline | WideHead})
	h.scr.cells[[2]int{11, 0}] = Cell{Attr: WideTail}
	h.scr.put(0, 12, "k", Cell{})
	h.scr.put(1, 2, "xyz", Cell{Attr: Strikethrough})
	// One inverse stretch across a weight and a width change, then a plain
	// cell; one colored-background stretch across a foreground, weight and
	// width change, a plain cell, then a lone colored-background cell.
	h.scr.put(2, 0, "abcde", Cell{Attr: Inverse})
	h.scr.put(2, 5, "中", Cell{Attr: Inverse | WideHead | Bold})
	h.scr.cells[[2]int{6, 2}] = Cell{Attr: WideTail}
	h.scr.put(2, 7, "fg", Cell{Attr: Inverse})
	h.scr.put(2, 9, "h", Cell{})
	h.scr.put(3, 0, "abc", Cell{BG: TrueColor(1, 2, 3)})
	h.scr.put(3, 3, "d", Cell{BG: TrueColor(1, 2, 3), FG: PaletteColor(3)})
	h.scr.put(3, 4, "中", Cell{BG: TrueColor(1, 2, 3), Attr: WideHead | Bold})
	h.scr.cells[[2]int{5, 3}] = Cell{BG: TrueColor(1, 2, 3), Attr: WideTail}
	h.scr.put(3, 6, "ef", Cell{BG: TrueColor(1, 2, 3)})
	h.scr.put(3, 8, "h", Cell{})
	h.scr.put(3, 10, "k", Cell{BG: TrueColor(1, 2, 3)})
	sc := h.tester.Scene()

	ox, oy, cw, lh := h.v.content.X, h.v.content.Y, h.v.cellW, h.v.lineH
	fg, tc := ui.RGB(10, 10, 10), ui.RGB(1, 2, 3)
	var underlines, strikes, inverses, colored []float64
	for _, op := range sc.Ops {
		switch {
		case op.Kind == ui.OpRect && op.Color == fg && near(op.Rect.H, 1.5) && near(op.Rect.Y, oy+lh-1.5):
			underlines = append(underlines, op.Rect.X-ox, op.Rect.W)
		case op.Kind == ui.OpRect && op.Color == fg && near(op.Rect.H, 1) && near(op.Rect.Y, oy+lh+lh*0.5):
			strikes = append(strikes, op.Rect.X-ox, op.Rect.W)
		case op.Kind == ui.OpRect && op.Color == fg && near(op.Rect.H, lh) && near(op.Rect.Y, oy+2*lh):
			inverses = append(inverses, op.Rect.X-ox, op.Rect.W)
		case op.Kind == ui.OpRect && op.Color == tc && near(op.Rect.H, lh) && near(op.Rect.Y, oy+3*lh):
			colored = append(colored, op.Rect.X-ox, op.Rect.W)
		}
	}
	if len(underlines) != 4 || !near(underlines[0], 0) || !near(underlines[1], 5*cw) || !near(underlines[2], 7*cw) || !near(underlines[3], 5*cw) {
		t.Fatalf("underline rects (x offset, width) = %v, want one over cols 0-4 and one over cols 7-11 (wide cell included)", underlines)
	}
	if len(strikes) != 2 || !near(strikes[0], 2*cw) || !near(strikes[1], 3*cw) {
		t.Fatalf("strikethrough rects (x offset, width) = %v, want one over cols 2-4", strikes)
	}
	if len(inverses) != 2 || !near(inverses[0], 0) || !near(inverses[1], 9*cw) {
		t.Fatalf("inverse background rects (x offset, width) = %v, want one over cols 0-8 across every span change", inverses)
	}
	if len(colored) != 4 || !near(colored[0], 0) || !near(colored[1], 8*cw) || !near(colored[2], 10*cw) || !near(colored[3], cw) {
		t.Fatalf("colored background rects (x offset, width) = %v, want one over cols 0-7 across every span change and one over col 10", colored)
	}
}

// TestViewDimBlendsTowardBackgroundAndItalicShearsBatch pins the two attributes
// the mono batch has no face for: Dim halves the foreground's distance to the
// cell background (after Inverse swaps the colors), and Italic draws its span
// stretch inside a shear about the baseline, so italic and regular cells never
// merge into one span.
func TestViewDimBlendsTowardBackgroundAndItalicShearsBatch(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Palette = Palette{Foreground: ui.RGB(255, 255, 255), Background: ui.RGB(0, 0, 0)}
	})
	h.scr.cols, h.scr.rows = 40, 3
	h.scr.cur = Cursor{Visible: false}
	h.scr.put(0, 0, "a", Cell{Attr: Dim})
	h.scr.put(0, 1, "b", Cell{Attr: Dim, FG: TrueColor(255, 0, 0)})
	h.scr.put(0, 2, "c", Cell{Attr: Dim | Inverse})
	h.scr.put(1, 0, "ab", Cell{})
	h.scr.put(1, 2, "cde", Cell{Attr: Italic})
	h.scr.put(1, 5, "f", Cell{})
	h.scr.put(1, 6, "g", Cell{Attr: Italic})
	sc := h.tester.Scene()

	grey, darkRed := ui.Color{R: 0.5, G: 0.5, B: 0.5, A: 1}, ui.Color{R: 0.5, A: 1}
	colorOf := func(text string) ui.Color {
		for _, op := range sc.Ops {
			if op.Kind == ui.OpTextMono && op.Text == text {
				return op.Color
			}
		}
		t.Fatalf("mono op %q not found", text)
		return ui.Color{}
	}
	if got := colorOf("a"); got != grey {
		t.Fatalf("dim default foreground = %+v, want halfway to the black background %+v", got, grey)
	}
	if got := colorOf("b"); got != darkRed {
		t.Fatalf("dim true-color foreground = %+v, want halfway from red to black %+v", got, darkRed)
	}
	if got := colorOf("c"); got != grey {
		t.Fatalf("dim inverse foreground = %+v, want halfway from black (swapped) to white %+v", got, grey)
	}

	// Walk the ops of row 1 in order: regular, sheared italic, regular, sheared italic.
	baseline := h.v.content.Y + h.v.lineH*0.8 + h.v.lineH
	var seq []string
	italicOpen := false
	for _, op := range sc.Ops {
		switch op.Kind {
		case ui.OpPushTransform:
			tr := sc.Transforms[op.Ref]
			if tr.A != 1 || tr.B != 0 || tr.D != 1 || tr.Ty != 0 || tr.C != -italicSlant || !near(tr.Tx, italicSlant*baseline) {
				t.Fatalf("italic transform %+v is not a shear of %g about the row baseline %g", tr, italicSlant, baseline)
			}
			if bx, by := tr.Apply(40, baseline); !near(bx, 40) || !near(by, baseline) {
				t.Fatalf("italic shear moves the baseline point (40, %g) to (%g, %g)", baseline, bx, by)
			}
			if tx, _ := tr.Apply(40, baseline-10); !(tx > 40) {
				t.Fatalf("italic shear leans backwards: a point 10pt above the baseline maps to x=%g", tx)
			}
			italicOpen = true
			seq = append(seq, "(")
		case ui.OpPopTransform:
			italicOpen = false
			seq = append(seq, ")")
		case ui.OpTextMono:
			if !near(op.Y, baseline) {
				continue
			}
			if italicOpen != (op.Text == "cde" || op.Text == "g") {
				t.Fatalf("mono op %q inside transform = %v", op.Text, italicOpen)
			}
			seq = append(seq, op.Text)
		}
	}
	if got := strings.Join(seq, " "); got != "ab ( cde ) f ( g )" {
		t.Fatalf("row 1 op sequence = %q, want regular and italic stretches in separate batches", got)
	}
}

func TestViewBarAndUnderlineCursorPaintThinRects(t *testing.T) {
	for _, tc := range []struct {
		style CursorStyle
		h     float64
		w     float64
	}{
		{CursorBar, 19.2, 2},
		{CursorUnderline, 2, 7.2},
	} {
		h := newHarness(t, func(o *Options) { o.Palette = Palette{Cursor: ui.RGB(0, 0, 200)} })
		h.scr.cur = Cursor{X: 2, Y: 1, Visible: true, Style: tc.style}
		sc := h.tester.Scene()
		cw, lh := h.v.cellW, h.v.lineH
		want := ui.Rect{X: h.v.content.X + 2*cw, Y: h.v.content.Y + lh, W: tc.w, H: tc.h}
		if tc.style == CursorUnderline {
			want.Y = h.v.content.Y + lh + lh - 2
		}
		if !hasRect(sc, want, ui.RGB(0, 0, 200)) {
			t.Fatalf("cursor style %d: rect %+v not painted", tc.style, want)
		}
	}
}

func TestViewAccessibilityValueIsVisibleText(t *testing.T) {
	h := newHarness(t, nil)
	h.scr.put(0, 0, "hijkl", Cell{})
	h.scr.put(1, 0, "中", Cell{Attr: WideHead})
	h.scr.cells[[2]int{1, 1}] = Cell{Attr: WideTail}
	h.scr.put(1, 2, "x", Cell{})
	h.v.Node().AccessibilityLabel("demo shell")
	h.v.SetScreen(h.scr) // the AX value refreshes when the screen is set
	nodes := h.tester.FindAX(ui.AXRoleTextArea, "demo shell")
	if len(nodes) != 1 {
		t.Fatalf("FindAX(AXTextArea, \"demo shell\") returned %d nodes", len(nodes))
	}
	rows := strings.Split(nodes[0].Value, "\n")
	if !strings.HasPrefix(rows[0], "hijkl") || !strings.HasPrefix(rows[1], "中x") {
		t.Fatalf("AX value rows = %q, want visible text with wide glyphs once", rows[:2])
	}
}

// gridMeasurer is a platform mono font for the grid: ASCII advances by em,
// wide runes are 1 em and a color-emoji rune is 1.4615 em.
type gridMeasurer struct{ em float64 }

func (m gridMeasurer) Measure(text string, size float64, weight ui.FontWeight) ui.TextMetrics {
	return m.MeasureMonospace(text, size, weight)
}

func (m gridMeasurer) MeasureMonospace(text string, size float64, weight ui.FontWeight) ui.TextMetrics {
	w := 0.0
	for _, r := range text {
		switch {
		case r == '👍':
			w += size * 1.4615
		case r >= 0x2E80:
			w += size
		default:
			w += size * m.em
		}
	}
	return ui.TextMetrics{Width: w, Ascent: size * 0.8, Descent: size * 0.2}
}

// textOp returns the mono op drawing text.
func textOp(t *testing.T, sc ui.Scene, text string) ui.Op {
	t.Helper()
	for _, op := range sc.Ops {
		if op.Kind == ui.OpTextMono && op.Text == text {
			return op
		}
	}
	t.Fatalf("no mono op for %q; painted %q", text, opTexts(sc, ui.OpTextMono))
	return ui.Op{}
}

// TestViewDefaultCellWidthIsTheMonoAdvance guards the grid contract: a cell
// holds one glyph of the mono font the grid is drawn with, so an unspecified
// CellWidth is that font's advance and the cursor follows the same grid.
func TestViewDefaultCellWidthIsTheMonoAdvance(t *testing.T) {
	h := newHarness(t, func(o *Options) { o.Palette = Palette{Cursor: ui.RGB(0, 0, 200)} })
	h.eng.SetTextMeasurer(gridMeasurer{em: 0.6182})
	h.scr.put(0, 0, "ab", Cell{})
	h.scr.cells[[2]int{0, 2}] = Cell{R: '👍', Attr: WideHead}
	h.scr.cells[[2]int{0, 3}] = Cell{Attr: WideTail}
	h.scr.put(0, 4, "cdefghijklmnop", Cell{})
	h.scr.cur = Cursor{X: 18, Y: 0, Visible: true, Style: CursorBlock} // the cell after the text
	sc := h.tester.Scene()
	wantCell := h.v.font * 0.6182
	if !near(h.v.cellW, wantCell) {
		t.Fatalf("cell width = %v, want the mono advance %v", h.v.cellW, wantCell)
	}
	want := ui.Rect{X: h.v.content.X + 18*wantCell, Y: h.v.content.Y, W: wantCell, H: h.v.lineH}
	if !hasRect(sc, want, ui.RGB(0, 0, 200)) {
		t.Fatalf("cursor rect for column 18 not painted at %+v", want)
	}
	// The emoji head is drawn smaller so its 1.4615 em glyph stays inside its
	// two cells, and the span after it still starts at its own column.
	emoji := textOp(t, sc, "👍")
	if w := 1.4615 * emoji.FontSize; w > 2*wantCell || emoji.FontSize < 0.75*h.v.font {
		t.Fatalf("emoji drawn at size %v, advancing %v, want within two cells %v", emoji.FontSize, w, 2*wantCell)
	}
	if x := textOp(t, sc, "cdefghijklmnop").X; !near(x, h.v.content.X+4*wantCell) {
		t.Fatalf("span after the wide head starts at %v, want column 4 at %v", x, h.v.content.X+4*wantCell)
	}
}
