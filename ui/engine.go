package ui

import (
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
)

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

	overlayLayer     *Node // window-level floating overlay layer, last child of root
	overlayHoverHook func()
	overlayPressHook func()

	viewRuns      int
	remakeCapture bool
	remakes       []remakeRecord
	diag          *testerDiagnostics // non-nil only for NewTester engines

	width, height float64
	textMeasure   TextMeasurer
	textCache     map[textKey]TextMetrics
	monoFit       map[fitKey]float64
	// wrapAppend keeps recent wrap layouts so streaming text that only grew at
	// the end wraps from its last line instead of wrapping the whole text.
	wrapAppend    [4]wrapAppendEntry
	wrapAppendSeq uint64
	richAppend    [4]richAppendEntry
	richAppendSeq uint64
	theme         *Theme
	themeExplicit bool // set via Engine.SetTheme; global SetTheme skips explicit engines
	layoutDirty   bool
	paintDirty    bool
	layoutGen     uint64
	measureEpoch  uint64
	laidOut       bool
	layoutVisits  int
	invalidate    func()

	hovered                *Node
	pressed                *Node
	focused                *Node
	pointerCapture         *Node
	hoverChain             []*Node
	hoverChainNext         []*Node
	dragSlider             *Node
	dragPicker             *Node
	dragText               *Node
	roSelDrag              *Node
	fileDropTarget         *Node
	dropDispatching        bool
	axTargets              []*Node
	axSubIndex             []int
	dragSelect             *Node
	dragTabClose           *Node
	dragLinkNode           *Node
	dragLinkSpan           int
	selectPopup            SelectPopupHandler
	typeaheadNode          *Node
	typeaheadBuf           string
	typeaheadAt            time.Time
	nowFn                  func() time.Time
	clock                  *manualClock
	transCtl               *transitionController
	scrollMotion           *engineScrollMotion
	externalFrameClock     bool
	frameClockHandler      func(active bool)
	frameClockDemand       bool
	pointerX, pointerY     float64
	pointerInside          bool
	heldMods               Modifiers
	scrollDrag             *Node
	scrollDragAxis         Direction
	scrollDragGrab         float64
	scrollMomentumActive   bool
	scrollSuppressMomentum bool
	textSelMode            int // 0 = character, 1 = word, 2 = line while dragging text
	textSelStart           int
	textSelEnd             int
	clipboard              Clipboard
	urlOpener              func(string)

	closed   atomic.Bool
	wakeID   uint64
	postQ    *enginePostQueue
	buildGID uint64

	scene Scene
	// sceneBufs alternate between builds, so no frame allocates a display
	// list and the previous one stays readable for one more build.
	sceneBufs   [2][]Op
	sceneTables [2]sceneTables
	sceneFlip   int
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
	th := activeThemeSnapshot()
	e := &Engine{
		view:         view,
		width:        float64(width),
		height:       float64(height),
		textMeasure:  heuristicMeasurer{},
		theme:        th,
		layoutDirty:  true,
		paintDirty:   true,
		measureEpoch: 1,
	}
	e.root = &Node{kind: kindRoot, engine: e, theme: th, st: defaultStyleFor(th), layoutDirty: true, measureDirty: true}
	e.root.owner = newOwner(nil)
	e.root.owner.engine = e
	e.postQ = &enginePostQueue{}
	e.root.st.Background = th.Background
	e.root.st.Align = AlignStretch
	e.root.dir = Vertical
	registerThemeEngine(e)
	return e
}

// SetTheme rethemes this engine's existing tree and future dynamic branches and
// pins that theme on this engine: later global ui.SetTheme calls do not override
// it. Un-pinned engines continue to follow global SetTheme. Color-only changes
// mark paint dirty only; changes to Theme.Metrics re-measure and re-layout, while
// explicit FontSize and Radius attributes stay in effect.
func (e *Engine) SetTheme(t Theme) {
	if e == nil || e.closed.Load() {
		return
	}
	e.themeExplicit = true
	e.setThemeSnapshot(newThemeSnapshot(t))
}

func (e *Engine) setThemeSnapshot(th *Theme) {
	if e == nil || th == nil || e.closed.Load() {
		return
	}
	metricsChanged := e.theme == nil || e.theme.Metrics != th.Metrics
	e.theme = th
	traverse(e.root, func(n *Node) { n.applyTheme(th) })
	if e.overlayLayer != nil {
		traverse(e.overlayLayer, func(n *Node) { n.applyTheme(th) })
	}
	if metricsChanged {
		e.measureEpoch++
		e.markAllLayoutDirty()
	}
	e.invalidateNow()
}

// Root returns the synthetic root node.
func (e *Engine) Root() *Node { return e.root }

// SetTextMeasurer installs a platform text measurer, such as CoreText on
// macOS.
func (e *Engine) SetTextMeasurer(m TextMeasurer) {
	if m != nil {
		e.textMeasure = m
	}
	// Cached metrics and fits belong to the measurer that produced them.
	clear(e.textCache)
	clear(e.monoFit)
	e.measureEpoch++
	e.markAllLayoutDirty()
}

// SetInvalidator sets the callback that asks the window backend to redraw.
// A non-nil callback also wakes the UI thread for Post.
func (e *Engine) SetInvalidator(fn func()) {
	if e == nil {
		return
	}
	e.invalidate = fn
	q := e.postQueue()
	q.mu.Lock()
	if !q.closed {
		q.wake = fn
	}
	q.mu.Unlock()
	e.registerWake(fn)
}

func (e *Engine) markLayoutDirty() {
	if e.root != nil {
		e.root.layoutDirty = true
		e.root.measureDirty = true
	}
	e.layoutDirty = true
	e.paintDirty = true
}

func (e *Engine) markNodeLayout(n *Node, remeasure bool) {
	if e == nil || n == nil {
		return
	}
	for p := n; p != nil; p = p.parent {
		p.layoutDirty = true
		if remeasure {
			p.measureDirty = true
		}
	}
	e.layoutDirty = true
	e.paintDirty = true
}

func (e *Engine) layoutNodeChanged(n *Node, remeasure bool) {
	e.markNodeLayout(n, remeasure)
	e.invalidateNow()
}

func (e *Engine) markAllLayoutDirty() {
	traverse(e.root, func(n *Node) {
		n.layoutDirty = true
		n.measureDirty = true
	})
	e.layoutDirty = true
	e.paintDirty = true
}

func (e *Engine) invalidateNow() {
	e.paintDirty = true
	if e.invalidate != nil {
		e.invalidate()
	}
}

func (e *Engine) ensureBuilt() {
	if e.built {
		return
	}
	checkBuildGID(e)
	prevCtx := captureContext()
	o := e.root.owner
	prevRootChildren := len(e.root.children)
	prevOwnerChildren := len(o.children)
	prevCleanups := len(o.cleanups)
	completed := false
	currentOwner = o
	curEngine = e
	curBuilder = &builder{engine: e, parent: e.root, owner: o, prev: curBuilder}
	defer prevCtx.restore()
	defer func() {
		if completed {
			return
		}
		extraChildren := o.children[prevOwnerChildren:]
		extraCleanups := o.cleanups[prevCleanups:]
		o.children = o.children[:prevOwnerChildren]
		o.cleanups = o.cleanups[:prevCleanups]
		for _, child := range e.root.children[prevRootChildren:] {
			markDetached(child)
		}
		e.root.children = e.root.children[:prevRootChildren]
		e.layoutDirty = true
		e.paintDirty = true
		func() {
			defer func() { _ = recover() }()
			disposeOwned(nil, extraChildren, extraCleanups)
		}()
	}()
	e.viewRuns++
	e.view()
	e.initOverlayLayer()
	e.built = true
	completed = true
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
	e.markLayoutDirty()
	e.invalidateNow()
}

