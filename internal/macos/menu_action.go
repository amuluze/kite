//go:build darwin && !ios

package macos

import "github.com/amuluze/kite/ui"

// PerformMenuAction dispatches a built-in menu command to the engine callback
// of the key window, falling back to the main window or the most recent open
// window that handles menu actions. Returns whether a window handled it.
func (a *App) PerformMenuAction(action ui.MenuAction) bool {
	if a == nil {
		return false
	}
	if a.app != 0 {
		for _, name := range [2]string{"keyWindow", "mainWindow"} {
			w := send(a.app, name)
			if w == 0 {
				continue
			}
			if v, ok := windowStates.Load(uintptr(w)); ok {
				win := v.(*Window)
				if invokeWindowMenuAction(win, action) {
					return true
				}
			}
		}
	}
	a.mu.Lock()
	windows := append([]*Window(nil), a.windows...)
	a.mu.Unlock()
	for i := len(windows) - 1; i >= 0; i-- {
		if invokeWindowMenuAction(windows[i], action) {
			return true
		}
	}
	return false
}

func invokeWindowMenuAction(w *Window, action ui.MenuAction) bool {
	if w == nil || w.closed.Load() || w.state == nil || w.state.callbacks.OnMenuAction == nil {
		return false
	}
	w.state.callbacks.OnMenuAction(action)
	return true
}

// CanPerformMenuAction reports whether a built-in menu command is currently
// available on an open window's focused text widget (side-effect-free).
func (a *App) CanPerformMenuAction(action ui.MenuAction) bool {
	if a == nil {
		return false
	}
	if a.app != 0 {
		for _, name := range [2]string{"keyWindow", "mainWindow"} {
			w := send(a.app, name)
			if w == 0 {
				continue
			}
			if v, ok := windowStates.Load(uintptr(w)); ok {
				if invokeWindowCanMenuAction(v.(*Window), action) {
					return true
				}
			}
		}
	}
	a.mu.Lock()
	windows := append([]*Window(nil), a.windows...)
	a.mu.Unlock()
	for i := len(windows) - 1; i >= 0; i-- {
		if invokeWindowCanMenuAction(windows[i], action) {
			return true
		}
	}
	return false
}

func invokeWindowCanMenuAction(w *Window, action ui.MenuAction) bool {
	if w == nil || w.closed.Load() || w.state == nil || w.state.callbacks.OnCanMenuAction == nil {
		return false
	}
	return w.state.callbacks.OnCanMenuAction(action)
}
