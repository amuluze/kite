package display

import "github.com/amuluze/kite/ui"

// ExpandableTextOptions configures ExpandableText.
type ExpandableTextOptions struct {
	// CollapsedLines is the maximum visible line count when collapsed; <= 0 uses 2.
	CollapsedLines int
	// MoreLabel is the expand button label; empty uses "Show more".
	MoreLabel string
	// LessLabel is the collapse button label; empty uses "Show less".
	LessLabel string
	// InitiallyExpanded starts the text in the expanded state.
	InitiallyExpanded bool
	// Disabled disables the expand/collapse button.
	Disabled bool
	// Key sets the node key on the root; the toggle button uses key+":toggle".
	Key string
}

// ExpandableText renders long text truncated to CollapsedLines with an accessible toggle button.
func ExpandableText(text string, opts ...ExpandableTextOptions) *ui.Node {
	o := ExpandableTextOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.CollapsedLines <= 0 {
		o.CollapsedLines = 2
	}
	if o.MoreLabel == "" {
		o.MoreLabel = "Show more"
	}
	if o.LessLabel == "" {
		o.LessLabel = "Show less"
	}
	m := metrics()
	expanded := ui.NewSignal(o.InitiallyExpanded)
	root := ui.Column().
		FillWidth().
		Gap(m.SpaceXS)
	if o.Key != "" {
		root.Key(o.Key)
	}
	root.Children(func() {
		ui.Show(expanded, func() {
			ui.Wrap(text).
				FillWidth().
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody)
		}, func() {
			ui.Wrap(text).
				FillWidth().
				MaxLines(o.CollapsedLines, true).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody)
		})
		toggle := ui.Button(func() string {
			if expanded.Get() {
				return o.LessLabel
			}
			return o.MoreLabel
		}).
			Disabled(o.Disabled).
			OnClick(func() {
				if o.Disabled {
					return
				}
				expanded.Set(!expanded.Peek())
			})
		if o.Key != "" {
			toggle.Key(o.Key + ":toggle")
		}
	})
	return root
}
