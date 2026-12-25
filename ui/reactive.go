// Package ui is Kite's architecture-independent native UI toolkit.
//
// The programming model follows MyGo 1.0 beta: a view is a Go function that runs
// once, builds elements, and binds element properties to signals. State lives
// in signals and memos; setters and effects run exactly the bindings that read
// what changed. Components use builder functions with chainable Attr styles
// without reflection-driven view or stylesheet parsing.
package ui

import "fmt"

// depNode is a reactive source: signals and memos.
type depNode struct {
	subs map[*computation]struct{}
}

func (d *depNode) subscribe(c *computation) {
	if d.subs == nil {
		d.subs = make(map[*computation]struct{})
	}
	d.subs[c] = struct{}{}
}

func (d *depNode) unsubscribe(c *computation) {
	delete(d.subs, c)
}

func (d *depNode) bump() { d.bumpExcept(nil) }

// bumpExcept wakes every subscriber but skip, the computation reading this
// source right now: its own read already returns the new value, and waking it
// would run it a second time for one change.
func (d *depNode) bumpExcept(skip *computation) {
	for c := range d.subs {
		if c != skip {
			c.markDirty()
		}
	}
}

// Signal holds a value that bindings, memos and effects follow.
type Signal[T any] struct {
	dep   depNode
	value T
	equal func(a, b T) bool
}

// NewSignal returns a signal holding v. Setting a value equal by == wakes
// nothing.
func NewSignal[T comparable](v T) *Signal[T] {
	return &Signal[T]{value: v, equal: func(a, b T) bool { return a == b }}
}

// NewSignalFunc is NewSignal for values that == does not compare, such as
// slices and maps. With a nil equal every Set notifies readers.
func NewSignalFunc[T any](v T, equal func(a, b T) bool) *Signal[T] {
	return &Signal[T]{value: v, equal: equal}
}

// Get returns the value, subscribing the running computation to it.
func (s *Signal[T]) Get() T {
	track(&s.dep)
	return s.value
}

// Peek returns the value without subscribing anything to it.
func (s *Signal[T]) Peek() T {
	if current != nil {
		noteUntrackedPeek()
	}
	return s.value
}

// Set changes the value and runs what reads it. Calling Set inside a Node.Draw
// or Node.DrawOver callback panics; read with Peek there and trigger updates
// from an Effect or plain callback, then call Repaint.
func (s *Signal[T]) Set(v T) {
	if paintCallbackDepth > 0 {
		panic("ui: Signal.Set is not allowed inside Draw/DrawOver callbacks; use Peek() to read and Effect plus Repaint() to update")
	}
	if current != nil || curBuilder != nil {
		noteSignalSet()
	}
	if s.equal != nil && s.equal(s.value, v) {
		return
	}
	s.value = v
	s.dep.bump()
	flush()
}

// Update sets the value to what fn returns of it.
func (s *Signal[T]) Update(fn func(T) T) {
	s.Set(fn(s.value))
}

// Any returns the value as an any, tracked as Get is.
func (s *Signal[T]) Any() any { return s.Get() }

// Format prints the value, read as Get reads it, so fmt.Sprintf("%d", n)
// follows the signal.
func (s *Signal[T]) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), s.Get())
}

// Notify wakes readers for a value changed in place.
func (s *Signal[T]) Notify() {
	s.dep.bump()
	flush()
}

// Memo is a value derived from signals and memos. It computes when read after
// a source changed, and wakes its readers only when its value changed.
type Memo[T any] struct {
	dep   depNode
	c     *computation
	fn    func() T
	equal func(a, b T) bool
	value T
	valid bool
	off   bool

	// reader is the computation whose read forced the current recompute.
	reader *computation
}

// NewMemo returns a memo of fn. Values are compared with ==.
func NewMemo[T comparable](fn func() T) *Memo[T] {
	return NewMemoFunc(fn, func(a, b T) bool { return a == b })
}

// NewMemoFunc is NewMemo with a custom equality function. With a nil equal
// every recomputation reports a change.
func NewMemoFunc[T any](fn func() T, equal func(a, b T) bool) *Memo[T] {
	if equal == nil {
		equal = func(a, b T) bool { return false }
	}
	m := &Memo[T]{fn: fn, equal: equal}
	m.c = &computation{fn: m.recompute, dirty: true, memoDep: &m.dep}
	m.c.initOwners(func() {
		m.off = true
		m.c.disposeLinks()
	})
	return m
}

