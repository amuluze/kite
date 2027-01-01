package ui

// KeyHandler handles a key event delivered by bubble from the focused node
// (or AX action target) up to its ancestors. Return true to consume the event
// and stop both bubbling and built-in key handling (such as Tab or arrows).
type KeyHandler func(KeyEvent) bool

// PointerHandler handles a pointer down, move or up event delivered by bubble
// (or directly to the pointer capture target and its ancestors). Return true
// to consume the event and stop bubbling and default click handling.
type PointerHandler func(PointerEvent) bool

// HoverHandler is notified when the pointer enters or leaves a node and its
// descendant hover chain.
type HoverHandler = func(bool)

// PointerEvent describes a pointer event delivered to a custom handler.
// X, Y are view points (top-left origin, same space as Bounds); LocalX, LocalY
// are relative to the receiving node's outer Bounds origin.
type PointerEvent struct {
	X, Y           float64
	LocalX, LocalY float64
	Button         int
	ClickCount     int
	Mods           Modifiers
}

// nodeInteraction is allocated lazily on nodes that use custom focus, event,
// AX override or state-style behavior so plain nodes stay compact.
type nodeInteraction struct {
	focusableSet bool
	focusable    bool
	imeSurface   IMESurface
	focusSig     *Signal[bool]
	hoverSig     *Signal[bool]
	pressSig     *Signal[bool]

	onKey  KeyHandler
	onDown PointerHandler
	onMove PointerHandler
	onUp   PointerHandler

	axRole     AXRole
	axRoleSet  bool
	axValue    string
	axValueSet bool
	axSetValue func(string)
	onSetValue func(string) bool
	axHint     string

	bare         bool
	hoverWatch   bool
	hoverInChain bool

	onShadowStyle func()
	onShadowPaint func()
	styleLayers   []*styleWhenLayer
	baseSt        styleState
	baseBg        colorSetting
	baseFg        colorSetting
	baseBorder    colorSetting
	baseOwners    map[styleProp]uint32

	// TextArea soft-wrap configuration, per-paragraph line cache and vertical
	// movement goal X (in points within the line's content).
	taNoWrap   bool
	taLines    *textAreaLineCache
	taGoalX    float64
	taGoalXSet bool

	// Per-node line layout caches. wrapCache stores the wrapped lines of a Wrap
	// node; richCache stores RichText lines keyed by spansRev so SetSpans makes
	// the entry stale.
	wrapCache *wrapLayoutResult
	richCache *richLinesCache

	// Virtualized List state (only set on kindScroll created by List or
	// MeasuredList).
	list         listBridge
	measuredList measuredListBridge

	// v0.6 custom drawing, transform, opacity, text metrics and image view state.
	drawFn, drawOverFn func(*Canvas, Rect)
	transform          AffineTransform
	transformSet       bool
	opacity            float64
	opacitySet         bool
	lineHeight         float64
	letterSpacing      float64
	imgFit             ImageFit
	imgFitSet          bool
	imgSmoothing       ImageSmoothing
	imgSmoothingSet    bool
	pathCache          map[string]cachedPathEntry
	trans              *nodeTransitionState

	// Custom widget extension hooks (used by priority-1 widgets without adding
	// more Kind values or widening Node).
	placeFn     func(e *Engine, n *Node, cr Rect)
	measureFn   func(e *Engine, n *Node, maxW, maxH float64) (w, h float64, ok bool)
	innerList   *Node              // inner virtual List for RowHeight forwarding (Table/Tree)
	widgetState any                // per-widget controller state owned by the widget's closure/owner
	tooltip     *tooltipController // Tooltip state (separate so Tooltip works on any widget)

	cursorSet  bool
	cursorKind CursorKind

	roles nodeWidgetRoles

	// Window-level overlay layer state.
	overlayLayerRoot   bool
	overlayPanel       bool
	overlayPassthrough bool
	overlayEntry       *overlayEntry

	// Radio option callbacks installed by RadioGroup's builder.
	radioActivate func()
	radioKey      KeyHandler
}

