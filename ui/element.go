package ui

// Node is an element in a view tree. Views build nodes once; properties bound
// with Bind or reactive attrs update them in place.
type Node struct {
	engine     *Engine
	parent     *Node
	children   []*Node
	layoutKids []*Node    // reusable scratch for layoutChildren when fragments are spliced
	flexItems  []flexItem // reusable flex-item scratch (no per-frame allocation)
	flowLines  []flowLine // reusable flow line scratch (no per-frame allocation)
	owner      *owner
	kind       Kind

	// Box direction (kindBox) and interaction state.
	dir            Direction
	gridCols       int
	primary        bool
	hovered        bool
	pressed        bool
	focused        bool
	checkedFlag    bool
	indeterminate  bool
	textSelectable bool
	windowDrag     bool
	axLabel        string
	onDropFiles    func([]string)
	roSelA, roSelB int
	disabled       bool

	// Styled properties and the theme snapshot resolved when the node was built.
	st          styleState
	theme       *Theme
	background  colorSetting
	foreground  colorSetting
	borderColor colorSetting

	// styleSeq orders style attribute applications on this node; styleOwners
	// records which application owns each reactive property, so an earlier
	// binding cannot overwrite a later declaration.
	styleSeq    uint32
	styleOwners map[styleProp]uint32

	// Content and bound values.
	spansRev          uint64 // bumped when SetSpans replaces spans
	text              string
	maxLines          int
	ellipsis          bool
	ellipsisText      string
	placeholder       string
	password          bool
	value             *Signal[string]
	checked           *Signal[bool]
	slider            *Signal[float64]
	sliderMin         float64
	sliderMax         float64
	sliderValue       float64
	sliderStep        float64
	progressMin       float64
	progressMax       float64
	progressVal       float64
	spans             []Span
	options           []string
	selectedIndex     int
	tabsReveal        int
	tabsRevealSet     bool
	tabsClosable      bool
	tabOnClose        func(label string, index int)
	tabCloseDownIdx   int
	caret             int
	selAnchor         int
	marked            string
	markCaret         int
	linkFocusIdx      int
	pickerSig         *Signal[Color]
	pickerH           float64
	pickerS           float64
	pickerV           float64
	pickerA           float64
	pickerAlpha       bool
	pickerSwatches    []Color
	pickerPart        pickerPart
	pickerSwatchFocus int
	syncingPicker     bool
	markAnchor        int
	contextMenu       []MenuItem
	syncingText       bool
	undoStack         []textSnapshot
	redoStack         []textSnapshot

	// Handlers.
	onClick  func()
	onSubmit func()
	onHover  func(bool)
	key      string

	// inter lazily holds custom focus/event/AX/conditional-style state on nodes
	// that opt in, keeping plain nodes compact.
	inter *nodeInteraction

	// Layout result, absolute top-left coordinates.
	abs Rect

	// Layout dirty state: layoutDirty marks placement work on this path,
	// measureDirty marks natural-size caches upstream that need recomputing.
	layoutDirty  bool
	measureDirty bool

	// Measurement memo, valid while the measurer epoch and constraints match.
	measured      Size
	measuredMaxW  float64
	measuredMaxH  float64
	measuredEpoch uint64

	// detached marks a node a Show branch replaced.
	detached bool

	// Dynamic Show container.
	dyn *dynamicState

	// Scroll container state (kindScroll), TextArea vertical offset, and
	// TextInput horizontal offset.
	scrollX         float64
	scrollY         float64
	scrollMax       float64
	scrollXMax      float64
	scrollFollow    bool
	textRevealCaret bool
	scrollFx        *scrollChromeState
}

// Element is an alias for Node, the type every widget constructor returns.
type Element = *Node

// Kind identifies a node's widget type.
type Kind uint8

