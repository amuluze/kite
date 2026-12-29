package navigation

import (
	"strconv"

	"github.com/amuluze/kite/ui"
)

// BreadcrumbItem describes one segment in a Breadcrumb trail.
type BreadcrumbItem struct {
	// Label is the visible segment text.
	Label string
	// Current marks the current-page segment. When no item is marked, the
	// last item is treated as current.
	Current bool
	// Disabled prevents activating a non-current segment.
	Disabled bool
	// OnClick runs when a non-current, enabled segment is activated.
	OnClick func()
}

// BreadcrumbOptions configures a Breadcrumb trail.
type BreadcrumbOptions struct {
	// Items lists path segments from root to current page.
	Items []BreadcrumbItem
	// Separator is drawn between segments. It defaults to "/".
	Separator string
	// OnSelect runs with the segment index and item when a clickable segment
	// is activated.
	OnSelect func(index int, item BreadcrumbItem)
	// Disabled disables every clickable segment.
	Disabled bool
	// Label overrides the accessibility label of the breadcrumb group.
	Label string
	// Key assigns a stable key prefix to the root and segment nodes.
	Key string
}

// Breadcrumb renders a navigation breadcrumb trail of clickable
// segments separated by text. The current segment is rendered as static,
// semibold text with an accessibility value of "current"; disabled segments
// stay visible but do not respond to pointer or keyboard input.
func Breadcrumb(opts BreadcrumbOptions) *ui.Node {
	m := metrics()
	sep := opts.Separator
	if sep == "" {
		sep = "/"
	}
	explicitCurrent := false
	for _, item := range opts.Items {
		if item.Current {
			explicitCurrent = true
			break
		}
	}

	root := ui.Flow().Key(opts.Key).Gap(m.SpaceXS).Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Breadcrumb")).
		Disabled(opts.Disabled)
	root.Children(func() {
		for i, item := range opts.Items {
			index := i
			it := item
			if index > 0 {
				ui.Text(sep).
					Key(subKey(opts.Key, "-separator-"+strconv.Itoa(index))).
					Foreground(ui.ThemeMuted)
			}
			isCurrent := it.Current || (!explicitCurrent && index == len(opts.Items)-1)
			if isCurrent {
				ui.Text(defaultLabel(it.Label, "Page")).
					Key(indexedKey(opts.Key, "item", index)).
					Style(ui.FontWeightOf(ui.WeightSemibold)).
					AccessibilityLabel(defaultLabel(it.Label, "Page")).
					AccessibilityValue("current")
				continue
			}
			activate := func() {
				if it.Disabled {
					return
				}
				if it.OnClick != nil {
					it.OnClick()
				}
				if opts.OnSelect != nil {
					opts.OnSelect(index, it)
				}
			}
			button := ui.Button(defaultLabel(it.Label, "Page")).
				Key(indexedKey(opts.Key, "item", index)).
				Disabled(opts.Disabled || it.Disabled).
				Role(ui.AXRoleLink).
				OnClick(activate).
				OnKey(func(ev ui.KeyEvent) bool {
					if isActivateSpace(ev) {
						activate()
						return true
					}
					return false
				})
			styleButton(button, m.SpaceSM, m.SpaceXS)
			button.Foreground(ui.ThemeAccent)
		}
	})
	return root
}
