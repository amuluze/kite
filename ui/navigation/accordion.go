package navigation

import (
	"fmt"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// AccordionItem describes one Accordion section.
type AccordionItem struct {
	// ID identifies the item in DefaultOpen and OnChange. An empty ID falls
	// back to the item's zero-based index as a decimal string.
	ID string
	// Title is the header label.
	Title string
	// Content builds the section body when expanded. It runs inside ui.Show,
	// so its bindings and cleanups are released when the item collapses.
	Content func()
	// Disabled prevents toggling this section.
	Disabled bool
	// DefaultOpen expands the section initially.
	DefaultOpen bool
}

// AccordionOptions configures an Accordion.
type AccordionOptions struct {
	// Items lists the accordion sections in display order.
	Items []AccordionItem
	// Multiple allows several sections to stay open at once. When false,
	// opening a section closes the previously open one.
	Multiple bool
	// DefaultOpen lists item IDs expanded initially. Individual items may also
	// set AccordionItem.DefaultOpen. Disabled items are ignored.
	DefaultOpen []string
	// OnChange reports the open item IDs in item order after a toggle.
	OnChange func(open []string)
	// Disabled disables every section header.
	Disabled bool
	// Label overrides the accessibility label of the accordion group.
	Label string
	// Key assigns a stable key prefix to the root and section nodes.
	Key string
}

func accordionID(items []AccordionItem, index int) string {
	if index >= 0 && index < len(items) && items[index].ID != "" {
		return items[index].ID
	}
	return strconv.Itoa(index)
}

// Accordion renders an accordion of collapsible sections with
// single-open or multi-open semantics. Header buttons participate in the Tab
// order, toggle with pointer click or Enter/Space, and Up/Down/Home/End move
// focus between enabled headers.
func Accordion(opts AccordionOptions) *ui.Node {
	m := metrics()
	n := len(opts.Items)
	ids := make([]string, n)
	initial := make([]bool, n)
	for i := range opts.Items {
		ids[i] = accordionID(opts.Items, i)
	}
	wanted := make(map[string]bool, len(opts.DefaultOpen))
	for _, id := range opts.DefaultOpen {
		wanted[id] = true
	}
	wantsOpen := func(i int) bool {
		return opts.Items[i].DefaultOpen || wanted[ids[i]]
	}
	if opts.Multiple {
		for i, item := range opts.Items {
			if wantsOpen(i) && !item.Disabled && !opts.Disabled {
				initial[i] = true
			}
		}
	} else {
		for i, item := range opts.Items {
			if wantsOpen(i) && !item.Disabled && !opts.Disabled {
				initial[i] = true
				break
			}
		}
	}
	open := make([]*ui.Signal[bool], n)
	for i := range open {
		open[i] = ui.NewSignal(initial[i])
	}
	enabled := make([]bool, n)
	headers := make([]*ui.Node, n)
	for i, item := range opts.Items {
		enabled[i] = !opts.Disabled && !item.Disabled
	}

	openIDs := func() []string {
		var out []string
		for i := range open {
			if open[i].Peek() {
				out = append(out, ids[i])
			}
		}
		return out
	}
	toggle := func(index int) {
		if !enabled[index] {
			return
		}
		ui.Batch(func() {
			if open[index].Peek() {
				open[index].Set(false)
			} else {
				if !opts.Multiple {
					for j := range open {
						if j != index && open[j].Peek() {
							open[j].Set(false)
						}
					}
				}
				open[index].Set(true)
			}
		})
		if opts.OnChange != nil {
			opts.OnChange(openIDs())
		}
	}

	headerKey := func(index int) string {
		return subKey(opts.Key, "-"+ids[index]+"-header")
	}
	contentKey := func(index int) string {
		return subKey(opts.Key, "-"+ids[index]+"-content")
	}
	focusHeader := func(index int) {
		if index >= 0 && index < len(headers) && headers[index] != nil && enabled[index] {
			headers[index].RequestFocus()
		}
	}

	root := ui.Column().Key(opts.Key).Gap(m.SpaceSM).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Accordion"))
	root.Children(func() {
		for i, item := range opts.Items {
			index := i
			it := item
			header := ui.ButtonBase().
				Key(headerKey(index)).
				Gap(m.SpaceXS).
				OnClick(func() { toggle(index) }).
				Disabled(opts.Disabled || it.Disabled).
				AccessibilityLabel(defaultLabel(it.Title, fmt.Sprintf("Section %d", index+1))).
				AccessibilityValue(func() string {
					if open[index].Get() {
						return "expanded"
					}
					return "collapsed"
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Up":
						focusHeader(moveEnabled(enabled, index, -1))
						return true
					case "Down":
						focusHeader(moveEnabled(enabled, index, 1))
						return true
					case "Home":
						focusHeader(firstEnabled(enabled))
						return true
					case "End":
						focusHeader(lastEnabled(enabled))
						return true
					}
					if isActivateSpace(ev) {
						toggle(index)
						return true
					}
					return false
				}).
				Children(func() {
					ui.Text(func() string {
						if open[index].Get() {
							return "▾"
						}
						return "▸"
					}).Foreground(ui.ThemeMuted)
					ui.Text(defaultLabel(it.Title, fmt.Sprintf("Section %d", index+1))).
						Style(ui.FontWeightOf(ui.WeightMedium))
				})
			styleButton(header, m.SpaceSM, m.SpaceXS)
			headers[index] = header

			ui.Show(open[index], func() {
				ui.Column().Key(contentKey(index)).
					Align(ui.AlignStretch).
					Style(ui.PaddingLTRB(m.SpaceSM, 0, 0, 0)).
					Children(func() {
						if it.Content != nil {
							it.Content()
						}
					})
			})
			if index < len(opts.Items)-1 {
				ui.Divider()
			}
		}
	})
	return root
}
