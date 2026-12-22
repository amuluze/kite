package ui

// Node is an element in a view tree. Views build nodes once; properties bound
// with Bind or reactive attrs update them in place.
type Node struct {
	engine   *Engine
	parent   *Node
	children []*Node
	owner    *owner
	kind     Kind

	// Box direction (kindBox) and interaction state.
	dir         Direction
	primary     bool
	hovered     bool
	pressed     bool
	focused     bool
	checkedFlag bool

	// Styled properties.
	st styleState

	// Content and bound values.
	text        string
	value       *Signal[string]
	checked     *Signal[bool]
	slider      *Signal[float64]
	sliderMin   float64
	sliderMax   float64
	sliderValue float64
	caret       int

	// Handlers.
	onClick  func()
	onSubmit func()
	onHover  func(bool)
	key      string

	// Layout result, absolute top-left coordinates.
	abs Rect

	// Measurement memo, valid for one layout pass.
	measured     Size
	measuredMaxW float64
	measuredMaxH float64
	measuredGen  uint64

	// detached marks a node a Show branch replaced.
	detached bool

	// Dynamic Show container.
	dyn *dynamicState
}

// Element is an alias for Node, the type every widget constructor returns.
type Element = *Node

// Kind identifies a node's widget type.
type Kind uint8

const (
	kindRoot Kind = iota
	kindBox
	kindText
	kindButton
	kindTextInput
	kindCheckbox
	kindSlider
	kindDivider
	kindSpacer
	kindDynamic
)

// Direction selects a container's layout direction.
type Direction uint8

const (
	// Vertical stacks children top to bottom.
	Vertical Direction = iota
	// Horizontal lays children out left to right.
	Horizontal
	// Overlay places children on top of each other.
	Overlay
)

type builder struct {
	engine *Engine
	parent *Node
	owner  *owner
	prev   *builder
}

var curBuilder *builder

func newElement(kind Kind) *Node {
	n := &Node{kind: kind, st: defaultStyle()}
	if b := curBuilder; b != nil {
		n.engine = b.engine
		n.parent = b.parent
		n.owner = b.owner
		if b.parent != nil {
			b.parent.children = append(b.parent.children, n)
		}
	}
	return n
}

func (n *Node) styleChanged() {
	if n.engine != nil {
		n.engine.contentChanged()
	}
}

func (n *Node) setText(s string) {
	if n.text == s {
		return
	}
	n.text = s
	if n.engine != nil {
		n.engine.contentChanged()
	}
}

// Children runs fn with n as the current container. Widgets created inside fn
// are appended to n in order.
func (n *Node) Children(fn func()) *Node {
	b := &builder{engine: n.engine, parent: n, owner: n.owner, prev: curBuilder}
	prevOwner := currentOwner
	if n.owner != nil {
		// Bindings created inside belong to the container's owner, the one
		// that disposes the container.
		currentOwner = n.owner
	}
	curBuilder = b
	fn()
	curBuilder = b.prev
	currentOwner = prevOwner
	return n
}

// Key assigns a stable lookup key used by tests and automation.
func (n *Node) Key(k string) *Node {
	n.key = k
	return n
}

// OnClick sets the click handler. Any node with one reports a click when the
// pointer is pressed and released inside it; buttons, checkboxes, text fields
// and sliders keep their own behavior and report it as well.
func (n *Node) OnClick(fn func()) *Node {
	n.onClick = fn
	return n
}

// OnSubmit sets the Enter handler for a text field.
func (n *Node) OnSubmit(fn func()) *Node {
	n.onSubmit = fn
	return n
}

// focusable reports whether a node takes keyboard focus.
func (n *Node) focusable() bool { return n.kind == kindTextInput }

func (n *Node) interactive() bool {
	return n.kind == kindButton || n.kind == kindTextInput || n.kind == kindCheckbox ||
		n.kind == kindSlider || n.clickable()
}

// clickable reports whether a press on n is tracked until the release.
func (n *Node) clickable() bool {
	return n.onClick != nil || n.kind == kindButton || n.kind == kindCheckbox
}

func (n *Node) contentRect() Rect {
	r := n.abs
	r.X += n.st.PaddingLeft
	r.Y += n.st.PaddingTop
	r.W = max(0, r.W-n.st.PaddingLeft-n.st.PaddingRight)
	r.H = max(0, r.H-n.st.PaddingTop-n.st.PaddingBottom)
	return r
}

func (n *Node) padX() float64 { return n.st.PaddingLeft + n.st.PaddingRight }
func (n *Node) padY() float64 { return n.st.PaddingTop + n.st.PaddingBottom }

// dynamicState rebuilds the children of a Show container whenever its
// condition changes.
type dynamicState struct {
	sets    int
	active  bool
	render  func(show bool)
	dispose func()
}

func (n *Node) renderDynamic(show bool) {
	d := n.dyn
	if d == nil || (d.sets > 0 && d.active == show) {
		return
	}
	d.sets++
	d.active = show
	if d.dispose != nil {
		d.dispose()
	}
	for _, c := range n.children {
		markDetached(c)
	}
	n.children = nil
	childOwner := newOwner(n.owner)
	prevOwner := currentOwner
	prev := curBuilder
	currentOwner = childOwner
	curBuilder = &builder{engine: n.engine, parent: n, owner: childOwner, prev: prev}
	d.render(show)
	curBuilder = prev
	currentOwner = prevOwner
	d.dispose = childOwner.dispose
	if n.engine != nil {
		n.engine.dropDetached()
		n.engine.contentChanged()
	}
}

// markDetached flags a subtree a Show branch replaced, so interaction state
// stops pointing at nodes that are no longer drawn.
func markDetached(n *Node) {
	n.detached = true
	for _, c := range n.children {
		markDetached(c)
	}
}

// traverse walks the tree depth-first, parents before children.
func traverse(n *Node, fn func(*Node)) {
	if n == nil {
		return
	}
	fn(n)
	for _, c := range n.children {
		traverse(c, fn)
	}
}