type nodeWidgetRoles struct {
	fontRole        uint8 // 0 body, 1 caption (FontSizeCaption), 2 title (FontSizeTitle)
	gapSpaceXS      bool
	marginBottomLG  bool
	paddingYSpaceXS bool
	radiusLarge     bool
	errorFg         bool
}

func (n *Node) ensureInter() *nodeInteraction {
	if n.inter == nil {
		n.inter = &nodeInteraction{}
	}
	return n.inter
}

func (n *Node) keyHandler() KeyHandler {
	if n == nil || n.inter == nil {
		return nil
	}
	return n.inter.onKey
}

func (n *Node) setFocusFlag(v bool) {
	if n == nil {
		return
	}
	n.focused = v
	if n.inter != nil && n.inter.focusSig != nil {
		n.inter.focusSig.Set(v)
	}
}

func (n *Node) setPressFlag(v bool) {
	if n == nil {
		return
	}
	n.pressed = v
	if n.inter != nil && n.inter.pressSig != nil {
		n.inter.pressSig.Set(v)
	}
}

// setHoverFlag updates hover-chain membership and its signal used by Hovered()
// conditions. n.hovered itself stays reserved for direct pointer hover so
// built-in hover paint never tints clickable ancestors.
func (n *Node) setHoverFlag(v bool) {
	if n == nil {
		return
	}
	if n.inter == nil {
		if !v {
			return
		}
		n.ensureInter()
	}
	n.inter.hoverInChain = v
	if n.inter.hoverSig != nil {
		n.inter.hoverSig.Set(v)
	}
}

func (n *Node) hoverSignal() *Signal[bool] {
	inter := n.ensureInter()
	if inter.hoverSig == nil {
		inter.hoverSig = NewSignal(inter.hoverInChain || n.hovered)
	}
	return inter.hoverSig
}

func (n *Node) pressSignal() *Signal[bool] {
	inter := n.ensureInter()
	if inter.pressSig == nil {
		inter.pressSig = NewSignal(n.pressed)
	}
	return inter.pressSig
}

// Focusable explicitly marks a custom container or control as keyboard-focusable
// (and therefore part of the Tab focus ring). Focusable() with no argument enables
// it; Focusable(false) disables focus on this node even if its kind is normally
// focusable. Disabled nodes and empty Tabs/Select never take focus.
func (n *Node) Focusable(enable ...bool) *Node {
	if n == nil {
		return n
	}
	v := true
	if len(enable) > 0 {
		v = enable[0]
	}
	inter := n.ensureInter()
	inter.focusableSet = true
	inter.focusable = v
	if !v && n.engine != nil && n.engine.focused == n {
		n.engine.setFocused(nil)
	}
	return n
}

// Focus requests keyboard focus for n through the engine focus rules.
func (n *Node) Focus() *Node { return n.RequestFocus() }

// RequestFocus moves keyboard focus to n if the node is attached, enabled and
// focusable. Detached (Show-replaced), disabled or non-focusable nodes keep the
// current focus unchanged. Direct Ref handles can simply hold the *Node.
func (n *Node) RequestFocus() *Node {
	if n == nil || n.engine == nil || n.engine.closed.Load() || n.detached || !n.focusable() {
		return n
	}
	if !nodeAttached(n.engine.root, n) {
		return n
	}
	n.engine.setFocused(n)
	return n
}

// Blur removes keyboard focus from n if n currently owns it.
func (n *Node) Blur() *Node {
	if n != nil && n.engine != nil && n.engine.focused == n {
		n.engine.setFocused(nil)
	}
	return n
}

// IsFocused reports whether n currently has keyboard focus and is attached.
func (n *Node) IsFocused() bool {
	return n != nil && n.focused && !n.detached && n.engine != nil && n.engine.focused == n
}

