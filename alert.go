package kite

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
