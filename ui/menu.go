package ui

// MenuItem describes a native menu entry. Exactly one content form applies:
//   - Separator: renders a separator line.
//   - Items != nil: renders a submenu titled Title; OnClick is ignored.
//   - Otherwise: a command item that invokes OnClick when selected.
//
// Shortcut is the AppKit key equivalent (for example "q" or ","). A non-empty
// Shortcut with zero Modifiers defaults to Command on macOS. Checked draws a
// checkmark and Disabled greys out the item without menu auto-validation.
type MenuItem struct {
	Title     string
	Shortcut  string
	Modifiers Modifiers
	Checked   bool
	Disabled  bool
	Separator bool
	Items     []MenuItem
	OnClick   func()
}

func cloneMenuItems(items []MenuItem) []MenuItem {
	if items == nil {
		return nil
	}
	out := make([]MenuItem, len(items))
	for i, it := range items {
		out[i] = it
		out[i].Items = cloneMenuItems(it.Items)
	}
	return out
}
