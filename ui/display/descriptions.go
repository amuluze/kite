package display

import "github.com/amuluze/kite/ui"

// DescriptionItem is one label/value pair rendered by Descriptions.
type DescriptionItem struct {
	// Label is the muted field label.
	Label string
	// Value is the field value; an empty value renders as an em dash.
	Value string
}

// DescriptionsOptions configures Descriptions.
type DescriptionsOptions struct {
	// Columns is the number of label/value cells per grid row; <= 0 uses 1.
	Columns int
	// Bordered wraps each cell in a themed surface with a border.
	Bordered bool
	// Title renders an optional heading above the grid.
	Title string
	// Key sets the node key on the root container.
	Key string
}

// Descriptions renders a responsive label/value definition grid from real data.
func Descriptions(items []DescriptionItem, opts ...DescriptionsOptions) *ui.Node {
	o := DescriptionsOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Columns <= 0 {
		o.Columns = 1
	}
	m := metrics()
	label := o.Title
	if label == "" {
		label = "Descriptions"
	}
	root := ui.Column().
		FillWidth().
		Gap(m.SpaceSM).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label)
	if o.Key != "" {
		root.Key(o.Key)
	}
	root.Children(func() {
		if o.Title != "" {
			ui.Text(o.Title).
				Foreground(ui.ThemeText).
				FontSize(m.FontSizeBody).
				Style(ui.FontWeightOf(ui.WeightSemibold))
		}
		if len(items) == 0 {
			return
		}
		grid := ui.Grid(o.Columns).
			FillWidth().
			Gap(m.SpaceSM)
		grid.Children(func() {
			for _, item := range items {
				it := item
				cell := ui.Column().Gap(m.SpaceXS / 2)
				if o.Bordered {
					cell.Background(ui.ThemeSurface).
						Border(1, ui.ThemeBorder).
						Radius(m.RadiusSmall).
						Pad(m.SpaceSM)
				}
				cell.Children(func() {
					ui.Text(it.Label).
						Foreground(ui.ThemeMuted).
						FontSize(m.FontSizeCaption)
					val := it.Value
					fg := ui.ThemeText
					if val == "" {
						val = "—"
						fg = ui.ThemeMuted
					}
					ui.Wrap(val).
						FillWidth().
						Foreground(fg).
						FontSize(m.FontSizeBody)
				})
			}
		})
	})
	return root
}
