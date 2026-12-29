package navigation

import "github.com/amuluze/kite/ui"

// TreeNavigationNode is one hierarchical entry in a TreeNavigation.
//
// TreeNavigationNode is part of the opt-in navigation component
// package and may change before it reaches the stable API baseline.
type TreeNavigationNode struct {
	// ID is the stable node identifier written to the selected signal.
	ID string
	// Label is the visible node text.
	Label string
	// Children are expanded beneath this node.
	Children []TreeNavigationNode
}

// TreeNavigationOptions configures a TreeNavigation.
//
// TreeNavigationOptions is part of the opt-in navigation
// component package and may change before it reaches the stable API baseline.
type TreeNavigationOptions struct {
	// Label is the accessible name of the tree.
	Label string
	// Disabled disables selection and keyboard interaction.
	Disabled bool
	// Height fixes the scroll viewport height in points (<= 0 defaults to a
	// bounded row-based height).
	Height float64
	// Key optionally assigns a stable lookup key to the tree.
	Key string
	// OnSelect runs after the selected key changes.
	OnSelect func(string)
}

// TreeNavigation renders a hierarchical navigation tree backed by the core Tree
// component, so disclosure expansion, keyboard navigation, typeahead and
// accessibility rows stay consistent with the core control. Nodes start
// collapsed; selected binds the selected node key.
//
// TreeNavigation composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func TreeNavigation(roots []TreeNavigationNode, selected *ui.Signal[string], opts TreeNavigationOptions) *ui.Node {
	m := metrics()
	sig := selected
	if sig == nil {
		sig = ui.NewSignal("")
	}
	nodes := append([]TreeNavigationNode(nil), roots...)
	count := 0
	var lazyCount func([]TreeNavigationNode)
	lazyCount = func(list []TreeNavigationNode) {
		for _, n := range list {
			count++
			lazyCount(n.Children)
		}
	}
	lazyCount(nodes)
	height := opts.Height
	if height <= 0 {
		height = float64(max(1, min(count, 8))) * m.RowHeight
	}
	tree := ui.Tree(nodes,
		func(node TreeNavigationNode) []TreeNavigationNode { return node.Children },
		func(node TreeNavigationNode) string { return node.ID },
		func(node TreeNavigationNode) string { return node.Label },
		sig,
	).
		Key(opts.Key).
		AccessibilityLabel(defaultLabel(opts.Label, "Tree navigation")).
		Disabled(opts.Disabled).
		Height(height).
		Typeahead(true)
	ui.Watch(sig.Get, func(_ string, prev string) {
		if prev != "" || sig.Peek() != "" {
			if opts.OnSelect != nil {
				opts.OnSelect(sig.Peek())
			}
		}
	})
	return tree
}