// Get returns the memo's value, computed if needed, and subscribes the running
// computation.
func (m *Memo[T]) Get() T {
	track(&m.dep)
	m.ensure()
	return m.value
}

// Peek returns the value without subscribing.
func (m *Memo[T]) Peek() T {
	m.ensure()
	if current != nil {
		noteUntrackedPeek()
	}
	return m.value
}

// Any returns the value as any, tracked as Get is.
func (m *Memo[T]) Any() any { return m.Get() }

// Format prints the value, read as Get reads it.
func (m *Memo[T]) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), m.Get())
}

func (m *Memo[T]) ensure() {
	if m.off {
		return
	}
	if m.valid && !m.c.dirty && !m.c.asyncSuspended {
		return
	}
	// Execute here when a read needs the value; a queued run that reaches
	// flush first finds the computation clean and skips it.
	reader := current
	m.reader = reader
	m.c.dirty = false
	defer func() { m.reader = nil }()
	m.c.execute()
	// Propagate internal async suspension to an outer computation so Memo
	// chains never substitute a zero T into bindings. Outside a computation
	// return the last committed snapshot without leaking the sentinel panic.
	if m.c.asyncSuspended && reader != nil {
		panic(m.c.asyncPanic)
	}
}

func (m *Memo[T]) recompute() {
	m.c.dirty = false
	completed := false
	defer func() {
		if !completed && !m.c.asyncSuspended {
			m.c.dirty = true
		}
	}()
	v := m.fn()
	changed := !m.valid || !m.equal(m.value, v)
	m.value = v
	m.valid = true
	completed = true
	if changed {
		m.dep.bumpExcept(m.reader)
	}
}

// computation runs an effect or a memo recomputation.
type computation struct {
	fn       func()
	dirty    bool
	queued   bool
	running  bool
	disposed bool
	// memoDep is the memo's own readers; a memo nothing reads stays lazy
	// and is only recomputed when read.
	memoDep *depNode
	// lifeOwner owns this computation across runs; runScope is reset before
	// each run and owns child computations and OnCleanup callbacks made by it.
	// Embedded structs avoid heap allocations per computation and per rerun.
	lifeOwner owner
	runScope  owner
	seen      map[*depNode]struct{}
	newDeps   []*depNode
	oldDeps   []*depNode

	// Async/boundary suspension state (UI thread only).
	boundary       *boundaryState
	suspB          *boundaryState
	errB           *boundaryState
	asyncSuspended bool
	asyncPanic     asyncSignalPanic
}

func (c *computation) initOwners(before func()) {
	c.boundary = curBoundary
	life := &c.lifeOwner
	life.engine = currentEngineContext()
	c.runScope.engine = life.engine
	life.children = append(life.children, &c.runScope)
	c.runScope.parent = life
	if before != nil {
		life.beforeDispose = before
	} else {
		life.beforeDispose = c.disposeLinks
	}
	registerOwned(life.dispose)
}

func (c *computation) markDirty() {
	if c.disposed || c.dirty {
		return
	}
	c.dirty = true
	if c.running {
		// Its own run reschedules it when it finishes.
		return
	}
	if c.memoDep != nil && len(c.memoDep.subs) == 0 {
		return
	}
	c.enqueue()
}

func (c *computation) enqueue() {
	if c.disposed || c.queued {
		return
	}
	c.queued = true
	queue = append(queue, c)
}

