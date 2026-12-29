// Package app provides Kite's native desktop application and window shell for macOS, written in pure Go
// with no cgo. It combines MyGo 1.0 beta's one-time views and signals with
// Viva-inspired component chaining and theme tokens, drawn directly with
// CoreGraphics and CoreText through a purego AppKit backend.
package app

import (
	"runtime/debug"
	"strings"

	"github.com/amuluze/kite/ui"
)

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
	// DefaultMenu overrides the app-wide default main menu for this window's
	// app when non-nil: true installs DefaultMainMenu(), false installs an
	// empty menu bar. Nil leaves App's setting (default enabled) unchanged.
	DefaultMenu *bool
	// Position sets the initial top-left position in screen points (origin at
	// the primary screen's top-left). Nil centers the window by default.
	Position *Point
	// Center centers the initial window (used when Position is nil).
	Center bool
	// Floating starts the window at the floating always-on-top window level.
	Floating bool
	// DisableAutomaticWindowTabbing overrides macOS automatic window tabbing
	// for the app when non-nil. Nil keeps Kite's default (tabbing disabled).
	DisableAutomaticWindowTabbing *bool
	// TerminateAfterLastWindowClosed overrides NSApplication's
	// applicationShouldTerminateAfterLastWindowClosed policy. Nil keeps the
	// default true (terminate when the last window closes).
	TerminateAfterLastWindowClosed *bool
	// OnLastWindowClosed runs on the main thread when the last open window closes.
	OnLastWindowClosed func()
	// OnReopen runs on the main thread for Dock icon reopen events
	// (applicationShouldHandleReopen). Nil restores existing hidden windows
	// using standard AppKit reopen behavior.
	OnReopen func()
	// OnMagnify runs on trackpad pinch magnification events with view
	// coordinates and the event's magnification delta (scale = 1 + delta).
	OnMagnify func(x, y, magnification float64)
	// OnSwipe runs on trackpad swipe gestures. Nil (default) does not
	// intercept swipe gestures and leaves scrolling untouched.
	OnSwipe func(dir SwipeDirection)
}

// Version is the application version. It can be set at link time with
// -ldflags "-X github.com/amuluze/kite/app.Version=..."; when empty, ResolveVersion
// falls back to the module version recorded by the Go toolchain.
var Version = ""

// ResolveVersion returns a non-empty Version override first, then the main
// module version from debug.ReadBuildInfo (ignoring "(devel)"), and finally
// "dev" for local unversioned builds.
func ResolveVersion() string {
	bi, _ := debug.ReadBuildInfo()
	return resolveVersion(Version, bi)
}

func resolveVersion(override string, bi *debug.BuildInfo) string {
	if s := strings.TrimSpace(override); s != "" {
		return s
	}
	if bi != nil {
		if v := strings.TrimSpace(bi.Main.Version); v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
