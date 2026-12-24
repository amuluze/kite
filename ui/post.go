package ui

import "sync"

type wakeEntry struct {
	id uint64
	fn func()
}

var (
	postMu       sync.Mutex
	postItems    []func()
	postWakes    []wakeEntry
	postWakeNext uint64
	postDraining bool
)

// Post schedules fn to run on the UI thread. It is safe to call from any
// goroutine and never runs fn inline. The UI engine drains the queue before
// layout, drawing and input; a native window additionally wakes the main
// thread, and Tester drains it in Pump and Scene.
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

// DrainPosted runs all work currently queued by Post in FIFO order on the
// calling thread. Call it only on the UI/main thread; Scene, input handlers
// and Tester.Pump call it automatically.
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

// Post schedules fn to run on the UI thread, unless the engine is closed.
// It is safe to call from any goroutine and never runs fn inline.
func (e *Engine) Post(fn func()) bool {
	if e == nil || fn == nil || e.closed.Load() {
		return false
	}
	return Post(func() {
		if e.closed.Load() {
			return
		}
		fn()
	})
}

// Close disposes the root owner, stops all reactive bindings, unregisters the
// window wake callback and rejects later Post calls. It is idempotent and
// must be called on the UI/main thread.
func (e *Engine) Close() {
	if e == nil || !e.closed.CompareAndSwap(false, true) {
		return
	}
	e.SetInvalidator(nil)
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
	e.dragLinkNode = nil
	e.dragLinkSpan = -1
	e.roSelDrag = nil
	e.scrollDrag = nil
	e.textSelMode = 0
}
