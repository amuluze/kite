package display

import "github.com/amuluze/kite/ui"

// TagOptions configures Tag.
type TagOptions struct {
	// Tone selects the semantic color pair; the zero value is BadgeNeutral.
	Tone BadgeTone
	// Key sets the node key on the tag container; a closable tag uses key+":close" for its button.
	Key string
	// Closable adds a removable close button at the trailing edge.
	Closable bool
	// Disabled disables the close button and dims the tag.
	Disabled bool
	// OnClose is invoked when the close button is activated.
	OnClose func()
}

// Tag renders a compact label chip with an optional close button.
func Tag(label string, opts ...TagOptions) *ui.Node {
	o := TagOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	bg, fg := toneColors(o.Tone)
	row := ui.Row().
		Align(ui.AlignCenter).
		Gap(m.SpaceXS/2).
		Background(bg).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusLarge).
		PadXY(m.SpaceSM, m.SpaceXS/2)
	if o.Key != "" {
		row.Key(o.Key)
	}
	row.Disabled(o.Disabled)
	row.Children(func() {
		ui.Text(label).
			Foreground(fg).
			FontSize(m.FontSizeCaption).
			Style(ui.FontWeightOf(ui.WeightMedium))
		if !o.Closable {
			return
		}
		closeBtn := ui.ButtonBase().
			Width(m.SpaceLG).
			Height(m.SpaceLG).
			AccessibilityLabel("Remove " + label).
			OnClick(func() {
				if o.Disabled || o.OnClose == nil {
					return
				}
				o.OnClose()
			}).
			Children(func() {
				ui.Text("×").Foreground(ui.ThemeMuted).FontSize(m.FontSizeCaption)
			})
		if o.Key != "" {
			closeBtn.Key(o.Key + ":close")
		}
	})
	return row
}

// Kbd renders one or more keyboard keycaps as monospace chips with a combined AX label.
func Kbd(keys ...string) *ui.Node {
	m := metrics()
	row := ui.Row().
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(joinKeys(keys))
	row.Children(func() {
		for _, key := range keys {
			ui.Text(key).
				Monospace().
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeCaption).
				Background(ui.ThemeSurface).
				Border(1, ui.ThemeBorder).
				Radius(m.RadiusSmall).
				PadXY(m.SpaceXS, m.SpaceXS/2)
		}
	})
	return row
}

func joinKeys(keys []string) string {
	if len(keys) == 0 {
		return ""
	}
	out := keys[0]
	for _, key := range keys[1:] {
		out += "+" + key
	}
	return out
}

// MarkerOptions configures Marker.
type MarkerOptions struct {
	// Tone selects the semantic dot color; the zero value is BadgeNeutral.
	Tone BadgeTone
	// Key sets the node key on the marker container.
	Key string
}

// Marker renders a semantic status dot paired with a text label.
func Marker(label string, opts ...MarkerOptions) *ui.Node {
	o := MarkerOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	row := ui.Row().
		Align(ui.AlignCenter).
		Gap(m.SpaceXS).
		Role(ui.AXRoleStaticText).
		AccessibilityLabel(label)
	if o.Key != "" {
		row.Key(o.Key)
	}
	row.Children(func() {
		ui.Text("●").
			Foreground(toneDotColor(o.Tone)).
			FontSize(m.FontSizeCaption)
		if label != "" {
			ui.Text(label).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody)
		}
	})
	return row
}

// TypographyVariant selects the semantic text style for Typography.
type TypographyVariant uint8

const (
	// TypographyBody uses the body font size and text color.
	TypographyBody TypographyVariant = iota
	// TypographyCaption uses the caption font size and muted color.
	TypographyCaption
	// TypographyTitle uses the title font size, bold weight and text color.
	TypographyTitle
	// TypographyCode uses body sizing with the monospaced face.
	TypographyCode
)

// TypographyOptions configures Typography.
type TypographyOptions struct {
	// Variant selects the semantic text style; the zero value is TypographyBody.
	Variant TypographyVariant
	// Muted overrides the foreground with the muted theme token.
	Muted bool
	// Align selects horizontal alignment within the wrapped text box.
	Align ui.TextAlign
	// MaxLines limits rendered lines with an ellipsis; zero is unlimited.
	MaxLines int
	// Key sets the node key.
	Key string
}

// Typography renders wrapped semantic text for body, caption, title or code roles.
func Typography(text string, opts ...TypographyOptions) *ui.Node {
	o := TypographyOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	m := metrics()
	node := ui.Wrap(text).FillWidth()
	if o.Key != "" {
		node.Key(o.Key)
	}
	switch o.Variant {
	case TypographyCaption:
		node.Foreground(ui.ThemeMuted).FontSize(m.FontSizeCaption)
	case TypographyTitle:
		node.Foreground(ui.ThemeText).
			FontSize(m.FontSizeTitle).
			Style(ui.FontWeightOf(ui.WeightBold))
	case TypographyCode:
		node.Foreground(ui.ThemeText).
			FontSize(m.FontSizeBody).
			Monospace()
	default:
		node.Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
	}
	if o.Muted {
		node.Foreground(ui.ThemeMuted)
	}
	node.TextAlign(o.Align)
	if o.MaxLines > 0 {
		node.MaxLines(o.MaxLines, true)
	}
	return node
}
