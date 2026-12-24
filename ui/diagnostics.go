package ui

// Diagnostics is a read-only snapshot of live reactive and mounted UI resources
// owned by an Engine. Intended for leak-baseline assertions in tests and
// diagnostics (not for per-frame rendering logic).
type Diagnostics struct {
	// Owners counts non-disposed owner scopes reachable from the engine root owner.
	Owners int
	// Computations counts non-disposed owner scopes carrying a reactive unlink hook
	// (reactive computations such as Effect/Memo bindings and scope hooks).
	Computations int
	// Cleanups counts registered OnCleanup callbacks still attached to live owners.
	Cleanups int
	// MountedNodes counts currently attached Node elements under the engine root.
	MountedNodes int
	// ActiveTransitions counts in-flight paint-only transition channels.
	ActiveTransitions int
}

// Diagnostics returns a read-only count snapshot of live owners, reactive hooks,
// cleanup callbacks, mounted nodes and active transitions. Call on the UI thread.
func (e *Engine) Diagnostics() Diagnostics {
	var d Diagnostics
	if e == nil {
		return d
	}
	seen := make(map[*owner]bool)
	var walkOwner func(o *owner)
	walkOwner = func(o *owner) {
		if o == nil || o.disposed || seen[o] {
			return
		}
		seen[o] = true
		d.Owners++
		if o.beforeDispose != nil {
			d.Computations++
		}
		d.Cleanups += len(o.cleanups)
		for _, ch := range o.children {
			walkOwner(ch)
		}
	}
	walkOwner(e.owner)
	if e.root != nil {
		walkOwner(e.root.owner)
	}

	var walkNodes func(n *Node)
	walkNodes = func(n *Node) {
		if n == nil {
			return
		}
		d.MountedNodes++
		for _, ch := range n.children {
			walkNodes(ch)
		}
	}
	walkNodes(e.root)
	d.ActiveTransitions = e.ActiveTransitionCount()
	return d
}
