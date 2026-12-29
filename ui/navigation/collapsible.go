package navigation

import "github.com/amuluze/kite/ui"

// CollapsibleOptions configures a Collapsible disclosure section.
type CollapsibleOptions struct {
	// Title is the visible header label.
	Title string
	// Open binds the expanded state to an external signal. When nil the
	// component owns an internal boolean signal initialized from DefaultOpen.
	Open *ui.Signal[bool]
	// DefaultOpen sets the initial expanded state when Open is nil.
	DefaultOpen bool
	// Disabled prevents pointer and keyboard toggling when true.
	Disabled bool
	// Label overrides the accessibility label of the section group.
	Label string
	// Key assigns a stable key prefix to the root, header and content nodes.
	Key string
}

// Collapsible renders a collapsible section whose header button
// toggles conditionally mounted content. Content is mounted through ui.Show so
// closing the section detaches it and disposes every binding and cleanup
// registered by content.
func Collapsible(opts CollapsibleOptions, content func()) *ui.Node {
	m := metrics()
	open := opts.Open
	if open == nil {
		open = ui.NewSignal(opts.DefaultOpen)
	}
	title := opts.Title
	if title == "" {
		title = "Details"
	}
	toggle := func() {
		if opts.Disabled {
			return
		}
		open.Set(!open.Peek())
	}
	headerKey := subKey(opts.Key, "-toggle")
	contentKey := subKey(opts.Key, "-content")

	root := ui.Column().Key(opts.Key).Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Collapsible"))
	root.Children(func() {
		header := ui.ButtonBase().Key(headerKey).Gap(m.SpaceXS).
			OnClick(toggle).
			OnKey(func(ev ui.KeyEvent) bool {
				if isActivateSpace(ev) {
					toggle()
					return true
				}
				return false
			}).
			Disabled(opts.Disabled).
			AccessibilityLabel(title).
			AccessibilityValue(func() string {
				if open.Get() {
					return "expanded"
				}
				return "collapsed"
			}).
			Children(func() {
				ui.Text(func() string {
					if open.Get() {
						return "▾"
					}
					return "▸"
				}).Foreground(ui.ThemeMuted)
				ui.Text(title).Style(ui.FontWeightOf(ui.WeightMedium))
			})
		styleButton(header, m.SpaceSM, m.SpaceXS)

		ui.Show(open, func() {
			ui.Column().Key(contentKey).
				Align(ui.AlignStretch).
				Gap(m.SpaceSM).
				Style(ui.PaddingLTRB(m.SpaceSM, 0, 0, 0)).
				Children(func() {
					if content != nil {
						content()
					}
				})
		})
	})
	return root
}
