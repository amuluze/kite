package ui

// ListValue is what Each and List accept: a slice, or a function, signal or memo
// returning one. T may be any type for List (rows are keyed by K); Each requires
// T comparable so unchanged items can be told apart by ==.
type ListValue[T any] interface {
	[]T | func() []T | *Signal[[]T] | *Memo[[]T]
}

type eachRow[T comparable, K comparable] struct {
	key   K
	item  T
	owner *owner
	nodes []*Node
}

// Each builds one row per item in items and returns the dynamic container.
// Rows are keyed by key: rows whose keys stay are kept in place, rows whose
// item changed under the same key are rebuilt, rows whose keys disappear are
// detached with their bindings disposed, and new keys get new rows. The row
// builder runs inside the current view only for newly built rows; use Children
// or direct widget constructors there. Each is layout-transparent: spliced row
// nodes participate in the nearest non-dynamic parent container's axis and Gap
// (like CSS display: contents). Bounds of the returned node is the union of its
// current rows' bounds; put padding/layout styles on row nodes rather than Each.
func Each[T comparable, K comparable, V ListValue[T]](items V, key func(T) K, row func(T)) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	var rows []*eachRow[T, K]

	buildRow := func(k K, item T) *eachRow[T, K] {
		checkBuildGID(n.engine)
		ro := newOwner(n.owner)
		prevCtx := captureContext()
		start := len(n.children)
		completed := false
		currentOwner = ro
		curEngine = n.engine
		curBuilder = &builder{engine: n.engine, parent: n, owner: ro, prev: prevCtx.builder}
		defer func() {
			prevCtx.restore()
			if completed {
				return
			}
			for _, node := range n.children[start:] {
				markDetached(node)
			}
			n.children = n.children[:start]
			ro.dispose()
		}()
		row(item)
		completed = true
		nodes := append([]*Node(nil), n.children[start:]...)
		return &eachRow[T, K]{key: k, item: item, owner: ro, nodes: nodes}
	}
	disposeRow := func(r *eachRow[T, K]) {
		for _, node := range r.nodes {
			markDetached(node)
		}
		r.owner.dispose()
	}
	sync := func(list []T) {
		start := len(n.children)
		var added []*eachRow[T, K]
		completed := false
		defer func() {
			if completed {
				return
			}
			for _, r := range added {
				for _, node := range r.nodes {
					markDetached(node)
				}
			}
			n.children = n.children[:start]
			for _, r := range added {
				r.owner.dispose()
			}
		}()
		byKey := make(map[K][]*eachRow[T, K], len(rows))
		for _, r := range rows {
			byKey[r.key] = append(byKey[r.key], r)
		}
		next := make([]*eachRow[T, K], 0, len(list))
		kept := make(map[*eachRow[T, K]]bool, len(rows))
		for _, item := range list {
			k := key(item)
			queue := byKey[k]
			if len(queue) > 0 {
				existing := queue[0]
				byKey[k] = queue[1:]
				if existing.item == item {
					kept[existing] = true
					next = append(next, existing)
					continue
				}
			}
			r := buildRow(k, item)
			added = append(added, r)
			next = append(next, r)
		}
		for _, r := range rows {
			if !kept[r] {
				disposeRow(r)
			}
		}
		rows = next
		children := make([]*Node, 0)
		for _, r := range rows {
			children = append(children, r.nodes...)
		}
		n.children = children
		completed = true
		if n.engine != nil {
			n.engine.dropDetached()
			n.engine.layoutNodeChanged(n, true)
		}
	}

	switch x := any(items).(type) {
	case []T:
		sync(x)
	case func() []T:
		NewEffect(func() { sync(x()) })
	case *Signal[[]T]:
		NewEffect(func() { sync(x.Get()) })
	case *Memo[[]T]:
		NewEffect(func() { sync(x.Get()) })
	}
	return n
}
