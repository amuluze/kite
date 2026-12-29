package media

import (
	"strconv"

	"github.com/amuluze/kite/ui"
)

func itoa(i int) string { return strconv.Itoa(i) }

// MessageScrollerOptions configures a MessageScroller.
type MessageScrollerOptions struct {
	// Items are item builders invoked in order inside the scroll viewport.
	Items []func() *ui.Node
	// Height is the scroll viewport height in points (<= 0 defaults to 240).
	Height float64
	// Offset is an optional external vertical scroll-offset signal. Changing it
	// scrolls the viewport to the requested offset (clamped by core Scroll).
	Offset *ui.Signal[float64]
	// JumpToTopLabel and JumpToBottomLabel override the jump button labels
	// ("Top" and "Bottom" by default).
	JumpToTopLabel    string
	JumpToBottomLabel string
	// Disabled disables item interaction and jump buttons.
	Disabled bool
	// Label overrides the accessible label ("Messages" by default).
	Label string
	// Key prefixes child keys ("<key>-viewport", "<key>-top",
	// "<key>-bottom") and assigns the root node key.
	Key string
}

// MessageScroller returns a scrollable message window built on
// the core Scroll container, with optional external offset binding via
// opts.Offset and Top/Bottom jump buttons. Item content stays clickable (the
// scroll container does not swallow child clicks); disabled state blocks both
// item clicks and jump buttons and is reflected in AX.
func MessageScroller(opts MessageScrollerOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	height := opts.Height
	if height <= 0 {
		height = 240
	}
	label := opts.Label
	if label == "" {
		label = "Messages"
	}
	topLabel := opts.JumpToTopLabel
	if topLabel == "" {
		topLabel = "Top"
	}
	bottomLabel := opts.JumpToBottomLabel
	if bottomLabel == "" {
		bottomLabel = "Bottom"
	}

	root := ui.Column().FillWidth().Gap(m.SpaceSM).
		Role(ui.AXRoleGroup).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	withKey(root, opts.Key)
	root.Children(func() {
		viewport := ui.Scroll().
			Key(childKey(opts.Key, "viewport")).
			FillWidth().
			Height(height).
			Background(ui.ThemeSurface).
			Border(1, ui.ThemeBorder).
			Radius(m.RadiusControl)
		viewport.Children(func() {
			for _, item := range opts.Items {
				if item != nil {
					item()
				}
			}
		})
		if opts.Offset != nil {
			offset := opts.Offset
			ui.Bind(func() float64 { return offset.Get() }, func(v float64) {
				viewport.ScrollTo(v)
			})
		}

		ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceSM).Children(func() {
			top := ui.Button(topLabel).
				Key(childKey(opts.Key, "top")).
				AccessibilityLabel("Jump to top").
				OnClick(func() {
					if opts.Disabled {
						return
					}
					viewport.ScrollTo(0)
					if opts.Offset != nil && opts.Offset.Peek() != 0 {
						opts.Offset.Set(0)
					}
				})
			_ = top
			bottom := ui.Button(bottomLabel).
				Key(childKey(opts.Key, "bottom")).
				AccessibilityLabel("Jump to bottom").
				OnClick(func() {
					if opts.Disabled {
						return
					}
					viewport.ScrollToBottom()
				})
			_ = bottom
		})
	})
	return root
}