const (
	kindRoot Kind = iota
	kindBox
	kindText
	kindWrap
	kindButton
	kindTextInput
	kindTextArea
	kindCheckbox
	kindSlider
	kindDivider
	kindSpacer
	kindScroll
	kindDynamic
	kindSwitch
	kindProgress
	kindTabs
	kindSelect
	kindRichText
	kindColorPicker
	kindRadio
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
	th := activeThemeSnapshot()
	if b := curBuilder; b != nil && b.engine != nil && b.engine.theme != nil {
		th = b.engine.theme
	}
	n := &Node{kind: kind, theme: th, st: defaultStyleFor(th), layoutDirty: true, measureDirty: true}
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
	if n.inter != nil && n.inter.onShadowStyle != nil {
		n.inter.onShadowStyle()
		return
	}
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
	}
}

func (n *Node) paintChanged() {
	if n.inter != nil && n.inter.trans != nil && n.engine != nil {
		n.engine.onTransitionNodeInvalidated(n)
	}
	if n.inter != nil && n.inter.onShadowPaint != nil {
		n.inter.onShadowPaint()
		return
	}
	if n.engine != nil {
		n.engine.invalidateNow()
	}
}

const maxTextHistory = 100

type textSnapshot struct {
	text          string
	caret, anchor int
}

func (n *Node) textSnapshot() textSnapshot {
	return textSnapshot{text: n.text, caret: n.caret, anchor: n.selAnchor}
}

func appendTextHistory(stack []textSnapshot, s textSnapshot) []textSnapshot {
	stack = append(stack, s)
	if len(stack) > maxTextHistory {
		copy(stack, stack[len(stack)-maxTextHistory:])
		for i := maxTextHistory; i < len(stack); i++ {
			stack[i] = textSnapshot{}
		}
		stack = stack[:maxTextHistory]
	}
	return stack
}

func (n *Node) pushTextUndo(s textSnapshot) {
	n.undoStack = appendTextHistory(n.undoStack, s)
	n.redoStack = nil
}

func (n *Node) pushTextRedo(s textSnapshot) {
	n.redoStack = appendTextHistory(n.redoStack, s)
}

func (n *Node) clearTextHistory() {
	n.undoStack = nil
	n.redoStack = nil
}

func (n *Node) setText(s string) {
	if n.text == s {
		return
	}
	n.text = s
	if n.textSelectable {
		n.roSelA, n.roSelB = 0, 0
	}
	if !n.syncingText {
		// External signal updates start a fresh history branch rather than
		// being undone back to text the user did not type.
		n.clearTextHistory()
	}
	if n.engine != nil {
		// TextInput has content-independent natural geometry and handles long
		// values by horizontal scrolling, so typing only dirties placement.
		n.engine.layoutNodeChanged(n, n.kind != kindTextInput)
	}
}

// Children runs fn with n as the current container. Widgets created inside fn
// are appended to n in order.
func (n *Node) Children(fn func()) *Node {
	checkBuildGID(n.engine)
	b := &builder{engine: n.engine, parent: n, owner: n.owner, prev: curBuilder}
	prevCtx := captureContext()
	if n.owner != nil {
		// Bindings created inside belong to the container's owner, the one
		// that disposes the container.
		currentOwner = n.owner
	}
	curEngine = n.engine
	curBuilder = b
	defer prevCtx.restore()
	fn()
	if n.engine != nil {
		n.engine.markNodeLayout(n, true)
		if n.engine.laidOut {
			n.engine.invalidateNow()
		}
	}
	return n
}

// Key assigns a stable lookup key used by tests and automation.
func (n *Node) Key(k string) *Node {
	n.key = k
	return n
}

// Bounds returns the node's absolute layout rectangle from the last layout
// pass. It is zero before layout or after Show/Each detaches the node.
func (n *Node) Bounds() Rect {
	if n == nil || n.detached {
		return Rect{}
	}
	return n.abs
}

// Disabled marks the node disabled (true when called without arguments). A
// disabled node and its descendants ignore pointer/keyboard input and paint
// muted. Pass false to enable it again; for reactive state use the Disabled
// attribute with Style.
func (n *Node) Disabled(disabled ...bool) *Node {
	v := true
	if len(disabled) > 0 {
		v = disabled[0]
	}
	n.claimStyleProp(stylePropDisabled)
	n.setDisabled(v)
	return n
}

