//go:build !darwin || ios

package kite

import (
	"errors"

	"github.com/amuluze/kite/ui"
)

// App is a stub on platforms other than macOS desktop.
type App struct{}

// Window is a stub on platforms other than macOS desktop.
type Window struct{}

var errUnsupported = errors.New("kite: native desktop UI is supported on macOS only")

// NewApp returns a stub application.
func NewApp() *App { return &App{} }

// NewWindow returns an error on unsupported platforms.
func (a *App) NewWindow(cfg Config, view func()) (*Window, error) { return nil, errUnsupported }

// Run returns an error on unsupported platforms.
func (a *App) Run() error { return errUnsupported }

// Quit is a no-op on unsupported platforms.
func (a *App) Quit() {}

// SetMenu returns an unsupported-platform error outside macOS desktop.
func (a *App) SetMenu(menus ...Menu) error { return errUnsupported }

// SetDefaultMenu returns an unsupported-platform error outside macOS desktop.
func (a *App) SetDefaultMenu(enabled bool) error { return errUnsupported }

// DefaultMenuEnabled returns false on unsupported platforms.
func (a *App) DefaultMenuEnabled() bool { return false }

// SetTerminateAfterLastWindowClosed is a no-op on unsupported platforms.
func (a *App) SetTerminateAfterLastWindowClosed(enabled bool) {}

// MenuHandle returns nil on unsupported platforms.
func (a *App) MenuHandle(key string) *MenuHandle { return nil }

// Run returns an error on unsupported platforms.
func Run(cfg Config, view func()) error { return errUnsupported }

// Engine returns nil on unsupported platforms.
func (w *Window) Engine() *ui.Engine { return nil }

// Resize is a no-op on unsupported platforms.
func (w *Window) Resize(width, height int) {}

// SetMinSize is a no-op on unsupported platforms.
func (w *Window) SetMinSize(width, height int) {}

// SetTitleBarStyle is a no-op on unsupported platforms.
func (w *Window) SetTitleBarStyle(style TitleBarStyle) {}

// TitleBarStyle returns TitleBarDefault on unsupported platforms.
func (w *Window) TitleBarStyle() TitleBarStyle { return TitleBarDefault }

// SetTitle is a no-op on unsupported platforms.
func (w *Window) SetTitle(title string) {}

// SetThemeMode is a no-op on unsupported platforms.
func (w *Window) SetThemeMode(mode ThemeMode) {}

// ThemeMode returns ThemeSystem on unsupported platforms.
func (w *Window) ThemeMode() ThemeMode { return ThemeSystem }

// Alert returns an unsupported-platform error outside macOS desktop.
func (w *Window) Alert(opts AlertOptions) (int, error) { return -1, errUnsupported }

// OpenFile returns an unsupported-platform error outside macOS desktop.
func (w *Window) OpenFile(opts FileDialogOptions) ([]string, error) { return nil, errUnsupported }

// SaveFile returns an unsupported-platform error outside macOS desktop.
func (w *Window) SaveFile(opts FileDialogOptions) (string, error) { return "", errUnsupported }

// Close is a no-op on unsupported platforms.
func (w *Window) Close() {}

// Position returns (0, 0) on unsupported platforms.
func (w *Window) Position() (int, int) { return 0, 0 }

// SetPosition is a no-op on unsupported platforms.
func (w *Window) SetPosition(x, y int) {}

// Size returns (0, 0) on unsupported platforms.
func (w *Window) Size() (int, int) { return 0, 0 }

// SetSize is a no-op on unsupported platforms.
func (w *Window) SetSize(width, height int) {}

// Center is a no-op on unsupported platforms.
func (w *Window) Center() {}

// Minimize is a no-op on unsupported platforms.
func (w *Window) Minimize() {}

// Zoom is a no-op on unsupported platforms.
func (w *Window) Zoom() {}

// IsFullscreen returns false on unsupported platforms.
func (w *Window) IsFullscreen() bool { return false }

// SetFullscreen is a no-op on unsupported platforms.
func (w *Window) SetFullscreen(full bool) {}

// SetAlwaysOnTop is a no-op on unsupported platforms.
func (w *Window) SetAlwaysOnTop(on bool) {}

// SetOpacity is a no-op on unsupported platforms.
func (w *Window) SetOpacity(alpha float64) {}

// Show is a no-op on unsupported platforms.
func (w *Window) Show() {}

// Hide is a no-op on unsupported platforms.
func (w *Window) Hide() {}

// Focus is a no-op on unsupported platforms.
func (w *Window) Focus() {}

// SaveWindowFrame returns an unsupported-platform error outside macOS.
func (w *Window) SaveWindowFrame(path string) error { return errUnsupported }

// RestoreWindowFrame returns an unsupported-platform error outside macOS.
func (w *Window) RestoreWindowFrame(path string) error { return errUnsupported }

// AlertSheet returns an unsupported-platform error outside macOS.
func (w *Window) AlertSheet(opts AlertOptions) (<-chan int, error) { return nil, errUnsupported }

// OpenFileSheet returns an unsupported-platform error outside macOS.
func (w *Window) OpenFileSheet(opts FileDialogOptions) (<-chan FileSheetResult, error) {
	return nil, errUnsupported
}

// SaveFileSheet returns an unsupported-platform error outside macOS.
func (w *Window) SaveFileSheet(opts FileDialogOptions) (<-chan FileSheetResult, error) {
	return nil, errUnsupported
}

// ShowFormModal returns an unsupported-platform error outside macOS.
func (w *Window) ShowFormModal(opts FormModalOptions) (*FormModalHandle, error) {
	return nil, errUnsupported
}

// NewStatusItem returns an unsupported-platform error outside macOS.
func (a *App) NewStatusItem(opts StatusItemOptions) (*StatusItem, error) {
	return nil, errUnsupported
}

// Notify returns an unsupported-platform error outside macOS.
func (a *App) Notify(opts NotifyOptions) error { return errUnsupported }

// NotificationAuthorizationStatus returns an unsupported-platform error outside macOS.
func (a *App) NotificationAuthorizationStatus() (<-chan NotificationAuthResult, error) {
	return nil, errUnsupported
}

// RequestNotificationAuthorization returns an unsupported-platform error outside macOS.
func (a *App) RequestNotificationAuthorization() (<-chan NotificationAuthResult, error) {
	return nil, errUnsupported
}

// StartFileDrag returns an unsupported-platform error outside macOS.
func (w *Window) StartFileDrag(paths []string) error { return errUnsupported }

// StartFileDragWithPreview returns an unsupported-platform error outside macOS.
func (w *Window) StartFileDragWithPreview(paths []string, previewText string) error {
	return errUnsupported
}

// PickColor returns an unsupported-platform error outside macOS.
func (w *Window) PickColor(initial ui.Color, onChange func(ui.Color)) error {
	return errUnsupported
}
