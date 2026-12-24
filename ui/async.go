package ui

import (
	"context"
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Async resource
// ---------------------------------------------------------------------------

// asyncSignalPanic is the private control-flow sentinel used ONLY for Async
// pending/error state propagation. Ordinary user panics never use this type.
type asyncSignalPanic struct {
	pending bool
	err     error
	src     asyncSourceRef
}

// asyncSourceRef abstracts Async retry/status hooks for type-independent error
// boundaries (Go methods cannot have their own type parameters).
type asyncSourceRef interface {
	requestRefreshUI()
	trackStatusSource()
	isPendingSource() bool
	errSource() error
}

// Async is a reactive-keyed asynchronous value. Its state is mutated only on
// the UI thread; fetch runs on background goroutines and delivers results back
// through the owning Engine's private queue (or process-level Post when there
// is no engine), guarded by a generation counter and context cancellation.
type Async[T any] struct {
	eng       *Engine
	value     T
	hasValue  bool
	pending   bool
	err       error
	gen       uint64
	disposed  bool
	cancel    context.CancelFunc
	dep       depNode
	statusDep depNode
	refresh   *Signal[int]
}

// NewAsync derives an Async value from a reactive source key and an async
// fetch. source is read reactively on the UI thread. When source's key changes
// (by ==), the previous in-flight context is cancelled and a fresh fetch starts;
// key changes clear the committed value so bindings and Loading enter the new
// key's pending state instead of showing another key's data. Refresh() re-fetches
// the SAME key with stale-while-revalidate semantics (Get keeps returning the
// last value while IsPending is true). Destroying the owning scope (Show branch
// switch, Effect stop, Engine.Close) cancels the in-flight request and drops
// late results.
func NewAsync[K comparable, T any](source func() K, fetch func(context.Context, K) (T, error)) *Async[T] {
	a := &Async[T]{eng: currentEngineContext(), refresh: NewSignal(0)}

	startFetch := func(k K, keepValue bool) {
		if a.disposed {
			return
		}
		if !keepValue {
			var zero T
			a.hasValue = false
			a.value = zero
		}
		a.gen++
		gen := a.gen
		if a.cancel != nil {
			a.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.cancel = cancel
		a.pending = true
		a.err = nil
		a.statusDep.bump()
		if !a.hasValue {
			a.dep.bump()
		}
		eng := a.eng
		go func(ctx context.Context, k K, gen uint64) {
			v, err := fetch(ctx, k)
			cb := func() {
				if a.disposed || a.gen != gen || ctx.Err() != nil {
					return
				}
				a.pending = false
				if err != nil {
					a.err = err
					if !a.hasValue {
						a.dep.bump()
					}
				} else {
					a.err = nil
					a.value = v
					a.hasValue = true
					a.dep.bump()
				}
				a.statusDep.bump()
				flush()
			}
			if eng != nil {
				eng.Post(cb)
			} else {
				Post(cb)
			}
		}(ctx, k, gen)
	}

	var (
		lastKey    K
		started    bool
		lastReload int
	)
	eff := NewEffect(func() {
		k := source()
		rv := a.refresh.Get()
		if !started || k != lastKey {
			started = true
			lastKey = k
			lastReload = rv
			startFetch(k, false)
			return
		}
		if rv != lastReload {
			lastReload = rv
			startFetch(k, true) // same-key Refresh: stale-while-revalidate
		}
	})
	registerOwnerCleanup(&eff.c.lifeOwner, func() {
		if a.disposed {
			return
		}
		a.disposed = true
		a.gen++
		if a.cancel != nil {
			a.cancel()
			a.cancel = nil
		}
	})
	return a
}

// Get returns the current value. Inside a computation (Effect, Memo, Bind, or
// Show condition) it subscribes to value and status changes: it returns the last
// committed value when hasValue (including during SWR revalidation), and raises
// the internal async sentinel while initially pending or on initial error so
// Memo chains propagate and Bind/Effect/Show hold their previous result. Outside
// a computation (event callbacks, plain code) it is a non-panicking snapshot
// read; inspect IsPending and Err for status. Prefer ui.Text(a.Get) for string
// Async bindings rather than eager Textf arguments.
func (a *Async[T]) Get() T {
	track(&a.dep)
	track(&a.statusDep)
	if current != nil {
		if a.hasValue {
			return a.value
		}
		if a.pending {
			panic(asyncSignalPanic{pending: true, src: a})
		}
		if a.err != nil {
			panic(asyncSignalPanic{err: a.err, src: a})
		}
	}
	if a.hasValue {
		return a.value
	}
	var zero T
	return zero
}

// Peek returns the latest committed value without subscribing and without
// panicking (zero T before the first successful load).
func (a *Async[T]) Peek() T {
	if a.hasValue {
		return a.value
	}
	var zero T
	return zero
}

// Err returns the latest fetch error (nil on success or after a new attempt
// starts and clears it), subscribing to status changes.
func (a *Async[T]) Err() error {
	track(&a.statusDep)
	return a.err
}

// IsPending reports whether a fetch is currently in flight, subscribing to
// status changes.
func (a *Async[T]) IsPending() bool {
	track(&a.statusDep)
	return a.pending
}

// Refresh starts a same-key revalidation with stale-while-revalidate semantics
// (keeps the last committed value and triggers Loading SWR behavior). No-op
// after disposal. When called from a goroutine other than the window's build
// goroutine on an Engine-bound Async, Refresh automatically posts itself to
// that engine's queue; unaffiliated Async instances must call it on the UI thread.
func (a *Async[T]) Refresh() {
	if a == nil || a.disposed {
		return
	}
	if a.eng != nil && a.eng.buildGID != 0 && currentGID() != a.eng.buildGID {
		a.eng.Post(a.Refresh)
		return
	}
	a.requestRefreshUI()
}

func (a *Async[T]) requestRefreshUI() {
	if a == nil || a.disposed || a.refresh == nil {
		return
	}
	a.refresh.Update(func(v int) int { return v + 1 })
}

func (a *Async[T]) trackStatusSource()    { track(&a.statusDep) }
func (a *Async[T]) isPendingSource() bool { return a.pending }
func (a *Async[T]) errSource() error      { return a.err }

// ---------------------------------------------------------------------------
// Error / loading boundaries and computation panic routing
// ---------------------------------------------------------------------------

type boundaryKind uint8

const (
	boundaryLoading boundaryKind = iota + 1
	boundaryError
)

func panicAsError(r any) error {
	if err, ok := r.(error); ok {
		return err
	}
	if s, ok := r.(string); ok {
		return errors.New(s)
	}
	return fmt.Errorf("%v", r)
}

func findBoundaryKind(start *boundaryState, kind boundaryKind) *boundaryState {
	for b := start; b != nil; b = b.parent {
		if b.disposed {
			continue
		}
		if b.kind == kind {
			return b
		}
	}
	return nil
}

func findErrorBoundary(start *boundaryState) *boundaryState {
	return findBoundaryKind(start, boundaryError)
}

func findLoadingBoundary(start *boundaryState) *boundaryState {
	return findBoundaryKind(start, boundaryLoading)
}

// reportAsyncStatus runs on the UI thread inside computation.execute's defer.
func reportAsyncStatus(c *computation, sp asyncSignalPanic) {
	if c.disposed {
		return
	}
	if sp.pending {
		// If this computation previously reported an error on a boundary, a
		// fresh pending state supersedes that failure record.
		if c.errB != nil {
			b := c.errB
			c.errB = nil
			if !b.disposed {
				delete(b.failed, c)
				delete(b.failSrc, c)
				b.scheduleCtl()
			}
		}
		if lb := findLoadingBoundary(c.boundary); lb != nil {
			if lb.suspended == nil {
				lb.suspended = make(map[*computation]asyncSignalPanic)
			}
			lb.suspended[c] = sp
			c.suspB = lb
			lb.scheduleCtl()
		}
		// Without a Loading boundary, c holds its last result and stays subscribed
		// to the Async status deps recorded before the sentinel panic.
		return
	}
	if sp.err != nil {
		if c.suspB != nil {
			b := c.suspB
			c.suspB = nil
			if !b.disposed {
				delete(b.suspended, c)
				b.scheduleCtl()
			}
		}
		if eb := findErrorBoundary(c.boundary); eb != nil {
			eb.reportFailure(c, sp.err, sp.src)
		}
	}
}

func notifyBoundarySuccess(c *computation) {
	if c.suspB == nil && c.errB == nil {
		return
	}
	if c.suspB != nil {
		b := c.suspB
		c.suspB = nil
		if !b.disposed {
			if _, ok := b.suspended[c]; ok {
				delete(b.suspended, c)
				b.scheduleCtl()
			}
		}
	}
	if c.errB != nil {
		b := c.errB
		c.errB = nil
		if !b.disposed {
			if _, ok := b.failed[c]; ok {
				delete(b.failed, c)
				delete(b.failSrc, c)
				b.scheduleCtl()
			}
		}
	}
}

func detachFromBoundaryMaps(c *computation) {
	if c.suspB != nil {
		b := c.suspB
		c.suspB = nil
		if !b.disposed {
			if _, ok := b.suspended[c]; ok {
				delete(b.suspended, c)
				b.scheduleCtl()
			}
		}
	}
	if c.errB != nil {
		b := c.errB
		c.errB = nil
		if !b.disposed {
			if _, ok := b.failed[c]; ok {
				delete(b.failed, c)
				delete(b.failSrc, c)
				b.scheduleCtl()
			}
		}
	}
}

type boundaryState struct {
	kind   boundaryKind
	parent *boundaryState
	host   *Node
	owner  *owner
	ctl    *Effect

	bodyComp  *computation
	bodyOwner *owner
	bodyNodes []*Node
	bodyBuilt bool

	fbOwner         *owner
	fbNodes         []*Node
	fbDirty         bool
	renderedErrText string

	shownMode  int
	shownNodes []*Node

	suspended    map[*computation]asyncSignalPanic
	failed       map[*computation]error
	failSrc      map[*computation]asyncSourceRef
	failedAsync  map[asyncSourceRef]struct{}
	retrying     bool
	retrySources []asyncSourceRef

	lastErr   error
	holdError bool
	disposed  bool

	renderFallback func(err error, reset func())
	bodyBuilder    func()
	loadingFB      func()
}

func (b *boundaryState) scheduleCtl() {
	if b.disposed || b.ctl == nil || b.ctl.c == nil || b.ctl.c.disposed {
		return
	}
	b.ctl.c.markDirty()
	b.ctl.c.enqueue()
}

func (b *boundaryState) reportFailure(c *computation, err error, src asyncSourceRef) {
	if b.disposed || err == nil {
		return
	}
	if b.failed == nil {
		b.failed = make(map[*computation]error)
	}
	b.failed[c] = err
	if b.failSrc == nil {
		b.failSrc = make(map[*computation]asyncSourceRef)
	}
	if src != nil {
		b.failSrc[c] = src
		if b.failedAsync == nil {
			b.failedAsync = make(map[asyncSourceRef]struct{})
		}
		b.failedAsync[src] = struct{}{}
	}
	c.errB = b
	changedMsg := b.lastErr == nil || b.lastErr.Error() != err.Error()
	b.lastErr = err
	b.holdError = true
	if changedMsg {
		b.fbDirty = true
	}
	b.scheduleCtl()
}

func newBoundaryComputation(o *owner, boundary *boundaryState, fn func()) *computation {
	prevCtx := captureContext()
	currentOwner = o
	curEngine = o.engine
	curBoundary = boundary
	c := &computation{fn: fn, dirty: true}
	c.initOwners(nil)
	prevCtx.restore()
	if !c.lifeOwner.disposed {
		c.execute()
	}
	return c
}

func newBoundaryEffect(o *owner, boundary *boundaryState, fn func()) *Effect {
	prevCtx := captureContext()
	currentOwner = o
	curEngine = o.engine
	curBoundary = boundary
	c := &computation{fn: fn, dirty: true}
	c.initOwners(nil)
	prevCtx.restore()
	if c.lifeOwner.disposed {
		c.disposeLinks()
		return &Effect{c: c}
	}
	c.execute()
	return &Effect{c: c}
}

// stageOnNode runs build inside buildOwner with curBuilder.parent = n so every
// new node gets parent = n and is appended to n.children after existing visible
// entries. Returns a copy of just the new nodes and restores n.children length.
// On panic it truncates the appended tail, detaches partial nodes, disposes
// buildOwner safely and lets the original panic continue unwinding.
func stageOnNode(n *Node, buildOwner *owner, boundary *boundaryState, build func()) (built []*Node) {
	prevCtx := captureContext()
	start := len(n.children)
	completed := false
	currentOwner = buildOwner
	curEngine = n.engine
	curBoundary = boundary
	curBuilder = &builder{engine: n.engine, parent: n, owner: buildOwner, prev: prevCtx.builder}
	defer func() {
		prevCtx.restore()
		if completed {
			n.children = n.children[:start]
			return
		}
		for _, c := range n.children[start:] {
			markDetached(c)
		}
		n.children = n.children[:start]
		func() {
			defer func() { _ = recover() }()
			buildOwner.dispose()
		}()
	}()
	build()
	built = append([]*Node(nil), n.children[start:]...)
	completed = true
	return built
}

func setDetachedTree(n *Node, detached bool) {
	if n == nil {
		return
	}
	n.detached = detached
	for _, c := range n.children {
		setDetachedTree(c, detached)
	}
}

func sameNodeSlice(a, b []*Node) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (b *boundaryState) setVisible(mode int, nodes []*Node) {
	if b.disposed {
		return
	}
	if b.shownMode == mode && sameNodeSlice(b.shownNodes, nodes) {
		return
	}
	for _, nd := range b.shownNodes {
		markDetached(nd)
	}
	n := b.host
	n.children = append([]*Node(nil), nodes...)
	for _, nd := range n.children {
		setDetachedTree(nd, false)
	}
	b.shownNodes = n.children
	b.shownMode = mode
	if e := n.engine; e != nil {
		e.dropDetached()
		e.layoutNodeChanged(n, true)
	}
}

func (b *boundaryState) disposeFallback() {
	oldNodes, oldOwner := b.fbNodes, b.fbOwner
	b.fbNodes, b.fbOwner = nil, nil
	if b.shownMode == 2 {
		b.shownNodes = nil
		b.shownMode = -1
	}
	for _, nd := range oldNodes {
		markDetached(nd)
	}
	if oldOwner != nil {
		oldOwner.dispose()
	}
}

func (b *boundaryState) rebuildErroredFallback() {
	if b.lastErr == nil || b.renderFallback == nil {
		return
	}
	newOwner := newOwner(b.owner)
	errVal, resetFn := b.lastErr, func() { b.resetBoundary() }
	fbNodes := stageOnNode(b.host, newOwner, b.parent, func() {
		b.renderFallback(errVal, resetFn)
	})
	b.disposeFallback()
	b.fbOwner = newOwner
	b.fbNodes = fbNodes
	b.fbDirty = false
	b.renderedErrText = b.lastErr.Error()
}

func (b *boundaryState) resetBoundary() {
	if b == nil || b.disposed {
		return
	}
	// Snapshot failed async sources for status-tracked retry, keeping any
	// sources still tracked from an in-flight retry so a second reset while
	// retrying does not drop them (which would clear retrying early and skip
	// refreshing the in-flight source). Re-requesting refresh cancels the prior
	// attempt via its context and bumps generation so its late result is dropped.
	srcs := make([]asyncSourceRef, 0, len(b.retrySources)+len(b.failedAsync))
	if b.retrying {
		for _, src := range b.retrySources {
			srcs = append(srcs, src)
		}
	}
	for src := range b.failedAsync {
		dup := false
		for _, existing := range srcs {
			if existing == src {
				dup = true
				break
			}
		}
		if !dup {
			srcs = append(srcs, src)
		}
	}
	b.retrySources = srcs
	b.failedAsync = nil
	b.retrying = len(srcs) > 0

	// Non-async failures (plain user panics) are cleared and their computations
	// re-enqueued to retry immediately; async failures re-run automatically via
	// their tracked Async status dependency subscriptions.
	for c := range b.failed {
		if b.failSrc[c] == nil {
			delete(b.failed, c)
			delete(b.failSrc, c)
			c.markDirty()
			c.enqueue()
		}
	}
	if !b.bodyBuilt && b.bodyComp != nil && !b.bodyComp.disposed {
		b.bodyComp.markDirty()
		b.bodyComp.enqueue()
	}
	for _, src := range srcs {
		src.requestRefreshUI()
	}
	b.scheduleCtl()
	flush()
}

func (b *boundaryState) applyVisibility() {
	if b.disposed || b.host == nil {
		return
	}
	if b.kind == boundaryLoading {
		if len(b.suspended) > 0 || !b.bodyBuilt {
			b.setVisible(2, b.fbNodes)
		} else {
			b.setVisible(1, b.bodyNodes)
		}
		return
	}

	// Errored boundary: evaluate in-flight async retry sources.
	if b.retrying {
		anyPending := false
		var firstErr error
		for _, src := range b.retrySources {
			src.trackStatusSource()
			if src.isPendingSource() {
				anyPending = true
			}
			if e := src.errSource(); e != nil && firstErr == nil {
				firstErr = e
			}
		}
		if !anyPending {
			b.retrying = false
			b.retrySources = nil
			if firstErr != nil {
				b.holdError = true
				if b.lastErr == nil || b.lastErr.Error() != firstErr.Error() {
					b.lastErr = firstErr
					b.fbDirty = true
				}
			} else {
				b.holdError = false
				clear(b.failed)
				clear(b.failSrc)
			}
		}
	}
	if len(b.failed) == 0 && !b.retrying && b.bodyBuilt {
		b.holdError = false
	}
	showFB := b.holdError || b.retrying || len(b.failed) > 0
	if showFB && b.lastErr != nil {
		if b.fbNodes == nil || b.fbDirty || b.shownMode != 2 {
			b.rebuildErroredFallback()
		}
		b.setVisible(2, b.fbNodes)
		return
	}
	if b.bodyBuilt {
		b.disposeFallback()
		b.setVisible(1, b.bodyNodes)
		return
	}
	// Initial pending inside Errored without a Loading parent: nothing committed
	// yet; render empty rather than calling user fallback with a nil error.
	b.setVisible(3, nil)
}

func newBoundaryShell(kind boundaryKind, outerBoundary *boundaryState) (*boundaryState, *Node) {
	n := newElement(kindDynamic)
	n.dir = Vertical
	b := &boundaryState{
		kind:      kind,
		parent:    outerBoundary,
		host:      n,
		shownMode: -1,
	}
	b.owner = newOwner(n.owner)
	b.owner.beforeDispose = func() {
		b.disposed = true
		clear(b.suspended)
		clear(b.failed)
		clear(b.failSrc)
		clear(b.failedAsync)
		b.suspended, b.failed, b.failSrc, b.failedAsync = nil, nil, nil, nil
	}
	return b, n
}

// Loading shows fallback during initial asynchronous loading (before any value
// for the current key has committed) and mounts body once all Async reads inside
// the boundary resolve. Revalidations on the same key (Async.Refresh) retain the
// body content (stale-while-revalidate). Ordinary user panics are NOT swallowed:
// without an outer Errored boundary they propagate to the caller. Both Loading
// and Errored are layout-transparent dynamic containers.
func Loading(fallback func(), body func()) *Node {
	b, n := newBoundaryShell(boundaryLoading, curBoundary)
	b.loadingFB = fallback
	b.bodyBuilder = body

	// Build body once (retried on Async status changes until it succeeds).
	b.bodyComp = newBoundaryComputation(b.owner, b, func() {
		if b.bodyBuilt || b.disposed {
			return
		}
		bodyOwner := newOwner(b.owner)
		built := stageOnNode(n, bodyOwner, b, b.bodyBuilder)
		// Commit body owner only after stageOnNode returns (build succeeded).
		oldBodyOwner := b.bodyOwner
		b.bodyOwner = bodyOwner
		b.bodyNodes = built
		b.bodyBuilt = true
		if oldBodyOwner != nil {
			oldBodyOwner.dispose()
		}
		b.scheduleCtl()
	})

	// Build static fallback once; its computations belong to the outer boundary
	// (or none), never to this Loading boundary.
	fbOwner := newOwner(b.owner)
	b.fbNodes = stageOnNode(n, fbOwner, b.parent, func() {
		b.loadingFB()
	})
	b.fbOwner = fbOwner

	// Controller effect: belongs to outer boundary so it never self-suspends.
	b.ctl = newBoundaryEffect(b.owner, b.parent, func() { b.applyVisibility() })
	// Ensure initial n.children reflect initial visibility immediately.
	b.applyVisibility()
	return n
}

// Errored catches Async error sentinels and ordinary user panics raised inside
// body (during body construction and in descendant computations, including
// later signal flushes) and renders fallback(err, reset) lazily when an error
// occurs. reset clears recorded errors, retries failed computations, and starts
// same-key Refresh on failed Async sources, keeping the error fallback visible
// while a retried Async source is still pending and switching back once it
// succeeds. Ordinary panics with no enclosing Errored propagate unchanged.
func Errored(fallback func(err error, reset func()), body func()) *Node {
	b, n := newBoundaryShell(boundaryError, curBoundary)
	b.renderFallback = fallback
	b.bodyBuilder = body

	b.bodyComp = newBoundaryComputation(b.owner, b, func() {
		if b.bodyBuilt || b.disposed {
			return
		}
		bodyOwner := newOwner(b.owner)
		built := stageOnNode(n, bodyOwner, b, b.bodyBuilder)
		oldBodyOwner := b.bodyOwner
		b.bodyOwner = bodyOwner
		b.bodyNodes = built
		b.bodyBuilt = true
		if oldBodyOwner != nil {
			oldBodyOwner.dispose()
		}
		b.scheduleCtl()
	})

	b.ctl = newBoundaryEffect(b.owner, b.parent, func() { b.applyVisibility() })
	b.applyVisibility()
	return n
}
