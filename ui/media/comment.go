package media

import "github.com/amuluze/kite/ui"

// CommentAction describes an action button attached to a Comment.
type CommentAction struct {
	// Label is the button text.
	Label string
	// Key optionally assigns a stable lookup key to the action button.
	Key string
	// Disabled disables this action button.
	Disabled bool
	// OnClick runs when the action is activated by click, keyboard or AX.
	OnClick func()
}

// CommentOptions configures a Comment with optional nested
// Replies.
type CommentOptions struct {
	// Avatar is an optional avatar slot builder invoked inside the comment row.
	Avatar func() *ui.Node
	// Author is the comment author name in the header.
	Author string
	// Time is the header timestamp text.
	Time string
	// Body is the comment body, wrapped with ui.Wrap.
	Body string
	// Actions are optional action buttons rendered below the body.
	Actions []CommentAction
	// Replies are optional nested comments rendered recursively with an
	// indentation bar, preserving depth ordering.
	Replies []CommentOptions
	// Disabled disables the comment, its actions and nested replies.
	Disabled bool
	// Label overrides the accessible label (defaults to "Author: Body").
	Label string
	// Key assigns the root key and prefixes action keys ("<key>-action-<i>").
	Key string
}

// Comment returns a recursive comment thread node with avatar,
// author, time, wrapped body, actions and nested Replies indented beneath the
// body. Every level is an AXGroup; Disabled disables actions and replies.
func Comment(opts CommentOptions) *ui.Node {
	return commentNode(opts, 0)
}

func commentNode(opts CommentOptions, depth int) *ui.Node {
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
		label = "Comment"
	}
	root := ui.Column().FillWidth().Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	if depth == 0 {
		withKey(root, opts.Key)
	}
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
				if len(opts.Replies) > 0 {
					replies := ui.Row().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM)
					replies.Children(func() {
						ui.Column().Width(2).Background(ui.ThemeBorder)
						thread := ui.Column().Grow().Gap(m.SpaceSM).Align(ui.AlignStretch)
						thread.Children(func() {
							for i := range opts.Replies {
								reply := opts.Replies[i]
								replyNode := commentNode(reply, depth+1)
								if reply.Key != "" {
									replyNode.Key(reply.Key)
								}
							}
						})
					})
				}
			})
		})
	})
	return root
}
