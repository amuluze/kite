//go:build darwin && !ios

package macos

import (
	"errors"
	"strings"
)

// DialogSpec holds native panel parameters shared by open and save dialogs.
type DialogSpec struct {
	Title                string
	Message              string
	Prompt               string
	Directory            string
	FileName             string
	Extensions           []string
	AllowMultiple        bool
	AllowDirectories     bool
	CanCreateDirectories bool
}

func boolArg(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// normalizeDialogExts trims whitespace and leading dots from extensions,
// skips empty entries, lowercases them, and de-duplicates preserving order.
// Returns nil when nothing remains (meaning "no type filter").
func normalizeDialogExts(exts []string) []string {
	if len(exts) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(exts))
	var out []string
	for _, ext := range exts {
		e := strings.ToLower(strings.TrimLeft(strings.TrimSpace(ext), "."))
		if e == "" || seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, e)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func setOptionalText(target id, setter, text string) {
	if text == "" {
		return
	}
	s := nsString(text)
	send(target, setter, uintptr(s))
	release(s)
}

func configureDialogPanel(panel id, spec DialogSpec) {
	withPool(func() {
		setOptionalText(panel, "setTitle:", spec.Title)
		setOptionalText(panel, "setMessage:", spec.Message)
		setOptionalText(panel, "setPrompt:", spec.Prompt)
		if spec.Directory != "" {
			s := nsString(spec.Directory)
			u := send(class("NSURL"), "fileURLWithPath:", uintptr(s))
			release(s)
			if u != 0 {
				send(panel, "setDirectoryURL:", uintptr(u))
			}
		}
		exts := normalizeDialogExts(spec.Extensions)
		if len(exts) > 0 {
			arr := send(class("NSMutableArray"), "array")
			for _, e := range exts {
				es := nsString(e)
				send(arr, "addObject:", uintptr(es))
				release(es)
			}
			send(panel, "setAllowedFileTypes:", uintptr(arr))
		}
		if spec.FileName != "" {
			setOptionalText(panel, "setNameFieldStringValue:", spec.FileName)
		}
	})
}

func dialogPathsFromArray(arr id) []string {
	if arr == 0 {
		return nil
	}
	n := sendInt(arr, "count")
	paths := make([]string, 0, n)
	for i := 0; i < n; i++ {
		item := send(arr, "objectAtIndex:", uintptr(i))
		if item == 0 {
			continue
		}
		u := send(item, "path")
		if p := goString(u); p != "" {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	return paths
}

const modalResponseOK = 1

// OpenDialog shows an application-modal NSOpenPanel on the main thread. On
// cancel it returns (nil, false, nil).
func (w *Window) OpenDialog(spec DialogSpec) ([]string, bool, error) {
	if w == nil || w.ns == 0 {
		return nil, false, errors.New("kite: window not available")
	}
	if w.closed.Load() {
		return nil, false, errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return nil, false, errors.New("kite: OpenDialog must be called on the main thread")
	}
	panel := send(class("NSOpenPanel"), "openPanel")
	if panel == 0 {
		return nil, false, errors.New("kite: NSOpenPanel creation failed")
	}
	retain(panel)
	defer release(panel)
	configureDialogPanel(panel, spec)
	// Open-specific toggles run after name field setup to avoid any resets.
	send(panel, "setCanChooseFiles:", 1)
	send(panel, "setCanChooseDirectories:", boolArg(spec.AllowDirectories))
	send(panel, "setAllowsMultipleSelection:", boolArg(spec.AllowMultiple))

	if sendInt(panel, "runModal") != modalResponseOK {
		return nil, false, nil
	}
	paths := dialogPathsFromArray(send(panel, "URLs"))
	if len(paths) == 0 {
		return nil, false, nil
	}
	return paths, true, nil
}

// SaveDialog shows an application-modal NSSavePanel on the main thread. On
// cancel it returns ("", false, nil).
func (w *Window) SaveDialog(spec DialogSpec) (string, bool, error) {
	if w == nil || w.ns == 0 {
		return "", false, errors.New("kite: window not available")
	}
	if w.closed.Load() {
		return "", false, errors.New("kite: window is closed")
	}
	if !isMainThread() {
		return "", false, errors.New("kite: SaveDialog must be called on the main thread")
	}
	panel := send(class("NSSavePanel"), "savePanel")
	if panel == 0 {
		return "", false, errors.New("kite: NSSavePanel creation failed")
	}
	retain(panel)
	defer release(panel)
	configureDialogPanel(panel, spec)
	send(panel, "setCanCreateDirectories:", boolArg(spec.CanCreateDirectories))

	if sendInt(panel, "runModal") != modalResponseOK {
		return "", false, nil
	}
	u := send(panel, "URL")
	if u == 0 {
		return "", false, nil
	}
	path := goString(send(u, "path"))
	if path == "" {
		return "", false, nil
	}
	return path, true, nil
}
