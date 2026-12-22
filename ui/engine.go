package ui

// Modifiers are keyboard modifier flags.
type Modifiers uint

const (
	ModShift Modifiers = 1 << iota
	ModCtrl
	ModAlt
	ModCmd
)

// KeyEvent is a keyboard event delivered to the focused widget.
type KeyEvent struct {
	// Key is a named key: "Backspace", "Delete", "Left", "Right", "Home",
	// "End", "Enter", "Tab", "Escape", or "". Printable input comes in Text.
	Key    string
	Text   string
	Mods   Modifiers
	Repeat bool
}

// Engine owns a built view tree, its reactive bindings, layout, scene and
// input state. It is independent of the native window backend.
type Engine struct {
	view func()

	root  *Node
	built bool
	owner *owner

	width, height float64
	textMeasure   TextMeasurer
	textCache     map[textKey]TextMetrics
	layoutDirty   bool
	layoutGen     uint64
	invalidate    func()

	hovered    *Node
	pressed    *Node
	focused    *Node
	dragSlider *Node

	scene Scene
	// sceneBufs alternate between builds, so no frame allocates a display
	// list and the previous one stays readable for one more build.
	sceneBufs [2][]Op
	sceneFlip int
}

// NewEngine returns an engine for a view at the given initial size.
func NewEngine(view func(), width, height int) *Engine {
	if view == nil {
		view = func() {}
	}
	if width <= 0 {
		width = 480
	}
	if height <= 0 {
		height = 320
	}
	e := &Engine{
		view:        view,
		width:       float64(width),
		height:      float64(height),
		textMeasure: heuristicMeasurer{},
		layoutDirty: true,
	}
	e.root = &Node{kind: kindRoot, engine: e, st: defaultStyle()}
	e.root.owner = newOwner(nil)
	e.root.st.Background = DefaultTheme.Background
	e.root.st.Align = AlignStretch
	e.root.dir = Vertical
	return e
}

// Root returns the synthetic root node.
func (e *Engine) Root() *Node { return e.root }

// SetTextMeasurer installs a platform text measurer, such as CoreText on
// macOS.
func (e *Engine) SetTextMeasurer(m TextMeasurer) {
	if m != nil {
		e.textMeasure = m
	}
	// Cached metrics belong to the measurer that produced them.
	clear(e.textCache)
	e.layoutDirty = true
}

// SetInvalidator sets the callback that asks the window backend to redraw.
func (e *Engine) SetInvalidator(fn func()) { e.invalidate = fn }

func (e *Engine) invalidateNow() {
	if e.invalidate != nil {
		e.invalidate()
	}
}

func (e *Engine) contentChanged() {
	e.layoutDirty = true
	e.invalidateNow()
}

func (e *Engine) ensureBuilt() {
	if e.built {
		return
	}
	e.built = true
	prevB, prevO := curBuilder, currentOwner
	currentOwner = e.root.owner
	curBuilder = &builder{engine: e, parent: e.root, owner: e.root.owner, prev: prevB}
	defer func() {
		curBuilder = prevB
		currentOwner = prevO
	}()
	e.view()
}

// Build runs the view function once.
func (e *Engine) Build() { e.ensureBuilt() }

func (e *Engine) ensureLayout() {
	e.ensureBuilt()
	if e.layoutDirty {
		e.layout()
	}
}

// Resize updates the viewport size and invalidates layout.
func (e *Engine) Resize(width, height float64) {
	if width <= 0 || height <= 0 {
		return
	}
	if e.width == width && e.height == height {
		return
	}
	e.width, e.height = width, height
	e.layoutDirty = true
	e.invalidateNow()
}

// Scene builds (or rebuilds) the display list at the given size and returns
// it. The saved scene is also available through LastScene.
//
// The returned Ops slice belongs to the engine, which alternates between two
// buffers: a scene stays intact until the second Scene call after it, and is
// overwritten by that call. Copy the slice to keep it longer.
func (e *Engine) Scene(width, height, scale float64) Scene {
	if width > 0 && height > 0 {
		if e.width != width || e.height != height {
			e.width, e.height = width, height
			e.layoutDirty = true
		}
	}
	e.ensureLayout()
	e.buildScene()
	return e.scene
}

