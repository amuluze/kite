package ui

// dynamicRunner stages branch builds on a kindDynamic node. New nodes are built
// after existing children; they replace the old branch only when the build
// completes without panic. On failure the partial new nodes and their owner are
// removed and the previous branch and its owner stay mounted.
type dynamicRunner struct {
	n     *Node
	kind  string
	owner *owner
	nodes []*Node
}

func (r *dynamicRunner) run(build func()) {
	n := r.n
	checkBuildGID(n.engine)
	childOwner := newOwner(n.owner)
	prevCtx := captureContext()
	start := len(n.children)
	completed := false
	currentOwner = childOwner
	curEngine = n.engine
	curBuilder = &builder{engine: n.engine, parent: n, owner: childOwner, prev: prevCtx.builder}
	defer func() {
		prevCtx.restore()
		if completed {
			return
		}
		for _, c := range n.children[start:] {
			markDetached(c)
		}
		n.children = n.children[:start]
		childOwner.dispose()
	}()
	build()
	completed = true
	newNodes := append([]*Node(nil), n.children[start:]...)
	wasBuilt := r.owner != nil
	oldNodes, oldOwner := r.nodes, r.owner
	r.nodes = newNodes
	if n.engine != nil && n.engine.remakeCapture {
		kind := r.kind
		if kind == "" {
			kind = "Dynamic"
		}
		n.engine.remakes = append(n.engine.remakes, remakeRecord{kind: kind, initial: !wasBuilt, nodes: len(newNodes)})
	}
	r.owner = childOwner
	n.children = newNodes
	for _, c := range oldNodes {
		markDetached(c)
	}
	if oldOwner != nil {
		oldOwner.dispose()
	}
	if n.engine != nil {
		n.engine.dropDetached()
		n.engine.layoutNodeChanged(n, true)
	}
}

// Dynamic re-runs fn and replaces its built children when reactive values read
// directly in fn's own frame change. Signals read inside child widgets' Bind
// or Effect bindings belong to those child computations and do not rebuild the
// Dynamic subtree. Dynamic is layout-transparent and preserves the previous
// branch if fn panics during a rebuild.
func Dynamic(fn func()) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	r := &dynamicRunner{n: n, kind: "Dynamic"}
	NewEffect(func() { r.run(fn) })
	return n
}

// DynamicOn rebuilds fn(key) inside a transparent dynamic container only when
// key() changes (by ==). Key is tracked reactively; fn runs untracked relative
// to outer changes and receives the current key. On build panic the previous
// branch is kept intact and the panic propagates.
func DynamicOn[K comparable](key func() K, fn func(K)) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	r := &dynamicRunner{n: n, kind: "DynamicOn"}
	var lastKey K
	hasKey := false
	NewEffect(func() {
		k := key()
		if hasKey && k == lastKey {
			return
		}
		r.run(func() { fn(k) })
		lastKey = k
		hasKey = true
	})
	return n
}

// DynamicOnFunc is DynamicOn for non-comparable key types using the supplied
// equality function (a nil equal rebuilds on every effect run).
func DynamicOnFunc[K any](key func() K, equal func(a, b K) bool, fn func(K)) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	r := &dynamicRunner{n: n, kind: "DynamicOn"}
	var lastKey K
	hasKey := false
	NewEffect(func() {
		k := key()
		if hasKey && equal != nil && equal(lastKey, k) {
			return
		}
		r.run(func() { fn(k) })
		lastKey = k
		hasKey = true
	})
	return n
}
