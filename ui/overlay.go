package ui

import (
	"sync"
	"time"
)

// overlayDismissReason explains why a window-level overlay was closed.
type overlayDismissReason uint8

const (
	overlayDismissProgrammatic overlayDismissReason = iota
	overlayDismissOutsidePress
	overlayDismissEscape
	overlayDismissFocusLoss
	overlayDismissAnchorGone
)

// overlayEntry tracks one floating overlay panel mounted in Engine.overlayLayer.
type overlayEntry struct {
	anchor           *Node
	panel            *Node
	owner            *owner
	position         func(anchor Rect, winW, winH float64, panel *Node) Rect
	onDismiss        func(overlayDismissReason)
	modal            bool
	dismissOnOutside bool
	dismissOnEscape  bool
	dismissOnBlur    bool
	restoreFocus     *Node
	closed           bool
}

func (e *Engine) initOverlayLayer() {
	if e == nil || e.overlayLayer != nil {
		return
	}
	th := e.theme
	if th == nil {
		th = activeThemeSnapshot()
	}
	// overlayLayer keeps a back-pointer to root for nodeAttached/ancestor walks,
	// but is intentionally NOT in root.children or root.owner.children: page
	// layout/owner accounting and clean-tree layout visit counts stay untouched
	// when no overlays are open. It is painted and hit-tested explicitly.
	ol := &Node{
		kind: kindBox, dir: Overlay, engine: e, theme: th, parent: e.root,
		st: defaultStyleFor(th), layoutDirty: true, measureDirty: true,
	}
	ol.owner = newOwner(nil)
	ol.owner.engine = e
	ol.st.Background = ColorClear
	ol.st.Align = AlignStart
	ol.st.Justify = JustifyStart
	ol.ensureInter().overlayLayerRoot = true
	e.overlayLayer = ol
}

// mountOverlay builds one root overlay node under a fresh child owner (parented
// to scope, or overlayLayer.owner when scope is nil) and appends it to the
// window-level overlay layer so it paints above and hit-tests before page content.
// position maps anchor bounds and window size to the panel's outer window frame.
func (e *Engine) mountOverlay(anchor *Node, scope *owner, position func(anchor Rect, winW, winH float64, panel *Node) Rect, onDismiss func(overlayDismissReason), build func()) *Node {
	if e == nil || build == nil {
		return nil
	}
	e.initOverlayLayer()
	scopeOwner := scope
	if scopeOwner == nil || scopeOwner.disposed {
		scopeOwner = e.overlayLayer.owner
	}
	oo := newOwner(scopeOwner)
	before := len(e.overlayLayer.children)
	prevCtx := captureContext()
	completed := false
	currentOwner = oo
	curEngine = e
	curBuilder = &builder{engine: e, parent: e.overlayLayer, owner: oo, prev: prevCtx.builder}
	defer func() {
		prevCtx.restore()
		if !completed {
			added := append([]*Node(nil), e.overlayLayer.children[before:]...)
			e.overlayLayer.children = e.overlayLayer.children[:before]
			for _, c := range added {
				markDetached(c)
			}
			oo.dispose()
			e.dropDetached()
		}
	}()
	build()
	completed = true
	if len(e.overlayLayer.children) <= before {
		oo.dispose()
		return nil
	}
	panel := e.overlayLayer.children[before]
	panel.ensureInter().overlayPanel = true
	entry := &overlayEntry{
		anchor: anchor, panel: panel, owner: oo, position: position, onDismiss: onDismiss,
		dismissOnOutside: true, dismissOnEscape: true, dismissOnBlur: true,
	}
	panel.inter.overlayEntry = entry
	// If the enclosing owner scope is disposed directly (for example a Show
	// branch removal), tear down overlay bookkeeping too. finishOverlayClose
	// is guarded by entry.closed so explicit dismissal is a no-op second pass.
	registerOwnerCleanup(oo, func() {
		finishOverlayClose(e, entry, overlayDismissAnchorGone)
	})
	e.overlayLayer.layoutDirty = true
	e.layoutDirty = true
	e.invalidateNow()
	return panel
}

func removeChildNode(list []*Node, target *Node) []*Node {
	for i, c := range list {
		if c == target {
			return append(list[:i:i], list[i+1:]...)
		}
	}
	return list
}

func finishOverlayClose(e *Engine, entry *overlayEntry, reason overlayDismissReason) {
	if e == nil || entry == nil || entry.closed {
		return
	}
	entry.closed = true
	panel := entry.panel
	hadFocus := e.focused != nil && nodeWithinSubtree(panel, e.focused)
	e.overlayLayer.children = removeChildNode(e.overlayLayer.children, panel)
	if e.pointerCapture != nil && nodeWithinSubtree(panel, e.pointerCapture) {
		e.releasePointerCapture()
	}
	if e.focused != nil && nodeWithinSubtree(panel, e.focused) {
		e.setFocused(nil)
	}
	markDetached(panel)
	defer func() {
		// Idempotent dispose (also triggers our guard-registered cleanup which
		// immediately sees entry.closed and returns).
		entry.owner.dispose()
		e.dropDetached()
		if hadFocus && entry.restoreFocus != nil {
			rf := entry.restoreFocus
			if !rf.detached && nodeAttached(e.root, rf) && !rf.effectiveDisabled() && e.topmostModalOverlay() == nil {
				e.setFocused(rf)
			}
		}
		if e.overlayLayer != nil {
			e.overlayLayer.layoutDirty = true
		}
		e.layoutDirty = true
		e.paintDirty = true
		e.invalidateNow()
	}()
	if entry.onDismiss != nil {
		entry.onDismiss(reason)
	}
}

