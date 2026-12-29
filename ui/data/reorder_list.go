package data

import (
	"math"
	"slices"

	"github.com/amuluze/kite/ui"
)

const (
	reorderListDefaultRowHeight = 30.0
	reorderListItemKeyPrefix    = "data:reorder-list:item:"
)

// ReorderListOptions configures a ReorderList.
type ReorderListOptions struct {
	// RowHeight is the height of each row in points. Values <= 0 default to
	// DefaultTheme.Metrics.RowHeight.
	RowHeight float64
	// Disabled disables pointer and keyboard reordering, excludes items from
	// the Tab chain and marks them disabled in the accessibility tree. It
	// accepts a bool, func() bool, ui.Condition, *ui.Signal[bool] or *ui.Memo[bool].
	Disabled any
	// OnReorder is called with a copy of the new ID order after each pointer or
	// keyboard reorder.
	OnReorder func(order []string)
	// Label overrides the accessibility label of the list group. An empty label
	// uses "Reorder list".
	Label string
}

// ReorderList renders a vertical list whose entries can be
// reordered by dragging with pointer capture or by moving the focused item
// with the keyboard: Up/Left moves it earlier and Down/Right moves it later.
// The order signal stores item IDs and updates on every reorder; a nil order
// signal lets the control keep an internal order while still reporting changes
// through OnReorder. External writes to order update the rendered order
// immediately. Unknown or duplicate IDs in order are ignored and missing
// catalog items are appended in Items order, so every item is shown once.
//
// ReorderList panics if any ReorderItem has an empty or duplicate ID.
func ReorderList(items []ReorderItem, order *ui.Signal[[]string], opts ...ReorderListOptions) *ui.Node {
	validateReorderItems(items)
	opt := ReorderListOptions{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	m := ui.DefaultTheme.Metrics
	rowH := opt.RowHeight
	if rowH <= 0 {
		rowH = m.RowHeight
	}
	if rowH <= 0 {
		rowH = reorderListDefaultRowHeight
	}
	gap := m.SpaceXS
	if gap < 0 {
		gap = 0
	}
	padX := m.SpaceSM
	if padX < 0 {
		padX = 0
	}
	radius := m.RadiusSmall
	label := opt.Label
	if label == "" {
		label = "Reorder list"
	}

	binding := newReorderBinding(items, order, opt.OnReorder)
	byID := itemByIDMap(items)
	pressed := ui.Pressed()
	var dragID string

	root := ui.Column().
		Gap(gap).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label)
	applyDisabledOption(root, opt.Disabled)
	rootNode := root

	moveBy := func(id string, delta int) bool {
		ids := binding.current()
		from := slices.Index(ids, id)
		if from < 0 {
			return false
		}
		to := from + delta
		if to < 0 || to >= len(ids) {
			return false
		}
		next, ok := swapReorderIDs(ids, from, to)
		if !ok {
			return false
		}
		return binding.commit(next)
	}

	moveToPointer := func(id string, y float64) {
		b := rootNode.Bounds()
		ids := binding.current()
		n := len(ids)
		if n <= 1 || b.H <= 0 {
			return
		}
		from := slices.Index(ids, id)
		if from < 0 {
			return
		}
		rowStep := rowH + gap
		if rowStep <= 0 {
			return
		}
		slot := int(math.Floor((y - b.Y) / rowStep))
		if slot < 0 {
			slot = 0
		}
		if slot >= n {
			slot = n - 1
		}
		if slot == from {
			return
		}
		next, ok := moveReorderID(ids, from, slot)
		if ok {
			binding.commit(next)
		}
	}

	root.Children(func() {
		ui.Each(binding.display, func(id string) string { return id }, func(id string) {
			item, ok := byID[id]
			if !ok {
				return
			}
			itemLabel := reorderItemLabel(item)
			var row *ui.Node
			row = ui.Row().
				Key(reorderListItemKey(id)).
				FillWidth().
				Height(rowH).
				Align(ui.AlignCenter).
				PadXY(padX, 0).
				Focusable().
				Role(ui.AXRoleRow).
				AccessibilityLabel(itemLabel).
				AccessibilityValue(positionValue(binding.display, id)).
				AccessibilityHint("Use Up and Down arrows to move").
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Up", "Left":
						moveBy(id, -1)
						return true
					case "Down", "Right":
						moveBy(id, 1)
						return true
					}
					return false
				}).
				OnPointerDown(func(ev ui.PointerEvent) bool {
					dragID = id
					row.RequestFocus()
					return true
				}).
				OnPointerMove(func(ev ui.PointerEvent) bool {
					if dragID != id || !pressed(row) {
						return false
					}
					moveToPointer(id, ev.Y)
					return true
				}).
				OnPointerUp(func(ev ui.PointerEvent) bool {
					if dragID != id {
						return false
					}
					dragID = ""
					return true
				}).
				BaseStyle(
					ui.Background(ui.ThemeSurface),
					ui.BorderWidth(1),
					ui.BorderColor(ui.ThemeBorder),
					ui.Radius(radius),
				).
				Style(
					ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
					ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
					ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
				)
			row.Children(func() {
				ui.Text(itemLabel).
					Foreground(ui.ThemeText).
					MaxLines(1)
			})
		})
	})
	return root
}

func reorderListItemKey(id string) string {
	return reorderListItemKeyPrefix + id
}