// FocusedSig returns a signal reflecting n's keyboard focus state, kept in sync
// by the engine on focus and blur.
func (n *Node) FocusedSig() *Signal[bool] {
	inter := n.ensureInter()
	if inter.focusSig == nil {
		inter.focusSig = NewSignal(n.IsFocused())
	}
	return inter.focusSig
}

// OnKey sets (or with nil clears) a keyboard bubble handler on n. Handlers run
// from the focused node up through its ancestors before built-in key handling.
func (n *Node) OnKey(fn KeyHandler) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().onKey = fn
	return n
}

// OnPointerDown sets a pointer press handler. Returning true consumes the press,
// stops bubbling, suppresses default click behavior and captures the pointer to
// this node until release, leaving the window, losing window focus, Escape,
// Disable or Detach.
func (n *Node) OnPointerDown(fn PointerHandler) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().onDown = fn
	return n
}

// OnPointerMove sets a pointer move handler. While the pointer is captured on n,
// moves are delivered to n and its ancestors even outside n's bounds.
func (n *Node) OnPointerMove(fn PointerHandler) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().onMove = fn
	return n
}

// OnPointerUp sets a pointer release handler. On default (non-captured) clicks,
// returning true suppresses the node's OnClick/toggle activation.
func (n *Node) OnPointerUp(fn PointerHandler) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().onUp = fn
	return n
}

// OnHover sets a hover callback. The callback receives true when the pointer
// enters n (or a descendant inside n) and false when the hover chain leaves n,
// including on window leave, disable or branch detach.
func (n *Node) OnHover(fn HoverHandler) *Node {
	if n == nil {
		return n
	}
	n.onHover = fn
	if n.engine != nil {
		n.engine.invalidateNow()
	}
	return n
}

// customInteractive reports whether node-specific handlers or focusable flags
// make this node a pointer/keyboard target regardless of widget kind.
func (n *Node) customInteractive() bool {
	if n == nil {
		return false
	}
	if n.onHover != nil {
		return true
	}
	if n.inter == nil {
		return false
	}
	return n.inter.hoverWatch || n.inter.onDown != nil || n.inter.onMove != nil || n.inter.onUp != nil || n.inter.onKey != nil ||
		(n.inter.focusableSet && n.inter.focusable)
}

func nodeAttached(root, n *Node) bool {
	if root == nil || n == nil {
		return false
	}
	for p := n; p != nil; p = p.parent {
		if p == root {
			return true
		}
	}
	return false
}

// PointerCapture returns the custom node currently holding pointer capture
// (set when its OnPointerDown handler consumes a press), or nil when none does.
func (e *Engine) PointerCapture() *Node {
	if e == nil || e.closed.Load() {
		return nil
	}
	return e.pointerCapture
}

func (e *Engine) releasePointerCapture() {
	if e == nil {
		return
	}
	if e.pointerCapture != nil {
		cap := e.pointerCapture
		e.pointerCapture = nil
		cap.setPressFlag(false)
	}
}

// HandleFocusLoss releases pointer capture and stuck pressed/drag states when
// the native window loses key focus. Keyboard focus itself is retained by the
// engine so returning to the window restores the previous focused widget.
// It runs the full CancelActiveGestures cleanup.
func (e *Engine) HandleFocusLoss() {
	e.CancelActiveGestures()
	if e != nil {
		e.dismissOverlaysOnBlur()
	}
}

