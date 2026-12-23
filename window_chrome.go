package kite

// TitleBarStyle selects the macOS title bar and content layout mode of a Window.
type TitleBarStyle uint8

const (
	// TitleBarDefault uses a standard opaque macOS title bar (default).
	TitleBarDefault TitleBarStyle = iota
	// TitleBarHidden hides the title bar background and text and lets content
	// extend to the top of the window (NSFullSizeContentViewWindowMask plus
	// transparent title bar), while keeping the standard traffic-light buttons
	// visible. Custom headers should reserve top padding for the traffic lights.
	TitleBarHidden
)