// Scene builds (or rebuilds) the display list at the given size and returns
// it. The saved scene is also available through LastScene.
//
// A clean Scene call reuses the last scene. A rebuild alternates between two
// buffers: a scene stays intact until the second rebuilding Scene call after
// it, and is overwritten by that call. Copy the slice to keep it longer.
func (e *Engine) Scene(width, height, scale float64) Scene {
	e.DrainPosted()
	e.tickTransitions()
	if width > 0 && height > 0 {
		if e.width != width || e.height != height {
			e.width, e.height = width, height
			e.markLayoutDirty()
		}
	}
	e.ensureLayout()
	if e.paintDirty {
		e.buildScene()
	}
	return e.scene
}

// LastScene returns the most recently built scene. Its Ops slice belongs to
// the engine and follows the same rule as Scene's.
func (e *Engine) LastScene() Scene { return e.scene }

// --- pointer input ---

func (e *Engine) hitTest(x, y float64) *Node {
	if e.overlayLayer != nil && len(e.overlayLayer.children) > 0 {
		if h := hitNodeMat(e.overlayLayer, x, y, IdentityTransform()); h != nil {
			return h
		}
	}
	return hitNode(e.root, x, y)
}

func hitNode(n *Node, x, y float64) *Node {
	return hitNodeMat(n, x, y, IdentityTransform())
}

