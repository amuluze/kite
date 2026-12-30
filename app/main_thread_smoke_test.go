//go:build darwin && !ios

package app

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

const rootMainSmokeEnv = "KITE_ROOT_MAIN_SMOKE"

func TestMain(m *testing.M) {
	if os.Getenv(rootMainSmokeEnv) == "1" {
		runtime.LockOSThread()
		if err := runRootMainThreadSmoke(); err != nil {
			fmt.Fprintln(os.Stderr, "KITE_ROOT_SMOKE_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("KITE_ROOT_SMOKE_OK")
		os.Exit(0)
	}
	if os.Getenv(rootMainSmokeEnv) == "off-main-newapp" {
		runtime.LockOSThread()
		if err := runRootOffMainNewAppCheck(); err != nil {
			fmt.Fprintln(os.Stderr, "KITE_ROOT_OFFMAIN_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("KITE_ROOT_OFFMAIN_OK")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestRootMainThreadSmoke(t *testing.T) {
	type res struct {
		out string
		err error
	}
	ch := make(chan res, 1)
	go func() {
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), rootMainSmokeEnv+"=1")
		out, err := cmd.CombinedOutput()
		ch <- res{string(out), err}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("root main-thread smoke failed: %v\n%s", r.err, r.out)
		}
	case <-time.After(35 * time.Second):
		t.Fatal("root main-thread smoke timed out")
	}
}

func runRootMainThreadSmoke() error {
	ptr, err := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
	if err != nil {
		return err
	}
	var (
		msgObj    func(o, s uintptr) uintptr
		msgArg    func(o, s uintptr, a uintptr) uintptr
		msgFloat  func(o, s uintptr, f float64) uintptr
		msgIntArg func(o, s uintptr, i int) uintptr
		msg2Arg   func(o, s uintptr, a1, a2 uintptr) uintptr
	)
	purego.RegisterFunc(&msgObj, ptr)
	purego.RegisterFunc(&msgArg, ptr)
	purego.RegisterFunc(&msgFloat, ptr)
	purego.RegisterFunc(&msgIntArg, ptr)
	purego.RegisterFunc(&msg2Arg, ptr)
	sel := func(s string) uintptr { return uintptr(objc.RegisterName(s)) }
	cls := func(c string) uintptr { return uintptr(objc.GetClass(c)) }

	pump := func(seconds float64) {
		deadline := time.Now().Add(time.Duration(seconds * float64(time.Second)))
		for time.Now().Before(deadline) {
			rl := msgObj(cls("NSRunLoop"), sel("currentRunLoop"))
			d := msgFloat(cls("NSDate"), sel("dateWithTimeIntervalSinceNow:"), 0.01)
			msgArg(rl, sel("runUntilDate:"), d)
		}
	}

	// 1) Default main menu installed by NewApp.
	a := NewApp()
	if !a.DefaultMenuEnabled() {
		return errors.New("NewApp should enable default main menu")
	}
	titles := a.app.MainMenuTitles()
	if len(titles) != 3 || titles[1] != "Edit" || titles[2] != "Window" {
		return fmt.Errorf("NewApp main menu titles = %v, want 3 menus with Edit/Window", titles)
	}
	// MenuHandle in-place updates must NOT bump menu generation (no bar rebuild).
	qh := a.MenuHandle("app.quit")
	if qh == nil {
		return errors.New("MenuHandle(app.quit) returned nil on default menu")
	}
	genBefore := a.app.MenuGeneration()
	if !qh.SetTitle("Quit Custom") || !qh.SetChecked(true) || !qh.SetDisabled(true) {
		return errors.New("MenuHandle operations failed on default menu item")
	}
	if a.app.MenuGeneration() != genBefore {
		return errors.New("MenuHandle in-place update rebuilt menu bar (generation changed)")
	}
	if a.MenuHandle("nonexistent-key") != nil {
		return errors.New("MenuHandle(nonexistent-key) should return nil")
	}
	// Replacing menu invalidates old handles and old tags.
	a.SetMenu(Menu{Title: "OnlyMenu", Items: []MenuItem{{Title: "Custom", Key: "m1", OnClick: func() {}}}})
	if qh.SetTitle("ShouldFail") || qh.SetDisabled(false) {
		return errors.New("stale MenuHandle succeeded after SetMenu replacement")
	}
	if mh := a.MenuHandle("m1"); mh == nil || !mh.SetTitle("Renamed") {
		return errors.New("fresh MenuHandle failed on new menu")
	}
	_ = a.SetDefaultMenu(true)

	// 2) Window shell methods and lifecycle config on root Window.
	tac := false
	dm := false
	pos := Point{X: 150, Y: 110}
	w, err := a.NewWindow(Config{
		Title:                          "RootSmoke",
		Width:                          360,
		Height:                         240,
		Resizable:                      true,
		Position:                       &pos,
		DefaultMenu:                    &dm,
		TerminateAfterLastWindowClosed: &tac,
	}, func() {
		ui.Column().Pad(12).Gap(8).Children(func() {
			ui.Button("RootButton").Width(120)
		})
	})
	if err != nil {
		return err
	}
	defer w.Close()
	if a.DefaultMenuEnabled() {
		return errors.New("Config.DefaultMenu=false did not disable default menu")
	}
	if a.app.TerminateAfterLastWindowClosed() {
		return errors.New("Config.TerminateAfterLastWindowClosed=false did not apply")
	}
	if x, y := w.Position(); x != 150 || y != 110 {
		return fmt.Errorf("initial Config.Position gave (%d,%d), want (150,110)", x, y)
	}
	w.SetPosition(220, 140)
	if x, y := w.Position(); math.Abs(float64(x-220)) > 2 || math.Abs(float64(y-140)) > 2 {
		return fmt.Errorf("SetPosition(220,140) gave (%d,%d)", x, y)
	}
	w.SetSize(400, 270)
	if sw, sh := w.Size(); math.Abs(float64(sw-400)) > 2 || math.Abs(float64(sh-270)) > 2 {
		return fmt.Errorf("SetSize(400,270) gave (%d,%d)", sw, sh)
	}
	w.SetAlwaysOnTop(true)
	if !w.native.IsAlwaysOnTop() {
		return errors.New("SetAlwaysOnTop(true) did not apply on root Window")
	}
	w.SetAlwaysOnTop(false)
	w.SetOpacity(0.65)
	if math.Abs(w.native.Opacity()-0.65) > 0.01 {
		return fmt.Errorf("SetOpacity(0.65) gave %v", w.native.Opacity())
	}
	w.SetOpacity(1)
	// Display clock (P3): NewWindow must auto-attach native display clock so a
	// background transition runs on CVDisplayLink and stops on settle.
	{
		tBg := ui.NewSignal(ui.RGB(200, 0, 0))
		dw, err := a.NewWindow(Config{Title: "DisplayClockSmoke", Width: 300, Height: 200, TerminateAfterLastWindowClosed: &tac}, func() {
			ui.Column().Pad(10).Children(func() {
				ui.Column().Width(120).Height(50).Background(tBg).Transition(250*time.Millisecond, ui.TransitionBackground)
			})
		})
		if err != nil {
			return fmt.Errorf("display clock NewWindow: %w", err)
		}
		// Headless CI windows may never receive AppKit drawRect for behind-window
		// invalidations; Scene() must run in the pump to evaluate transition state.
		pumpDisplayWindow := func(seconds float64) (sawWanted, sawRunning bool) {
			deadline := time.Now().Add(time.Duration(seconds * float64(time.Second)))
			for time.Now().Before(deadline) {
				pump(0.005)
				dw.eng.DrainPosted()
				_ = dw.eng.Scene(300, 200, 1)
				if dw.native.DisplayClockWanted() {
					sawWanted = true
				}
				if dw.native.IsDisplayClockRunning() {
					sawRunning = true
				}
			}
			return
		}
		dw.Hide()
		dw.Show()
		pumpDisplayWindow(0.05)
		// NewWindow applies system accessibilityDisplayShouldReduceMotion; CI runner
		// images may enable Reduce Motion, which intentionally skips transitions.
		// Force reduce-motion off on this test engine so a 250ms transition runs.
		dw.eng.SetReduceMotion(false)
		attached := dw.native.HasDisplayClock()
		tBg.Set(ui.RGB(0, 200, 0))
		startedWanted, _ := pumpDisplayWindow(0.08)
		pumpDisplayWindow(0.6) // continue pumping until the 250ms transition settles
		stoppedDemand := !dw.native.DisplayClockWanted() && !dw.native.IsDisplayClockRunning()
		diagStart, diagEnd := "", ""
		if !startedWanted {
			diagStart = fmt.Sprintf("reduceMotion=%v %s", dw.eng.ReduceMotion(), dw.native.DisplayClockDebugState())
		}
		if !stoppedDemand {
			diagEnd = dw.native.DisplayClockDebugState()
		}
		dw.Close()
		pump(0.03)
		if !attached {
			return errors.New("NewWindow did not attach native display clock")
		}
		if !startedWanted {
			return errors.New("NewWindow display clock demand did not become active on transition: " + diagStart)
		}
		if !stoppedDemand {
			return errors.New("NewWindow display clock demand still active after transition settled: " + diagEnd)
		}
		fmt.Printf("APP_DISPLAY_CLOCK_OK autoWiring=ok demandStart=ok demandStop=ok\n")
	}
	// Opt-in pure purego Metal renderer smoke on a real app.Window.
	{
		mw, err := a.NewWindow(Config{Title: "MetalOptInSmoke", Width: 320, Height: 220, TerminateAfterLastWindowClosed: &tac}, func() {
			ui.Column().Fill().Pad(12).Gap(10).Children(func() {
				ui.Text("Metal GPU").FontSize(20)
				ui.Column().Width(140).Height(60).Background(ui.Hex("#007AFF")).Radius(12)
			})
		})
		if err != nil {
			return fmt.Errorf("metal opt-in NewWindow: %w", err)
		}
		if !mw.SetMetalRenderer(true) || !mw.native.IsMetalRendererEnabled() {
			mw.Close()
			return errors.New("SetMetalRenderer(true) returned false on real app window")
		}
		mw.Show()
		pump(0.2)
		commits := mw.native.MetalFrameCommits()
		if !mw.SetMetalRenderer(false) || mw.native.IsMetalRendererEnabled() {
			mw.Close()
			return errors.New("SetMetalRenderer(false) failed to disable Metal")
		}
		mw.Close()
		pump(0.05)
		fmt.Printf("APP_METAL_SMOKE_OK enabled=true commits=%d disabledClean=true\n", commits)
	}
	if w.IsFullscreen() {
		return errors.New("unexpected initial IsFullscreen=true")
	}
	w.SetFullscreen(false) // no-op when already false
	w.Hide()
	w.Show()
	w.Center()

	// Frame save/restore to caller-specified path only.
	tmp := os.TempDir()
	dir, err := os.MkdirTemp(tmp, "kite-root-frame-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := w.SaveWindowFrame(""); err == nil {
		return errors.New("SaveWindowFrame(\"\") should error")
	}
	fp := filepath.Join(dir, "frame.json")
	if err := w.SaveWindowFrame(fp); err != nil {
		return err
	}
	if err := w.RestoreWindowFrame(filepath.Join(dir, "missing.json")); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("RestoreWindowFrame missing file err = %v, want os.ErrNotExist", err)
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("not-json"), 0o600)
	if err := w.RestoreWindowFrame(bad); err == nil {
		return errors.New("RestoreWindowFrame invalid JSON should error")
	}
	// Off-screen JSON on a disconnected display falls back to a visible screen.
	off := filepath.Join(dir, "off.json")
	_ = os.WriteFile(off, []byte(`{"x":90000,"y":90000,"width":380,"height":260}`), 0o600)
	if err := w.RestoreWindowFrame(off); err != nil {
		return fmt.Errorf("off-screen RestoreWindowFrame should succeed with fallback, got %v", err)
	}
	fr := w.native.FrameScreen()
	overlapOK := false
	for _, v := range w.native.VisibleScreenFrames() {
		ow := math.Min(fr.Origin.X+fr.Size.Width, v.Origin.X+v.Size.Width) - math.Max(fr.Origin.X, v.Origin.X)
		oh := math.Min(fr.Origin.Y+fr.Size.Height, v.Origin.Y+v.Size.Height) - math.Max(fr.Origin.Y, v.Origin.Y)
		if ow > 0 && oh > 0 {
			overlapOK = true
		}
	}
	if !overlapOK {
		return fmt.Errorf("restored off-screen frame %+v still outside all visible frames", fr)
	}

	// 3) Root AlertSheet end-to-end with programmatic endSheet:returnCode:.
	ach, err := w.AlertSheet(AlertOptions{Title: "Root Sheet", Message: "M", Buttons: []string{"Yes", "No"}})
	if err != nil {
		return err
	}
	pump(0.12)
	parentNs := w.native.NativeHandle()
	attached := msgObj(parentNs, sel("attachedSheet"))
	if attached == 0 {
		return errors.New("root AlertSheet did not create attachedSheet")
	}
	msg2Arg(parentNs, sel("endSheet:returnCode:"), attached, 1000) // NSAlertFirstButtonReturn = 1000
	deadline := time.Now().Add(2 * time.Second)
	gotIdx := -99
	for time.Now().Before(deadline) {
		pump(0.03)
		select {
		case v := <-ach:
			gotIdx = v
		default:
		}
		if gotIdx != -99 {
			break
		}
	}
	if gotIdx != 0 {
		return fmt.Errorf("root AlertSheet got index %d, want 0", gotIdx)
	}

	// 4) ShowFormModal on real NSPanel/sheet window: Escape -> false, Enter -> true, OnClose once each, child engine closed.
	for _, mode := range []string{"Escape", "Enter"} {
		closeCalls := 0
		closeVal := false
		h, err := w.ShowFormModal(FormModalOptions{
			Title: "FormModal " + mode,
			View: func() {
				ui.TextInput(ui.NewSignal("")).Width(220).Height(28)
			},
			OnClose: func(ok bool) {
				closeCalls++
				closeVal = ok
			},
		})
		if err != nil {
			return err
		}
		if h.Engine() == nil {
			return errors.New("FormModalHandle.Engine returned nil")
		}
		pump(0.15) // allow child window view paint & sheet layout
		h.Engine().HandleKey(ui.KeyEvent{Key: mode})
		deadline := time.Now().Add(2 * time.Second)
		var doneVal bool
		gotDone := false
		for time.Now().Before(deadline) {
			pump(0.03)
			select {
			case v := <-h.Done():
				doneVal = v
				gotDone = true
			default:
			}
			if gotDone {
				break
			}
		}
		pump(0.08)
		if _, stillOpen := <-h.Done(); stillOpen {
			return fmt.Errorf("FormModal Done channel not closed after single result")
		}
		want := mode == "Enter"
		if !gotDone || doneVal != want || closeCalls != 1 || closeVal != want {
			return fmt.Errorf("FormModal %s result: gotDone=%v val=%v want=%v closeCalls=%d closeVal=%v",
				mode, gotDone, doneVal, want, closeCalls, closeVal)
		}
	}

	// 5) Root StatusItem, StartFileDrag guard and PickColor guards.
	si, err := a.NewStatusItem(StatusItemOptions{Title: "RootTray", Menus: []Menu{{Items: []MenuItem{{Title: "Ping", OnClick: func() {}}}}}})
	if err != nil || si == nil {
		return fmt.Errorf("root NewStatusItem failed: %v", err)
	}
	si.SetTitle("RootTray2")
	if err := si.SetMenu(Menu{Items: []MenuItem{{Title: "Pong", OnClick: func() {}}}}); err != nil {
		return fmt.Errorf("root StatusItem SetMenu failed: %v", err)
	}
	si.Close()
	if err := si.SetMenu(); err == nil {
		return errors.New("closed root StatusItem SetMenu must return error")
	}
	if err := w.StartFileDrag(nil); err == nil {
		return errors.New("root StartFileDrag(nil) must error")
	}
	if err := w.PickColor(ui.RGB(0, 0, 0), nil); err == nil {
		return errors.New("root PickColor with nil callback must error")
	}
	// Root Notify on unbundled binary returns ErrNotificationsUnavailable via errors.Is.
	if err := a.Notify(NotifyOptions{Title: "No"}); !errors.Is(err, ErrNotificationsUnavailable) {
		return fmt.Errorf("root Notify on unbundled test binary err = %v, want ErrNotificationsUnavailable", err)
	}

	w.Close()
	pump(0.1)
	return nil
}
