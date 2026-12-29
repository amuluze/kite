package app

import "github.com/amuluze/kite/ui"

// FileDialogOptions configures native open and save file dialogs.
// Extensions are file extensions with or without a leading dot (for example
// "png" or ".md"); an empty slice disables file-type filtering. Directory, when
// non-empty, is the initial directory path.
type FileDialogOptions struct {
	Title      string
	Message    string
	Prompt     string
	Directory  string
	FileName   string   // default/initial file name in the panel's name field
	Extensions []string // allowed file extensions, e.g. []string{"png", ".md"}

	// AllowMultiple lets OpenFile return multiple selected paths.
	AllowMultiple bool
	// AllowDirectories lets OpenFile choose directories (and files).
	AllowDirectories bool
	// CanCreateDirectories lets SaveFile create new folders in the panel.
	CanCreateDirectories bool
}

// FileSheetResult is delivered on the channel returned by OpenFileSheet or
// SaveFileSheet. For OpenFileSheet Paths holds chosen files (multiple when
// AllowMultiple is true); for SaveFileSheet Path holds the destination path.
// Err is nil on cancel; an empty result with nil Err means the user cancelled.
type FileSheetResult struct {
	Paths []string
	Path  string
	Err   error
}

// AlertStyle selects the icon/tone of a native NSAlert dialog.
type AlertStyle uint8

const (
	// AlertInfo shows an informational alert (default).
	AlertInfo AlertStyle = iota
	// AlertWarning shows a warning alert.
	AlertWarning
	// AlertCritical shows a critical alert.
	AlertCritical
)

// AlertOptions configures a native modal alert shown by Window.Alert.
// Buttons are in declaration/index order; Buttons[0] (returned index 0) is the
// default Return-key button, which macOS typically places on the trailing
// edge. An empty Buttons slice uses "OK".
type AlertOptions struct {
	Title   string
	Message string
	Buttons []string
	Style   AlertStyle
}

// FormModalOptions configures a window-modal custom form dialog backed by its
// own ui.Engine on an NSPanel/NSWindow sheet. The dialog shares the parent
// window's theme, text measurer and clipboard, and its engine is closed
// (disposing its v0.1 owner tree) when the dialog closes.
type FormModalOptions struct {
	Title  string
	Width  int // content width in points (default 420 when <= 0)
	Height int // content height in points (default 260 when <= 0)
	// View builds custom form content above the Cancel/Confirm button row.
	View func()
	// ConfirmLabel is the default confirm button label (default "OK").
	// Pressing Enter (without Shift) triggers confirm.
	ConfirmLabel string
	// CancelLabel is the cancel button label (default "Cancel").
	// Pressing Escape triggers cancel.
	CancelLabel string
	// OnClose runs once on the main thread after the modal finishes with the
	// confirmed flag (true for Confirm/Enter, false for Cancel/Escape/Close).
	OnClose func(confirmed bool)
}

// FormModalHandle controls a non-blocking form modal and observes its result.
// Methods are safe to call with nil receivers.
type FormModalHandle struct {
	closeCancelFn func()
	doneCh        chan bool
	eng           *ui.Engine
}

// Engine returns the form modal's child UI engine (nil on zero/nil handle). The
// child engine is closed automatically when the modal closes or finishes; normal
// application state should be bound through signals in FormModalOptions.View
// rather than driven through this handle, which is mainly for automation/inspection.
func (h *FormModalHandle) Engine() *ui.Engine {
	if h == nil {
		return nil
	}
	return h.eng
}

// Close dismisses the form modal as cancelled (confirmed = false). Calling
// Close after the modal already closed is a no-op.
func (h *FormModalHandle) Close() {
	if h == nil || h.closeCancelFn == nil {
		return
	}
	h.closeCancelFn()
}

// Done returns a buffered receive-only channel that receives the final
// confirmed result exactly once and is then closed.
func (h *FormModalHandle) Done() <-chan bool {
	if h == nil {
		return nil
	}
	return h.doneCh
}

// formModalView is the pure ui view for a form modal (unit-testable with Tester).
func formModalView(opts FormModalOptions, closeFn func(bool)) func() {
	confirmLabel := opts.ConfirmLabel
	if confirmLabel == "" {
		confirmLabel = "OK"
	}
	cancelLabel := opts.CancelLabel
	if cancelLabel == "" {
		cancelLabel = "Cancel"
	}
	return func() {
		var rootCol *ui.Node
		rootCol = ui.Column().Fill().Pad(14).Gap(10).Focusable().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == "Escape" {
				closeFn(false)
				return true
			}
			if ev.Key == "Enter" && ev.Mods&ui.ModShift == 0 {
				closeFn(true)
				return true
			}
			return false
		}).Children(func() {
			if opts.View != nil {
				opts.View()
			}
			ui.Row().Justify(ui.JustifyEnd).Gap(8).Children(func() {
				ui.Button(cancelLabel).Key("form-modal-cancel").OnClick(func() { closeFn(false) })
				ui.PrimaryButton(confirmLabel).Key("form-modal-confirm").OnClick(func() { closeFn(true) })
			})
		})
		// Focus the root column on mount so Escape/Enter bubble even before
		// the user clicks any child widget; children can still take focus later.
		ui.NewEffect(func() {
			rootCol.Focus()
		})
	}
}