// hitNodeMat walks with cumulative matrix mat mapping n's painted layout space
// (including n's own Transform, which wraps both n's own box and children) to
// root view space. Point (x, y) is always expressed in root view space.
func hitNodeMat(n *Node, x, y float64, mat AffineTransform) *Node {
	if n == nil {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if n.kind == kindScroll && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	if n.inter != nil && n.inter.overlayPassthrough {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if h := hitNodeMat(n.children[i], x, y, mn); h != nil {
			return h
		}
	}
	if (n.interactive() || (n.inter != nil && n.inter.overlayPanel)) && n.abs.Contains(lx, ly) {
		return n
	}
	return nil
}

// scrollChainAt returns enabled scroll containers under (x, y) ordered from
// innermost to outermost, pruning children clipped by ancestor viewports.
func scrollChainAt(n *Node, x, y float64) []*Node {
	return scrollChainAtMat(n, x, y, IdentityTransform())
}

func scrollChainAtMat(n *Node, x, y float64, mat AffineTransform) []*Node {
	var out []*Node
	if n == nil || n.effectiveDisabled() {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if (n.kind == kindScroll || n.kind == kindTextArea || n.kind == kindTabs) && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		out = append(out, scrollChainAtMat(n.children[i], x, y, mn)...)
	}
	if n.kind == kindScroll || n.kind == kindTextArea || n.kind == kindTabs {
		out = append(out, n)
	}
	return out
}

// setHovered updates the hover chain from n (innermost target) up through its
// ancestors: leaving nodes fire onHover(false) inner-first, entering nodes fire
// outer-first. Moving between descendants of the same container does not
// re-trigger the container's hover callback.
func (e *Engine) setHovered(n *Node) {
	old := e.hoverChain
	next := e.hoverChainNext[:0]
	for p := n; p != nil; p = p.parent {
		if p.detached {
			break
		}
		next = append(next, p)
	}

	// Keep the longest shared tail (root side) of the old and new chains.
	shared := 0
	maxShared := len(old)
	if len(next) < maxShared {
		maxShared = len(next)
	}
	for shared < maxShared && old[len(old)-1-shared] == next[len(next)-1-shared] {
		shared++
	}
	changed := shared < len(old) || shared < len(next)
	if !changed {
		return
	}

	// Update chain signals and direct hover flags before callbacks so reads
	// are consistent. Only the innermost hit node gets direct n.hovered for paint.
	for i := 0; i < len(old)-shared; i++ {
		old[i].setHoverFlag(false)
		old[i].hovered = false
	}
	for i := 0; i < len(next); i++ {
		next[i].setHoverFlag(true)
		next[i].hovered = i == 0
	}
	if len(next) == 0 {
		e.hovered = nil
	} else {
		e.hovered = next[0]
	}
	e.hoverChain, e.hoverChainNext = next, old[:0]
	// Leave callbacks inner-first, then enter callbacks outer-first.
	for i := 0; i < len(old)-shared; i++ {
		if old[i].onHover != nil {
			old[i].onHover(false)
		}
	}
	for i := len(next) - 1 - shared; i >= 0; i-- {
		if next[i].onHover != nil {
			next[i].onHover(true)
		}
	}
	e.onHoverChainChanged()
	e.invalidateNow()
}

// HandleMouseMove updates hover state or continues a scrollbar, slider or text drag.
func (e *Engine) HandleMouseMove(x, y float64) {
	if e == nil || e.closed.Load() {
		return
	}
	e.DrainPosted()
	e.ensureLayout()
	e.pointerX, e.pointerY = x, y
	e.pointerInside = true
	e.revealScrollbarAtPoint(x, y)
	if e.pointerCapture != nil {
		capNode := e.pointerCapture
		if capNode.detached || capNode.effectiveDisabled() || !nodeAttached(e.root, capNode) {
			e.releasePointerCapture()
		} else {
			e.bubblePointerMove(capNode, x, y)
			e.setHovered(e.hitTest(x, y))
			e.invalidateNow()
			return
		}
	}
	if e.scrollDrag != nil {
		if e.scrollDrag.detached || e.scrollDrag.effectiveDisabled() {
			e.scrollDrag = nil
		} else {
			e.updateScrollbarDrag(x, y)
			return
		}
	}
	if e.roSelDrag != nil {
		if e.roSelDrag.detached || e.roSelDrag.effectiveDisabled() {
			e.roSelDrag = nil
		} else {
			if e.roSelDrag.kind == kindRichText {
				e.roSelDrag.roSelB = e.richIndexAtPoint(e.roSelDrag, x, y)
				if e.roSelDrag.roSelA != e.roSelDrag.roSelB && e.dragLinkNode == e.roSelDrag {
					e.dragLinkNode = nil
					e.dragLinkSpan = -1
				}
			} else {
				e.roSelDrag.roSelB = e.staticIndexAtPoint(e.roSelDrag, x, y)
			}
			e.roSelDrag.paintChanged()
			e.setHovered(e.hitTest(x, y))
			e.invalidateNow()
			return
		}
	}
	if e.dragLinkNode != nil {
		if e.dragLinkNode.detached || e.dragLinkNode.effectiveDisabled() {
			e.dragLinkNode = nil
			e.dragLinkSpan = -1
		} else {
			e.invalidateNow()
			return
		}
	}
	if e.dragTabClose != nil {
		if e.dragTabClose.detached || e.dragTabClose.effectiveDisabled() {
			e.dragTabClose.tabCloseDownIdx = -1
			e.dragTabClose = nil
		} else {
			e.invalidateNow()
			return
		}
	}
	if e.dragSelect != nil {
		if e.dragSelect.detached || e.dragSelect.effectiveDisabled() {
			e.dragSelect.setPressFlag(false)
			e.dragSelect = nil
		} else {
			e.dragSelect.setPressFlag(e.nodeContainsViewPoint(e.dragSelect, x, y))
			e.setHovered(e.hitTest(x, y))
			e.invalidateNow()
			return
		}
	}
	if e.dragPicker != nil {
		p := e.dragPicker
		if p.detached || p.effectiveDisabled() {
			e.dragPicker = nil
		} else {
			e.pickerDragToPoint(p, p.pickerPart, x, y)
			return
		}
	}
	if e.dragSlider != nil {
		e.setSliderFromPoint(e.dragSlider, x, y)
		return
	}
	if e.dragText != nil {
		if e.dragText.detached || e.dragText.effectiveDisabled() {
			e.dragText = nil
			e.textSelMode = 0
		} else {
			e.dragTextSelectionToPoint(e.dragText, x, y)
			e.setHovered(e.hitTest(x, y))
			return
		}
	}
	hitMove := e.hitTest(x, y)
	movedCustom := e.bubblePointerMove(hitMove, x, y)
	e.setHovered(hitMove)
	if movedCustom {
		e.invalidateNow()
	}
}

// HandleMouseDown begins a single-click press, focus change or slider drag.
func (e *Engine) HandleMouseDown(x, y float64, button int) {
	e.HandleMouseDownWithMods(x, y, button, 1, 0)
}

// HandleMouseDownCount begins a press with a platform click count: 1 places
// the caret, 2 selects a word and 3 or more select a line.
func (e *Engine) HandleMouseDownCount(x, y float64, button, clickCount int) {
	e.HandleMouseDownWithMods(x, y, button, clickCount, 0)
}

// HandleMouseDownWithMods is like HandleMouseDownCount and also accepts key
// modifiers. ModShift on text fields extends the selection from the current
// anchor to the clicked position. Presses on disabled controls are swallowed
// (no focus change, no click fall-through to ancestors).
func (e *Engine) HandleMouseDownWithMods(x, y float64, button, clickCount int, mods Modifiers) {
	if e == nil || e.closed.Load() {
		return
	}
	mods |= e.heldMods
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	if button != 0 {
		return
	}
	e.textSelMode = 0
	e.onPointerDownOverlays(x, y)
	if e.beginScrollbarDrag(x, y) {
		// Scrollbar presses are chrome interactions: do not focus, press or
		// click underlying content controls.
		return
	}
	hit := e.pointerTarget(x, y)
	if hit == nil {
		e.setFocused(nil)
		return
	}
	if hit.effectiveDisabled() {
		return
	}
	e.releasePointerCapture()
	if capNode := e.bubblePointerDown(hit, x, y, button, clickCount, mods); capNode != nil {
		if capNode.detached || !nodeAttached(e.root, capNode) {
			e.invalidateNow()
			return
		}
		e.pointerCapture = capNode
		capNode.setPressFlag(true)
		e.pressed = nil
		e.setHovered(hit)
		e.invalidateNow()
		return
	}
	if listNode, rowIdx, ok := listClickRowTarget(e, x, y, hit); ok {
		e.setFocused(listNode)
		if rowIdx >= 0 {
			listNode.listData().handleRowClick(rowIdx, mods)
		}
		e.invalidateNow()
		return
	}
	switch hit.kind {
	case kindTextInput, kindTextArea:
		e.setFocused(hit)
		if mods&ModShift != 0 {
			e.beginTextShiftClickSelection(hit, x, y)
		} else {
			e.beginTextMouseSelection(hit, x, y, clickCount)
		}
		e.dragText = hit
	case kindText, kindWrap:
		if !(nodeInOverlayPanel(hit) && !hit.focusable()) {
			e.setFocused(hit)
		}
		if !hit.textSelectable {
			break
		}
		runesLen := len([]rune(hit.text))
		if mods&ModShift != 0 {
			hit.roSelB = e.staticIndexAtPoint(hit, x, y)
		} else {
			idx := e.staticIndexAtPoint(hit, x, y)
			switch {
			case clickCount >= 3:
				hit.roSelA, hit.roSelB = 0, runesLen
			case clickCount == 2:
				hit.roSelA, hit.roSelB = wordSpanAtRunes([]rune(hit.text), idx)
			default:
				hit.roSelA, hit.roSelB = idx, idx
			}
		}
		e.roSelDrag = hit
		hit.paintChanged()
		e.setHovered(hit)
		e.invalidateNow()
		return
	case kindButton, kindCheckbox, kindRadio, kindSwitch:
		e.setFocused(hit)
	case kindTabs:
		if len(hit.options) == 0 {
			e.setFocused(nil)
		} else {
			e.setFocused(hit)
			if hit.tabsClosable {
				if ci := e.tabCloseAtPoint(hit, x, y); ci >= 0 {
					e.dragTabClose = hit
					hit.tabCloseDownIdx = ci
					e.invalidateNow()
					return
				}
			}
			e.selectTab(hit, e.tabIndexAtPoint(hit, x, y))
		}
	case kindRichText:
		e.dragLinkNode = nil
		e.dragLinkSpan = -1
		if !hit.textSelectable {
			if idx := e.richLinkSpanAtPoint(hit, x, y); idx >= 0 {
				e.dragLinkNode = hit
				e.dragLinkSpan = idx
				hit.linkFocusIdx = idx
				e.setHovered(hit)
				e.invalidateNow()
			} else {
				if !hit.clickable() {
					e.setFocused(nil)
					return
				}
			}
			if e.dragLinkNode != nil {
				return
			}
		} else {
			e.setFocused(hit)
			idx := e.richIndexAtPoint(hit, x, y)
			if mods&ModShift != 0 {
				hit.roSelB = idx
			} else {
				runes := richSourceRunes(hit)
				switch {
				case clickCount >= 3:
					hit.roSelA, hit.roSelB = 0, len(runes)
				case clickCount == 2:
					hit.roSelA, hit.roSelB = wordSpanAtRunes(runes, idx)
				default:
					hit.roSelA, hit.roSelB = idx, idx
				}
			}
			e.roSelDrag = hit
			if mods&ModShift == 0 && clickCount == 1 {
				if li := e.richLinkSpanAtPoint(hit, x, y); li >= 0 {
					e.dragLinkNode = hit
					e.dragLinkSpan = li
					hit.linkFocusIdx = li
				} else {
					hit.linkFocusIdx = -1
				}
			}
			hit.paintChanged()
			e.setHovered(hit)
			e.invalidateNow()
			return
		}
	case kindSelect:
		if len(hit.options) == 0 {
			e.setFocused(nil)
		} else {
			e.setFocused(hit)
			hit.setPressFlag(true)
			e.dragSelect = hit
		}
	case kindSlider:
		e.setFocused(hit)
		hit.setPressFlag(true)
		e.dragSlider = hit
		e.setSliderFromPoint(hit, x, y)
	case kindColorPicker:
		e.pickerPointerDown(hit, x, y)
	default:
		if hit.focusable() {
			e.setFocused(hit)
		} else if !nodeInOverlayPanel(hit) {
			e.setFocused(nil)
		}
	}
	if hit.kind != kindSlider && (hit.clickable() || (hit.inter != nil && hit.inter.onUp != nil)) {
		hit.setPressFlag(true)
		e.pressed = hit
	}
	e.setHovered(hit)
	e.invalidateNow()
}

// HandleMouseUp finishes a press, click or slider drag.
func (e *Engine) HandleMouseUp(x, y float64, button int) {
	if e == nil || e.closed.Load() {
		return
	}
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	if button != 0 {
		return
	}
	if e.pointerCapture != nil {
		capNode := e.pointerCapture
		e.releasePointerCapture()
		if !capNode.detached && !capNode.effectiveDisabled() {
			e.bubblePointerUp(capNode, x, y, button, 1, 0)
		}
		e.setHovered(e.hitTest(x, y))
		e.invalidateNow()
		return
	}
	roSelConsumed := false
	if e.roSelDrag != nil {
		dn := e.roSelDrag
		e.roSelDrag = nil
		roSelConsumed = true
		if dn.kind == kindRichText && dn.textSelectable && e.dragLinkNode == dn && !dn.detached {
			a, b := dn.staticSelBounds(len(richSourceRunes(dn)))
			if a == b {
				// Collapsed click on a link without drag: fall through to link activation.
				roSelConsumed = false
			}
		}
	}
	if roSelConsumed {
		e.invalidateNow()
		return
	}
	if e.dragLinkNode != nil {
		n, idx := e.dragLinkNode, e.dragLinkSpan
		e.dragLinkNode = nil
		e.dragLinkSpan = -1
		if !n.detached && !n.effectiveDisabled() && n.runIsLink(idx) && e.richLinkSpanAtPoint(n, x, y) == idx {
			e.activateRichLink(n, idx)
		}
		e.invalidateNow()
		return
	}
	if e.dragTabClose != nil {
		n := e.dragTabClose
		downIdx := n.tabCloseDownIdx
		n.tabCloseDownIdx = -1
		e.dragTabClose = nil
		if !n.detached && !n.effectiveDisabled() && downIdx >= 0 && downIdx < len(n.options) &&
			n.tabsClosable && n.tabOnClose != nil && e.tabCloseAtPoint(n, x, y) == downIdx {
			n.tabOnClose(n.options[downIdx], downIdx)
		}
		e.invalidateNow()
		return
	}
	if e.dragSelect != nil {
		s := e.dragSelect
		e.dragSelect = nil
		inside := !s.detached && !s.effectiveDisabled() && e.nodeContainsViewPoint(s, x, y)
		s.setPressFlag(false)
		if inside {
			e.openSelectPopup(s)
		}
		e.invalidateNow()
		return
	}
	if e.scrollDrag != nil {
		e.scrollDrag = nil
		e.invalidateNow()
		return
	}
	if e.dragPicker != nil {
		e.dragPicker = nil
		e.invalidateNow()
		return
	}
	if e.dragSlider != nil {
		s := e.dragSlider
		e.setSliderFromPoint(s, x, y)
		s.setPressFlag(false)
		e.dragSlider = nil
		if s.onClick != nil && e.nodeContainsViewPoint(s, x, y) {
			s.onClick()
		}
		e.invalidateNow()
		return
	}
	if e.dragText != nil {
		n := e.dragText
		e.dragText = nil
		if !n.detached && !n.effectiveDisabled() {
			e.dragTextSelectionToPoint(n, x, y)
		}
		e.textSelMode = 0
		e.invalidateNow()
	}
	p := e.pressed
	if p == nil {
		return
	}
	e.pressed = nil
	inside := e.nodeContainsViewPoint(p, x, y)
	p.setPressFlag(false)
	upConsumed := e.bubblePointerUp(p, x, y, button, 1, 0)
	if inside && !upConsumed {
		if p.kind == kindCheckbox || p.kind == kindSwitch {
			e.toggleCheckbox(p)
		}
		if p.kind == kindRadio && p.inter != nil && p.inter.radioActivate != nil {
			p.inter.radioActivate()
		}
		if p.onClick != nil {
			p.onClick()
		}
	}
	e.invalidateNow()
}

func (e *Engine) moveTextCaretToPoint(n *Node, x, y float64, keepAnchor bool) {
	if n == nil {
		return
	}
	oldCaret, oldAnchor, oldMarked := n.caret, n.selAnchor, n.marked
	e.clearMarked(n)
	idx := e.textIndexAtPoint(n, x, y)
	n.caret = idx
	if !keepAnchor {
		n.selAnchor = idx
	}
	if (n.kind == kindTextArea || n.kind == kindTextInput) && (n.caret != oldCaret || n.selAnchor != oldAnchor || oldMarked != "") {
		if n.kind == kindTextArea {
			n.textRevealCaret = true
		}
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

func (e *Engine) beginTextMouseSelection(n *Node, x, y float64, clickCount int) {
	oldCaret, oldAnchor, oldMarked := n.caret, n.selAnchor, n.marked
	e.clearMarked(n)
	idx := e.textIndexAtPoint(n, x, y)
	e.textSelStart, e.textSelEnd = idx, idx
	e.textSelMode = 0
	n.caret, n.selAnchor = idx, idx
	if clickCount >= 2 {
		mode := 1
		if clickCount >= 3 {
			mode = 2
		}
		start, end := textUnitBounds([]rune(n.text), idx, mode)
		n.selAnchor, n.caret = start, end
		e.textSelStart, e.textSelEnd = start, end
		e.textSelMode = mode
	}
	if (n.kind == kindTextArea || n.kind == kindTextInput) && (n.caret != oldCaret || n.selAnchor != oldAnchor || oldMarked != "") {
		if n.kind == kindTextArea {
			n.textRevealCaret = true
		}
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

func (e *Engine) dragTextSelectionToPoint(n *Node, x, y float64) {
	if e.textSelMode == 0 {
		e.moveTextCaretToPoint(n, x, y, true)
		return
	}
	oldCaret, oldAnchor, oldMarked := n.caret, n.selAnchor, n.marked
	e.clearMarked(n)
	idx := e.textIndexAtPoint(n, x, y)
	s, end := textUnitBounds([]rune(n.text), idx, e.textSelMode)
	switch {
	case s == e.textSelStart && end == e.textSelEnd:
		n.selAnchor, n.caret = e.textSelStart, e.textSelEnd
	case end <= e.textSelStart:
		n.selAnchor, n.caret = e.textSelEnd, s
	case s >= e.textSelEnd:
		n.selAnchor, n.caret = e.textSelStart, end
	default:
		n.selAnchor, n.caret = e.textSelStart, e.textSelEnd
	}
	if (n.kind == kindTextArea || n.kind == kindTextInput) && (n.caret != oldCaret || n.selAnchor != oldAnchor || oldMarked != "") {
		if n.kind == kindTextArea {
			n.textRevealCaret = true
		}
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

func textUnitBounds(runes []rune, at, mode int) (int, int) {
	if len(runes) == 0 {
		return 0, 0
	}
	if at < 0 {
		at = 0
	} else if at > len(runes) {
		at = len(runes)
	}
	if mode >= 2 {
		start, end := lineBounds(runes, at)
		if end < len(runes) && runes[end] == '\n' {
			end++
		}
		return start, end
	}
	probe := at
	if probe >= len(runes) {
		probe = len(runes) - 1
	}
	// A click in the right half of a word maps to the boundary after it;
	// bias that boundary to the word on its left rather than the space.
	if probe > 0 && !isWordRune(runes[probe]) && isWordRune(runes[probe-1]) {
		probe--
	}
	cls := textUnitClass(runes[probe])
	start := probe
	for start > 0 && runes[start-1] != '\n' && textUnitClass(runes[start-1]) == cls {
		start--
	}
	end := probe + 1
	for end < len(runes) && runes[end] != '\n' && textUnitClass(runes[end]) == cls {
		end++
	}
	// Never split a grapheme cluster at a selection unit boundary.
	start = snapGraphemeBoundaryDown(runes, start)
	end = snapGraphemeBoundaryUp(runes, end)
	if end <= start {
		gStart := snapGraphemeBoundaryDown(runes, probe)
		gEnd := nextGraphemeBoundary(runes, gStart)
		return gStart, max(gEnd, min(gStart+1, len(runes)))
	}
	return start, end
}

func textUnitClass(r rune) int {
	switch {
	case r == '\n':
		return 3
	case isWordRune(r):
		return 0
	case r == ' ' || r == '\t':
		return 1
	default:
		return 2
	}
}

func (e *Engine) toggleCheckbox(n *Node) {
	if n == nil {
		return
	}
	if n.kind == kindCheckbox && n.indeterminate {
		n.indeterminate = false
		if n.checked != nil {
			n.checked.Set(true)
		} else {
			n.checkedFlag = true
		}
		n.paintChanged()
		e.invalidateNow()
		return
	}
	if n.checked != nil {
		n.checked.Update(func(b bool) bool { return !b })
	} else {
		n.checkedFlag = !n.checkedFlag
	}
	e.invalidateNow()
}

func (e *Engine) setSliderValue(n *Node, v float64) {
	if n == nil {
		return
	}
	e.setSliderRawValue(n, snapSliderValue(n, v))
}

// setSliderRawValue clamps to range without step snapping (used by Home/End).
func (e *Engine) setSliderRawValue(n *Node, v float64) {
	if n == nil {
		return
	}
	v = clamp(v, n.sliderMin, n.sliderMax)
	if v == n.sliderValue {
		return
	}
	if n.slider != nil {
		n.slider.Set(v)
	} else {
		n.sliderValue = v
	}
	e.invalidateNow()
}

func snapSliderValue(n *Node, v float64) float64 {
	if n.sliderStep <= 0 {
		return clamp(v, n.sliderMin, n.sliderMax)
	}
	span := n.sliderMax - n.sliderMin
	if span <= 0 {
		return n.sliderMin
	}
	steps := math.Round((v - n.sliderMin) / n.sliderStep)
	snapped := n.sliderMin + steps*n.sliderStep
	snapped = clamp(snapped, n.sliderMin, n.sliderMax)
	// Strip float64 accumulation noise such as 0.30000000000000004 without
	// assuming a fixed decimal precision.
	if cleaned, err := strconv.ParseFloat(strconv.FormatFloat(snapped, 'g', 15, 64), 64); err == nil {
		snapped = cleaned
	}
	return clamp(snapped, n.sliderMin, n.sliderMax)
}

func sliderArrowTarget(n *Node, dir, fallbackStep float64) float64 {
	if n.sliderStep <= 0 {
		return n.sliderValue + dir*fallbackStep
	}
	off := (n.sliderValue - n.sliderMin) / n.sliderStep
	// Epsilon guards float64 division noise like 2.5/0.5 = 4.999999999999999.
	const eps = 1e-9
	var idx float64
	if dir > 0 {
		idx = math.Floor(off+eps) + 1
	} else {
		idx = math.Ceil(off-eps) - 1
	}
	return n.sliderMin + idx*n.sliderStep
}

// --- keyboard input ---

func (e *Engine) clearMarked(n *Node) {
	if n == nil || n.marked == "" {
		return
	}
	n.marked = ""
	n.markCaret, n.markAnchor = 0, 0
	if n.kind == kindTextArea {
		e.markNodeLayout(n, true)
	} else if n.kind == kindTextInput {
		e.markNodeLayout(n, false)
	}
}

func (e *Engine) setFocused(n *Node) {
	if n != e.typeaheadNode {
		e.clearTypeahead(nil)
	}
	if e.focused == n {
		return
	}
	if n != nil && (n.detached || n.effectiveDisabled()) {
		n = nil
	}
	if e.focused != nil {
		e.focused.setFocusFlag(false)
		e.focused.linkFocusIdx = -1
		e.focused.pickerPart = pickerPartNone
		e.focused.selAnchor = e.focused.caret
		if s := e.focused.imeHandler(); s != nil {
			s.UnmarkText()
		}
		e.clearMarked(e.focused)
		if e.focused.kind == kindTextInput {
			e.focused.scrollX = 0
			e.markNodeLayout(e.focused, false)
		}
	}
	e.focused = n
	if n != nil {
		n.setFocusFlag(true)
		if n.kind == kindRichText {
			if idx, ok := n.activeLinkSpan(); ok {
				n.linkFocusIdx = idx
			}
		}
		if n.kind == kindColorPicker {
			n.pickerPart = n.resolvedPickerPart()
		}
		if n.kind == kindTextInput || n.kind == kindTextArea {
			n.caret = len([]rune(n.text))
			n.selAnchor = n.caret
			if n.kind == kindTextArea {
				n.textRevealCaret = true
			}
			e.markNodeLayout(n, false)
		}
	}
	e.invalidateNow()
}

func (e *Engine) focusables() []*Node {
	traverseRoot := e.root
	if mp := e.topmostModalOverlay(); mp != nil {
		traverseRoot = mp
	}
	var out []*Node
	traverseVisible(traverseRoot, nil, func(n *Node) {
		if n.focusable() && !isDisposed(n) {
			out = append(out, n)
		}
	})
	if traverseRoot != e.root && len(out) == 0 && !traverseRoot.detached {
		return []*Node{traverseRoot}
	}
	return out
}

func rectsOverlap(a, b Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// traverseVisible walks the tree, pruning subtrees clipped out by a scroll
// viewport.
func traverseVisible(n *Node, clip *Rect, fn func(*Node)) {
	if n == nil || n.detached {
		return
	}
	if clip != nil && !rectsOverlap(*clip, n.abs) {
		return
	}
	fn(n)
	next := clip
	if n.kind == kindScroll {
		cr := n.contentRect()
		if clip != nil {
			inter := Rect{
				X: max(clip.X, cr.X),
				Y: max(clip.Y, cr.Y),
				W: min(clip.X+clip.W, cr.X+cr.W) - max(clip.X, cr.X),
				H: min(clip.Y+clip.H, cr.Y+cr.H) - max(clip.Y, cr.Y),
			}
			if inter.W <= 0 || inter.H <= 0 {
				return
			}
			next = &inter
		} else {
			next = &cr
		}
	}
	for _, c := range n.children {
		traverseVisible(c, next, fn)
	}
}

// isDisposed reports whether a Show branch replaced n.
func isDisposed(n *Node) bool { return n == nil || n.detached }

// dropDetached forgets interaction state that points at nodes a Show branch
// replaced, so events cannot reach them and the engine stops retaining them.
// disabledChanged clears interaction state that points into a node which just
// became disabled.
func (e *Engine) disabledChanged(n *Node) {
	if e.focused != nil && nodeWithin(e.focused, n) {
		e.setFocused(nil)
	}
	if e.hovered != nil && nodeWithin(e.hovered, n) {
		e.setHovered(nil)
	}
	if e.pressed != nil && nodeWithin(e.pressed, n) {
		e.pressed.setPressFlag(false)
		e.pressed = nil
	}
	if e.dragSlider != nil && nodeWithin(e.dragSlider, n) {
		e.dragSlider.setPressFlag(false)
		e.dragSlider = nil
	}
	if e.dragPicker != nil && nodeWithin(e.dragPicker, n) {
		e.dragPicker = nil
	}
	if e.dragText != nil && nodeWithin(e.dragText, n) {
		e.dragText = nil
		e.textSelMode = 0
	}
	if e.scrollDrag != nil && nodeWithin(e.scrollDrag, n) {
		e.scrollDrag = nil
	}
	if e.dragSelect != nil && nodeWithin(e.dragSelect, n) {
		e.dragSelect.setPressFlag(false)
		e.dragSelect = nil
	}
	if e.dragTabClose != nil && nodeWithin(e.dragTabClose, n) {
		e.dragTabClose.tabCloseDownIdx = -1
		e.dragTabClose = nil
	}
	if e.pointerCapture != nil && nodeWithin(e.pointerCapture, n) {
		e.releasePointerCapture()
	}
	if e.fileDropTarget != nil && nodeWithin(e.fileDropTarget, n) {
		e.fileDropTarget = nil
	}
	if e.dragLinkNode != nil && nodeWithin(e.dragLinkNode, n) {
		e.dragLinkNode = nil
		e.dragLinkSpan = -1
	}
	if e.roSelDrag != nil && nodeWithin(e.roSelDrag, n) {
		e.roSelDrag = nil
	}
}

func (e *Engine) dropDetached() {
	if e.focused != nil && e.focused.detached {
		e.setFocused(nil)
	}
	if e.hovered != nil && e.hovered.detached {
		e.setHovered(nil)
	}
	if e.pressed != nil && e.pressed.detached {
		e.pressed.setPressFlag(false)
		e.pressed = nil
	}
	if e.dragSlider != nil && e.dragSlider.detached {
		e.dragSlider.setPressFlag(false)
		e.dragSlider = nil
	}
	if e.dragPicker != nil && e.dragPicker.detached {
		e.dragPicker = nil
	}
	if e.dragText != nil && e.dragText.detached {
		e.dragText = nil
		e.textSelMode = 0
	}
	if e.scrollDrag != nil && e.scrollDrag.detached {
		e.scrollDrag = nil
	}
	if e.dragSelect != nil && e.dragSelect.detached {
		e.dragSelect = nil
	}
	if e.dragTabClose != nil && e.dragTabClose.detached {
		e.dragTabClose.tabCloseDownIdx = -1
		e.dragTabClose = nil
	}
	if e.dragLinkNode != nil && e.dragLinkNode.detached {
		e.dragLinkNode = nil
		e.dragLinkSpan = -1
	}
	if e.roSelDrag != nil && e.roSelDrag.detached {
		e.roSelDrag = nil
	}
	if e.fileDropTarget != nil && e.fileDropTarget.detached {
		e.fileDropTarget = nil
	}
	if e.pointerCapture != nil && (e.pointerCapture.detached || !nodeAttached(e.root, e.pointerCapture)) {
		e.releasePointerCapture()
	}
	e.pruneDetachedTransitions()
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
	n.syncingText = true
	defer func() { n.syncingText = false }()
	if n.value != nil {
		n.value.Set(s)
	} else {
		n.setText(s)
	}
}

func (e *Engine) restoreTextSnapshot(n *Node, s textSnapshot) {
	runes := []rune(s.text)
	n.caret, n.selAnchor = s.caret, s.anchor
	if n.caret < 0 {
		n.caret = 0
	} else if n.caret > len(runes) {
		n.caret = len(runes)
	}
	if n.selAnchor < 0 {
		n.selAnchor = 0
	} else if n.selAnchor > len(runes) {
		n.selAnchor = len(runes)
	}
	n.marked = ""
	n.markCaret, n.markAnchor = 0, 0
	e.setTextValue(n, s.text)
	if n.kind == kindTextArea || n.kind == kindTextInput {
		if n.kind == kindTextArea {
			n.textRevealCaret = true
		}
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

func (e *Engine) undoText(n *Node) {
	if len(n.undoStack) == 0 {
		// HandleKey may have just cleared an IME preedit; ensure that repaint
		// reaches the screen even when there is no history entry to restore.
		e.invalidateNow()
		return
	}
	prev := n.undoStack[len(n.undoStack)-1]
	n.undoStack[len(n.undoStack)-1] = textSnapshot{}
	n.undoStack = n.undoStack[:len(n.undoStack)-1]
	n.pushTextRedo(n.textSnapshot())
	e.restoreTextSnapshot(n, prev)
}

func (e *Engine) redoText(n *Node) {
	if len(n.redoStack) == 0 {
		e.invalidateNow()
		return
	}
	next := n.redoStack[len(n.redoStack)-1]
	n.redoStack[len(n.redoStack)-1] = textSnapshot{}
	n.redoStack = n.redoStack[:len(n.redoStack)-1]
	n.undoStack = appendTextHistory(n.undoStack, n.textSnapshot())
	e.restoreTextSnapshot(n, next)
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func wordLeft(runes []rune, at int) int {
	if at > len(runes) {
		at = len(runes)
	}
	for at > 0 && !isWordRune(runes[at-1]) {
		at--
	}
	for at > 0 && isWordRune(runes[at-1]) {
		at--
	}
	return at
}

func wordRight(runes []rune, at int) int {
	if at < 0 {
		at = 0
	}
	for at < len(runes) && !isWordRune(runes[at]) {
		at++
	}
	for at < len(runes) && isWordRune(runes[at]) {
		at++
	}
	return at
}

// HandleKey processes a named key or printable text for the focused widget.
func (e *Engine) HandleKey(ev KeyEvent) {
	if e == nil || e.closed.Load() {
		return
	}
	ev.Mods |= e.heldMods
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	// Escape always releases custom pointer capture, even if an OnKey handler
	// consumes the key to suppress default blur behavior.
	if ev.Key == "Escape" {
		e.releasePointerCapture()
	}
	if e.focused != nil && !e.focused.detached && !e.focused.effectiveDisabled() {
		if e.bubbleKey(e.focused, ev) {
			e.invalidateNow()
			return
		}
	}
	if ev.Key == "Escape" && e.dismissOverlaysForEscape() {
		e.invalidateNow()
		return
	}
	n := e.focused
	if n == nil || (n.kind != kindTextInput && n.kind != kindTextArea) {
		if n != nil && !n.effectiveDisabled() {
			if isModKeyEvent(ev, "c") && e.copyFocusedDataSelection() {
				return
			}
			switch n.kind {
			case kindButton:
				if !ev.Repeat && (ev.Key == "Enter" || (ev.Key == "" && ev.Text == " ")) {
					if n.onClick != nil {
						n.onClick()
					}
					e.invalidateNow()
					return
				}
			case kindCheckbox, kindSwitch:
				if !ev.Repeat && (ev.Key == " " || (ev.Key == "" && ev.Text == " ")) {
					e.toggleCheckbox(n)
					return
				}
			case kindTabs:
				switch ev.Key {
				case "Left":
					e.moveTabSelection(n, n.selectedIndex-1)
					return
				case "Right":
					e.moveTabSelection(n, n.selectedIndex+1)
					return
				case "Home":
					e.moveTabSelection(n, 0)
					return
				case "End":
					e.moveTabSelection(n, len(n.options)-1)
					return
				case "Delete", "Backspace":
					if !ev.Repeat && n.tabsClosable && n.tabOnClose != nil &&
						n.selectedIndex >= 0 && n.selectedIndex < len(n.options) {
						n.tabOnClose(n.options[n.selectedIndex], n.selectedIndex)
					}
					return
				}
			case kindSelect:
				switch ev.Key {
				case "Up", "Down", "Home", "End", "Enter":
					e.clearTypeahead(n)
				}
				switch ev.Key {
				case "Up":
					e.moveSelectIndex(n, n.selectedIndex-1)
					return
				case "Down":
					e.moveSelectIndex(n, n.selectedIndex+1)
					return
				case "Home":
					e.moveSelectIndex(n, 0)
					return
				case "End":
					e.moveSelectIndex(n, len(n.options)-1)
					return
				case "Enter":
					if !ev.Repeat {
						e.openSelectPopup(n)
					}
					return
				}
				if ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
					e.clearTypeahead(n)
					if !ev.Repeat {
						e.openSelectPopup(n)
					}
					return
				}
				if ev.Key == "" && ev.Text != "" && ev.Mods&(ModCtrl|ModCmd|ModAlt) == 0 {
					if e.selectTypeahead(n, ev.Text) {
						return
					}
				}
			case kindRichText:
				if e.richSelectKey(n, ev) {
					return
				}
				if links := n.linkSpanIndices(); len(links) > 0 {
					switch ev.Key {
					case "Left", "Up":
						e.moveRichLinkFocus(n, links, -1)
						return
					case "Right", "Down":
						e.moveRichLinkFocus(n, links, 1)
						return
					case "Home":
						n.linkFocusIdx = links[0]
						e.invalidateNow()
						return
					case "End":
						n.linkFocusIdx = links[len(links)-1]
						e.invalidateNow()
						return
					case "Enter":
						if !ev.Repeat {
							if idx, ok := n.activeLinkSpan(); ok {
								e.activateRichLink(n, idx)
							}
						}
						return
					case " ":
						if !ev.Repeat {
							if idx, ok := n.activeLinkSpan(); ok {
								e.activateRichLink(n, idx)
							}
						}
						return
					case "":
						if ev.Text == " " {
							if !ev.Repeat {
								if idx, ok := n.activeLinkSpan(); ok {
									e.activateRichLink(n, idx)
								}
							}
							return
						}
					}
				}
			case kindText, kindWrap:
				if e.staticKey(n, ev) {
					return
				}
			case kindColorPicker:
				if e.handleColorPickerKey(n, ev) {
					return
				}
			case kindRadio:
				if n.inter != nil && n.inter.radioKey != nil && n.inter.radioKey(ev) {
					e.invalidateNow()
					return
				}
			case kindScroll:
				if ls := n.listData(); ls != nil && ls.handleListKey(ev) {
					return
				}
			case kindSlider:
				step := (n.sliderMax - n.sliderMin) / 100
				page := (n.sliderMax - n.sliderMin) / 10
				if n.sliderStep > 0 {
					step = n.sliderStep
					page = n.sliderStep * 10
				}
				switch ev.Key {
				case "Left", "Down":
					e.setSliderValue(n, sliderArrowTarget(n, -1, step))
					return
				case "Right", "Up":
					e.setSliderValue(n, sliderArrowTarget(n, 1, step))
					return
				case "Home":
					e.setSliderRawValue(n, n.sliderMin)
					return
				case "End":
					e.setSliderRawValue(n, n.sliderMax)
					return
				case "PageUp":
					e.setSliderValue(n, n.sliderValue+page)
					return
				case "PageDown":
					e.setSliderValue(n, n.sliderValue-page)
					return
				}
			}
		}
		if ev.Key == "Tab" {
			delta := 1
			if ev.Mods&ModShift != 0 {
				delta = -1
			}
			e.moveFocus(delta)
			return
		}
		if ev.Key == "Escape" {
			e.setFocused(nil)
		}
		return
	}
	multiline := n.kind == kindTextArea
	runes := []rune(n.text)
	if n.caret < 0 {
		n.caret = 0
	}
	if n.caret > len(runes) {
		n.caret = len(runes)
	}
	if n.selAnchor < 0 {
		n.selAnchor = 0
	}
	if n.selAnchor > len(runes) {
		n.selAnchor = len(runes)
	}
	if n.marked != "" && (ev.Key != "" || ev.Text != "") {
		e.clearMarked(n)
	}
	oldCaret, oldAnchor := n.caret, n.selAnchor
	oldText := n.text
	changed := false
	replaceSelection := func(text string) {
		start, end := n.selectionBounds(len(runes))
		rs := []rune(text)
		next := make([]rune, 0, len(runes)-(end-start)+len(rs))
		next = append(next, runes[:start]...)
		next = append(next, rs...)
		next = append(next, runes[end:]...)
		runes = next
		n.caret = start + len(rs)
		n.selAnchor = n.caret
		changed = true
	}
	deleteSelection := func() bool {
		start, end := n.selectionBounds(len(runes))
		if start == end {
			return false
		}
		runes = append(runes[:start], runes[end:]...)
		n.caret = start
		n.selAnchor = start
		changed = true
		return true
	}
	commitEdit := func() {
		if !changed {
			return
		}
		if string(runes) != oldText {
			n.pushTextUndo(textSnapshot{text: oldText, caret: oldCaret, anchor: oldAnchor})
		}
		e.setTextValue(n, string(runes))
	}
	if ev.Key == "" && ev.Mods&(ModCmd|ModCtrl) != 0 {
		switch strings.ToLower(ev.Text) {
		case "z":
			if ev.Mods&ModShift != 0 {
				e.redoText(n)
			} else {
				e.undoText(n)
			}
			return
		case "y":
			e.redoText(n)
			return
		case "a":
			n.selAnchor = 0
			n.caret = len(runes)
		case "c":
			start, end := n.selectionBounds(len(runes))
			if !n.password && start < end && e.clipboard != nil {
				e.clipboard.WriteText(string(runes[start:end]))
			}
		case "x":
			start, end := n.selectionBounds(len(runes))
			if !n.password && start < end {
				if e.clipboard != nil {
					e.clipboard.WriteText(string(runes[start:end]))
				}
				deleteSelection()
			}
		case "v":
			if e.clipboard != nil {
				text := e.clipboard.ReadText()
				if !multiline {
					text = strings.ReplaceAll(text, "\r\n", " ")
					text = strings.ReplaceAll(text, "\n", " ")
					text = strings.ReplaceAll(text, "\r", " ")
				}
				if text != "" {
					replaceSelection(text)
				}
			}
		}
		commitEdit()
		if changed || n.caret != oldCaret || n.selAnchor != oldAnchor {
			n.textRevealCaret = n.textRevealCaret || multiline
			e.markNodeLayout(n, false)
		}
		e.invalidateNow()
		return
	}
	shift := ev.Mods&ModShift != 0
	moveNoShift := func(to int) {
		n.caret = to
		n.selAnchor = to
	}
	moveTo := func(to int) {
		if to < 0 {
			to = 0
		} else if to > len(runes) {
			to = len(runes)
		}
		if shift {
			n.caret = to
		} else {
			moveNoShift(to)
		}
	}
	if ev.Key != "Up" && ev.Key != "Down" && n.inter != nil {
		n.inter.taGoalXSet = false
	}
	switch ev.Key {
	case "Backspace":
		if !deleteSelection() {
			target := n.caret
			switch {
			case ev.Mods&ModCmd != 0:
				target = 0
				if multiline {
					target, _ = lineBounds(runes, n.caret)
				}
			case ev.Mods&ModAlt != 0:
				target = snapGraphemeBoundaryDown(runes, wordLeft(runes, n.caret))
			case n.caret > 0:
				target = prevGraphemeBoundary(runes, n.caret)
			}
			if target < n.caret {
				runes = append(runes[:target], runes[n.caret:]...)
				n.caret = target
				n.selAnchor = target
				changed = true
			}
		}
	case "Delete":
		if !deleteSelection() {
			target := n.caret
			switch {
			case ev.Mods&ModCmd != 0:
				target = len(runes)
				if multiline {
					_, target = lineBounds(runes, n.caret)
				}
			case ev.Mods&ModAlt != 0:
				target = snapGraphemeBoundaryDown(runes, wordRight(runes, n.caret))
			case n.caret < len(runes):
				target = nextGraphemeBoundary(runes, n.caret)
			}
			if target > n.caret {
				runes = append(runes[:n.caret], runes[target:]...)
				changed = true
			}
		}
	case "Left":
		switch {
		case ev.Mods&ModAlt != 0:
			moveTo(snapGraphemeBoundaryDown(runes, wordLeft(runes, n.caret)))
		case ev.Mods&ModCmd != 0:
			to := 0
			if multiline {
				to, _ = lineBounds(runes, n.caret)
			}
			moveTo(to)
		case shift:
			if n.caret > 0 {
				n.caret = prevGraphemeBoundary(runes, n.caret)
			}
		default:
			if start, end := n.selectionBounds(len(runes)); start < end {
				moveNoShift(start)
			} else if n.caret > 0 {
				moveNoShift(prevGraphemeBoundary(runes, n.caret))
			}
		}
	case "Right":
		switch {
		case ev.Mods&ModAlt != 0:
			moveTo(snapGraphemeBoundaryDown(runes, wordRight(runes, n.caret)))
		case ev.Mods&ModCmd != 0:
			to := len(runes)
			if multiline {
				_, to = lineBounds(runes, n.caret)
			}
			moveTo(to)
		case shift:
			if n.caret < len(runes) {
				n.caret = nextGraphemeBoundary(runes, n.caret)
			}
		default:
			if start, end := n.selectionBounds(len(runes)); start < end {
				moveNoShift(end)
			} else if n.caret < len(runes) {
				moveNoShift(nextGraphemeBoundary(runes, n.caret))
			}
		}
	case "Up":
		if multiline {
			if ev.Mods&ModCmd != 0 {
				moveTo(0)
			} else {
				moveTo(e.moveTextAreaVerticalCaret(n, runes, -1))
			}
		}
	case "Down":
		if multiline {
			if ev.Mods&ModCmd != 0 {
				moveTo(len(runes))
			} else {
				moveTo(e.moveTextAreaVerticalCaret(n, runes, 1))
			}
		}
	case "Home":
		to := 0
		if multiline && ev.Mods&ModCmd == 0 {
			to, _ = lineBounds(runes, n.caret)
		}
		moveTo(to)
	case "End":
		to := len(runes)
		if multiline && ev.Mods&ModCmd == 0 {
			_, to = lineBounds(runes, n.caret)
		}
		moveTo(to)
	case "Tab":
		delta := 1
		if ev.Mods&ModShift != 0 {
			delta = -1
		}
		e.moveFocus(delta)
		return
	case "Escape":
		e.setFocused(nil)
		return
	case "Enter":
		if multiline {
			if ev.Mods&(ModCmd|ModCtrl) != 0 {
				if n.onSubmit != nil {
					n.onSubmit()
				}
				return
			}
			replaceSelection("\n")
		} else {
			if n.onSubmit != nil {
				n.onSubmit()
			}
			return
		}
	case "":
		for _, r := range ev.Text {
			if r == '\n' && multiline {
				replaceSelection("\n")
				continue
			}
			if r < 0x20 || r == 0x7f {
				continue
			}
			replaceSelection(string(r))
		}
	}
	commitEdit()
	revealTextArea := multiline && (changed || n.caret != oldCaret || n.selAnchor != oldAnchor || isCaretNavigationKey(ev.Key))
	if changed || n.caret != oldCaret || n.selAnchor != oldAnchor || revealTextArea {
		if revealTextArea {
			n.textRevealCaret = true
		}
		e.markNodeLayout(n, false)
	}
	e.invalidateNow()
}

// HandleText inserts printable text into the focused text field.
func (e *Engine) HandleText(text string) {
	e.HandleKey(KeyEvent{Text: text})
}

// Focused returns the keyboard-focused node, if any.
func (e *Engine) Focused() *Node { return e.focused }

// ContextMenuAt returns a defensive copy of the context menu items that apply
// at view point (x, y), or nil when no enabled, visible ancestor offers one.
// Like pointer hit testing, floating overlays (Dialog, Popover, ...) are searched
// before page content; right-click itself does not change focus or selection.
// Platform backends call this on right-click and present a native menu.
func (e *Engine) ContextMenuAt(x, y float64) []MenuItem {
	if e == nil || e.closed.Load() {
		return nil
	}
	e.DrainPosted()
	e.ensureLayout()
	var n *Node
	if e.overlayLayer != nil {
		n = contextMenuNodeAt(e.overlayLayer, x, y)
	}
	if n == nil {
		n = contextMenuNodeAt(e.root, x, y)
	}
	if n == nil {
		return nil
	}
	return cloneMenuItems(n.contextMenu)
}

func contextMenuNodeAt(n *Node, x, y float64) *Node {
	return contextMenuNodeAtMat(n, x, y, IdentityTransform())
}

func contextMenuNodeAtMat(n *Node, x, y float64, mat AffineTransform) *Node {
	if n == nil || n.detached || n.effectiveDisabled() {
		return nil
	}
	mn := mat.Mul(nodeTransform(n))
	lx, ly := localPointInSpace(mn, x, y)
	if n.kind == kindScroll && !n.contentRect().Contains(lx, ly) {
		return nil
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		if hit := contextMenuNodeAtMat(n.children[i], x, y, mn); hit != nil {
			return hit
		}
	}
	if len(n.contextMenu) > 0 && n.abs.Contains(lx, ly) {
		return n
	}
	return nil
}

// --- sizing helpers used by native backend ---

// Width returns the current viewport width.
func (e *Engine) Width() float64 { return e.width }

// Height returns the current viewport height.
func (e *Engine) Height() float64 { return e.height }

// HandleMouseLeave clears hover state when the pointer leaves the window.
func (e *Engine) HandleMouseLeave() {
	if e == nil || e.closed.Load() {
		return
	}
	e.DrainPosted()
	e.ensureLayout()
	e.pointerInside = false
	e.releasePointerCapture()
	e.setHovered(nil)
}

// HandleScroll applies a vertical wheel delta to a scroll container under
// (x, y). It is equivalent to HandleScrollDelta with dx = 0.
func (e *Engine) HandleScroll(x, y, dy float64) {
	e.HandleScrollDelta(x, y, 0, dy)
}

// HandleScrollDelta routes horizontal and vertical wheel deltas to the
// innermost scroll container under (x, y) matching each axis and able to move
// in the requested direction. Containers at a boundary or without overflow on
// that axis yield to outer containers. Positive dy moves toward later vertical
// content; upward scrolling breaks bottom-follow, reaching bottom restores it.
// Scroll phase bit values passed to HandleScrollDeltaPhase match AppKit's
// NSEventPhase constants and are used with NSEvent.momentumPhase (inertia only).
const (
	ScrollPhaseNone       = 0
	ScrollPhaseBegan      = 1
	ScrollPhaseStationary = 2
	ScrollPhaseChanged    = 4
	ScrollPhaseEnded      = 8
	ScrollPhaseCancelled  = 16
)

// HandleScrollDelta applies a non-momentum (finger/wheel) scroll delta.
func (e *Engine) HandleScrollDelta(x, y, dx, dy float64) {
	e.HandleScrollDeltaPhase(x, y, dx, dy, ScrollPhaseNone)
}

// HandleScrollDeltaPhase handles trackpad wheel scroll with its momentumPhase
// (0 for finger touch contact; NSEventPhase bits for inertia). Programmatic
// ScrollTo/ScrollToX/ScrollToIndex calls during active inertia suppress trailing
// momentum deltas so inertia tails cannot overwrite the target position. A new
// finger scroll (momentumPhase == 0) or momentum Ended/Cancelled phase clears
// the suppression immediately.
func (e *Engine) HandleScrollDeltaPhase(x, y, dx, dy float64, momentumPhase uint) {
	if e == nil || e.closed.Load() {
		return
	}
	if momentumPhase != ScrollPhaseNone {
		e.scrollMomentumActive = true
		if e.scrollSuppressMomentum {
			if momentumPhase&(ScrollPhaseEnded|ScrollPhaseCancelled) != 0 {
				e.scrollMomentumActive = false
				e.scrollSuppressMomentum = false
			}
			return
		}
		if momentumPhase&(ScrollPhaseEnded|ScrollPhaseCancelled) != 0 {
			e.scrollMomentumActive = false
		}
	} else {
		e.scrollMomentumActive = false
		e.scrollSuppressMomentum = false
	}
	prevCtx := e.enterEngineContext()
	defer prevCtx.restore()
	e.DrainPosted()
	e.ensureLayout()
	if dx == 0 && dy == 0 {
		return
	}
	chain := scrollChainAt(e.root, x, y)
	changed := false
	if dx != 0 {
		if s := scrollAxisTarget(chain, Horizontal, dx); s != nil {
			e.cancelSmoothScrollForNode(s)
			scrollbarActivity(s, scrollbarIdleDelay)
			before := s.scrollX
			s.scrollX = clamp(s.scrollX+dx, 0, s.scrollXMax)
			if s.kind == kindTextArea && s.marked != "" {
				s.textRevealCaret = true
			}
			if s.scrollX != before {
				e.markNodeLayout(s, false)
				changed = true
			}
		}
	}
	if dy != 0 {
		if s := scrollAxisTarget(chain, Vertical, dy); s != nil {
			e.cancelSmoothScrollForNode(s)
			scrollbarActivity(s, scrollbarIdleDelay)
			before := s.scrollY
			s.scrollY = clamp(s.scrollY+dy, 0, s.scrollMax)
			if s.kind == kindTextArea {
				if s.marked != "" {
					s.textRevealCaret = true
				}
			} else {
				if dy < 0 {
					s.scrollFollow = false
				} else if s.scrollMax > 0 && s.scrollY >= s.scrollMax {
					s.scrollFollow = true
				}
			}
			if s.scrollY != before {
				e.markNodeLayout(s, false)
				changed = true
			}
		}
	}
	if changed {
		e.invalidateNow()
	}
}

func (e *Engine) markProgrammaticScroll() {
	if e != nil && e.scrollMomentumActive {
		e.scrollSuppressMomentum = true
	}
}

func scrollAxisTarget(chain []*Node, axis Direction, delta float64) *Node {
	for _, s := range chain {
		if s.kind == kindScroll {
			if s.dir != axis {
				continue
			}
		} else if s.kind != kindTextArea && s.kind != kindTabs {
			continue
		}
		if s.kind == kindTabs && axis != Horizontal {
			continue
		}
		pos, maxOff := s.scrollY, s.scrollMax
		if axis == Horizontal {
			pos, maxOff = s.scrollX, s.scrollXMax
		}
		if maxOff <= 0 {
			continue
		}
		if (delta < 0 && pos <= 0) || (delta > 0 && pos >= maxOff) {
			continue
		}
		return s
	}
	return nil
}
