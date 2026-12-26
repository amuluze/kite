package ui

import "strings"

// Tester drives a view without a window: it builds the view once, lays it out
// at a fixed size, records display lists and dispatches pointer and keyboard
// events through the same engine the native backend uses.
type Tester struct {
	e             *Engine
	width, height float64
}

// NewTester builds view at width and height with a deterministic heuristic
// text measurer.
func NewTester(view func(), width, height int) *Tester {
	e := NewEngine(view, width, height)
	e.diag = &testerDiagnostics{}
	e.remakeCapture = true
	e.textMeasure = heuristicMeasurer{}
	e.SetInvalidator(nil)
	e.Build()
	t := &Tester{e: e, width: float64(width), height: float64(height)}
	e.Scene(t.width, t.height, 1)
	return t
}

// Engine exposes the underlying engine for advanced assertions or custom
// backends.
func (t *Tester) Engine() *Engine { return t.e }

// Scene rebuilds and returns the current display list. Its Ops slice belongs
// to the engine and follows the same rule as Engine.Scene's.
func (t *Tester) Scene() Scene {
	return t.e.Scene(t.width, t.height, 1)
}

// Resize changes the tester viewport and re-lays out the view.
func (t *Tester) Resize(width, height int) {
	t.width, t.height = float64(width), float64(height)
	t.e.Resize(t.width, t.height)
	t.Scene()
}

// Pump drains all work queued by Post and rebuilds the current scene. Use it
// after a background goroutine posts updates, before asserting on Texts or
// Scene.
func (t *Tester) Pump() {
	t.e.DrainPosted()
	t.Scene()
}

// Scroll dispatches a vertical wheel delta at the viewport center and rebuilds
// the scene.
func (t *Tester) Scroll(dy float64) {
	t.e.HandleScroll(t.width/2, t.height/2, dy)
	t.Scene()
}

// ScrollKey dispatches a vertical wheel delta at the center of the scroll
// container, TextArea, or Tabs with the given key. It returns false if the key
// is not one of those laid-out nodes.
func (t *Tester) ScrollKey(key string, dy float64) bool {
	return t.ScrollDeltaKey(key, 0, dy)
}

// ScrollDeltaKey dispatches horizontal and vertical wheel deltas at the center
// of the scroll container, TextArea, or Tabs with the given key. Delta routing
// follows the containers' scroll axes under the pointer, so dx over a nested
// vertical scroll can reach an outer horizontal scroll.
func (t *Tester) ScrollDeltaKey(key string, dx, dy float64) bool {
	n := t.FindKey(key)
	if n == nil || (n.kind != kindScroll && n.kind != kindTextArea && n.kind != kindTabs) || n.abs.W <= 0 || n.abs.H <= 0 {
		return false
	}
	r := n.contentRect()
	t.e.HandleScrollDelta(r.X+r.W/2, r.Y+r.H/2, dx, dy)
	t.Scene()
	return true
}

// Texts returns all text strings drawn in the current scene.
func (t *Tester) Texts() []string {
	s := t.Scene()
	out := make([]string, 0, len(s.Ops))
	for _, op := range s.Ops {
		if op.Kind == OpText || op.Kind == OpTextMono {
			out = append(out, op.Text)
		}
	}
	return out
}

// HasText reports whether any drawn text equals s.
func (t *Tester) HasText(s string) bool {
	for _, text := range t.Texts() {
		if text == s {
			return true
		}
	}
	return false
}

// HasTextContaining reports whether any drawn text contains s.
func (t *Tester) HasTextContaining(s string) bool {
	for _, text := range t.Texts() {
		if strings.Contains(text, s) {
			return true
		}
	}
	return false
}

// FindKey returns the node with key k, if any. Window overlay panels (Dialog,
// Popover, Toast, dropdowns) are searched from topmost to bottom-most before the
// page root tree, matching what is visually and interactively on top.
func (t *Tester) FindKey(k string) *Node {
	if t == nil || t.e == nil {
		return nil
	}
	var found *Node
	if ol := t.e.overlayLayer; ol != nil {
		for i := len(ol.children) - 1; i >= 0 && found == nil; i-- {
			traverse(ol.children[i], func(n *Node) {
				if found == nil && n.key == k {
					found = n
				}
			})
		}
	}
	if found == nil && t.e.root != nil {
		traverse(t.e.root, func(n *Node) {
			if found == nil && n.key == k {
				found = n
			}
		})
	}
	return found
}

