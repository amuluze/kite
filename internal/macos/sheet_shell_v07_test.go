//go:build darwin && !ios

package macos

import (
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

func pendingSheetCount() int {
	sheetMu.Lock()
	defer sheetMu.Unlock()
	return len(pendingSheets)
}

func runV07NativeShellSmoke(a *App, pumpRunLoop func(float64)) error {
	caretsPainted := 0
	cb := Callbacks{
		OnPaint: func(ctx uintptr, w, h, s float64) { caretsPainted++ },
	}
	sw, err := a.NewWindow(WindowOptions{Title: "V07Shell", Width: 420, Height: 300, Resizable: true}, cb)
	if err != nil {
		return fmt.Errorf("create v07 smoke window: %w", err)
	}
	defer func() {
		if !sw.Closed() {
			sw.Close()
			pumpRunLoop(0.05)
		}
	}()
	// Order in behind other windows without key focus or app activation.
	send(sw.ns, "orderBack:", 0)
	pumpRunLoop(0.05)

	// 1) Window shell geometry, opacity, alwaysOnTop, size.
	if err := sw.SetPosition(180, 140); err != nil {
		return err
	}
	px, py := sw.Position()
	if math.Abs(px-180) > 2 || math.Abs(py-140) > 2 {
		return fmt.Errorf("native Position after SetPosition(180,140) = (%v,%v)", px, py)
	}
	sw.Resize(460, 320)
	cw, ch := sw.ContentSize()
	if math.Abs(cw-460) > 2 || math.Abs(ch-320) > 2 {
		return fmt.Errorf("native ContentSize after Resize = (%v,%v)", cw, ch)
	}
	if err := sw.SetAlwaysOnTop(true); err != nil || !sw.IsAlwaysOnTop() {
		return fmt.Errorf("SetAlwaysOnTop(true) did not apply: err=%v isTop=%v", err, sw.IsAlwaysOnTop())
	}
	_ = sw.SetAlwaysOnTop(false)
	if sw.IsAlwaysOnTop() {
		return fmt.Errorf("SetAlwaysOnTop(false) did not reset level")
	}
	if err := sw.SetOpacity(0.5); err != nil || math.Abs(sw.Opacity()-0.5) > 0.01 {
		return fmt.Errorf("SetOpacity(0.5) failed: err=%v val=%v", err, sw.Opacity())
	}
	_ = sw.SetOpacity(1)
	sw.Hide()
	sw.Show()
	sw.Center()
	_ = sw.SetFullscreen(false) // already not fullscreen: must be a clean no-op

	// 2) Non-blocking AlertSheet: returns immediately, does not enter runModal;
	// programmatically end via AppKit endSheet:returnCode: with second button code.
	start := time.Now()
	ach, err := sw.AlertSheet(AlertSpec{Title: "Sheet Q", Message: "Pick", Buttons: []string{"First", "Second"}})
	if err != nil {
		return fmt.Errorf("AlertSheet error: %w", err)
	}
	// Wall-clock ceiling guards against a regression to a blocking modal loop
	// (which would never return without user input); allow headroom for shared CI
	// runners where AppKit window-server round trips can exceed 1s under load.
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		return fmt.Errorf("AlertSheet blocked caller stack for %v", elapsed)
	}
	pumpRunLoop(0.08)
	attached := send(sw.ns, "attachedSheet")
	if attached == 0 {
		return fmt.Errorf("AlertSheet did not attach an NSWindow sheet to parent")
	}
	select {
	case v := <-ach:
		return fmt.Errorf("AlertSheet delivered result %d before user/sheet completion", v)
	default:
	}
	send(sw.ns, "endSheet:returnCode:", uintptr(attached), 1001) // NSAlertFirstButtonReturn + 1
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pumpRunLoop(0.02)
		select {
		case idx, ok := <-ach:
			if !ok || idx != 1 {
				return fmt.Errorf("AlertSheet result idx=%d ok=%v, want 1", idx, ok)
			}
			if _, openAgain := <-ach; openAgain {
				return fmt.Errorf("AlertSheet channel was not closed after delivery")
			}
			goto alertDone
		default:
		}
	}
	return fmt.Errorf("AlertSheet channel did not receive result after endSheet")

