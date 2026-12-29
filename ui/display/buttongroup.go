package display

import "github.com/amuluze/kite/ui"

// ButtonGroupOptions configures ButtonGroup.
type ButtonGroupOptions struct {
	// Vertical stacks buttons in a column instead of a row.
	Vertical bool
	// Label is the group accessible label; empty uses "Button group".
	Label string
	// Disabled disables every button in the group.
	Disabled bool
	// Key sets the node key on the group container.
	Key string
}

// ButtonGroup renders a horizontal or vertical group container for related buttons.
func ButtonGroup(content func(), opts ...ButtonGroupOptions) *ui.Node {
	o := ButtonGroupOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	label := o.Label
	if label == "" {
		label = "Button group"
	}
	var group *ui.Node
	if o.Vertical {
		group = ui.Column()
	} else {
		group = ui.Row()
	}
	group.
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		Disabled(o.Disabled)
	if o.Key != "" {
		group.Key(o.Key)
	}
	group.Children(func() {
		if content != nil {
			content()
		}
	})
	return group
}
