package ui

import "runtime"

// contextState bundles the implicit build/reactive/boundary globals so every
// entry point saves and restores them atomically as one unit. The underlying
// package variables remain the single source of truth.
type contextState struct {
	builder  *builder
	owner    *owner
	engine   *Engine
	boundary *boundaryState
}

var (
	curEngine   *Engine
	curBoundary *boundaryState
)

func captureContext() contextState {
	return contextState{builder: curBuilder, owner: currentOwner, engine: curEngine, boundary: curBoundary}
}

func (s contextState) restore() {
	curBuilder = s.builder
	currentOwner = s.owner
	curEngine = s.engine
	curBoundary = s.boundary
}

// currentEngineContext resolves the window Engine of the active view builder,
// event entry point or computation owner.
func currentEngineContext() *Engine {
	if curEngine != nil {
		return curEngine
	}
	if curBuilder != nil && curBuilder.engine != nil {
		return curBuilder.engine
	}
	if currentOwner != nil && currentOwner.engine != nil {
		return currentOwner.engine
	}
	return nil
}

func (e *Engine) enterEngineContext() contextState {
	prev := captureContext()
	curEngine = e
	return prev
}

// Context is a window-scoped handle captured inside a view, Effect/Memo run or
// Engine event callback. Post delivers to that window's queue and Cleanup binds
// to its owner scope (the window root owner when invoked inside an event
// callback without an active owner).
type Context struct {
	engine *Engine
	owner  *owner
}

// CurrentContext returns the active window context, or nil outside a view
// build, computation run or Engine event callback.
func CurrentContext() *Context {
	eng := currentEngineContext()
	if eng == nil && currentOwner == nil {
		return nil
	}
	o := currentOwner
	if o == nil && eng != nil {
		o = eng.root.owner
	}
	return &Context{engine: eng, owner: o}
}

// Engine returns the window engine owning this context (nil when bound only to
// an unaffiliated reactive owner).
func (c *Context) Engine() *Engine {
	if c == nil {
		return nil
	}
	return c.engine
}

// Post schedules fn on this context's window queue (or the process-level Post
// queue when no window engine is attached). It never runs fn inline and returns
// false when fn is nil or the owning engine is closed.
func (c *Context) Post(fn func()) bool {
	if c == nil || fn == nil {
		return false
	}
	if c.engine != nil {
		return c.engine.Post(fn)
	}
	return Post(fn)
}

// Cleanup registers fn on the current active owner, or on the context's
// captured owner when called inside an event callback without an active owner.
// It follows OnCleanup disposal semantics (LIFO, idempotent via owner).
func (c *Context) Cleanup(fn func()) {
	if fn == nil {
		return
	}
	if currentOwner != nil {
		OnCleanup(fn)
		return
	}
	if c == nil || c.owner == nil {
		panic("ui: Context.Cleanup called without a context owner")
	}
	registerOwnerCleanup(c.owner, fn)
}

// currentGID reads the calling goroutine's numeric id from runtime.Stack's
// first line. Pure Go, no cgo; only called on one-time view/dynamic build paths.
func currentGID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	const prefix = "goroutine "
	if n <= len(prefix) {
		return 0
	}
	var id uint64
	for i := len(prefix); i < n && buf[i] >= '0' && buf[i] <= '9'; i++ {
		id = id*10 + uint64(buf[i]-'0')
	}
	return id
}

// checkBuildGID pins an engine's view construction to the goroutine that first
// built it and rejects cross-goroutine dynamic reconstruction.
func checkBuildGID(e *Engine) {
	if e == nil {
		return
	}
	id := currentGID()
	if e.buildGID == 0 {
		e.buildGID = id
		return
	}
	if e.buildGID != id {
		panic("ui: cross-goroutine view construction is not allowed; use Context.Post or Engine.Post")
	}
}
