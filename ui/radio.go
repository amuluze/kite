package ui

import "fmt"

type radioGroupController struct {
	sel       *Signal[string]
	opts      []string
	rows      []*Node
	rowsOwner *owner
	built     bool
}

func equalStrings(a, b []string) bool {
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

func (st *radioGroupController) rovingIndexFor(val string) int {
	for i, opt := range st.opts {
		if opt == val {
			return i
		}
	}
	return 0
}

func (st *radioGroupController) syncFlags(val string) {
	roving := st.rovingIndexFor(val)
	for i, r := range st.rows {
		if r == nil {
			continue
		}
		r.checkedFlag = i < len(st.opts) && st.opts[i] == val
		r.ensureInter().focusableSet = true
		r.inter.focusable = i == roving
		r.paintChanged()
	}
}

func (st *radioGroupController) disposeRows() {
	if st.rowsOwner != nil {
		st.rowsOwner.dispose()
		st.rowsOwner = nil
	}
	st.rows = nil
}

func (st *radioGroupController) rebuild(n *Node, opts []string) {
	if st.built && equalStrings(st.opts, opts) {
		return
	}
	st.built = true
	st.opts = append([]string(nil), opts...)

	if n.engine != nil {
		for _, r := range st.rows {
			markDetached(r)
		}
		for _, r := range st.rows {
			n.children = removeChildNode(n.children, r)
		}
	}
	st.disposeRows()
	st.rows = make([]*Node, 0, len(st.opts))

	if len(st.opts) > 0 {
		th := n.resolvedTheme()
		childOwner := newOwner(n.owner)
		st.rowsOwner = childOwner
		prevCtx := captureContext()
		currentOwner = childOwner
		curEngine = n.engine
		curBuilder = &builder{engine: n.engine, parent: n, owner: childOwner, prev: prevCtx.builder}
		for _, label := range st.opts {
			r := newElement(kindRadio)
			r.text = label
			r.st.FontSize = th.Metrics.FontSizeBody
			r.st.Foreground = th.Text
			lab := label
			row := r
			r.ensureInter().focusableSet = true
			r.ensureInter().focusable = false
			r.inter.radioActivate = func() {
				st.activate(n, lab, row)
			}
			r.inter.radioKey = func(ev KeyEvent) bool {
				return st.key(n, row, ev)
			}
			NewEffect(func() {
				v := st.sel.Get()
				r.checkedFlag = v == lab
				r.paintChanged()
			})
			st.rows = append(st.rows, r)
		}
		prevCtx.restore()
	}
	st.syncFlags(st.sel.Peek())
	if n.engine != nil {
		n.engine.dropDetached()
		n.engine.markNodeLayout(n, true)
		n.engine.invalidateNow()
	}
}

func (st *radioGroupController) activate(n *Node, label string, row *Node) {
	if n.effectiveDisabled() || row.effectiveDisabled() {
		return
	}
	Batch(func() {
		st.sel.Set(label)
	})
	st.syncFlags(label)
}

func (st *radioGroupController) key(n *Node, row *Node, ev KeyEvent) bool {
	if len(st.opts) == 0 {
		return false
	}
	if n.effectiveDisabled() || row.effectiveDisabled() {
		return true
	}
	pos := -1
	for i, r := range st.rows {
		if r == row {
			pos = i
			break
		}
	}
	if pos < 0 {
		return false
	}
	count := len(st.opts)
	switch ev.Key {
	case "Up", "Left":
		next := ((pos-1)%count + count) % count
		st.selectIndex(n, next)
		return true
	case "Down", "Right":
		next := (pos + 1) % count
		st.selectIndex(n, next)
		return true
	case "Home":
		st.selectIndex(n, 0)
		return true
	case "End":
		st.selectIndex(n, count-1)
		return true
	}
	if ev.Key == " " || (ev.Key == "" && ev.Text == " ") {
		st.selectIndex(n, pos)
		return true
	}
	return false
}

func (st *radioGroupController) selectIndex(n *Node, idx int) {
	if idx < 0 || idx >= len(st.opts) {
		return
	}
	label := st.opts[idx]
	Batch(func() {
		st.sel.Set(label)
	})
	st.syncFlags(label)
	if n.engine != nil && idx < len(st.rows) {
		n.engine.setFocused(st.rows[idx])
	}
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// RadioGroup builds a single-select radio button group from []string, a reactive
// []string signal/memo/closure, bound to selected (or an internal signal when nil).
func RadioGroup(options any, selected *Signal[string]) *Node {
	sel := selected
	if sel == nil {
		sel = NewSignal("")
	}
	n := Column()
	th := n.resolvedTheme()
	n.st.Gap = th.Metrics.SpaceSM
	n.Role(AXRoleRadioGroup)
	st := &radioGroupController{sel: sel}
	n.ensureInter().widgetState = st

	switch x := options.(type) {
	case nil:
		st.rebuild(n, nil)
	case []string:
		st.rebuild(n, append([]string(nil), x...))
	case *Signal[[]string]:
		NewEffect(func() {
			opts := x.Get()
			untracked(func() { st.rebuild(n, opts) })
		})
	case *Memo[[]string]:
		NewEffect(func() {
			opts := x.Get()
			untracked(func() { st.rebuild(n, opts) })
		})
	case func() []string:
		NewEffect(func() {
			opts := x()
			untracked(func() { st.rebuild(n, opts) })
		})
	default:
		panic(fmt.Sprintf("ui: options: unsupported value type %T (want []string, *Signal[[]string], *Memo[[]string], or func() []string)", options))
	}

	// Keep roving tabindex and dot state in sync with external selected writes.
	NewEffect(func() {
		v := sel.Get()
		untracked(func() { st.syncFlags(v) })
	})
	if n.owner != nil {
		registerOwnerCleanup(n.owner, func() { st.disposeRows() })
	}
	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// RadioDirection sets the layout direction of a RadioGroup to Vertical (default)
// or Horizontal. Other directions and non-RadioGroup nodes are ignored.
func (n *Node) RadioDirection(dir Direction) *Node {
	if n == nil || n.inter == nil {
		return n
	}
	st, ok := n.inter.widgetState.(*radioGroupController)
	if !ok || st == nil {
		return n
	}
	switch dir {
	case Vertical, Horizontal:
		if n.dir != dir {
			n.dir = dir
			n.styleChanged()
		}
	}
	return n
}