alertDone:
	if pendingSheetCount() != 0 {
		return fmt.Errorf("pendingSheets map leaked %d entries after alert sheet completion", pendingSheetCount())
	}

	// 3) SaveDialogSheet: verify non-blocking open + cancel result, then open again and set URL and end with OK.
	sch, err := sw.SaveDialogSheet(DialogSpec{Title: "Save Sheet", FileName: "v07-save.txt", Extensions: []string{".txt"}, CanCreateDirectories: true})
	if err != nil {
		return fmt.Errorf("SaveDialogSheet error: %w", err)
	}
	pumpRunLoop(0.08)
	sAtt := send(sw.ns, "attachedSheet")
	if sAtt == 0 {
		return fmt.Errorf("SaveDialogSheet did not attach")
	}
	send(sw.ns, "endSheet:returnCode:", uintptr(sAtt), 0) // NSModalResponseCancel = 0
	res := <-sch
	if res.Err != nil || res.Path != "" || res.Paths != nil {
		return fmt.Errorf("cancelled SaveDialogSheet returned unexpected result %+v", res)
	}

	// Save with OK code and explicit file URL set programmatically on panel -> Path reported without writing file.
	sch2, err := sw.SaveDialogSheet(DialogSpec{Title: "Save Sheet 2", FileName: "v07-target.txt"})
	if err != nil {
		return fmt.Errorf("SaveDialogSheet 2 error: %w", err)
	}
	pumpRunLoop(0.08)
	sheetWin2 := send(sw.ns, "attachedSheet")
	if sheetWin2 == 0 {
		return fmt.Errorf("SaveDialogSheet 2 not attached")
	}
	// Use public NSSavePanel nameFieldStringValue to choose target name, read its URL and complete with OK.
	var panelObj id
	sheetMu.Lock()
	for _, ps := range pendingSheets {
		if ps.kind == sheetKindSave {
			panelObj = ps.modalObj
			break
		}
	}
	sheetMu.Unlock()
	if panelObj == 0 {
		return fmt.Errorf("pending save panel entry missing")
	}
	nf := nsString("v07-target.txt")
	send(panelObj, "setNameFieldStringValue:", uintptr(nf))
	release(nf)
	pumpRunLoop(0.03)
	wantPath := goString(send(send(panelObj, "URL"), "path"))
	if wantPath == "" {
		return fmt.Errorf("NSSavePanel URL path empty after setting name field")
	}
	send(sw.ns, "endSheet:returnCode:", uintptr(sheetWin2), modalResponseOK)
	res2 := <-sch2
	if res2.Err != nil {
		return fmt.Errorf("OK SaveDialogSheet err=%v", res2.Err)
	}
	if res2.Path != wantPath || res2.Path == "" {
		return fmt.Errorf("SaveDialogSheet OK Path = %q, want %q", res2.Path, wantPath)
	}
	if pendingSheetCount() != 0 {
		return fmt.Errorf("pendingSheets not empty after save sheets: %d", pendingSheetCount())
	}

	// 4) Parent window closes before user responds -> sheet channel gets -1 and closes; zero pending leak.
	sw2, err := a.NewWindow(WindowOptions{Title: "V07ParentClose", Width: 300, Height: 200}, cb)
	if err != nil {
		return err
	}
	send(sw2.ns, "orderBack:", 0)
	pch, err := sw2.AlertSheet(AlertSpec{Title: "Doomed", Buttons: []string{"OK"}})
	if err != nil {
		return err
	}
	pumpRunLoop(0.06)
	sw2.Close()
	pumpRunLoop(0.1)
	idx, ok := <-pch
	if !ok || idx != -1 {
		return fmt.Errorf("parent-close AlertSheet got idx=%v ok=%v, want (-1, true)", idx, ok)
	}
	if _, open := <-pch; open {
		return fmt.Errorf("parent-close AlertSheet channel still open")
	}
	if pendingSheetCount() != 0 {
		return fmt.Errorf("pendingSheets leaked after parent close: %d", pendingSheetCount())
	}

	// 5) Child/sheet KiteView IME candidate rect: a focused TextInput on a child KiteView
	// must produce a non-degenerate screen rect from firstRectForCharacterRange.
	sig := ui.NewSignal("")
	var inputRef *ui.Node
	engChild := ui.NewEngine(func() {
		ui.Column().Pad(16).Children(func() {
			inputRef = ui.TextInput(sig).Width(240).Height(32).Key("modal-ime")
		})
	}, 360, 200)
	engChild.SetTheme(ui.DefaultTheme)
	engChild.SetTextMeasurer(TextMeasurer{})
	engChild.SetClipboard(Pasteboard{})
	cWin, err := a.newWindow(WindowOptions{Title: "V07IMEChild", Width: 360, Height: 200, Background: ui.DefaultTheme.Background}, Callbacks{
		OnPaint: func(ctx uintptr, w, h, s float64) {
			PaintScene(ctx, w, h, engChild.Scene(w, h, s))
		},
		OnKey: func(ev ui.KeyEvent) { engChild.HandleKey(ev) },
		OnCaretRect: func() (float64, float64, float64, float64, bool) {
			r, ok := engChild.FocusedCaretRect()
			return r.X, r.Y, r.W, r.H, ok
		},
	}, false)
	if err != nil {
		return err
	}
	defer func() {
		engChild.Close()
		if !cWin.Closed() {
			cWin.Close()
			pumpRunLoop(0.05)
		}
	}()
	_ = engChild.Scene(360, 200, 1)
	inputRef.Focus()
	_ = engChild.Scene(360, 200, 1)
	pumpRunLoop(0.05)
	var firstRectFnLocal func(obj id, s objc.SEL, r NSRange, actual *NSRange) cgRect
	purego.RegisterFunc(&firstRectFnLocal, msgSendForStructResult(unsafe.Sizeof(cgRect{})))
	sr := NSRange{Location: 0, Length: 0}
	caretScreen := firstRectFnLocal(cWin.view, sel("firstRectForCharacterRange:actualRange:"), sr, nil)
	if caretScreen.W <= 0 || caretScreen.H <= 0 {
		return fmt.Errorf("child KiteView firstRectForCharacterRange returned degenerate rect %+v", caretScreen)
	}
	if err := runV07DesktopIntegrationSmoke(a, sw, pumpRunLoop); err != nil {
		return err
	}

	// 6) App deactivation / window resign-key delegate callbacks fire OnFocusLoss (CancelActiveGestures).
	lossCalls := 0
	fw, err := a.newWindow(WindowOptions{Title: "V07Focus", Width: 200, Height: 150}, Callbacks{
		OnFocusLoss: func() { lossCalls++ },
	}, false)
	if err != nil {
		return err
	}
	send(a.delegate, "applicationDidResignActive:", 0)
	if lossCalls != 1 {
		fw.Close()
		pumpRunLoop(0.05)
		return fmt.Errorf("applicationDidResignActive: did not fire OnFocusLoss on open windows: %d", lossCalls)
	}
	fw.Close()
	pumpRunLoop(0.05)

	// 7) Fullscreen deterministic smoke (no visible Space switch on developer desktop / headless CI):
	// IsFullscreen reflects styleMask, SetFullscreen(false) when already non-fullscreen is a clean no-op,
	// closed window returns error, and NSWindow implements toggleFullScreen:.
	fsw, err := a.newWindow(WindowOptions{Title: "V07FS", Width: 360, Height: 240, Resizable: true}, Callbacks{}, false)
	if err != nil {
		return err
	}
	if fsw.IsFullscreen() {
		fsw.Close()
		return fmt.Errorf("new non-fullscreen window reports IsFullscreen=true")
	}
	if err := fsw.SetFullscreen(false); err != nil || fsw.IsFullscreen() {
		fsw.Close()
		return fmt.Errorf("SetFullscreen(false) on non-fullscreen window should be clean no-op, err=%v", err)
	}
	if !sendBool(fsw.ns, "respondsToSelector:", uintptr(sel("toggleFullScreen:"))) {
		fsw.Close()
		return fmt.Errorf("NSWindow does not respond to toggleFullScreen:")
	}
	fsw.Close()
	pumpRunLoop(0.05)
	if err := fsw.SetFullscreen(true); err == nil {
		return fmt.Errorf("SetFullscreen(true) on closed window must return error")
	}

	// 8) Real main-thread a.SetMenu generation bump and old tag removal on NSApplication.
	genBeforeSetMenu := a.MenuGeneration()
	if err := a.SetMenu([]MenuSpec{{Title: "Live", Items: []MenuItemSpec{{Title: "M1", Key: "live1", OnClick: func() {}}}}}); err != nil {
		return err
	}
	if a.MenuGeneration() == genBeforeSetMenu || !a.HasMenuItemKey(a.MenuGeneration(), "live1") {
		return fmt.Errorf("SetMenu on main thread did not bump generation or register Key mapping")
	}
	if err := a.SetMenu(nil); err != nil {
		return err
	}
	if a.HasMenuItemKey(a.MenuGeneration(), "live1") {
		return fmt.Errorf("old menu Key mapping leaked after SetMenu(nil)")
	}

	_ = caretsPainted
	return nil
}
