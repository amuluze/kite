package data

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/amuluze/kite/ui"
)

const (
	columnResizeDefaultMinWidth  = 48.0
	columnResizeDefaultRowHeight = 28.0
	columnResizeDefaultHandleW   = 8.0
)

// ColumnResizeOptions configures a ColumnResize control.
type ColumnResizeOptions struct {
	// Labels optionally supplies a header label for each column. Labels beyond
	// the current width count are ignored; columns without a label render empty.
	Labels []string
	// MinWidth is the minimum width in points a column is clamped to while
	// resizing. Values <= 0 default to 48.
	MinWidth float64
	// Step is the points a focused separator moves a column pair on each
	// Left/Right key press. Values <= 0 default to DefaultTheme.Metrics.SpaceSM.
	Step float64
	// Height is the header strip height in points. Values <= 0 default to
	// DefaultTheme.Metrics.ControlHeight.
	Height float64
	// Disabled disables pointer and keyboard resizing, excludes separators from
	// the Tab chain and marks them disabled in the accessibility tree. It
	// accepts a bool, func() bool, ui.Condition, *ui.Signal[bool] or *ui.Memo[bool].
	Disabled any
	// OnResize is called with a copy of the column widths after each change. It
	// is not called for no-op drags or key presses already at the clamp.
	OnResize func(widths []float64)
	// Label overrides the accessibility label of the resize group. An empty
	// label uses "Column resize".
	Label string
}

