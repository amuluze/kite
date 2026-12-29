package data

import (
	"fmt"
	"slices"

	"github.com/amuluze/kite/ui"
)

// ReorderItem describes one entry rendered by ReorderList or
// ReorderGrid. ID is the stable identity stored in the order signal; Label is
// the visible text and accessibility label (an empty Label falls back to ID).
type ReorderItem struct {
	ID    string
	Label string
}

func validateReorderItems(items []ReorderItem) {
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if item.ID == "" {
			panic("data: ReorderItem ID must not be empty")
		}
		if _, dup := seen[item.ID]; dup {
			panic(fmt.Sprintf("data: duplicate ReorderItem ID %q", item.ID))
		}
		seen[item.ID] = struct{}{}
	}
}

func reorderItemLabel(item ReorderItem) string {
	if item.Label != "" {
		return item.Label
	}
	return item.ID
}

func itemByIDMap(items []ReorderItem) map[string]ReorderItem {
	out := make(map[string]ReorderItem, len(items))
	for _, item := range items {
		out[item.ID] = item
	}
	return out
}

// sanitizeOrder filters unknown and duplicate IDs from order and appends any
// catalog items missing from it, so the rendered list always shows every item
// exactly once in a deterministic order.
func sanitizeOrder(order []string, items []ReorderItem) []string {
	known := make(map[string]struct{}, len(items))
	for _, item := range items {
		known[item.ID] = struct{}{}
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, id := range order {
		if _, ok := known[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, item := range items {
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		out = append(out, item.ID)
	}
	return out
}

// moveReorderID removes the ID at from and inserts it at to, returning a copy.
func moveReorderID(ids []string, from, to int) ([]string, bool) {
	if from < 0 || from >= len(ids) || to < 0 || to >= len(ids) || from == to {
		return nil, false
	}
	next := append([]string(nil), ids...)
	id := next[from]
	if from < to {
		copy(next[from:to], next[from+1:to+1])
	} else {
		copy(next[to+1:from+1], next[to:from])
	}
	next[to] = id
	return next, true
}

// swapReorderIDs exchanges the entries at i and j, returning a copy.
func swapReorderIDs(ids []string, i, j int) ([]string, bool) {
	if i < 0 || i >= len(ids) || j < 0 || j >= len(ids) || i == j {
		return nil, false
	}
	next := append([]string(nil), ids...)
	next[i], next[j] = next[j], next[i]
	return next, true
}

func positionValue(display *ui.Memo[[]string], id string) *ui.Memo[string] {
	return ui.NewMemo(func() string {
		ids := display.Get()
		idx := slices.Index(ids, id)
		if idx < 0 {
			return ""
		}
		return fmt.Sprintf("%d of %d", idx+1, len(ids))
	})
}

type reorderBinding struct {
	order     *ui.Signal[[]string]
	display   *ui.Memo[[]string]
	onReorder func([]string)
}

func newReorderBinding(items []ReorderItem, order *ui.Signal[[]string], onReorder func([]string)) *reorderBinding {
	if order == nil {
		initial := make([]string, len(items))
		for i, item := range items {
			initial[i] = item.ID
		}
		order = ui.NewSignalFunc(initial, slices.Equal)
	}
	return &reorderBinding{
		order:     order,
		display:   ui.NewMemoFunc(func() []string { return sanitizeOrder(order.Get(), items) }, slices.Equal),
		onReorder: onReorder,
	}
}

func (b *reorderBinding) current() []string {
	if b == nil || b.display == nil {
		return nil
	}
	return b.display.Peek()
}

func (b *reorderBinding) commit(next []string) bool {
	if b == nil || b.order == nil {
		return false
	}
	clean := append([]string(nil), next...)
	if slices.Equal(b.current(), clean) {
		return false
	}
	b.order.Set(clean)
	if b.onReorder != nil {
		b.onReorder(append([]string(nil), clean...))
	}
	return true
}

func applyDisabledOption(root *ui.Node, v any) {
	if root == nil || v == nil {
		return
	}
	switch x := v.(type) {
	case bool:
		root.Style(ui.Disabled(x))
	case func() bool:
		root.Style(ui.Disabled(x))
	case ui.Condition:
		root.Style(ui.Disabled(x))
	case *ui.Signal[bool]:
		root.Style(ui.Disabled(x))
	case *ui.Memo[bool]:
		root.Style(ui.Disabled(x))
	default:
		panic(fmt.Sprintf("data: unsupported Disabled value %T", v))
	}
}
