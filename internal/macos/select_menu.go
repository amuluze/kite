//go:build darwin && !ios

package macos

import "github.com/amuluze/kite/ui"

func selectMenuSpecs(options []string, current int, choose func(index int)) []MenuItemSpec {
	if len(options) == 0 {
		return nil
	}
	specs := make([]MenuItemSpec, len(options))
	for i, label := range options {
		index := i
		specs[i] = MenuItemSpec{
			Title:   label,
			Checked: i == current,
			OnClick: func() { choose(index) },
		}
	}
	return specs
}

// selectMenuAnchor converts a top-left-origin UI anchor rectangle to the
// bottom-left view coordinate expected by popUpMenuPositioningItem:.
func selectMenuAnchor(viewBoundsHeight float64, anchor ui.Rect) NSPoint {
	return NSPoint{X: anchor.X, Y: viewBoundsHeight - (anchor.Y + anchor.H)}
}

// ShowSelectMenu presents an AppKit popup menu for a Select control and blocks
// in menu tracking until dismissed. It returns the chosen index and true when
// an item was selected. Must run on the main thread.
func (w *Window) ShowSelectMenu(anchor ui.Rect, options []string, current int) (int, bool) {
	if w == nil || w.closed.Load() || w.view == 0 || w.app == nil || w.app.delegate == 0 ||
		len(options) == 0 || !isMainThread() {
		return 0, false
	}
	chosen, picked := -1, false
	specs := selectMenuSpecs(options, current, func(index int) {
		chosen, picked = index, true
	})
	menu, tags := buildContextMenu(specs, w.app.delegate)
	defer func() {
		clearMenuTags(tags)
		release(menu)
	}()
	if sendInt(menu, "numberOfItems") == 0 {
		return 0, false
	}
	b := msgRect(w.view, sel("bounds"))
	loc := selectMenuAnchor(b.Size.Height, anchor)
	// Passing item=0 positions the menu at loc in view coordinates; item action
	// callbacks run inside the modal menu loop before it returns.
	msgPopUpMenu(menu, sel("popUpMenuPositioningItem:atLocation:inView:"), 0, loc, w.view)
	return chosen, picked
}