func (c *computation) execute() {
	if c.disposed || c.running {
		return
	}
	// Dispose the previous run's owned child scopes before touching this run's
	// dependency lists, so a cleanup panic leaves c's own subscriptions intact.
	c.runScope.clearOwned()
	if c.disposed {
		return
	}
	c.running = true
	c.dirty = false
	c.asyncSuspended = false
	c.asyncPanic = asyncSignalPanic{}
	computeDepth++
	prev := current
	prevCtx := captureContext()
	current = c
	currentOwner = &c.runScope
	curEngine = c.runScope.engine
	curBoundary = c.boundary
	clear(c.seen)
	if c.seen == nil {
		c.seen = make(map[*depNode]struct{})
	}
	c.newDeps = c.newDeps[:0]
	panicked := true
	defer func() {
		r := recover()
		current = prev
		prevCtx.restore()
		c.running = false
		computeDepth--
		if c.disposed {
			// Stopped while running: drop every link it made.
			for _, d := range c.oldDeps {
				d.unsubscribe(c)
			}
			for _, d := range c.newDeps {
				d.unsubscribe(c)
			}
			c.oldDeps, c.newDeps = nil, nil
		} else {
			for _, d := range c.oldDeps {
				if _, kept := c.seen[d]; !kept {
					d.unsubscribe(c)
				}
			}
			c.oldDeps = append(c.oldDeps[:0], c.newDeps...)
		}
		repanic := false
		if r != nil {
			if sp, ok := r.(asyncSignalPanic); ok {
				// Internal async status sentinel: hold last committed result,
				// keep dependencies recorded above, never spin on dirty.
				c.asyncSuspended = true
				c.asyncPanic = sp
				c.dirty = false
				panicked = false
				reportAsyncStatus(c, sp)
			} else if b := findErrorBoundary(c.boundary); b != nil && !c.disposed {
				// Nearest Errored boundary consumes an ordinary panic and
				// suspends only this failed computation.
				b.reportFailure(c, panicAsError(r), nil)
				c.dirty = false
				panicked = false
			} else {
				// Ordinary user panic with no error boundary: re-raise the
				// original value AFTER all bookkeeping above completes.
				repanic = true
			}
		} else {
			notifyBoundarySuccess(c)
		}
		if c.dirty && !c.disposed && (c.memoDep == nil || len(c.memoDep.subs) > 0) {
			// A dependency changed during the run; run again afterwards. Lazy
			// memos with no readers stay off the queue until read.
			c.enqueue()
		}
		if !panicked && computeDepth == 0 {
			flush()
		}
		if repanic {
			panic(r)
		}
	}()
	c.fn()
	panicked = false
}

func (c *computation) dispose() {
	if c == nil {
		return
	}
	c.lifeOwner.dispose()
}

func (c *computation) disposeLinks() {
	if c.disposed {
		return
	}
	c.disposed = true
	c.dirty = false
	detachFromBoundaryMaps(c)
	for _, d := range c.oldDeps {
		d.unsubscribe(c)
	}
	for _, d := range c.newDeps {
		d.unsubscribe(c)
	}
	c.oldDeps = nil
	c.newDeps = nil
}

// Effect is a running reactive effect. Stop unsubscribes it.
type Effect struct {
	c *computation
}

// NewEffect runs fn now and again whenever what it read changes. Child effects,
// memos and OnCleanup callbacks created by one run belong to that run and are
// disposed before the next run or when the effect stops or its owner is disposed.
func NewEffect(fn func()) *Effect {
	c := &computation{fn: fn, dirty: true}
	c.initOwners(nil)
	if c.lifeOwner.disposed {
		c.disposeLinks()
		return &Effect{c: c}
	}
	completed := false
	defer func() {
		if !completed {
			c.lifeOwner.dispose()
		}
	}()
	c.execute()
	completed = true
	noteStaticEffect(c, completed)
	return &Effect{c: c}
}

// OnCleanup registers fn to run on the UI/main thread when the current owner is
// disposed: a Show branch switch, an Each row removal, an Effect re-run or Stop,
// or Engine.Close. Calling with fn == nil is a no-op. A non-nil fn outside an
// active owner panics. Registered callbacks run in LIFO order; during callbacks
// no new owner is current, so cleanup closures must not create new UI bindings.
func OnCleanup(fn func()) {
	if fn == nil {
		return
	}
	if currentOwner == nil {
		panic("ui: OnCleanup called without an active owner")
	}
	registerOwned(fn)
}

// Stop disposes the effect, unsubscribing its dependencies and running the
// cleanups and child scopes owned by its current run. Stop is idempotent.
func (e *Effect) Stop() {
	if e != nil && e.c != nil {
		e.c.dispose()
	}
}

// Bind runs read, calls write with its value, and runs again whenever what
// read read changes. The initial run calls write immediately. What write
// reads is not followed.
func Bind[T comparable](read func() T, write func(T)) *Effect {
	var last T
	first := true
	return NewEffect(func() {
		v := read()
		if first || v != last {
			first = false
			last = v
			untracked(func() { write(v) })
		}
	})
}