// CancelActiveGestures cancels all in-progress pointer presses, drags (slider,
// scrollbar, text selection, read-only selection, list/link tab drags, picker
// drags), pointer capture, file-drop hover target, hover chain and held
// modifier flags without firing OnClick or pointer-up activation handlers.
// Window blur (key resign, app deactivation, first-responder resign) calls this
// so a drag interrupted by switching apps cannot continue moving values or
// trigger a click later. Keyboard focus is retained. Safe to call repeatedly.
func (e *Engine) CancelActiveGestures() {
	if e == nil || e.closed.Load() {
		return
	}
	e.heldMods = 0
	e.releasePointerCapture()
	if e.pressed != nil {
		e.pressed.setPressFlag(false)
		e.pressed = nil
	}
	if e.dragSlider != nil {
		e.dragSlider.setPressFlag(false)
		e.dragSlider = nil
	}
	if e.dragSelect != nil {
		e.dragSelect.setPressFlag(false)
		e.dragSelect = nil
	}
	if e.dragPicker != nil {
		e.dragPicker = nil
	}
	if e.dragText != nil {
		e.dragText = nil
		e.textSelMode = 0
	}
	if e.roSelDrag != nil {
		e.roSelDrag = nil
	}
	if e.scrollDrag != nil {
		e.scrollDrag = nil
	}
	if e.dragTabClose != nil {
		e.dragTabClose.tabCloseDownIdx = -1
		e.dragTabClose = nil
	}
	if e.dragLinkNode != nil {
		e.dragLinkNode = nil
		e.dragLinkSpan = -1
	}
	if e.fileDropTarget != nil {
		e.fileDropTarget = nil
	}
	if e.hovered != nil || len(e.hoverChain) > 0 {
		e.setHovered(nil)
	}
	e.invalidateNow()
}

// bubbleKey delivers ev to OnKey handlers starting at from and walking up to
// ancestors, stopping at the first handler returning true. It returns true when
// consumed. Built-in widget key logic is intentionally not part of this walk.
func (e *Engine) bubbleKey(from *Node, ev KeyEvent) bool {
	for p := from; p != nil; p = p.parent {
		if p.detached {
			return false
		}
		if h := p.keyHandler(); h != nil {
			if h(ev) {
				return true
			}
		}
	}
	return false
}

func makePointerEvent(n *Node, x, y, lx, ly float64, button, clickCount int, mods Modifiers) PointerEvent {
	return PointerEvent{X: x, Y: y, LocalX: lx, LocalY: ly, Button: button, ClickCount: clickCount, Mods: mods}
}

func (e *Engine) localOffsetPoint(n *Node, x, y float64) (float64, float64) {
	lx, ly := e.viewPointToLocal(n, x, y)
	return lx - n.abs.X, ly - n.abs.Y
}

// bubblePointerDown walks from start up through ancestors. It returns the node
// whose OnPointerDown consumed the press (and captured the pointer), or nil.
func (e *Engine) bubblePointerDown(start *Node, x, y float64, button, clickCount int, mods Modifiers) *Node {
	for p := start; p != nil; p = p.parent {
		if p.detached || p.effectiveDisabled() {
			return nil
		}
		if p.inter != nil && p.inter.onDown != nil {
			lx, ly := e.localOffsetPoint(p, x, y)
			if p.inter.onDown(makePointerEvent(p, x, y, lx, ly, button, clickCount, mods)) {
				return p
			}
		}
	}
	return nil
}

func (e *Engine) bubblePointerMove(start *Node, x, y float64) bool {
	called := false
	for p := start; p != nil; p = p.parent {
		if p.detached {
			break
		}
		if !p.effectiveDisabled() && p.inter != nil && p.inter.onMove != nil {
			called = true
			lx, ly := e.localOffsetPoint(p, x, y)
			if p.inter.onMove(makePointerEvent(p, x, y, lx, ly, 0, 0, 0)) {
				return true
			}
		}
	}
	return called
}

func (e *Engine) bubblePointerUp(start *Node, x, y float64, button, clickCount int, mods Modifiers) bool {
	for p := start; p != nil; p = p.parent {
		if p.detached {
			return false
		}
		if !p.effectiveDisabled() && p.inter != nil && p.inter.onUp != nil {
			lx, ly := e.localOffsetPoint(p, x, y)
			if p.inter.onUp(makePointerEvent(p, x, y, lx, ly, button, clickCount, mods)) {
				return true
			}
		}
	}
	return false
}