func (n *Node) setDisabled(v bool) {
	if n == nil || n.disabled == v {
		return
	}
	n.disabled = v
	if n.engine != nil {
		if v {
			n.engine.disabledChanged(n)
		}
		n.engine.invalidateNow()
	}
}

// effectiveDisabled reports whether n or any ancestor is disabled.
func (n *Node) effectiveDisabled() bool {
	for p := n; p != nil; p = p.parent {
		if p.disabled {
			return true
		}
	}
	return false
}

func nodeWithin(n, ancestor *Node) bool {
	for p := n; p != nil; p = p.parent {
		if p == ancestor {
			return true
		}
	}
	return false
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

// ContextMenu sets a static right-click menu for this node. Descendants
// without their own ContextMenu inherit the nearest ancestor's menu. Calling
// with no arguments clears the menu. Items are copied, so later caller slice
// mutations do not affect the menu; call ContextMenu again to update states.
func (n *Node) ContextMenu(items ...MenuItem) *Node {
	if n == nil {
		return n
	}
	if len(items) == 0 {
		n.contextMenu = nil
	} else {
		n.contextMenu = cloneMenuItems(items)
	}
	return n
}

// ScrollTo sets the vertical scroll offset of a vertical Scroll container or
// TextArea (clamped to [0, max] at layout) and turns off sticking to the bottom
// on Scroll containers. It does not move or reveal the caret.
func (n *Node) ScrollTo(offset float64) *Node {
	if n == nil || (n.kind != kindScroll && n.kind != kindTextArea) {
		return n
	}
	if offset < 0 {
		offset = 0
	}
	n.scrollFollow = false
	n.textRevealCaret = false
	n.scrollY = offset
	if n.engine != nil {
		n.engine.cancelSmoothScrollForNode(n)
		scrollbarActivity(n, scrollbarIdleDelay)
		n.engine.markProgrammaticScroll()
		n.engine.layoutNodeChanged(n, false)
	}
	return n
}

// ScrollToBottom keeps the viewport pinned to the end of the content, including
// when the content later grows.
func (n *Node) ScrollToBottom() *Node {
	if n == nil {
		return n
	}
	n.scrollFollow = true
	if n.engine != nil {
		n.engine.cancelSmoothScrollForNode(n)
		scrollbarActivity(n, scrollbarIdleDelay)
		n.engine.layoutNodeChanged(n, false)
	}
	return n
}

// ScrollToX sets the horizontal scroll offset of a horizontal Scroll container,
// TextArea, or horizontal Tabs strip (clamped to its scroll range at layout).
// It does not move the caret or select another tab.
func (n *Node) ScrollToX(offset float64) *Node {
	if n == nil || (n.kind != kindScroll && n.kind != kindTextArea && n.kind != kindTabs) || (n.kind == kindScroll && n.dir != Horizontal) {
		return n
	}
	if offset < 0 {
		offset = 0
	}
	n.scrollX = offset
	n.textRevealCaret = false
	if n.engine != nil {
		n.engine.cancelSmoothScrollForNode(n)
		scrollbarActivity(n, scrollbarIdleDelay)
		n.engine.markProgrammaticScroll()
		n.engine.layoutNodeChanged(n, false)
	}
	return n
}

// ScrollOffset returns the current vertical scroll offset in points (for
// vertical Scroll containers and TextArea).
func (n *Node) ScrollOffset() float64 {
	if n == nil {
		return 0
	}
	return n.scrollY
}

// ScrollXOffset returns the current horizontal offset of a horizontal Scroll
// container or TextArea.
func (n *Node) ScrollXOffset() float64 {
	if n == nil || (n.kind != kindScroll && n.kind != kindTextArea && n.kind != kindTabs) || (n.kind == kindScroll && n.dir != Horizontal) {
		return 0
	}
	return n.scrollX
}

// selectionBounds returns the normalized selected rune range [start, end),
// clamped to runeLen.
func (n *Node) selectionBounds(runeLen int) (start, end int) {
	a, b := n.selAnchor, n.caret
	if a < 0 {
		a = 0
	}
	if a > runeLen {
		a = runeLen
	}
	if b < 0 {
		b = 0
	}
	if b > runeLen {
		b = runeLen
	}
	if a > b {
		return b, a
	}
	return a, b
}

// focusable reports whether a node takes keyboard focus.
func (n *Node) focusable() bool {
	if n == nil || n.detached || n.effectiveDisabled() || ((n.kind == kindTabs || n.kind == kindSelect) && len(n.options) == 0) {
		return false
	}
	if n.inter != nil && n.inter.focusableSet {
		return n.inter.focusable
	}
	return n.kind == kindButton || n.kind == kindTextInput || n.kind == kindTextArea ||
		n.kind == kindCheckbox || n.kind == kindRadio || n.kind == kindSwitch || n.kind == kindSlider || n.kind == kindTabs || n.kind == kindSelect ||
		n.kind == kindColorPicker || (n.kind == kindRichText && n.hasLinkSpans()) ||
		(n.kind == kindScroll && n.listData() != nil)
}

func (n *Node) interactive() bool {
	if n == nil || n.effectiveDisabled() {
		return false
	}
	return n.customInteractive() || n.kind == kindButton || n.kind == kindTextInput || n.kind == kindTextArea ||
		n.kind == kindCheckbox || n.kind == kindRadio || n.kind == kindSwitch || n.kind == kindSlider || n.kind == kindTabs || n.kind == kindSelect ||
		n.kind == kindColorPicker || (n.kind == kindRichText && (n.hasLinkSpans() || n.textSelectable)) ||
		((n.kind == kindText || n.kind == kindWrap) && n.textSelectable) || n.clickable()
}

// clickable reports whether a press on n is tracked until the release.
func (n *Node) clickable() bool {
	return n.onClick != nil || n.kind == kindButton || n.kind == kindCheckbox || n.kind == kindRadio || n.kind == kindSwitch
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

func (n *Node) marginX() float64 { return n.st.MarginLeft + n.st.MarginRight }
func (n *Node) marginY() float64 { return n.st.MarginTop + n.st.MarginBottom }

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
	checkBuildGID(n.engine)
	wasBuilt := d.sets > 0
	d.sets++
	d.active = show
	oldDispose := d.dispose
	d.dispose = nil
	oldChildren := n.children
	n.children = nil
	for _, c := range oldChildren {
		markDetached(c)
	}
	childOwner := newOwner(n.owner)
	prevCtx := captureContext()
	completed := false
	currentOwner = childOwner
	curEngine = n.engine
	curBuilder = &builder{engine: n.engine, parent: n, owner: childOwner, prev: prevCtx.builder}
	defer func() {
		prevCtx.restore()
		if completed {
			return
		}
		for _, c := range n.children {
			markDetached(c)
		}
		n.children = nil
		// Reset state flags and invalidate cached layout/scene BEFORE partial
		// cleanup can panic again, so Scene never serves pre-switch ops.
		d.sets = 0
		d.active = false
		d.dispose = nil
		if n.engine != nil {
			n.engine.dropDetached()
			n.engine.markNodeLayout(n, true)
			n.engine.invalidateNow()
		}
		func() {
			defer func() { _ = recover() }() // preserve original render/cleanup panic
			childOwner.dispose()
		}()
	}()
	// Detach old nodes and clear d.dispose before running cleanups so a panic
	// in user cleanup leaves an empty, retryable Show container.
	if oldDispose != nil {
		oldDispose()
	}
	d.render(show)
	completed = true
	d.dispose = childOwner.dispose
	if n.engine != nil && n.engine.remakeCapture {
		n.engine.remakes = append(n.engine.remakes, remakeRecord{kind: "Show", initial: !wasBuilt, nodes: len(n.children)})
	}
	if n.engine != nil {
		n.engine.dropDetached()
		n.engine.layoutNodeChanged(n, true)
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
