package ui

import "sync"

type wakeEntry struct {
	id uint64
	fn func()
}

// enginePostQueue is an Engine's private post queue. Its callbacks are only
// ever drained by that Engine (Scene, input, DrainPosted or native OnWake), and
// its wake callback only wakes that Engine's window/view.
type enginePostQueue struct {
	mu       sync.Mutex
	items    []func()
	wake     func()
	draining bool
	closed   bool
}

var (
	postMu       sync.Mutex
	postItems    []func()
	postWakes    []wakeEntry
	postWakeNext uint64
	postDraining bool
)

// Post schedules fn on the process-level compatibility queue. It is safe to
// call from any goroutine and never runs fn inline. Process-level semantics:
// every registered native window wake is notified and the first pump/DrainPosted
// to run drains the task. For per-window isolation use Engine.Post or
// Context.Post.
func Post(fn func()) bool {
	if fn == nil {
		return false
	}
	postMu.Lock()
	postItems = append(postItems, fn)
	wakes := postWakes
	postMu.Unlock()
	for _, w := range wakes {
		w.fn()
	}
	return true
}

// DrainPosted runs all work currently queued by the process-level Post in FIFO
// order on the calling thread, and also drains the per-engine queues of any
// engine when invoked through Engine.DrainPosted. Call it only on the UI/main
// thread.
func DrainPosted() {
	postMu.Lock()
	if postDraining {
		postMu.Unlock()
		return
	}
	postDraining = true
	postMu.Unlock()
	defer func() {
		postMu.Lock()
		postDraining = false
		postMu.Unlock()
	}()
	for {
		postMu.Lock()
		if len(postItems) == 0 {
			postItems = nil
			postMu.Unlock()
			return
		}
		fn := postItems[0]
		postItems[0] = nil
		postItems = postItems[1:]
		postMu.Unlock()
		fn()
	}
}

func (e *Engine) postQueue() *enginePostQueue {
	// Serialize lazy init under postMu for zero-value engines; NewEngine
	// pre-populates postQ so the common path still pays only a tiny lock/read.
	postMu.Lock()
	q := e.postQ
	if q == nil {
		q = &enginePostQueue{}
		e.postQ = q
	}
	postMu.Unlock()
	return q
}

func (e *Engine) registerWake(fn func()) {
	postMu.Lock()
	defer postMu.Unlock()
	next := make([]wakeEntry, 0, len(postWakes)+1)
	for _, w := range postWakes {
		if e.wakeID != 0 && w.id == e.wakeID {
			continue
		}
		next = append(next, w)
	}
	e.wakeID = 0
	if fn != nil {
		postWakeNext++
		e.wakeID = postWakeNext
		next = append(next, wakeEntry{id: e.wakeID, fn: fn})
	}
	postWakes = next
}

// Post schedules fn on this engine's private UI queue, unless the engine is
// closed. It is safe to call from any goroutine and never runs fn inline. Only
// this engine's wake callback is notified, and only this engine's drain loop
// executes fn (never another window).
func (e *Engine) Post(fn func()) bool {
	if e == nil || fn == nil || e.closed.Load() {
		return false
	}
	q := e.postQueue()
	q.mu.Lock()
	if q.closed || e.closed.Load() {
		q.mu.Unlock()
		return false
	}
	q.items = append(q.items, fn)
	wake := q.wake
	q.mu.Unlock()
	if wake != nil {
		wake()
	}
	return true
}

// DrainPosted runs all work currently queued by this engine's Post in FIFO
// order on the calling thread, then drains the process-level Post queue for
// compatibility. It must be called on the UI/main thread; Engine.Scene, input
// handlers and Tester.Pump call it automatically. Reentrant calls are no-ops,
// and tasks still queued are dropped once the engine is closed.
func (e *Engine) DrainPosted() {
	if e == nil {
		return
	}
	q := e.postQueue()
	q.mu.Lock()
	if q.draining || q.closed {
		q.mu.Unlock()
		DrainPosted()
		return
	}
	q.draining = true
	q.mu.Unlock()
	defer func() {
		q.mu.Lock()
		q.draining = false
		q.mu.Unlock()
	}()
	for {
		q.mu.Lock()
		if q.closed || len(q.items) == 0 {
			q.items = nil
			q.mu.Unlock()
			break
		}
		fn := q.items[0]
		q.items[0] = nil
		q.items = q.items[1:]
		q.mu.Unlock()
		if fn != nil {
			fn()
		}
	}
	DrainPosted()
}

// Close disposes the root owner, stops all reactive bindings, discards the
// private post queue, unregisters the window wake callback and rejects later
// Post calls. It is idempotent and must be called on the UI/main thread.
func (e *Engine) Close() {
	if e == nil || !e.closed.CompareAndSwap(false, true) {
		return
	}
	if q := e.postQueue(); q != nil {
		q.mu.Lock()
		q.closed = true
		q.items = nil
		q.wake = nil
		q.mu.Unlock()
	}
	e.closeExternalFrameClock()
	e.stopTransitionsOnClose()
	e.stopScrollMotionOnClose()
	e.clearManualClock()
	e.SetInvalidator(nil)
	if e.overlayLayer != nil {
		e.dismissAllOverlays(overlayDismissProgrammatic)
		if e.overlayLayer.owner != nil {
			e.overlayLayer.owner.dispose()
		}
	}
	if e.root != nil && e.root.owner != nil {
		e.root.owner.dispose()
	}
	for _, n := range e.hoverChain {
		if n != nil {
			n.hovered = false
			if n.inter != nil {
				n.inter.hoverInChain = false
				if n.inter.hoverSig != nil {
					n.inter.hoverSig.Set(false)
				}
			}
		}
	}
	e.hoverChain = nil
	e.hoverChainNext = nil
	if e.pointerCapture != nil {
		e.pointerCapture.setPressFlag(false)
	}
	e.pointerCapture = nil
	if e.focused != nil {
		e.focused.setFocusFlag(false)
	}
	if e.pressed != nil {
		e.pressed.setPressFlag(false)
	}
	if e.dragSlider != nil {
		e.dragSlider.setPressFlag(false)
	}
	if e.dragPicker != nil {
		e.dragPicker.pickerPart = pickerPartNone
	}
	if e.dragSelect != nil {
		e.dragSelect.setPressFlag(false)
	}
	e.hovered = nil
	e.pressed = nil
	e.focused = nil
	e.dragSlider = nil
	e.dragText = nil
	e.dragPicker = nil
	e.dragSelect = nil
	if e.dragTabClose != nil {
		e.dragTabClose.tabCloseDownIdx = -1
	}
	e.dragTabClose = nil
	e.fileDropTarget = nil
	e.axTargets = nil
	e.axSubIndex = nil
	e.dragLinkNode = nil
	e.dragLinkSpan = -1
	e.roSelDrag = nil
	e.scrollDrag = nil
	e.textSelMode = 0
}
