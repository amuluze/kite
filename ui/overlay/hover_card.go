package overlay

import "github.com/amuluze/kite/ui"

// HoverCardOptions configures a hover-triggered anchored card.
type HoverCardOptions struct {
	// Content declares the card body. It runs once per opened card instance.
	Content func()
	// Placement selects the preferred side of the anchor (default PopoverBottom).
	Placement ui.PopoverPlacement
	// Width is the card width in points (<= 0 defaults to 260).
	Width float64
	// Height optionally fixes the card height; <= 0 sizes to natural content.
	Height float64
	// Offset is the gap between anchor and card in points (0 defaults to 6).
	Offset float64
	// Disabled disables the trigger and prevents the card from opening.
	Disabled bool
	// DisableOutsideClose keeps the card open on presses outside panel/anchor.
	DisableOutsideClose bool
	// DisableEscapeClose keeps the card open on Escape.
	DisableEscapeClose bool
	// OnClose receives every popover close reason after the open signal updates.
	OnClose func(ui.PopoverCloseReason)
}

// HoverCard opens an anchored card while the pointer hovers the
// trigger or the card itself, and returns trigger. If open is nil, an internal
// signal is used; a caller-supplied open signal is still kept in sync with
// hover and close events.
//
// Hover entry and exit use the public OnHover contract. Leaving the trigger or
// card schedules a close check through the public Post queue so moving across
// the gap into the card cancels the close deterministically. The card uses the
// core Popover contract for placement, outside presses, Escape, focus loss, and
// owner cleanup. A nil trigger returns nil; a disabled card never opens. Stable
// root key: "ui-hover-card".
func HoverCard(trigger *ui.Node, open *ui.Signal[bool], opts HoverCardOptions) *ui.Node {
	if trigger == nil {
		return nil
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	if opts.Disabled {
		trigger.Disabled(true)
		open = ui.NewSignal(false)
	}
	m := ui.DefaultTheme.Metrics
	width := opts.Width
	if width <= 0 {
		width = 260
	}
	triggerHovered := false
	panelHovered := false
	closeScheduled := false
	scheduleCloseCheck := func() {
		if closeScheduled {
			return
		}
		closeScheduled = true
		ui.Post(func() {
			closeScheduled = false
			if open.Peek() && !triggerHovered && !panelHovered {
				open.Set(false)
			}
		})
	}
	trigger.OnHover(func(inside bool) {
		if opts.Disabled {
			return
		}
		triggerHovered = inside
		if inside {
			if !open.Peek() {
				open.Set(true)
			}
			return
		}
		scheduleCloseCheck()
	})
	trigger.Popover(open, ui.PopoverOptions{
		Placement:           opts.Placement,
		Width:               width,
		Height:              opts.Height,
		Offset:              opts.Offset,
		DisableOutsideClose: opts.DisableOutsideClose,
		DisableEscapeClose:  opts.DisableEscapeClose,
		OnClose: func(reason ui.PopoverCloseReason) {
			triggerHovered = false
			panelHovered = false
			if opts.OnClose != nil {
				opts.OnClose(reason)
			}
		},
	}, func() {
		root := ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM).Key("ui-hover-card")
		root.OnHover(func(inside bool) {
			panelHovered = inside
			if !inside {
				scheduleCloseCheck()
			}
		})
		root.Children(func() {
			if opts.Content != nil {
				opts.Content()
			}
		})
	})
	return trigger
}
