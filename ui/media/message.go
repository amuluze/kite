package media

import "github.com/amuluze/kite/ui"

// MessageAction describes an action button attached to a Message.
type MessageAction struct {
	// Label is the button text.
	Label string
	// Key optionally assigns a stable lookup key to the action button.
	Key string
	// Disabled disables this action button.
	Disabled bool
	// OnClick runs when the action is activated by click, keyboard or AX.
	OnClick func()
}

// MessageOptions configures a Message row combining an avatar,
// author, time, body and actions.
type MessageOptions struct {
	// Avatar is an optional avatar slot builder invoked inside the message row.
	Avatar func() *ui.Node
	// Author is the sender name in the header.
	Author string
	// Time is the header timestamp text.
	Time string
	// Body is the message body, wrapped with ui.Wrap.
	Body string
	// Actions are optional action buttons rendered below the body.
	Actions []MessageAction
	// Disabled disables the message and all of its actions.
	Disabled bool
	// Label overrides the accessible label (defaults to "Author: Body").
	Label string
	// Key assigns a stable lookup key to the root node and prefixes action keys
	// ("<key>-action-<i>") for actions without their own Key.
	Key string
}

// Message returns a message layout with an optional avatar slot,
// author and time header, wrapped body and optional action buttons. The root is
// an AXGroup with an accessible label; Disabled disables the whole message and
// every action.
func Message(opts MessageOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	label := opts.Label
	if label == "" {
		switch {
		case opts.Author != "" && opts.Body != "":
			label = opts.Author + ": " + opts.Body
		case opts.Author != "":
			label = opts.Author
		default:
			label = opts.Body
		}
	}
	if label == "" {
		label = "Message"
	}
	root := ui.Column().FillWidth().Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	withKey(root, opts.Key)
	root.Children(func() {
		row := ui.Row().FillWidth().Align(ui.AlignStart).Gap(m.SpaceSM)
		row.Children(func() {
			if opts.Avatar != nil {
				opts.Avatar()
			}
			content := ui.Column().Grow().Gap(m.SpaceXS).Align(ui.AlignStretch)
			content.Children(func() {
				header := ui.Row().Align(ui.AlignCenter).Gap(m.SpaceSM)
				header.Children(func() {
					if opts.Author != "" {
						ui.Text(opts.Author).Bold().Foreground(ui.ThemeText)
					}
					if opts.Time != "" {
						ui.Text(opts.Time).
							FontSize(m.FontSizeCaption).
							Foreground(ui.ThemeMuted)
					}
				})
				if opts.Body != "" {
					ui.Wrap(opts.Body).Foreground(ui.ThemeText)
				}
				if len(opts.Actions) > 0 {
					actions := ui.Row().Align(ui.AlignCenter).Gap(m.SpaceSM)
					actions.Children(func() {
						for i := range opts.Actions {
							action := opts.Actions[i]
							actionKey := action.Key
							if actionKey == "" && opts.Key != "" {
								actionKey = childKey(opts.Key, "action-"+itoa(i))
							}
							btn := ui.Button(action.Label).OnClick(func() {
								if opts.Disabled || action.Disabled {
									return
								}
								if action.OnClick != nil {
									action.OnClick()
								}
							}).Disabled(opts.Disabled || action.Disabled)
							withKey(btn, actionKey)
						}
					})
				}
			})
		})
	})
	return root
}
