package overlay

import "github.com/amuluze/kite/ui"

const (
	popconfirmConfirmKey     = "ui-popconfirm-confirm"
	popconfirmCancelKey      = "ui-popconfirm-cancel"
	popconfirmTitleKey       = "ui-popconfirm-title"
	popconfirmDescriptionKey = "ui-popconfirm-description"
)

// PopconfirmOptions configures an anchored Popconfirm bubble.
type PopconfirmOptions struct {
	// Title is the bold prompt text rendered when non-empty.
	Title string
	// Description is supporting text rendered when non-empty.
	Description string
	// ConfirmLabel is the confirm button label (default "Confirm").
	ConfirmLabel string
	// CancelLabel is the cancel button label (default "Cancel").
	CancelLabel string
	// Destructive styles the confirm button with the ThemeError token.
	Destructive bool
	// ConfirmDisabled disables the confirm button while keeping the bubble open.
	ConfirmDisabled bool
	// Placement selects the preferred side of the anchor (default PopoverBottom).
	Placement ui.PopoverPlacement
	// Width is the bubble width in points (<= 0 defaults to 280).
	Width float64
	// Offset is the gap between anchor and bubble in points (0 defaults to 6).
	Offset float64
	// ToggleOnClick makes trigger clicks toggle the bubble when a caller-supplied
	// open signal is used. When open is nil the trigger is always a toggle
	// trigger.
	ToggleOnClick bool
	// Disabled disables the trigger and prevents the bubble from opening.
	Disabled bool
	// DisableOutsideClose keeps the bubble open on presses outside panel/anchor.
	DisableOutsideClose bool
	// DisableEscapeClose keeps the bubble open on Escape.
	DisableEscapeClose bool
	// OnConfirm runs when the confirm button is activated. The bubble then
	// closes unless the callback already closed it.
	OnConfirm func()
	// OnCancel runs when the cancel button, Escape, or an outside press closes
	// the bubble. Programmatic external closes do not invoke OnCancel.
	OnCancel func()
	// OnClose receives every popover close reason after the open signal updates.
	OnClose func(ui.PopoverCloseReason)
}

// Popconfirm anchors a confirmation bubble to trigger and returns
// trigger. If trigger is nil, an inert zero-size anchor node is created and
// returned for placement; if open is nil, an internal signal is created and
// trigger clicks toggle the bubble. With a caller-supplied open signal, trigger
// activation is left to the caller unless ToggleOnClick is set.
//
// Confirm and cancel buttons use stable keys "ui-popconfirm-confirm" and
// "ui-popconfirm-cancel". The bubble uses the core Popover contract for
// placement, outside presses, Escape, focus loss, and owner cleanup. A nil or
// disabled component stays closed even when the caller sets its open signal.
func Popconfirm(trigger *ui.Node, open *ui.Signal[bool], opts PopconfirmOptions) *ui.Node {
	if trigger == nil {
		trigger = ui.Column()
	}
	internal := open == nil
	if internal {
		open = ui.NewSignal(false)
	}
	if opts.Disabled {
		trigger.Disabled(true)
		open = ui.NewSignal(false)
	}
	if internal || opts.ToggleOnClick {
		trigger.OnClick(func() {
			if opts.Disabled {
				return
			}
			open.Set(!open.Peek())
		})
	}
	m := ui.DefaultTheme.Metrics
	confirmLabel := opts.ConfirmLabel
	if confirmLabel == "" {
		confirmLabel = "Confirm"
	}
	cancelLabel := opts.CancelLabel
	if cancelLabel == "" {
		cancelLabel = "Cancel"
	}
	width := opts.Width
	if width <= 0 {
		width = 280
	}
	trigger.Popover(open, ui.PopoverOptions{
		Placement:           opts.Placement,
		Width:               width,
		Offset:              opts.Offset,
		DisableOutsideClose: opts.DisableOutsideClose,
		DisableEscapeClose:  opts.DisableEscapeClose,
		OnClose: func(reason ui.PopoverCloseReason) {
			if (reason == ui.PopoverClosedEscape || reason == ui.PopoverClosedOutsidePress) && opts.OnCancel != nil {
				opts.OnCancel()
			}
			if opts.OnClose != nil {
				opts.OnClose(reason)
			}
		},
	}, func() {
		root := ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM)
		root.Children(func() {
			if opts.Title != "" {
				ui.Text(opts.Title).Key(popconfirmTitleKey).Bold().
					FontSize(m.FontSizeBody).Foreground(ui.ThemeText)
			}
			if opts.Description != "" {
				ui.Wrap(opts.Description).Key(popconfirmDescriptionKey).
					FontSize(m.FontSizeBody).Foreground(ui.ThemeMuted)
			}
			footer := ui.Row().FillWidth().Justify(ui.JustifyEnd).Align(ui.AlignCenter).Gap(m.SpaceSM)
			footer.Children(func() {
				ui.Button(cancelLabel).Key(popconfirmCancelKey).OnClick(func() {
					if opts.OnCancel != nil {
						opts.OnCancel()
					}
					if open.Peek() {
						open.Set(false)
					}
				})
				confirm := ui.PrimaryButton(confirmLabel)
				if opts.Destructive {
					confirm = ui.Button(confirmLabel).Background(ui.ThemeError).Foreground(ui.ThemeOnAccent)
				}
				confirm.Key(popconfirmConfirmKey).
					Disabled(opts.ConfirmDisabled).
					OnClick(func() {
						if opts.OnConfirm != nil {
							opts.OnConfirm()
						}
						if open.Peek() {
							open.Set(false)
						}
					})
			})
		})
	})
	return trigger
}
