//go:build darwin && !ios

package macos

// Pasteboard bridges the general NSPasteboard to ui.Clipboard for Cmd+C/X/V.
type Pasteboard struct{}

// ReadText returns the general pasteboard's UTF-8 plain text, or "".
func (Pasteboard) ReadText() string {
	load()
	var out string
	withPool(func() {
		pb := send(class("NSPasteboard"), "generalPasteboard")
		typ := nsString("public.utf8-plain-text")
		defer release(typ)
		out = goString(send(pb, "stringForType:", uintptr(typ)))
	})
	return out
}

// WriteText replaces the general pasteboard contents with text.
func (Pasteboard) WriteText(text string) {
	load()
	withPool(func() {
		pb := send(class("NSPasteboard"), "generalPasteboard")
		send(pb, "clearContents")
		typ := nsString("public.utf8-plain-text")
		defer release(typ)
		str := nsString(text)
		defer release(str)
		send(pb, "setString:forType:", uintptr(str), uintptr(typ))
	})
}