// LastScene returns the most recently built scene. Its Ops slice belongs to
// the engine and follows the same rule as Scene's.
func (e *Engine) LastScene() Scene { return e.scene }

// --- pointer input ---

func (e *Engine) hitTest(x, y float64) *Node {
	return hitNode(e.root, x, y)
}

func hitNode(n *Node, x, y float64) *Node {
	for i := len(n.children) - 1; i >= 0; i-- {
		if h := hitNode(n.children[i], x, y); h != nil {
			return h
		}
	}
	if n.interactive() && n.abs.Contains(x, y) {
		return n
	}
	return nil
}

func (e *Engine) setHovered(n *Node) {
	if e.hovered == n {
		return
	}
	if e.hovered != nil {
		e.hovered.hovered = false
		if e.hovered.onHover != nil {
			e.hovered.onHover(false)
		}
	}
	e.hovered = n
	if n != nil {
		n.hovered = true
		if n.onHover != nil {
			n.onHover(true)
		}
	}
	e.invalidateNow()
}

// HandleMouseMove updates hover state or continues a slider drag.
func (e *Engine) HandleMouseMove(x, y float64) {
	e.ensureLayout()
	if e.dragSlider != nil {
		e.setSliderFromX(e.dragSlider, x)
		return
	}
	e.setHovered(e.hitTest(x, y))
}

// HandleMouseDown begins a press, focus change or slider drag.
func (e *Engine) HandleMouseDown(x, y float64, button int) {
	e.ensureLayout()
	if button != 0 {
		return
	}
	hit := e.hitTest(x, y)
	if hit == nil {
		e.setFocused(nil)
		return
	}
	switch hit.kind {
	case kindTextInput:
		e.setFocused(hit)
	case kindSlider:
		e.setFocused(nil)
		hit.pressed = true
		e.dragSlider = hit
		e.setSliderFromX(hit, x)
	default:
		e.setFocused(nil)
	}
	if hit.kind != kindSlider && hit.clickable() {
		hit.pressed = true
		e.pressed = hit
	}
	e.setHovered(hit)
	e.invalidateNow()
}

// HandleMouseUp finishes a press, click or slider drag.
func (e *Engine) HandleMouseUp(x, y float64, button int) {
	e.ensureLayout()
	if button != 0 {
		return
	}
	if e.dragSlider != nil {
		s := e.dragSlider
		e.setSliderFromX(s, x)
		s.pressed = false
		e.dragSlider = nil
		if s.onClick != nil && s.abs.Contains(x, y) {
			s.onClick()
		}
		e.invalidateNow()
		return
	}
	p := e.pressed
	if p == nil {
		return
	}
	e.pressed = nil
	inside := p.abs.Contains(x, y)
	p.pressed = false
	if inside {
		if p.kind == kindCheckbox {
			if p.checked != nil {
				p.checked.Update(func(b bool) bool { return !b })
			} else {
				p.checkedFlag = !p.checkedFlag
			}
		}
		if p.onClick != nil {
			p.onClick()
		}
	}
	e.invalidateNow()
}

func (e *Engine) setSliderFromX(n *Node, x float64) {
	cr := n.contentRect()
	const thumb = 16.0
	trackX := cr.X + thumb/2
	trackW := cr.W - thumb
	if trackW <= 0 {
		return
	}
	frac := clamp((x-trackX)/trackW, 0, 1)
	v := n.sliderMin + frac*(n.sliderMax-n.sliderMin)
	if n.slider != nil {
		n.slider.Set(v)
	} else {
		n.sliderValue = v
	}
	e.invalidateNow()
}

// --- keyboard input ---

