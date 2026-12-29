package media

import "github.com/amuluze/kite/ui"

// BubbleSide selects which side of the row a Bubble sits on.
type BubbleSide int

const (
	// BubbleLeft aligns the bubble to the leading edge.
	BubbleLeft BubbleSide = iota
	// BubbleRight aligns the bubble to the trailing edge.
	BubbleRight
)

// BubbleVariant selects a Bubble color variant.
type BubbleVariant int

const (
	// BubbleDefault uses the surface background with a border.
	BubbleDefault BubbleVariant = iota
	// BubbleAccent uses the accent background and on-accent text.
	BubbleAccent
	// BubbleMuted uses the alternate surface background and muted
	// text.
	BubbleMuted
)

// BubbleOptions configures a chat Bubble.
type BubbleOptions struct {
	// Text is the bubble body text.
	Text string
	// Side aligns the bubble left or right within the full-width row.
	Side BubbleSide
	// Variant selects the background/foreground theme token pair.
	Variant BubbleVariant
	// Wrap wraps Text with ui.Wrap when true; otherwise a single-line Text is
	// used.
	Wrap bool
	// Response is optional muted response text rendered below the bubble.
	Response string
	// ResponseContent is an optional response slot built below the bubble; it
	// runs inside the slot's builder context and takes precedence over Response.
	ResponseContent func() *ui.Node
	// Disabled disables the node and marks it disabled in accessibility.
	Disabled bool
	// Label overrides the accessible label (Text by default).
	Label string
	// Key assigns a stable lookup key to the root node.
	Key string
}

// Bubble returns a read-only chat bubble aligned to either side
// with default/accent/muted variants, optional wrapping and an optional
// response line or content slot. The root is an AXGroup carrying the accessible
// label, and Disabled is reflected in accessibility.
func Bubble(opts BubbleOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	background, foreground := ui.ThemeSurface, ui.ThemeText
	switch opts.Variant {
	case BubbleAccent:
		background, foreground = ui.ThemeAccent, ui.ThemeOnAccent
	case BubbleMuted:
		background, foreground = ui.ThemeSurfaceAlt, ui.ThemeMuted
	}
	label := opts.Label
	if label == "" {
		label = opts.Text
	}
	if label == "" {
		label = "Bubble"
	}
	justify := ui.JustifyStart
	if opts.Side == BubbleRight {
		justify = ui.JustifyEnd
	}
	root := ui.Row().FillWidth().Justify(justify).
		Role(ui.AXRoleGroup).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	withKey(root, opts.Key)
	root.Children(func() {
		columnAlign := ui.AlignStart
		if opts.Side == BubbleRight {
			columnAlign = ui.AlignEnd
		}
		col := ui.Column().MaxWidth(320).Gap(m.SpaceXS).Align(columnAlign)
		col.Children(func() {
			bubble := ui.Column().
				MaxWidth(320).
				PadXY(m.SpaceMD, m.SpaceSM).
				Radius(m.RadiusLarge).
				Background(background).
				Align(ui.AlignStart).
				Gap(m.SpaceXS)
			if opts.Variant == BubbleDefault {
				bubble.Border(1, ui.ThemeBorder)
			}
			bubble.Children(func() {
				if opts.Text == "" {
					return
				}
				if opts.Wrap {
					ui.Wrap(opts.Text).Foreground(foreground)
				} else {
					ui.Text(opts.Text).Foreground(foreground)
				}
			})
			if opts.ResponseContent != nil {
				slot := ui.Column().Align(columnAlign)
				slot.Children(func() {
					opts.ResponseContent()
				})
			} else if opts.Response != "" {
				ui.Text(opts.Response).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted)
			}
		})
	})
	return root
}
