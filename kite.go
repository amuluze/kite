// Package kite is a native desktop framework for macOS written in pure Go
// with no cgo. It combines MyGo 1.0's one-time views and signals with Viva's
// typed, reflection-free components and CPU fallback rendering.
package kite

import "github.com/amuluze/kite/ui"

// ThemeMode selects a window's theme source.
type ThemeMode uint8

const (
	// ThemeSystem follows the macOS light/dark appearance.
	ThemeSystem ThemeMode = iota
	// ThemeLight uses ui.DefaultTheme.
	ThemeLight
	// ThemeDark uses ui.DarkTheme.
	ThemeDark
)

// Config configures a window.
type Config struct {
	// Title is the window title shown in the title bar.
	Title string
	// Width and Height are the initial content size in points. Zero uses
	// 720x480.
	Width, Height int
	// Resizable allows the user to resize the window.
	Resizable bool
	// Background is the window background color. Zero uses the selected theme
	// background and follows system appearance changes.
	Background ui.Color
	// ThemeMode selects the window theme. Zero follows the macOS appearance;
	// ThemeLight and ThemeDark pin the built-in light or dark theme.
	ThemeMode ThemeMode
	// MinWidth and MinHeight are the minimum content size in points. Positive
	// values also clamp initial Width/Height and programmatic Resize.
	MinWidth, MinHeight int
	// OnShouldClose runs on the main thread before a user-initiated close
	// (close button, Cmd+W, or the Close menu item). Return false to cancel
	// closing—for example after showing a confirmation Alert. Programmatic
	// Window.Close() bypasses this hook. Must not call Window.Close().
	OnShouldClose func() bool
	// OnClosed runs once on the main thread after the window has closed.
	OnClosed func()
	// TitleBarStyle selects a standard title bar (default) or a hidden,
	// transparent full-size-content title bar with traffic lights visible.
	TitleBarStyle TitleBarStyle
}