// Batch runs fn, deferring reactive work until it returns.
func Batch(fn func()) {
	batchDepth++
	defer func() {
		batchDepth--
		if batchDepth == 0 {
			flush()
		}
	}()
	fn()
}

// --- tracking & scheduling ---

var (
	current      *computation
	computeDepth int
	batchDepth   int
	flushing     bool
	queue        []*computation
	queueHead    int
)

// untracked runs fn without subscribing the running computation to what fn
// reads, without hiding the fact that a computation is on the stack.
func untracked(fn func()) {
	prev := current
	current = nil
	defer func() { current = prev }()
	fn()
}

func track(d *depNode) {
	if current == nil || current.disposed {
		return
	}
	if _, ok := current.seen[d]; ok {
		return
	}
	current.seen[d] = struct{}{}
	current.newDeps = append(current.newDeps, d)
	// Subscribe at first read, not only when the run finishes: a write
	// made during this run must still mark the running computation dirty.
	d.subscribe(current)
}

func flush() {
	if flushing || batchDepth > 0 || computeDepth > 0 {
		return
	}
	flushing = true
	defer func() { flushing = false }()
	for queueHead < len(queue) {
		c := queue[queueHead]
		queue[queueHead] = nil
		queueHead++
		c.queued = false
		if c.disposed || !c.dirty || c.running {
			continue
		}
		c.execute()
	}
	queue = queue[:0]
	queueHead = 0
}

// --- owner tree ---

type owner struct {
	parent        *owner
	children      []*owner
	cleanups      []func()
	beforeDispose func() // computation unlink hook, runs before child scopes/cleanups
	engine        *Engine
	disposed      bool
}

var currentOwner *owner

func newOwner(parent *owner) *owner {
	o := &owner{parent: parent}
	if parent != nil {
		parent.children = append(parent.children, o)
		o.engine = parent.engine
	}
	return o
}

func registerOwnerCleanup(o *owner, cleanup func()) {
	if o == nil {
		return
	}
	if o.disposed {
		cleanup()
		return
	}
	o.cleanups = append(o.cleanups, cleanup)
}

func registerOwned(cleanup func()) {
	if currentOwner == nil {
		return
	}
	registerOwnerCleanup(currentOwner, cleanup)
}

// clearOwned disposes the scope's contents for a computation rerun while
// keeping the reusable run scope itself attached and alive.
func (o *owner) clearOwned() {
	if o == nil || o.disposed {
		return
	}
	children, cleanups := o.children, o.cleanups
	o.children, o.cleanups = nil, nil
	disposeOwned(nil, children, cleanups)
}

func (o *owner) dispose() {
	if o == nil || o.disposed {
		return
	}
	o.disposed = true
	if p := o.parent; p != nil {
		// Detach from the parent, or every rebuilt branch leaves a dead owner
		// behind for the parent's lifetime.
		for i, c := range p.children {
			if c == o {
				p.children = append(p.children[:i:i], p.children[i+1:]...)
				break
			}
		}
		o.parent = nil
	}
	before := o.beforeDispose
	o.beforeDispose = nil
	children := o.children
	cleanups := o.cleanups
	o.children = nil
	o.cleanups = nil
	disposeOwned(before, children, cleanups)
}

func disposeOwned(before func(), children []*owner, cleanups []func()) {
	prevCtx := captureContext()
	currentOwner = nil
	batchDepth++
	var firstPanic any
	// Hold batchDepth for the entire disposal so signal writes from cleanup
	// callbacks flush only after every scope in this tree is disposed/unlinked.
	func() {
		defer func() {
			batchDepth--
			prevCtx.restore()
		}()
		runSafe := func(fn func()) {
			defer func() {
				if r := recover(); r != nil && firstPanic == nil {
					firstPanic = r
				}
			}()
			fn()
		}
		if before != nil {
			runSafe(before)
		}
		for _, c := range children {
			if c != nil {
				runSafe(c.dispose)
			}
		}
		for i := len(cleanups) - 1; i >= 0; i-- {
			if cleanups[i] != nil {
				runSafe(cleanups[i])
			}
		}
	}()
	if batchDepth == 0 {
		if firstPanic != nil {
			// Flush surviving external subscribers, but keep the first cleanup
			// panic authoritative if a deferred effect also panics.
			func() {
				defer func() { _ = recover() }()
				flush()
			}()
			panic(firstPanic)
		}
		flush()
	}
}
