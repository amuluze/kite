package media

import "github.com/amuluze/kite/ui"

// AvatarOptions configures an Avatar.
type AvatarOptions struct {
	// Name is used to derive initials and as the default accessible label.
	Name string
	// Initials overrides the initials derived from Name when non-empty.
	Initials string
	// Image, when non-nil, is drawn as a cover-cropped avatar image.
	Image *ui.Image
	// Size is the avatar width and height in points (<= 0 defaults to 40).
	Size float64
	// Radius is the corner radius in points; <= 0 draws a circle (Size/2).
	Radius float64
	// Color is the background theme token; zero defaults to ui.ThemeAccent.
	Color ui.ThemeColor
	// Foreground is the initials text theme token; zero defaults to
	// ui.ThemeOnAccent.
	Foreground ui.ThemeColor
	// Disabled disables the node and marks it disabled in accessibility.
	Disabled bool
	// Label overrides the accessible label.
	Label string
	// Key assigns a stable lookup key to the root node.
	Key string
}

// Avatar returns a read-only rounded or circular avatar that
// shows initials derived from opts.Name (or opts.Initials) or opts.Image. The
// node exposes an AXStaticText role with an accessible label and reflects the
// disabled state through its enabled flag.
func Avatar(opts AvatarOptions) *ui.Node {
	size := opts.Size
	if size <= 0 {
		size = 40
	}
	radius := opts.Radius
	if radius <= 0 {
		radius = size / 2
	}
	background := opts.Color
	if background == 0 {
		background = ui.ThemeAccent
	}
	foreground := opts.Foreground
	if foreground == 0 {
		foreground = ui.ThemeOnAccent
	}
	if opts.Disabled {
		background = ui.ThemeSurfaceAlt
		foreground = ui.ThemeMuted
	}

	initials := opts.Initials
	if initials == "" {
		initials = initialsFor(opts.Name)
	}
	label := opts.Label
	switch {
	case label != "":
	case opts.Name != "":
		label = opts.Name
	case opts.Initials != "":
		label = opts.Initials
	default:
		label = "Avatar"
	}

	m := ui.DefaultTheme.Metrics
	root := ui.Column().Width(size).Height(size).
		Align(ui.AlignCenter).Justify(ui.JustifyCenter).
		Radius(radius).Background(background).
		Role(ui.AXRoleStaticText).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	withKey(root, opts.Key)
	root.Children(func() {
		if opts.Image != nil {
			ui.ImageView(opts.Image).Width(size).Height(size).
				Fit(ui.FitCover).Radius(radius)
			return
		}
		fontSize := size * 0.4
		if fontSize < m.FontSizeCaption {
			fontSize = m.FontSizeCaption
		}
		ui.Text(initials).Bold().FontSize(fontSize).Foreground(foreground)
	})
	return root
}
