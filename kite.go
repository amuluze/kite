// Package kite is a native desktop framework for macOS written in pure Go
// with no cgo. It combines MyGo 1.0's one-time views and signals with Viva's
// typed, reflection-free components and CPU fallback rendering.
package kite

import "github.com/amuluze/kite/ui"

// Config configures a window.
type Config struct {
	// Title is the window title shown in the title bar.
	Title string
	// Width and Height are the initial content size in points. Zero uses
	// 720x480.
	Width, Height int
	// Resizable allows the user to resize the window.
	Resizable bool
	// Background is the window background color. Zero uses the default theme
	// background.
	Background ui.Color
}
