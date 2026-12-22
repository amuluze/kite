package ui

// ListValue is what Each accepts: a slice, or a function, signal or memo
// returning one. T must be comparable so unchanged items can be told apart
// by ==.
type ListValue[T comparable] interface {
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
// or direct widget constructors there. The container lays rows out vertically.
func Each[T comparable, K comparable, V ListValue[T]](items V, key func(T) K, row func(T)) *Node {
	n := newElement(kindDynamic)
	n.dir = Vertical
	var rows []*eachRow[T, K]

	buildRow := func(k K, item T) *eachRow[T, K] {
		ro := newOwner(n.owner)
		prevOwner, prevBuilder := currentOwner, curBuilder
		start := len(n.children)
		currentOwner = ro
		curBuilder = &builder{engine: n.engine, parent: n, owner: ro, prev: prevBuilder}
		row(item)
		curBuilder = prevBuilder
		currentOwner = prevOwner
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
			next = append(next, buildRow(k, item))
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
		if n.engine != nil {
			n.engine.dropDetached()
			n.engine.contentChanged()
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