func (e *Engine) dismissOverlay(panel *Node, reason overlayDismissReason) {
	if e == nil || panel == nil || panel.inter == nil || panel.inter.overlayEntry == nil {
		return
	}
	finishOverlayClose(e, panel.inter.overlayEntry, reason)
}

func (e *Engine) isOverlayOpen(panel *Node) bool {
	if e == nil || panel == nil || panel.inter == nil || panel.detached {
		return false
	}
	entry := panel.inter.overlayEntry
	if entry == nil || entry.closed {
		return false
	}
	for _, c := range e.overlayLayer.children {
		if c == panel {
			return true
		}
	}
	return false
}

func (e *Engine) prepareOverlays() {
	if e == nil || e.overlayLayer == nil {
		return
	}
	if e.closed.Load() {
		e.dismissAllOverlays(overlayDismissProgrammatic)
		return
	}
	snapshot := append([]*Node(nil), e.overlayLayer.children...)
	for _, panel := range snapshot {
		if panel == nil || panel.inter == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if entry == nil || entry.closed {
			continue
		}
		if panel.detached || (entry.anchor != nil && (entry.anchor.detached || !nodeAttached(e.root, entry.anchor) || entry.anchor.effectiveDisabled())) {
			finishOverlayClose(e, entry, overlayDismissAnchorGone)
		}
	}
}

func (e *Engine) placeOverlayLayer() {
	if e == nil || e.overlayLayer == nil || len(e.overlayLayer.children) == 0 {
		return
	}
	win := Rect{X: 0, Y: 0, W: e.width, H: e.height}
	for _, panel := range e.overlayLayer.children {
		if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if entry.closed {
			continue
		}
		anchorRect := win
		if entry.anchor != nil {
			anchorRect = e.mapRectToView(entry.anchor, entry.anchor.Bounds())
		}
		r := anchorRect
		if entry.position != nil {
			r = entry.position(anchorRect, e.width, e.height, panel)
		}
		r.W = max(0, r.W)
		r.H = max(0, r.H)
		panel.st.Width = Dim{Mode: DimFixed, Value: r.W}
		panel.st.Height = Dim{Mode: DimFixed, Value: r.H}
		panel.st.MarginLeft = r.X
		panel.st.MarginTop = r.Y
		panel.st.MarginRight = 0
		panel.st.MarginBottom = 0
		panel.layoutDirty = true
		panel.measureDirty = true
	}
	e.overlayLayer.layoutDirty = true
	e.placeTree(e.overlayLayer, win)
}

func (e *Engine) dismissOverlaysForEscape() bool {
	if e == nil || e.overlayLayer == nil {
		return false
	}
	// Close the topmost non-passthrough overlay first; otherwise dismiss an
	// active tooltip bubble. Entries with dismissOnEscape=false are skipped.
	for pass := 0; pass < 2; pass++ {
		for i := len(e.overlayLayer.children) - 1; i >= 0; i-- {
			panel := e.overlayLayer.children[i]
			if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
				continue
			}
			entry := panel.inter.overlayEntry
			if entry.closed || !entry.dismissOnEscape || panel.inter.overlayPassthrough != (pass == 1) {
				continue
			}
			finishOverlayClose(e, entry, overlayDismissEscape)
			return true
		}
	}
	return false
}

// topmostModalOverlay returns the panel of the highest open non-passthrough
// modal overlay, or nil when no modal overlay is open.
func (e *Engine) topmostModalOverlay() *Node {
	if e == nil || e.overlayLayer == nil {
		return nil
	}
	for i := len(e.overlayLayer.children) - 1; i >= 0; i-- {
		panel := e.overlayLayer.children[i]
		if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if !entry.closed && entry.modal && !panel.inter.overlayPassthrough && e.isOverlayOpen(panel) {
			return panel
		}
	}
	return nil
}

func (e *Engine) dismissAllOverlays(reason overlayDismissReason) {
	if e == nil || e.overlayLayer == nil {
		return
	}
	snapshot := append([]*Node(nil), e.overlayLayer.children...)
	for _, panel := range snapshot {
		if panel == nil || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		finishOverlayClose(e, panel.inter.overlayEntry, reason)
	}
}

