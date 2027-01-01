// Package terminal provides an optional character-grid view for terminals and
// other cell-based displays, built only on the public Kite UI API.
//
// The view paints a [Screen] of cells and turns keyboard, paste and
// input-method input into [Driver] calls. It owns no screen data and knows
// nothing about processes or PTYs: the embedder supplies what to show, where
// input goes and, through [Palette] and [Metrics], how cells look.
//
// Every export is Experimental until the package is validated in the gallery
// and a real application.
package terminal