// FindText returns the first interactive node whose label equals text, giving
// topmost window overlays priority over page content.
func (t *Tester) FindText(text string) *Node {
	if t == nil || t.e == nil {
		return nil
	}
	var found *Node
	match := func(n *Node) {
		if found == nil && n.interactive() && n.text == text {
			found = n
		}
	}
	if ol := t.e.overlayLayer; ol != nil {
		for i := len(ol.children) - 1; i >= 0 && found == nil; i-- {
			traverse(ol.children[i], match)
		}
	}
	if found == nil && t.e.root != nil {
		traverse(t.e.root, match)
	}
	return found
}

// ClickText clicks the center of the first interactive widget labeled text.
// Pending posted tasks and dirty layout are flushed before reading bounds so
// clicks land on the widget's current position. Returns false if not laid out.
func (t *Tester) ClickText(text string) bool {
	if t == nil || t.e == nil {
		return false
	}
	t.e.DrainPosted()
	t.e.ensureLayout()
	n := t.FindText(text)
	if n == nil || n.detached || n.abs.W <= 0 || n.abs.H <= 0 {
		return false
	}
	t.Click(n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2)
	return true
}

// ClickKey clicks the center of the widget with the given key. Pending posted
// tasks and dirty layout are flushed before reading bounds so newly mounted or
// moved widgets are clicked at their current position (including overlays).
func (t *Tester) ClickKey(key string) bool {
	if t == nil || t.e == nil {
		return false
	}
	t.e.DrainPosted()
	t.e.ensureLayout()
	n := t.FindKey(key)
	if n == nil || n.detached || n.abs.W <= 0 || n.abs.H <= 0 {
		return false
	}
	t.Click(n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2)
	return true
}

// Click dispatches a single-click press and release at (x, y).
func (t *Tester) Click(x, y float64) {
	t.ClickCount(x, y, 1)
}

// ClickCount dispatches a press and release with a platform click count,
// allowing word (2) and line (3) selection tests.
func (t *Tester) ClickCount(x, y float64, count int) {
	t.Move(x, y)
	t.e.HandleMouseDownCount(x, y, 0, count)
	t.e.HandleMouseUp(x, y, 0)
	t.Scene()
}

// Move dispatches a pointer move to (x, y).
func (t *Tester) Move(x, y float64) {
	t.e.HandleMouseMove(x, y)
	t.Scene()
}

// Drag dispatches a press at (x1, y1), moves to (x2, y2), and releases.
func (t *Tester) Drag(x1, y1, x2, y2 float64) {
	t.Move(x1, y1)
	t.e.HandleMouseDown(x1, y1, 0)
	t.e.HandleMouseMove(x2, y2)
	t.e.HandleMouseUp(x2, y2, 0)
	t.Scene()
}

// Type inserts printable text into the focused text field.
func (t *Tester) Type(text string) {
	t.e.HandleText(text)
	t.Scene()
}

// Press sends a named key ("Backspace", "Enter", "Tab", ...) to the focused
// widget.
func (t *Tester) Press(key string) {
	t.e.HandleKey(KeyEvent{Key: key})
	t.Scene()
}

// PressWithMods sends a named key when key has more than one rune, or a single
// printable character as Text otherwise, with the given modifiers.
func (t *Tester) PressWithMods(key string, mods Modifiers) {
	ev := KeyEvent{Mods: mods}
	if len([]rune(key)) == 1 {
		ev.Text = key
	} else {
		ev.Key = key
	}
	t.e.HandleKey(ev)
	t.Scene()
}

// FocusedKey returns the key of the focused node, or "".
func (t *Tester) FocusedKey() string {
	if n := t.e.Focused(); n != nil {
		return n.key
	}
	return ""
}