func (e *Engine) setFocused(n *Node) {
	if e.focused == n {
		return
	}
	if e.focused != nil {
		e.focused.focused = false
	}
	e.focused = n
	if n != nil {
		n.focused = true
		if n.kind == kindTextInput {
			n.caret = len([]rune(n.text))
		}
	}
	e.invalidateNow()
}

func (e *Engine) focusables() []*Node {
	var out []*Node
	traverse(e.root, func(n *Node) {
		if n.focusable() && !isDisposed(n) {
			out = append(out, n)
		}
	})
	return out
}

// isDisposed reports whether a Show branch replaced n.
func isDisposed(n *Node) bool { return n == nil || n.detached }

// dropDetached forgets interaction state that points at nodes a Show branch
// replaced, so events cannot reach them and the engine stops retaining them.
func (e *Engine) dropDetached() {
	if e.focused != nil && e.focused.detached {
		e.setFocused(nil)
	}
	if e.hovered != nil && e.hovered.detached {
		e.setHovered(nil)
	}
	if e.pressed != nil && e.pressed.detached {
		e.pressed.pressed = false
		e.pressed = nil
	}
	if e.dragSlider != nil && e.dragSlider.detached {
		e.dragSlider.pressed = false
		e.dragSlider = nil
	}
}

func (e *Engine) moveFocus(delta int) {
	fs := e.focusables()
	if len(fs) == 0 {
		e.setFocused(nil)
		return
	}
	idx := -1
	for i, n := range fs {
		if n == e.focused {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(fs)) % len(fs)
	e.setFocused(fs[idx])
}

func (e *Engine) setTextValue(n *Node, s string) {
	if n.value != nil {
		n.value.Set(s)
	} else {
		n.setText(s)
	}
}

// HandleKey processes a named key or printable text for the focused widget.
func (e *Engine) HandleKey(ev KeyEvent) {
	e.ensureLayout()
	n := e.focused
	if n == nil || n.kind != kindTextInput {
		if ev.Key == "Tab" {
			e.moveFocus(1)
		}
		return
	}
	runes := []rune(n.text)
	if n.caret < 0 {
		n.caret = 0
	}
	if n.caret > len(runes) {
		n.caret = len(runes)
	}
	changed := false
	switch ev.Key {
	case "Backspace":
		if n.caret > 0 {
			runes = append(runes[:n.caret-1], runes[n.caret:]...)
			n.caret--
			changed = true
		}
	case "Delete":
		if n.caret < len(runes) {
			runes = append(runes[:n.caret], runes[n.caret+1:]...)
			changed = true
		}
	case "Left":
		if n.caret > 0 {
			n.caret--
		}
	case "Right":
		if n.caret < len(runes) {
			n.caret++
		}
	case "Home":
		n.caret = 0
	case "End":
		n.caret = len(runes)
	case "Tab":
		e.moveFocus(1)
		return
	case "Escape":
		e.setFocused(nil)
		return
	case "Enter":
		if n.onSubmit != nil {
			n.onSubmit()
		}
		return
	case "":
		for _, r := range ev.Text {
			if r < 0x20 || r == 0x7f {
				continue
			}
			runes = append(runes, 0)
			copy(runes[n.caret+1:], runes[n.caret:])
			runes[n.caret] = r
			n.caret++
			changed = true
		}
	}
	if changed {
		e.setTextValue(n, string(runes))
	}
	e.invalidateNow()
}

// HandleText inserts printable text into the focused text field.
func (e *Engine) HandleText(text string) {
	e.HandleKey(KeyEvent{Text: text})
}

// Focused returns the keyboard-focused node, if any.
func (e *Engine) Focused() *Node { return e.focused }

// --- sizing helpers used by native backend ---

// Width returns the current viewport width.
func (e *Engine) Width() float64 { return e.width }

// Height returns the current viewport height.
func (e *Engine) Height() float64 { return e.height }

// HandleMouseLeave clears hover state when the pointer leaves the window.
func (e *Engine) HandleMouseLeave() {
	e.ensureLayout()
	e.setHovered(nil)
}