func (e *Engine) onPointerDownOverlays(x, y float64) {
	if e == nil {
		return
	}
	if e.overlayPressHook != nil {
		e.overlayPressHook()
	}
	e.cancelHoveredTooltipTimers()
	if e.overlayLayer == nil {
		return
	}
	// Passthrough overlays (tooltips) keep their legacy dismiss-on-press behavior.
	snapshot := append([]*Node(nil), e.overlayLayer.children...)
	for _, panel := range snapshot {
		if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if entry.closed || !panel.inter.overlayPassthrough {
			continue
		}
		finishOverlayClose(e, entry, overlayDismissProgrammatic)
	}

	// Non-passthrough overlays follow stacking order: pressing inside a higher
	// panel (or its anchor) must not dismiss modal or non-modal overlays below it.
	children := e.overlayLayer.children
	inside := make([]bool, len(children))
	entries := make([]*overlayEntry, len(children))
	topHit := -1
	for i, panel := range children {
		if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if entry.closed || panel.inter.overlayPassthrough {
			continue
		}
		entries[i] = entry
		insidePanel := e.nodeContainsViewPoint(panel, x, y)
		insideAnchor := entry.anchor != nil && e.nodeContainsViewPoint(entry.anchor, x, y)
		inside[i] = insidePanel || insideAnchor
		if inside[i] {
			topHit = i
		}
	}

	var toClose []*overlayEntry
	if topHit >= 0 {
		for i := topHit + 1; i < len(children); i++ {
			entry := entries[i]
			if entry == nil || entry.closed || inside[i] || entry.modal || !entry.dismissOnOutside {
				continue
			}
			toClose = append(toClose, entry)
		}
	} else {
		for i := len(children) - 1; i >= 0; i-- {
			entry := entries[i]
			if entry == nil || entry.closed {
				continue
			}
			if entry.modal {
				if !entry.dismissOnOutside {
					break
				}
				toClose = append(toClose, entry)
				continue
			}
			if entry.dismissOnOutside {
				toClose = append(toClose, entry)
			}
		}
	}
	for _, entry := range toClose {
		if !entry.closed && e.isOverlayOpen(entry.panel) {
			finishOverlayClose(e, entry, overlayDismissOutsidePress)
		}
	}
}

// dismissOverlaysOnBlur closes overlays that opt into dismissal on window focus
// loss (dismissOnBlur, default true), leaving modal dialogs in place.
func (e *Engine) dismissOverlaysOnBlur() {
	if e == nil || e.overlayLayer == nil {
		return
	}
	snapshot := append([]*Node(nil), e.overlayLayer.children...)
	for _, panel := range snapshot {
		if panel == nil || panel.detached || panel.inter == nil || panel.inter.overlayEntry == nil {
			continue
		}
		entry := panel.inter.overlayEntry
		if entry.closed || !entry.dismissOnBlur || !e.isOverlayOpen(panel) {
			continue
		}
		finishOverlayClose(e, entry, overlayDismissFocusLoss)
	}
}

func (e *Engine) onHoverChainChanged() {
	if e != nil && e.overlayHoverHook != nil {
		e.overlayHoverHook()
	}
}

// scheduleUIDelay schedules fn after d on the UI thread. When the engine's
// manual clock is active (Tester.SetClock) it uses virtual time; otherwise a
// real timer posts back through Engine.Post. Returns an idempotent cancel func.
func (e *Engine) scheduleUIDelay(d time.Duration, fn func()) (cancel func()) {
	if e == nil || e.closed.Load() || fn == nil {
		return func() {}
	}
	if d < 0 {
		d = 0
	}
	if e.clock != nil {
		return e.scheduleClockAfter(d, func() {
			if !e.closed.Load() {
				fn()
			}
		})
	}
	var mu sync.Mutex
	cancelled := false
	t := time.AfterFunc(d, func() {
		mu.Lock()
		c := cancelled
		mu.Unlock()
		if c || e.closed.Load() {
			return
		}
		e.Post(func() {
			mu.Lock()
			c = cancelled
			mu.Unlock()
			if !c && !e.closed.Load() {
				fn()
			}
		})
	})
	return func() {
		mu.Lock()
		cancelled = true
		mu.Unlock()
		t.Stop()
	}
}

func nodeInOverlayPanel(n *Node) bool {
	for p := n; p != nil; p = p.parent {
		if p.inter != nil && p.inter.overlayPanel {
			return true
		}
	}
	return false
}

// placeBelowAnchor returns a dropdown/popup frame below anchor (left-aligned),
// flipping above anchor when there is not enough room below and there is enough
// above, and clamping inside the window bounds.
func placeBelowAnchor(anchor Rect, popupW, popupH, gap, winW, winH float64) Rect {
	w := clamp(popupW, 0, max(0, winW))
	h := clamp(popupH, 0, max(0, winH))
	x := clamp(anchor.X, 0, max(0, winW-w))
	y := anchor.Y + anchor.H + gap
	if y+h > winH {
		aboveY := anchor.Y - gap - h
		if aboveY >= 0 {
			y = aboveY
		} else {
			y = max(0, winH-h)
		}
	}
	return Rect{X: x, Y: max(0, min(y, max(0, winH-h))), W: w, H: h}
}
