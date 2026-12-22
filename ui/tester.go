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

// Texts returns all text strings drawn in the current scene.
func (t *Tester) Texts() []string {
	s := t.Scene()
	out := make([]string, 0, len(s.Ops))
	for _, op := range s.Ops {
		if op.Kind == OpText {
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

// FindKey returns the node with key k, if any.
func (t *Tester) FindKey(k string) *Node {
	var found *Node
	traverse(t.e.root, func(n *Node) {
		if found == nil && n.key == k {
			found = n
		}
	})
	return found
}

// FindText returns the first interactive node whose label equals text.
func (t *Tester) FindText(text string) *Node {
	var found *Node
	traverse(t.e.root, func(n *Node) {
		if found == nil && n.interactive() && n.text == text {
			found = n
		}
	})
	return found
}

// ClickText clicks the center of the first interactive widget labeled text.
// It returns false if no such widget is laid out.
func (t *Tester) ClickText(text string) bool {
	n := t.FindText(text)
	if n == nil || n.abs.W <= 0 || n.abs.H <= 0 {
		return false
	}
	t.Click(n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2)
	return true
}

// ClickKey clicks the center of the widget with the given key.
func (t *Tester) ClickKey(key string) bool {
	n := t.FindKey(key)
	if n == nil || n.abs.W <= 0 || n.abs.H <= 0 {
		return false
	}
	t.Click(n.abs.X+n.abs.W/2, n.abs.Y+n.abs.H/2)
	return true
}

// Click dispatches a pointer move, press and release at (x, y).
func (t *Tester) Click(x, y float64) {
	t.Move(x, y)
	t.e.HandleMouseDown(x, y, 0)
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

// FocusedKey returns the key of the focused node, or "".
func (t *Tester) FocusedKey() string {
	if n := t.e.Focused(); n != nil {
		return n.key
	}
	return ""
}