// ColumnResize renders a table-style row of labeled columns with
// draggable separators and a widths signal bound to the drag state. Dragging a
// separator resizes that column and its right neighbor while keeping the pair's
// total width constant and clamping both columns to at least the configured
// minimum width; widths are also adjustable with Left/Right when a separator is
// focused. External writes to widths update the layout immediately.
//
// The widths signal should compare slices by value, for example
// ui.ListValueFunc(initialWidths) or ui.NewSignalFunc(initialWidths, slices.Equal).
// ColumnResize panics if widths is nil.
func ColumnResize(widths *ui.Signal[[]float64], opts ...ColumnResizeOptions) *ui.Node {
	if widths == nil {
		panic("data: ColumnResize requires a non-nil widths signal")
	}
	opt := ColumnResizeOptions{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	m := ui.DefaultTheme.Metrics
	height := opt.Height
	if height <= 0 {
		height = m.ControlHeight
	}
	if height <= 0 {
		height = columnResizeDefaultRowHeight
	}
	minWidth := opt.MinWidth
	if minWidth <= 0 {
		minWidth = columnResizeDefaultMinWidth
	}
	step := opt.Step
	if step <= 0 {
		step = m.SpaceSM
	}
	if step <= 0 {
		step = 8
	}
	handleW := m.SpaceSM
	if handleW < columnResizeDefaultHandleW {
		handleW = columnResizeDefaultHandleW
	}
	padX := m.SpaceSM
	if padX < 0 {
		padX = 0
	}
	label := opt.Label
	if label == "" {
		label = "Column resize"
	}
	pressed := ui.Pressed()

	root := ui.Row().
		Height(height).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusSmall).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label)
	applyDisabledOption(root, opt.Disabled)
	root.Width(func() float64 {
		var total float64
		for _, w := range widths.Get() {
			if w > 0 && !math.IsNaN(w) && !math.IsInf(w, 0) {
				total += w
			}
		}
		return total
	})

	indices := ui.NewMemoFunc(func() []int {
		n := len(widths.Get())
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}, slices.Equal)

	emitResize := func(next []float64) {
		if opt.OnResize != nil {
			opt.OnResize(append([]float64(nil), next...))
		}
	}
	applyPair := func(i int, desiredLeft float64, base []float64) ([]float64, bool) {
		n := len(base)
		if i < 0 || i+1 >= n {
			return nil, false
		}
		newLeft, newRight := clampColumnPair(base[i], base[i+1], desiredLeft, minWidth)
		next := append([]float64(nil), base...)
		next[i], next[i+1] = newLeft, newRight
		if slices.Equal(base, next) {
			return nil, false
		}
		return next, true
	}
	commitPair := func(next []float64) {
		widths.Set(next)
		emitResize(next)
	}
	adjustBy := func(i int, dx float64) bool {
		base := widths.Peek()
		if i < 0 || i+1 >= len(base) {
			return false
		}
		next, ok := applyPair(i, base[i]+dx, base)
		if !ok {
			return false
		}
		commitPair(next)
		return true
	}

	root.Children(func() {
		ui.Each(indices, func(i int) int { return i }, func(i int) {
			colLabel := ""
			if i >= 0 && i < len(opt.Labels) {
				colLabel = opt.Labels[i]
			}
			cell := ui.Stack().
				Key(columnResizeCellKey(i)).
				Width(func() float64 {
					ws := widths.Get()
					if i >= 0 && i < len(ws) {
						if ws[i] > 0 && !math.IsNaN(ws[i]) && !math.IsInf(ws[i], 0) {
							return ws[i]
						}
					}
					return 0
				}).
				Height(height).
				Justify(ui.JustifyCenter)

			if colLabel != "" {
				cell.Children(func() {
					ui.Text(colLabel).
						Foreground(ui.ThemeText).
						PadXY(padX, m.SpaceXS).
						MaxLines(1)
				})
			}

			cell.Children(func() {
				ui.Show(func() bool {
					return i+1 < len(widths.Get())
				}, func() {
					var (
						handle       *ui.Node
						dragStartX   float64
						dragStartW   []float64
						dragHasStart bool
					)
					handleLabel := fmt.Sprintf("Resize column %d", i+1)
					if colLabel != "" {
						handleLabel = "Resize column " + colLabel
					}
					handle = ui.Stack().
						Key(columnResizeHandleKey(i)).
						AlignSelf(ui.AlignEnd).
						Width(handleW).
						Height(height).
						Focusable().
						Role(ui.AXRoleSplitter).
						AccessibilityLabel(handleLabel).
						AccessibilityHint("Drag or use Left and Right arrows to resize").
						AccessibilityValue(ui.NewMemo(func() string {
							ws := widths.Get()
							if i >= 0 && i < len(ws) {
								return strconv.FormatFloat(ws[i], 'f', -1, 64)
							}
							return ""
						})).
						OnKey(func(ev ui.KeyEvent) bool {
							switch ev.Key {
							case "Left":
								adjustBy(i, -step)
								return true
							case "Right":
								adjustBy(i, step)
								return true
							case "Home":
								base := widths.Peek()
								if i >= 0 && i+1 < len(base) {
									if next, ok := applyPair(i, minWidth, base); ok {
										commitPair(next)
									}
								}
								return true
							case "End":
								base := widths.Peek()
								if i >= 0 && i+1 < len(base) {
									total := base[i] + base[i+1]
									if next, ok := applyPair(i, total-minWidth, base); ok {
										commitPair(next)
									}
								}
								return true
							}
							return false
						}).
						OnPointerDown(func(ev ui.PointerEvent) bool {
							ws := widths.Peek()
							if i < 0 || i+1 >= len(ws) {
								return false
							}
							if dragStartW == nil {
								dragStartW = make([]float64, 2)
							}
							dragStartW[0], dragStartW[1] = ws[i], ws[i+1]
							dragStartX = ev.X
							dragHasStart = true
							handle.RequestFocus()
							return true
						}).
						OnPointerMove(func(ev ui.PointerEvent) bool {
							if !dragHasStart || !pressed(handle) || i < 0 {
								return false
							}
							base := widths.Peek()
							if i+1 >= len(base) {
								return false
							}
							desiredLeft := dragStartW[0] + (ev.X - dragStartX)
							// Keep the pair's drag-start span while preserving the
							// dragged column's delta; clamp both columns to min.
							newLeft, newRight := clampColumnPair(dragStartW[0], dragStartW[1], desiredLeft, minWidth)
							next := append([]float64(nil), base...)
							next[i], next[i+1] = newLeft, newRight
							if !slices.Equal(base, next) {
								commitPair(next)
							}
							return true
						}).
						OnPointerUp(func(ev ui.PointerEvent) bool {
							if !dragHasStart {
								return false
							}
							dragHasStart = false
							return true
						}).
						BaseStyle(
							ui.Background(ui.ColorClear),
						).
						Style(
							ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
							ui.StyleWhen(ui.Pressed(), ui.Background(ui.ThemePressed)),
							ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
						)
					handle.Children(func() {
						ui.Column().
							Width(1).
							Height(height).
							AlignSelf(ui.AlignCenter).
							Background(ui.ThemeBorder)
					})
				})
			})
		})
	})
	return root
}

func clampColumnPair(left, right, desiredLeft, minWidth float64) (float64, float64) {
	if minWidth < 0 || math.IsNaN(minWidth) {
		minWidth = 0
	}
	if math.IsNaN(left) || left < 0 {
		left = 0
	}
	if math.IsNaN(right) || right < 0 {
		right = 0
	}
	if math.IsNaN(desiredLeft) || math.IsInf(desiredLeft, 0) {
		desiredLeft = left
	}
	total := left + right
	if total < 2*minWidth {
		return minWidth, minWidth
	}
	lo := minWidth
	hi := total - minWidth
	if desiredLeft < lo {
		desiredLeft = lo
	}
	if desiredLeft > hi {
		desiredLeft = hi
	}
	return desiredLeft, total - desiredLeft
}

func columnResizeCellKey(i int) string {
	return fmt.Sprintf("data:column-resize:cell:%d", i)
}

func columnResizeHandleKey(i int) string {
	return fmt.Sprintf("data:column-resize:handle:%d", i)
}
