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
