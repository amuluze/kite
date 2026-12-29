package data

import (
	"math"
	"slices"

	"github.com/amuluze/kite/ui"
)

const (
	reorderGridDefaultColumns   = 3
	reorderGridDefaultCellWBase = 4.0
	reorderGridDefaultCellHBase = 2.0
	reorderGridItemKeyPrefix    = "data:reorder-grid:item:"
)

// ReorderGridOptions configures a ReorderGrid.
type ReorderGridOptions struct {
	// Columns is the number of grid columns. Values <= 0 default to 3; negative
	// values panic.
	Columns int
	// CellWidth is the preferred width of each cell in points, used to size the
	// default grid width. Values <= 0 default to four times
	// DefaultTheme.Metrics.ControlHeight.
	CellWidth float64
	// CellHeight is the height of each cell in points. Values <= 0 default to
	// twice DefaultTheme.Metrics.RowHeight.
	CellHeight float64
	// Disabled disables pointer and keyboard reordering, excludes items from
	// the Tab chain and marks them disabled in the accessibility tree. It
	// accepts a bool, func() bool, ui.Condition, *ui.Signal[bool] or *ui.Memo[bool].
	Disabled any
	// OnReorder is called with a copy of the new ID order after each pointer or
	// keyboard reorder.
	OnReorder func(order []string)
	// Label overrides the accessibility label of the grid group. An empty label
	// uses "Reorder grid".
	Label string
}

// ReorderGrid renders a fixed-column grid whose entries can be
// reordered by dragging with pointer capture or by moving the focused cell with
// the keyboard: Left/Right/Up/Down swaps it with the adjacent cell in that
// direction, staying within row and grid bounds. The order signal stores item
// IDs and updates on every reorder; a nil order signal lets the control keep
// an internal order while still reporting changes through OnReorder. External
// writes to order update the rendered order immediately. Unknown or duplicate
// IDs in order are ignored and missing catalog items are appended in Items
// order, so every item is shown once.
//
// ReorderGrid panics if any ReorderItem has an empty or duplicate ID, or if
// Columns is negative.
func ReorderGrid(items []ReorderItem, order *ui.Signal[[]string], opts ...ReorderGridOptions) *ui.Node {
	validateReorderItems(items)
	opt := ReorderGridOptions{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	if opt.Columns < 0 {
		panic("data: ReorderGrid Columns must not be negative")
	}
	cols := opt.Columns
	if cols <= 0 {
		cols = reorderGridDefaultColumns
	}
	m := ui.DefaultTheme.Metrics
	baseW := m.ControlHeight
	if baseW <= 0 {
		baseW = columnResizeDefaultRowHeight
	}
	baseH := m.RowHeight
	if baseH <= 0 {
		baseH = reorderListDefaultRowHeight
	}
	cellW := opt.CellWidth
	if cellW <= 0 {
		cellW = baseW * reorderGridDefaultCellWBase
	}
	cellH := opt.CellHeight
	if cellH <= 0 {
		cellH = baseH * reorderGridDefaultCellHBase
	}
	gap := m.SpaceXS
	if gap < 0 {
		gap = 0
	}
	padX := m.SpaceXS
	if padX < 0 {
		padX = 0
	}
	radius := m.RadiusControl
	label := opt.Label
	if label == "" {
		label = "Reorder grid"
	}

	binding := newReorderBinding(items, order, opt.OnReorder)
	byID := itemByIDMap(items)
	pressed := ui.Pressed()
	var dragID string

	defaultWidth := float64(cols)*cellW + float64(cols-1)*gap
	root := ui.Grid(cols).
		Gap(gap).
		Width(defaultWidth).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label)
	applyDisabledOption(root, opt.Disabled)
	rootNode := root

	swapWith := func(id string, target int) bool {
		ids := binding.current()
		from := slices.Index(ids, id)
		if from < 0 || target < 0 || target >= len(ids) || from == target {
			return false
		}
		next, ok := swapReorderIDs(ids, from, target)
		if !ok {
			return false
		}
		return binding.commit(next)
	}

	moveCell := func(id string, dRow, dCol int) bool {
		ids := binding.current()
		n := len(ids)
		from := slices.Index(ids, id)
		if from < 0 {
			return false
		}
		row := from / cols
		col := from % cols
		nextCol := col + dCol
		nextRow := row + dRow
		if nextCol < 0 || nextCol >= cols || nextRow < 0 {
			return false
		}
		target := nextRow*cols + nextCol
		if target < 0 || target >= n {
			return false
		}
		return swapWith(id, target)
	}

	moveToPointer := func(id string, x, y float64) {
		b := rootNode.Bounds()
		ids := binding.current()
		n := len(ids)
		if n <= 1 || b.W <= 0 || b.H <= 0 {
			return
		}
		colW := (b.W - gap*float64(cols-1)) / float64(cols)
		if colW <= 0 {
			return
		}
		from := slices.Index(ids, id)
		if from < 0 {
			return
		}
		col := int(math.Floor((x - b.X) / (colW + gap)))
		if col < 0 {
			col = 0
		}
		if col >= cols {
			col = cols - 1
		}
		row := int(math.Floor((y - b.Y) / (cellH + gap)))
		if row < 0 {
			row = 0
		}
		target := row*cols + col
		if target >= n {
			target = n - 1
		}
		if target < 0 || target == from {
			return
		}
		next, ok := moveReorderID(ids, from, target)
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
			var cell *ui.Node
			cell = ui.Column().
				Key(reorderGridItemKey(id)).
				FillWidth().
				Height(cellH).
				Align(ui.AlignCenter).
				Justify(ui.JustifyCenter).
				PadXY(padX, 0).
				Focusable().
				Role(ui.AXRoleRow).
				AccessibilityLabel(itemLabel).
				AccessibilityValue(positionValue(binding.display, id)).
				AccessibilityHint("Use arrow keys to reorder").
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Left":
						moveCell(id, 0, -1)
						return true
					case "Right":
						moveCell(id, 0, 1)
						return true
					case "Up":
						moveCell(id, -1, 0)
						return true
					case "Down":
						moveCell(id, 1, 0)
						return true
					}
					return false
				}).
				OnPointerDown(func(ev ui.PointerEvent) bool {
					dragID = id
					cell.RequestFocus()
					return true
				}).
				OnPointerMove(func(ev ui.PointerEvent) bool {
					if dragID != id || !pressed(cell) {
						return false
					}
					moveToPointer(id, ev.X, ev.Y)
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
			cell.Children(func() {
				ui.Text(itemLabel).
					Foreground(ui.ThemeText).
					MaxLines(1)
			})
		})
	})
	return root
}

func reorderGridItemKey(id string) string {
	return reorderGridItemKeyPrefix + id
}
