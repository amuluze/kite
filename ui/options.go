package ui

import "fmt"

// applyOptionsInput wires static or reactive options into SetOptions for Tabs
// and Select. Reactive []string sources are observed with an Effect (slices are
// not comparable so Bind's value equality cannot be used) and push each new
// slice through the unified SetOptions path.
func applyOptionsInput(n *Node, options any) {
	switch x := options.(type) {
	case nil:
		n.SetOptions(nil)
	case []string:
		n.SetOptions(x)
	case *Signal[[]string]:
		NewEffect(func() {
			opts := x.Get()
			untracked(func() { n.SetOptions(opts) })
		})
	case *Memo[[]string]:
		NewEffect(func() {
			opts := x.Get()
			untracked(func() { n.SetOptions(opts) })
		})
	case func() []string:
		NewEffect(func() {
			opts := x()
			untracked(func() { n.SetOptions(opts) })
		})
	default:
		panic(fmt.Sprintf("ui: options: unsupported value type %T (want []string, *Signal[[]string], *Memo[[]string], or func() []string)", options))
	}
}

// SetOptions replaces the option labels of a Tabs or Select node (copied from
// options) and re-syncs selectedIndex from the bound selected signal (or clamps
// the current index when unbound). An unmatched selected signal still falls back
// to index 0 display without rewriting the signal. Nil or empty options clear
// selection to -1. It is the shared update entry for reactive options sources.
func (n *Node) SetOptions(options []string) *Node {
	if n == nil || (n.kind != kindTabs && n.kind != kindSelect) {
		return n
	}
	n.options = append([]string(nil), options...)
	switch {
	case len(n.options) == 0:
		n.selectedIndex = -1
	case n.value != nil:
		n.selectedIndex = optionIndexForLabel(n.options, n.value.Peek())
	default:
		if n.selectedIndex < 0 {
			n.selectedIndex = 0
		} else if n.selectedIndex >= len(n.options) {
			n.selectedIndex = len(n.options) - 1
		}
	}
	if n.kind == kindTabs {
		n.tabCloseDownIdx = -1
		if n.engine != nil {
			n.tabsReveal = n.selectedIndex
			n.tabsRevealSet = true
		}
	}
	if n.engine != nil {
		n.engine.layoutNodeChanged(n, true)
		n.engine.invalidateNow()
	} else {
		n.paintChanged()
	}
	return n
}
