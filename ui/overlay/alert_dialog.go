package overlay

import "github.com/amuluze/kite/ui"

const (
	alertDialogConfirmKey     = "ui-alert-dialog-confirm"
	alertDialogCancelKey      = "ui-alert-dialog-cancel"
	alertDialogDescriptionKey = "ui-alert-dialog-description"
)

// AlertDialogOptions configures a modal AlertDialog.
type AlertDialogOptions struct {
	// Title is rendered as the dialog heading when non-empty.
	Title string
	// Description is rendered as the main body text when non-empty. Long text
	// wraps inside the dialog card.
	Description string
	// Body optionally declares custom content rendered below Description.
	Body func()
	// ConfirmLabel is the confirm button label (default "Confirm").
	ConfirmLabel string
	// CancelLabel is the cancel button label (default "Cancel").
	CancelLabel string
	// Destructive styles the confirm button with the ThemeError token.
	Destructive bool
	// HideCancel omits the cancel button. Escape and scrim policies still apply.
	HideCancel bool
	// Width is the dialog card width in points (<= 0 defaults to 420).
	Width float64
	// DisableEscape prevents Escape from closing the dialog.
	DisableEscape bool
	// CloseOnScrim closes the dialog when pressing the dimmed scrim outside the
	// card. The scrim is always modal and swallows background presses.
	CloseOnScrim bool
	// OnConfirm runs when the confirm button is activated. The dialog then
	// closes unless the callback already closed it.
	OnConfirm func()
	// OnCancel runs when the cancel button, Escape, or the closing scrim is used.
	OnCancel func()
	// OnClose receives every dialog close reason after the open signal has been
	// updated. Programmatic closes do not invoke OnCancel.
	OnClose func(ui.DialogCloseReason)
}

// AlertDialog mounts a modal confirmation or warning dialog bound
// to open and returns the host node to place in the layout. The host renders no
// visible content itself; the modal card appears above page content while open
// is true.
//
// The dialog uses the core Dialog contract for modal focus trapping, Escape and
// scrim policies, focus restoration, and owner-scope teardown. Confirm and cancel
// buttons use stable keys "ui-alert-dialog-confirm" and "ui-alert-dialog-cancel"
// for automation and tests. A nil open signal returns an inert host node.
func AlertDialog(open *ui.Signal[bool], opts AlertDialogOptions) *ui.Node {
	host := ui.Column()
	if open == nil {
		return host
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
		width = 420
	}
	dialogOpts := ui.DialogOptions{
		Title:           opts.Title,
		Width:           width,
		DisableEscape:   opts.DisableEscape,
		CloseOnScrim:    opts.CloseOnScrim,
		HideCloseButton: true,
		OnClose: func(reason ui.DialogCloseReason) {
			if (reason == ui.DialogClosedEscape || reason == ui.DialogClosedScrim) && opts.OnCancel != nil {
				opts.OnCancel()
			}
			if opts.OnClose != nil {
				opts.OnClose(reason)
			}
		},
	}
	host.Dialog(open, dialogOpts, func() {
		root := ui.Column().FillWidth().Align(ui.AlignStretch).Gap(m.SpaceMD)
		root.Children(func() {
			if opts.Description != "" {
				ui.Wrap(opts.Description).Key(alertDialogDescriptionKey).
					Foreground(ui.ThemeText).FontSize(m.FontSizeBody)
			}
			if opts.Body != nil {
				opts.Body()
			}
			footer := ui.Row().FillWidth().Justify(ui.JustifyEnd).Align(ui.AlignCenter).Gap(m.SpaceSM)
			footer.Children(func() {
				if !opts.HideCancel {
					ui.Button(cancelLabel).Key(alertDialogCancelKey).OnClick(func() {
						if opts.OnCancel != nil {
							opts.OnCancel()
						}
						if open.Peek() {
							open.Set(false)
						}
					})
				}
				confirm := ui.PrimaryButton(confirmLabel)
				if opts.Destructive {
					confirm = ui.Button(confirmLabel).Background(ui.ThemeError).Foreground(ui.ThemeOnAccent)
				}
				confirm.Key(alertDialogConfirmKey).OnClick(func() {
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
	return host
}
