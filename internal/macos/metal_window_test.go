//go:build darwin && !ios

package macos

import (
	"errors"
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestMetalWindowLifecycleNative(t *testing.T) {
	out, err := runDisplayLinkUnitChildOutput(t, "metal-window-lifecycle")
	if err != nil {
		t.Fatalf("metal window child failed: %v\n%s", err, out)
	}
	t.Logf("metal window child output:\n%s", out)
}

func checkMetalWindowLifecycleNative(a *App) error {
	beforeWin := ResourceStats().WindowRegistry
	bg := ui.NewSignal(ui.RGB(40, 120, 240))
	var eng *ui.Engine
	eng = ui.NewEngine(func() {
		ui.Column().Fill().Pad(16).Gap(12).Children(func() {
			ui.Text("Metal Window Native").FontSize(20).Foreground(ui.RGB(20, 20, 20))
			ui.Column().Width(200).Height(80).Background(bg).Radius(12).Transition(120*1000*1000, ui.TransitionBackground)
		})
	}, 420, 260)
	eng.SetTextMeasurer(TextMeasurer{})
	defer eng.Close()

	var w *Window
	var okMetal []bool
	w, err := a.NewWindow(WindowOptions{Title: "Metal Native", Width: 420, Height: 260}, Callbacks{
		OnPaint: func(ctx uintptr, width, height, scale float64) {
			scene := eng.Scene(width, height, scale)
			ok := w.TryPaintSceneMetal(width, height, scale, scene)
			okMetal = append(okMetal, ok)
			if !ok {
				w.PaintScene(ctx, width, height, scale, scene)
			}
		},
	})
	if err != nil {
		return fmt.Errorf("NewWindow: %w", err)
	}
	_ = okMetal
	_ = errors.New

	if !w.SetMetalRendererEnabled(true) {
		return errors.New("SetMetalRendererEnabled(true) returned false on real window")
	}
	if w.SetMetalRendererEnabled(true) != true {
		return errors.New("idempotent SetMetalRendererEnabled(true) failed")
	}
	w.show()
	pumpMainRunLoop(0.08, func() { eng.DrainPosted(); send(w.view, "displayIfNeeded") })
	if w.metalRenderer == nil || w.metalLayer == 0 {
		return fmt.Errorf("metal objects missing after enable: renderer=%v layer=%x", w.metalRenderer != nil, w.metalLayer)
	}
	if len(okMetal) == 0 || !okMetal[len(okMetal)-1] {
		return fmt.Errorf("drawRect did not present a Metal frame successfully, samples=%v", okMetal)
	}
	// Hidden window must not submit Metal frames.
	w.Hide()
	pumpMainRunLoop(0.03, nil)
	if w.TryPaintSceneMetal(420, 260, 1, eng.Scene(420, 260, 1)) {
		w.Close()
		return errors.New("hidden window submitted Metal frame")
	}
	w.Show()
	// Directly exercise TryPaintSceneMetal success & fallback paths.
	if !w.TryPaintSceneMetal(420, 260, 1, eng.Scene(420, 260, 1)) {
		w.Close()
		return errors.New("TryPaintSceneMetal failed on valid visible window")
	}
	bad := ui.Scene{Width: 420, Height: 260, Ops: []ui.Op{{Kind: ui.OpPopLayer}}}
	if w.TryPaintSceneMetal(420, 260, 1, bad) {
		w.Close()
		return errors.New("unsupported/malformed scene must return false for CG fallback")
	}
	// Idle window: after scene settles, idle pumps must produce 0 new Metal commits.
	w.Show()
	pumpMainRunLoop(0.1, nil)
	idleCommits := w.MetalFrameCommits()
	pumpMainRunLoop(0.2, nil)
	if got := w.MetalFrameCommits(); got != idleCommits {
		w.Close()
		return fmt.Errorf("idle Metal window produced extra commits: before=%d after=%d", idleCommits, got)
	}

	// Disable restores CG cleanly; re-enable works.
	if !w.SetMetalRendererEnabled(false) {
		w.Close()
		return errors.New("SetMetalRendererEnabled(false) failed")
	}
	if !w.SetMetalRendererEnabled(true) {
		w.Close()
		return errors.New("re-enable Metal failed")
	}
	w.Close()
	pumpMainRunLoop(0.05, nil)
	if w.metalRenderer != nil || w.metalLayer != 0 || w.metalView != 0 {
		return fmt.Errorf("window close did not release Metal objects")
	}
	if afterWin := ResourceStats().WindowRegistry; afterWin != beforeWin {
		return fmt.Errorf("window registry leaked: before=%d after=%d", beforeWin, afterWin)
	}
	fmt.Printf("METAL_WINDOW_LIFECYCLE_OK\n")
	return nil
}
