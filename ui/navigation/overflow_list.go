package navigation

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

// OverflowListItem describes one item in an OverflowList.
type OverflowListItem struct {
	// Label is the visible button text.
	Label string
	// Disabled prevents selecting this item.
	Disabled bool
}

// OverflowListOptions configures an OverflowList.
type OverflowListOptions struct {
	// Items lists entries in display order.
	Items []OverflowListItem
	// MaxVisible limits how many items are shown inline. When <= 0 all items
	// are shown inline and no overflow button is rendered.
	MaxVisible int
	// OnSelect runs with the original item index and item when any visible or
	// overflow menu entry is activated.
	OnSelect func(index int, item OverflowListItem)
	// Disabled disables the list and its overflow menu button.
	Disabled bool
	// Label overrides the accessibility label of the list group.
	Label string
	// Key assigns a stable key prefix to the root, item and overflow nodes.
	Key string
}

// OverflowList renders a horizontal list with an overflow menu,
// keeping at most MaxVisible item buttons inline. Remaining items are never
// dropped: they are reachable through a "+N" button that opens a Popover
// listing every overflow entry. Clicking an overflow entry selects it and
// closes the menu.
func OverflowList(opts OverflowListOptions) *ui.Node {
	m := metrics()
	total := len(opts.Items)
	visible := total
	if opts.MaxVisible > 0 && opts.MaxVisible < total {
		visible = opts.MaxVisible
	}
	overflowCount := total - visible
	open := ui.NewSignal(false)

	selectItem := func(index int) {
		if index < 0 || index >= total || opts.Disabled || opts.Items[index].Disabled {
			return
		}
		if opts.OnSelect != nil {
			opts.OnSelect(index, opts.Items[index])
		}
	}

	root := ui.Row().Key(opts.Key).Gap(m.SpaceSM).Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Overflow list")).
		Disabled(opts.Disabled)
	root.Children(func() {
		for i := range visible {
			index := i
			item := opts.Items[index]
			activate := func() { selectItem(index) }
			btn := ui.Button(defaultLabel(item.Label, "Item")).
				Key(indexedKey(opts.Key, "item", index)).
				Disabled(opts.Disabled || item.Disabled).
				OnClick(activate).
				OnKey(func(ev ui.KeyEvent) bool {
					if isActivateSpace(ev) {
						activate()
						return true
					}
					return false
				})
			styleButton(btn, m.SpaceSM, m.SpaceXS)
		}
		if overflowCount > 0 {
			toggleMore := func() { open.Set(!open.Peek()) }
			more := ui.Button(fmt.Sprintf("+%d", overflowCount)).
				Key(subKey(opts.Key, "-more")).
				Disabled(opts.Disabled).
				AccessibilityLabel(fmt.Sprintf("%d more items", overflowCount)).
				AccessibilityValue(func() string {
					if open.Get() {
						return "expanded"
					}
					return "collapsed"
				}).
				OnClick(toggleMore).
				OnKey(func(ev ui.KeyEvent) bool {
					if isActivateSpace(ev) {
						toggleMore()
						return true
					}
					return false
				})
			styleButton(more, m.SpaceSM, m.SpaceXS)
			more.Popover(open, ui.PopoverOptions{
				Placement: ui.PopoverBottom,
				Offset:    m.SpaceXS,
			}, func() {
				col := ui.Column().Gap(m.SpaceXS).Align(ui.AlignStretch)
				col.Children(func() {
					for i := visible; i < total; i++ {
						index := i
						item := opts.Items[index]
						choose := func() {
							selectItem(index)
							open.Set(false)
						}
						entry := ui.Button(defaultLabel(item.Label, "Item")).
							Key(indexedKey(opts.Key, "overflow", index)).
							Disabled(item.Disabled).
							TextAlign(ui.TextStart).
							FillWidth().
							OnClick(choose).
							OnKey(func(ev ui.KeyEvent) bool {
								if isActivateSpace(ev) {
									choose()
									return true
								}
								return false
							})
						styleButton(entry, m.SpaceSM, m.SpaceXS)
					}
				})
			})
		}
	})
	return root
}
