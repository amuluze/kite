//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/amuluze/kite/ui"
)

const (
	windowSmokeEnv    = "KITE_NATIVE_WINDOW_SMOKE"
	mainThreadUnitEnv = "KITE_MAIN_THREAD_UNIT_CHECK"
)

// TestMain provides an opt-in main-OS-thread execution mode for real NSWindow
// integration checks. Normal test runs are unchanged.
func TestMain(m *testing.M) {
	if selector := os.Getenv(mainThreadUnitEnv); selector != "" {
		runtime.LockOSThread()
		load()
		if !isMainThread() {
			fmt.Fprintln(os.Stderr, "KITE_MAIN_THREAD_UNIT_FAIL: not on main OS thread")
			os.Exit(1)
		}
		if err := runMainThreadUnitCheck(selector); err != nil {
			fmt.Fprintln(os.Stderr, "KITE_MAIN_THREAD_UNIT_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("KITE_MAIN_THREAD_UNIT_OK")
		os.Exit(0)
	}
	if os.Getenv(windowSmokeEnv) == "1" {
		runtime.LockOSThread()
		if err := runWindowLifecycleMainThreadSmoke(); err != nil {
			fmt.Fprintln(os.Stderr, "KITE_WINDOW_SMOKE_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("KITE_WINDOW_SMOKE_OK")
		os.Exit(0)
	}
	if os.Getenv(resourceSmokeEnv) == "1" {
		runtime.LockOSThread()
		if err := runResourceBaselineMainThreadSmoke(); err != nil {
			fmt.Fprintln(os.Stderr, "KITE_RESOURCE_SMOKE_FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("KITE_RESOURCE_SMOKE_OK")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runMainThreadUnitChild(t *testing.T, selector string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), mainThreadUnitEnv+"="+selector)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("main-thread unit check %q timed out: %v\n%s", selector, ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("main-thread unit check %q failed: %v\n%s", selector, err, out)
	}
	if !strings.Contains(string(out), "KITE_MAIN_THREAD_UNIT_OK") {
		t.Fatalf("main-thread unit check %q missing OK marker:\n%s", selector, out)
	}
}

func runMainThreadUnitCheck(selector string) error {
	if selector == "background-newapp-reject" {
		return checkBackgroundNewAppRejectedOffMainThread()
	}
	a, err := NewApp()
	if err != nil {
		return err
	}
	defer send(a.app, "setDelegate:", 0)
	switch selector {
	case "cursor":
		return checkCursorObjects(a)
	case "window-close":
		return checkWindowShouldClose(a)
	case "lifecycle-conformance":
		return checkLifecycleConformance(a)
	case "retained-window-paint":
		return checkRetainedWindowPaint(a)
	case "display-link-native":
		return checkCVDisplayLinkNative()
	case "window-display-clock":
		return checkWindowDisplayClockLifecycle(a)
	case "display-clock-cadence-compare":
		return checkDisplayClockCadenceCompare(a)
	case "metal-window-lifecycle":
		return checkMetalWindowLifecycleNative(a)
	case "alert-config":
		return checkAlertConfiguration()
	case "ax-system-client-ipc-host":
		return runAXSystemClientHostIPC()
	default:
		return fmt.Errorf("unknown main-thread unit selector %q", selector)
	}
}

func TestNewAppRejectsBackgroundOSThread(t *testing.T) {
	runMainThreadUnitChild(t, "background-newapp-reject")
}

// checkBackgroundNewAppRejectedOffMainThread runs on the child process's main
// goroutine, which TestMain has locked to the initial OS thread. While this
// locked goroutine blocks waiting for the worker, the runtime never schedules
// another goroutine on that thread — unlike probabilistic parking loops that
// miss m0 under parallel `go test ./...` load. The worker also verifies its own
// OS thread identity directly.
func checkBackgroundNewAppRejectedOffMainThread() error {
	if !onInitialMainThread() {
		return fmt.Errorf("checker itself is not running on the initial OS thread")
	}
	type result struct {
		a         *App
		err       error
		initialOK bool
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		a, err := NewApp()
		ch <- result{a: a, err: err, initialOK: onInitialMainThread()}
	}()
	select {
	case got := <-ch:
		if got.initialOK {
			return fmt.Errorf("worker goroutine unexpectedly ran on the initial OS thread")
		}
		if got.a != nil || got.err == nil || !strings.Contains(got.err.Error(), "main thread") {
			return fmt.Errorf("background NewApp() = (%v, %v), want (nil, main thread error)", got.a, got.err)
		}
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("background NewApp timed out")
	}
}

func TestNativeMainThreadWindowLifecycleSmoke(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), windowSmokeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("main-thread window smoke timed out: %v\n%s", ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("main-thread window smoke failed: %v\n%s", err, out)
	}
	t.Logf("child smoke output:\n%s", out)
}

func runWindowLifecycleMainThreadSmoke() error {
	load()
	if !isMainThread() {
		return fmt.Errorf("smoke entry point is not running on the main OS thread")
	}
	a, err := NewApp()
	if err != nil {
		return err
	}

	var getMinSizeFn func(obj id, sel objc.SEL) NSSize
	purego.RegisterFunc(&getMinSizeFn, msgSendForStructResult(unsafe.Sizeof(NSSize{})))
	getContentSize := func(obj id, selector string) NSSize {
		if selector == "contentMinSize" {
			return getMinSizeFn(obj, sel("contentMinSize"))
		}
		// NSWindow has setContentSize: but reads its content size via contentView.bounds.
		return msgRect(send(obj, "contentView"), sel("bounds")).Size
	}

	var dateSinceFn func(cls id, s objc.SEL, interval float64) id
	purego.RegisterFunc(&dateSinceFn, msgSendAddr)
	mainLoop := send(class("NSRunLoop"), "mainRunLoop")
	pumpRunLoop := func(seconds float64) {
		deadline := dateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), seconds)
		send(mainLoop, "runUntilDate:", uintptr(deadline))
	}

	smokePix := make([]byte, 16*16*4)
	for i := range smokePix {
		if i%4 == 0 || i%4 == 3 {
			smokePix[i] = 255
		}
	}
	smokeImg, _ := ui.NewImage(16, 16, smokePix)
	eng := ui.NewEngine(func() {
		ui.Column().Pad(12).Gap(6).Children(func() {
			ui.RichText(
				ui.Span{Text: "Native "},
				ui.Span{Text: "CoreText", FontWeight: ui.WeightBold, Color: ui.ThemeAccent},
			)
			ui.Progress(ui.NewSignal(0.4), 0, 1)
			// v0.6 primitives painted through a real NSView drawRect: callback.
			// One PushOpacity is intentionally left unbalanced in Draw to
			// exercise Canvas auto-balance under real AppKit drawing.
			ui.Column().Width(140).Height(48).Opacity(0.9).Draw(func(c *ui.Canvas, r ui.Rect) {
				c.DrawShadow(r, ui.Shadow{Color: ui.RGBA(0, 0, 0, 90), Blur: 6, OffsetX: 1, OffsetY: 2}, 6)
				c.FillGradient(r, ui.LinearGradient{
					StartX: 0, EndX: 1,
					Stops: []ui.GradientStop{{Color: ui.RGB(40, 120, 240), Position: 0}, {Color: ui.RGB(120, 40, 220), Position: 1}},
				}, 6)
				c.FillPath(ui.Path{}.Circle(r.X+18, r.Y+24, 8), ui.ColorWhite)
				c.DrawImage(smokeImg, ui.Rect{X: r.X + 34, Y: r.Y + 12, W: 24, H: 24}, ui.FitContain, 4)
				c.PushTransform(ui.Translate(4, 0))
			}).Children(func() {
				ui.Button("T").Transform(ui.RotateAround(0.15, 60, 24))
			})
		})
	}, 480, 360)
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	eng.Build()

	allowClose := false
	shouldCloseCalls := 0
	onCloseCalls := 0
	paintCalls := 0
	var lastPaintW, lastPaintH float64

	w, err := a.NewWindow(WindowOptions{
		Title:     "Kite Smoke (hidden)",
		Width:     300,
		Height:    200,
		MinWidth:  360,
		MinHeight: 240,
		Resizable: true,
	}, Callbacks{
		OnPaint: func(ctx uintptr, width, height, scale float64) {
			paintCalls++
			lastPaintW, lastPaintH = width, height
			scene := eng.Scene(width, height, scale)
			PaintScene(ctx, width, height, scene)
		},
		OnShouldClose: func() bool {
			shouldCloseCalls++
			return allowClose
		},
		OnClose: func() {
			onCloseCalls++
			eng.Close()
		},
	})
	if err != nil {
		return fmt.Errorf("NewWindow on main thread: %w", err)
	}
	if sendBool(w.ns, "isVisible") {
		return fmt.Errorf("smoke window became visible on screen; expected hidden")
	}

	// 1. contentMinSize and initial size clamping on a real NSWindow.
	minSize := getContentSize(w.ns, "contentMinSize")
	if math.Abs(minSize.Width-360) > 0.5 || math.Abs(minSize.Height-240) > 0.5 {
		return fmt.Errorf("contentMinSize = %+v, want 360x240", minSize)
	}
	size := getContentSize(w.ns, "contentSize")
	if size.Width < 360 || size.Height < 240 {
		return fmt.Errorf("initial contentSize %+v not clamped to minimum 360x240", size)
	}
	w.Resize(200, 150)
	size = getContentSize(w.ns, "contentSize")
	if size.Width < 360 || size.Height < 240 {
		return fmt.Errorf("Resize below minimum produced contentSize %+v", size)
	}
	w.Resize(480, 360)
	size = getContentSize(w.ns, "contentSize")
	if math.Abs(size.Width-480) > 0.5 || math.Abs(size.Height-360) > 0.5 {
		return fmt.Errorf("Resize(480,360) produced contentSize %+v", size)
	}
	w.SetMinSize(400, 300)
	minSize = getContentSize(w.ns, "contentMinSize")
	if math.Abs(minSize.Width-400) > 0.5 || math.Abs(minSize.Height-300) > 0.5 {
		return fmt.Errorf("SetMinSize contentMinSize = %+v, want 400x300", minSize)
	}

	// 1b. View registered for file drag types on creation.
	regTypes := send(w.view, "registeredDraggedTypes")
	foundFileURL := false
	for i := 0; i < sendInt(regTypes, "count"); i++ {
		if goString(send(regTypes, "objectAtIndex:", uintptr(i))) == pboardTypeFileURL {
			foundFileURL = true
		}
	}
	if !foundFileURL {
		return fmt.Errorf("KiteView registeredDraggedTypes does not include public.file-url: %v", regTypes)
	}

	// 2. windowShouldClose delegate veto on the real delegate.
	if sendBool(a.delegate, "windowShouldClose:", uintptr(w.ns)) {
		return fmt.Errorf("windowShouldClose should return false when OnShouldClose returns false")
	}
	if shouldCloseCalls != 1 {
		return fmt.Errorf("OnShouldClose calls = %d, want 1", shouldCloseCalls)
	}
	allowClose = true
	if !sendBool(a.delegate, "windowShouldClose:", uintptr(w.ns)) {
		return fmt.Errorf("windowShouldClose should return true when OnShouldClose returns true")
	}

	// 3. Real drawRect pipeline on hidden window backing store.
	send(w.view, "setNeedsDisplay:", 1)
	send(w.view, "display")
	pumpRunLoop(0.05)
	if paintCalls == 0 {
		return fmt.Errorf("real drawRect did not invoke OnPaint (paintCalls=0)")
	}
	if lastPaintW <= 0 || lastPaintH <= 0 {
		return fmt.Errorf("OnPaint dimensions invalid: %v x %v", lastPaintW, lastPaintH)
	}

	// 4. Main menu installation and tag callback dispatch on real main thread.
	menuClicked := 0
	menuDynOK := true
	if err := a.SetMenu([]MenuSpec{{
		Title: "Smoke",
		Items: []MenuItemSpec{
			{Title: "Ping", Shortcut: "p", OnClick: func() { menuClicked++ }},
			{Title: "Dyn", OnClick: func() {}, Validate: func() bool { return menuDynOK }},
		}},
	}); err != nil {
		return fmt.Errorf("SetMenu on main thread: %w", err)
	}
	mainMenu := send(a.app, "mainMenu")
	if mainMenu == 0 || sendInt(mainMenu, "numberOfItems") != 1 {
		return fmt.Errorf("NSApplication mainMenu not installed")
	}
	topItem := send(mainMenu, "itemAtIndex:", 0)
	subMenu := send(topItem, "submenu")
	if subMenu == 0 || sendInt(subMenu, "numberOfItems") != 2 || !sendBool(subMenu, "autoenablesItems") {
		return fmt.Errorf("top menu submenu items/autoenables mismatch")
	}
	menuItem := send(subMenu, "itemAtIndex:", 0)
	send(a.delegate, "kiteMenuItemAction:", uintptr(menuItem))
	if menuClicked != 1 {
		return fmt.Errorf("menu callback fired %d times, want 1", menuClicked)
	}
	dynItem := send(subMenu, "itemAtIndex:", 1)
	menuDynOK = false
	if sendBool(a.delegate, "validateMenuItem:", uintptr(dynItem)) || sendBool(dynItem, "isEnabled") {
		return fmt.Errorf("validateMenuItem: did not disable dynamic item on real main menu")
	}
	menuDynOK = true
	if !sendBool(a.delegate, "validateMenuItem:", uintptr(dynItem)) || !sendBool(dynItem, "isEnabled") {
		return fmt.Errorf("validateMenuItem: did not re-enable dynamic item on real main menu")
	}
	if err := a.SetMenu(nil); err != nil {
		return fmt.Errorf("clearing menu: %w", err)
	}

	// 3b. Cross-thread ui.Post from a background goroutine is delivered and
	// executed on the main thread during native draw pumping.
	postedOnMain := false
	postedDone := make(chan struct{})
	go func() {
		ui.Post(func() {
			postedOnMain = isMainThread()
			close(postedDone)
		})
	}()
	postedFlushed := false
	for i := 0; i < 20; i++ {
		select {
		case <-postedDone:
			postedFlushed = true
		default:
		}
		if postedFlushed {
			break
		}
		send(w.view, "setNeedsDisplay:")
		send(w.view, "display")
		pumpRunLoop(0.05)
	}
	if !postedFlushed || !postedOnMain {
		return fmt.Errorf("cross-thread ui.Post did not execute on main thread (flushed=%v onMain=%v)", postedFlushed, postedOnMain)
	}

	// 4b. Real KiteView NSTextInputClient bridge: composed preedit, selectedRange,
	// attributedSubstring consistency, characterIndexForPoint, and commit.
	imeText := ui.NewSignal("a")
	imeEng := ui.NewEngine(func() {
		ui.TextInput(imeText).Width(220).Height(34)
	}, 480, 360)
	imeEng.SetTextMeasurer(TextMeasurer{})
	imeEng.SetTheme(ui.DefaultTheme)
	imeEng.Scene(480, 360, 1)
	imeEng.HandleKey(ui.KeyEvent{Key: "Tab"}) // focus the only TextInput
	if _, _, _, _, ok := imeEng.FocusedTextState(); !ok {
		return fmt.Errorf("TextInput failed to focus via Tab in IME bridge test")
	}

	savedCB := w.state.callbacks
	w.state.callbacks.OnTextState = imeEng.FocusedTextState
	w.state.callbacks.OnIMEText = imeEng.FocusedIMEText
	w.state.callbacks.OnIMERanges = imeEng.FocusedIMERanges
	w.state.callbacks.OnSetMarkedText = imeEng.SetMarkedTextRange
	w.state.callbacks.OnUnmarkText = func() { imeEng.UnmarkText() }
	w.state.callbacks.OnInsertText = imeEng.CommitTextRange
	w.state.callbacks.OnCaretRect = func() (float64, float64, float64, float64, bool) {
		r, ok := imeEng.FocusedCaretRect()
		return r.X, r.Y, r.W, r.H, ok
	}
	w.state.callbacks.OnCharIndexForPoint = imeEng.CharacterIndexForPoint

	var insertFn func(obj id, s objc.SEL, text id, replacement NSRange)
	purego.RegisterFunc(&insertFn, msgSendAddr)
	var attrSubFn func(obj id, s objc.SEL, r NSRange, actual *NSRange) id
	purego.RegisterFunc(&attrSubFn, msgSendAddr)
	var selRangeFn func(obj id, s objc.SEL) NSRange
	purego.RegisterFunc(&selRangeFn, msgSendAddr)
	var charIdxFn func(obj id, s objc.SEL, p NSPoint) uint
	purego.RegisterFunc(&charIdxFn, msgSendAddr)

	var bridgeText string
	var bridgeSel, bridgeRepl ui.TextRange
	prevSetMarkedCB := w.state.callbacks.OnSetMarkedText
	w.state.callbacks.OnSetMarkedText = func(text string, s, r ui.TextRange) {
		bridgeText, bridgeSel, bridgeRepl = text, s, r
		prevSetMarkedCB(text, s, r)
	}
	sMark := nsString("拼")
	callSetMarkedTextSysV(msgSendAddr, w.view, sel("setMarkedText:selectedRange:replacementRange:"), sMark, NSRange{Location: 2, Length: 0}, NSRange{Location: nsNotFound, Length: 0})
	release(sMark)
	w.state.callbacks.OnSetMarkedText = prevSetMarkedCB
	if bridgeText != "拼" || bridgeSel.Location != 2 || bridgeSel.Length != 0 || bridgeRepl.Location != ui.TextRangeNotFound {
		return fmt.Errorf("native setMarkedText bridge delivered wrong args: text=%q sel=%+v repl=%+v, want 拼 / {2,0} / NSNotFound", bridgeText, bridgeSel, bridgeRepl)
	}
	if _, _, _, marked, ok := imeEng.FocusedTextState(); !ok || marked != "拼" || !sendBool(w.view, "hasMarkedText") {
		return fmt.Errorf("setMarkedText did not produce active preedit: marked=%q ok=%v", marked, ok)
	}
	_, engineSel, engineSelOK := imeEng.FocusedIMERanges()
	sr := selRangeFn(w.view, sel("selectedRange"))
	if sr.Location != 2 || !engineSelOK || sr != (NSRange{Location: uint(engineSel.Location), Length: uint(engineSel.Length)}) {
		return fmt.Errorf("selectedRange mismatch: native=%+v engineSel=%+v(ok=%v), want Location 2 after 'a拼'", sr, engineSel, engineSelOK)
	}
	var actualSub NSRange
	attrStr := attrSubFn(w.view, sel("attributedSubstringForProposedRange:actualRange:"), NSRange{Location: 0, Length: 2}, &actualSub)
	if got := textString(attrStr); got != "a拼" {
		return fmt.Errorf("attributedSubstring over [0,2) during preedit = %q, want %q (composed IME text consistency)", got, "a拼")
	}
	if actualSub.Location != 0 || actualSub.Length != 2 {
		return fmt.Errorf("attributedSubstring actualRange = %+v, want {0,2}", actualSub)
	}

	// firstRect and characterIndexForPoint through real view/window coordinate conversion.
	var firstRectFn func(obj id, s objc.SEL, r NSRange, actual *NSRange) cgRect
	purego.RegisterFunc(&firstRectFn, msgSendForStructResult(unsafe.Sizeof(cgRect{})))
	caretScreen := firstRectFn(w.view, sel("firstRectForCharacterRange:actualRange:"), sr, nil)
	if caretScreen.W <= 0 || caretScreen.H <= 0 {
		return fmt.Errorf("firstRectForCharacterRange returned degenerate rect %+v", caretScreen)
	}
	// A view point inside the text input converted to window coords via toView:nil:
	viewPt := NSPoint{X: 20, Y: 22}
	winPt := msgConvertPoint(w.view, sel("convertPoint:toView:"), viewPt, 0)
	cidx := charIdxFn(w.view, sel("characterIndexForPoint:"), winPt)
	if cidx == nsNotFound || cidx > 10 {
		return fmt.Errorf("characterIndexForPoint inside text = %d, expected valid UTF-16 index", cidx)
	}
	outCidx := charIdxFn(w.view, sel("characterIndexForPoint:"), NSPoint{X: -5000, Y: -5000})
	if outCidx != nsNotFound {
		return fmt.Errorf("characterIndexForPoint far outside widget = %d, want NSNotFound", outCidx)
	}

	// Commit preedit and verify unmarkText path on fresh preedit as well.
	sIns := nsString("拼")
	insertFn(w.view, sel("insertText:replacementRange:"), sIns, NSRange{Location: nsNotFound, Length: 0})
	release(sIns)
	if imeText.Peek() != "a拼" || sendBool(w.view, "hasMarkedText") {
		return fmt.Errorf("insertText commit = %q hasMarked=%v, want %q/false", imeText.Peek(), sendBool(w.view, "hasMarkedText"), "a拼")
	}
	// Explicit insertText replacementRange in UTF-16 document space: replace "a" (0..1) with "字".
	sRepA := nsString("字")
	insertFn(w.view, sel("insertText:replacementRange:"), sRepA, NSRange{Location: 0, Length: 1})
	release(sRepA)
	if imeText.Peek() != "字拼" {
		return fmt.Errorf("insertText explicit replacementRange [0,1) produced %q, want %q", imeText.Peek(), "字拼")
	}
	if sr := selRangeFn(w.view, sel("selectedRange")); sr.Location != 1 || sr.Length != 0 {
		return fmt.Errorf("selectedRange after explicit insertText = %+v, want {1,0}", sr)
	}

	// Caret is between "字" and trailing "拼" (UTF-16 offset 1). Preedit "拼音" is 2 UTF-16 units at [1,3),
	// so markedRange = {1,2} and intra-preedit selected {1,1} -> selectedRange = {2,1}.
	sPre := nsString("拼音")
	callSetMarkedTextSysV(msgSendAddr, w.view, sel("setMarkedText:selectedRange:replacementRange:"), sPre,
		NSRange{Location: 1, Length: 1}, NSRange{Location: nsNotFound, Length: 0})
	release(sPre)
	mr := selRangeFn(w.view, sel("markedRange"))
	if mr.Location != 1 || mr.Length != 2 {
		return fmt.Errorf("markedRange during preedit = %+v, want {1,2}", mr)
	}
	if sr := selRangeFn(w.view, sel("selectedRange")); sr.Location != 2 || sr.Length != 1 {
		return fmt.Errorf("selectedRange intra-preedit selection = %+v, want {2,1}", sr)
	}
	if imeText.Peek() != "字拼" {
		return fmt.Errorf("preedit leaked into committed text: %q", imeText.Peek())
	}

	// Partial setMarkedText replacing only last preedit char (composed UTF-16 [2,3) = "音") with "声".
	sPart := nsString("声")
	callSetMarkedTextSysV(msgSendAddr, w.view, sel("setMarkedText:selectedRange:replacementRange:"), sPart,
		NSRange{Location: 0, Length: 2}, NSRange{Location: 2, Length: 1})
	release(sPart)
	if imeText.Peek() != "字拼" {
		return fmt.Errorf("partial preedit edit touched underlying text: %q", imeText.Peek())
	}
	if mRange, _, ok := imeEng.FocusedIMERanges(); !ok || mRange.Length != 2 {
		return fmt.Errorf("FocusedIMERanges after partial preedit = %+v ok=%v, want Length 2", mRange, ok)
	}
	if sr := selRangeFn(w.view, sel("selectedRange")); sr.Location != 2 || sr.Length != 1 {
		return fmt.Errorf("selectedRange after partial preedit edit = %+v, want {2,1}", sr)
	}
	if comp, ok := imeEng.FocusedIMEText(); !ok || comp != "字拼声拼" {
		return fmt.Errorf("composed text after partial preedit = %q ok=%v, want %q", comp, ok, "字拼声拼")
	}

	// Commit full preedit with insertText NSNotFound replacementRange.
	sCommit2 := nsString("拼声")
	insertFn(w.view, sel("insertText:replacementRange:"), sCommit2, NSRange{Location: nsNotFound, Length: 0})
	release(sCommit2)
	if imeText.Peek() != "字拼声拼" || sendBool(w.view, "hasMarkedText") {
		return fmt.Errorf("commit after partial preedit = %q marked=%v, want %q/false", imeText.Peek(), sendBool(w.view, "hasMarkedText"), "字拼声拼")
	}

	// Out-of-bounds explicit replacementRange must be ignored.
	sOOB := nsString("坏")
	insertFn(w.view, sel("insertText:replacementRange:"), sOOB, NSRange{Location: 999, Length: 2})
	release(sOOB)
	if imeText.Peek() != "字拼声拼" {
		return fmt.Errorf("out-of-bounds replacementRange changed text to %q", imeText.Peek())
	}

	sMark2 := nsString("に")
	callSetMarkedTextSysV(msgSendAddr, w.view, sel("setMarkedText:selectedRange:replacementRange:"), sMark2, NSRange{}, NSRange{})
	release(sMark2)
	send(w.view, "unmarkText")
	if sendBool(w.view, "hasMarkedText") {
		tErr := "unmarkText did not clear marked text"
		w.state.callbacks = savedCB
		return fmt.Errorf("%s", tErr)
	}
	w.state.callbacks = savedCB

	// 4b2. NSWorkspace URL opening validation and workspace resolution (no browser launched).
	if OpenURL("") || OpenURL("   ") || OpenURL("not-an-absolute-url") {
		return fmt.Errorf("OpenURL accepted empty or schemeless URLs")
	}
	appURLOK := false
	withPool(func() {
		s := nsString("https://example.com/docs")
		nsURL := send(class("NSURL"), "URLWithString:", uintptr(s))
		release(s)
		if nsURL == 0 || goString(send(nsURL, "scheme")) != "https" {
			return
		}
		ws := send(class("NSWorkspace"), "sharedWorkspace")
		if ws != 0 {
			appURL := send(ws, "URLForApplicationToOpenURL:", uintptr(nsURL))
			if appURL != 0 {
				appURLOK = true
			}
		}
	})
	if !appURLOK {
		return fmt.Errorf("NSWorkspace did not resolve a handler URL for https URL")
	}

	// 4c. Native NSAppearance chrome appearance switching on real NSWindow.
	if !sendBool(class("NSAppearance"), "respondsToSelector:", uintptr(sel("appearanceNamed:"))) {
		return fmt.Errorf("NSAppearance missing +appearanceNamed:")
	}
	w.SetAppearance(true, false)
	if send(w.ns, "appearance") == 0 || !w.IsDark() {
		return fmt.Errorf("SetAppearance(dark) did not make window/view dark: appearance=%x IsDark=%v", send(w.ns, "appearance"), w.IsDark())
	}
	w.SetAppearance(false, false)
	if send(w.ns, "appearance") == 0 || w.IsDark() {
		return fmt.Errorf("SetAppearance(light) did not make window/view light")
	}
	w.SetAppearance(true, true)
	if send(w.ns, "appearance") != 0 {
		return fmt.Errorf("followSystem appearance should reset NSWindow.appearance to nil, got %x", send(w.ns, "appearance"))
	}

	// 4c2. Window title/background and app-level policy/environment helpers.
	w.SetTitle("Kite Smoke Renamed")
	if got := goString(send(w.ns, "title")); got != "Kite Smoke Renamed" {
		return fmt.Errorf("SetTitle did not update NSWindow title: got %q", got)
	}
	w.SetBackground(ui.RGBA(18, 24, 30, 255))
	if w.Closed() {
		return fmt.Errorf("window closed unexpectedly after SetTitle/SetBackground")
	}
	_ = w.IsDark()
	_ = a.IsDark()
	_ = ReduceMotionEnabled()
	a.SetTerminateAfterLastWindowClosed(false)
	if a.TerminateAfterLastWindowClosed() {
		return fmt.Errorf("SetTerminateAfterLastWindowClosed(false) was not reflected by getter")
	}
	a.SetTerminateAfterLastWindowClosed(true)
	if !a.TerminateAfterLastWindowClosed() {
		return fmt.Errorf("SetTerminateAfterLastWindowClosed(true) was not reflected by getter")
	}
	a.SetDisableAutomaticWindowTabbing(true)
	if sendBool(class("NSWindow"), "allowsAutomaticWindowTabbing") {
		return fmt.Errorf("SetDisableAutomaticWindowTabbing(true) did not disable global automatic tabbing")
	}
	a.SetDisableAutomaticWindowTabbing(false)
	if !sendBool(class("NSWindow"), "allowsAutomaticWindowTabbing") {
		return fmt.Errorf("SetDisableAutomaticWindowTabbing(false) did not restore global automatic tabbing")
	}

	// 4d. Native title bar style toggling on hidden NSWindow.
	w.SetTitleBarStyle(true)
	if sendInt(w.ns, "styleMask")&int(nsWindowStyleFullSizeContent) == 0 {
		return fmt.Errorf("SetTitleBarStyle(true) did not set FullSizeContentView in styleMask")
	}
	if sendInt(w.ns, "titleVisibility") != 1 || !sendBool(w.ns, "titlebarAppearsTransparent") {
		return fmt.Errorf("hidden title bar flags mismatch: visibility=%d transparent=%v", sendInt(w.ns, "titleVisibility"), sendBool(w.ns, "titlebarAppearsTransparent"))
	}
	w.SetTitleBarStyle(false)
	if sendInt(w.ns, "styleMask")&int(nsWindowStyleFullSizeContent) != 0 {
		return fmt.Errorf("SetTitleBarStyle(false) did not clear FullSizeContentView")
	}
	if sendInt(w.ns, "titleVisibility") != 0 || sendBool(w.ns, "titlebarAppearsTransparent") {
		return fmt.Errorf("restored default title bar flags mismatch")
	}
	// Also verify initial WindowOptions.TitleBarHidden at creation on a second hidden window.
	w2, err := a.NewWindow(WindowOptions{Title: "HiddenBarSmoke", Width: 300, Height: 200, TitleBarHidden: true}, Callbacks{})
	if err != nil {
		return fmt.Errorf("NewWindow TitleBarHidden: %w", err)
	}
	if sendInt(w2.ns, "styleMask")&int(nsWindowStyleFullSizeContent) == 0 || sendInt(w2.ns, "titleVisibility") != 1 || !sendBool(w2.ns, "titlebarAppearsTransparent") || sendBool(w2.ns, "isVisible") {
		return fmt.Errorf("initial TitleBarHidden window properties mismatch or became visible")
	}
	w2.Close()
	if !w2.closed.Load() {
		return fmt.Errorf("w2.Close did not mark window closed")
	}

	// 4e. Window drag selector registration and zero-event guard (never enters modal drag).
	if !sendBool(w.ns, "respondsToSelector:", uintptr(sel("performWindowDragWithEvent:"))) {
		return fmt.Errorf("NSWindow does not implement performWindowDragWithEvent:")
	}
	w.PerformWindowDrag(0) // must return immediately for nil event without invoking AppKit drag

	// 4f. Real AppKit NSAccessibilityElement objects from hidden KiteView, cache identity, and AX actions.
	savedAXCB := w.state.callbacks
	axClicks := 0
	axEng := ui.NewEngine(func() {
		ui.Column().Children(func() {
			ui.Button("AXRun").OnClick(func() { axClicks++ })
			ui.TextInput(ui.NewSignal("pw-secret")).Password().Placeholder("SecretField")
			ui.Slider(ui.NewSignal(10.0), 0, 100).Step(5)
		})
	}, 400, 300)
	axEng.SetTextMeasurer(TextMeasurer{})
	axEng.SetTheme(ui.DefaultTheme)
	axEng.Scene(400, 300, 1)
	w.state.callbacks.OnAXSnapshot = axEng.AccessibilitySnapshot
	w.state.callbacks.OnAXAction = axEng.AccessibilityAction
	w.state.axCacheValid = false

	arrA := send(w.view, "accessibilityChildren")
	if arrA == 0 || sendInt(arrA, "count") < 3 || !w.state.axCacheValid {
		return fmt.Errorf("initial accessibilityChildren cache invalid: arrA=%x count=%d valid=%v", arrA, sendInt(arrA, "count"), w.state.axCacheValid)
	}
	// This smoke runs on the initial OS main thread, exercising Invalidate's main-thread fast path.
	w.Invalidate()
	if w.state.axCacheValid {
		return fmt.Errorf("main-thread Invalidate left axCacheValid=true (stale AX metadata until drawRect)")
	}
	arrB := send(w.view, "accessibilityChildren")
	arrB2 := send(w.view, "accessibilityChildren")
	if arrB == 0 || sendInt(arrB, "count") < 3 || arrB != arrB2 {
		return fmt.Errorf("rebuilt accessibilityChildren cache mismatch: arrB=%x arrB2=%x count=%d", arrB, arrB2, sendInt(arrB, "count"))
	}
	var frameFn func(obj id, s objc.SEL) NSRect
	purego.RegisterFunc(&frameFn, msgSendForStructResult(unsafe.Sizeof(NSRect{})))
	var roleFn func(obj id, s objc.SEL) id
	purego.RegisterFunc(&roleFn, msgSendAddr)
	if goString(roleFn(w.view, sel("accessibilityRole"))) != "AXGroup" {
		return fmt.Errorf("KiteView accessibilityRole should be AXGroup")
	}
	btnElem := id(0)
	foundMaskedPw := false
	for i := 0; i < sendInt(arrB, "count"); i++ {
		el := send(arrB, "objectAtIndex:", uintptr(i))
		role := goString(roleFn(el, sel("accessibilityRole")))
		fr := frameFn(el, sel("accessibilityFrame"))
		if role == "" || fr.Size.Width <= 0 || fr.Size.Height <= 0 {
			return fmt.Errorf("AX element %d invalid role=%q frame=%+v", i, role, fr)
		}
		lbl := goString(send(el, "accessibilityLabel"))
		if lbl == "AXRun" {
			btnElem = el
		}
		if lbl == "SecretField" {
			val := goString(send(el, "accessibilityValue"))
			if strings.Contains(val, "secret") {
				return fmt.Errorf("AX password value leaked plaintext: %q", val)
			}
			foundMaskedPw = true
		}
	}
	if btnElem == 0 || !foundMaskedPw {
		return fmt.Errorf("expected AX button and masked password elements (btn=%x masked=%v)", btnElem, foundMaskedPw)
	}
	if !sendBool(btnElem, "accessibilityPerformPress") || axClicks != 1 {
		return fmt.Errorf("AX accessibilityPerformPress on real NSAccessibilityElement failed: clicks=%d", axClicks)
	}
	w.state.axCacheValid = false
	arrC := send(w.view, "accessibilityChildren")
	if arrC == 0 || sendInt(arrC, "count") != sendInt(arrB, "count") {
		return fmt.Errorf("AX rebuild after invalidation count mismatch")
	}
	cleanupViewAX(w.state)
	w.state.callbacks = savedAXCB

	// 4g. Custom AX roles/help/SetValue/node-ref cached actions and native focus-loss release.
	if err := runCustomAXBridgeSmoke(a, w); err != nil {
		return fmt.Errorf("custom AX bridge smoke failed: %w", err)
	}

	// 4g2. AX foundation: element identity pooling, live held-ref sync, diff
	// notifications, two-way focus bridge and accessibilityHitTest:.
	if err := runAXFoundationBridgeSmoke(a, w); err != nil {
		return fmt.Errorf("AX foundation bridge smoke failed: %w", err)
	}

	// 4g3. AX collection hierarchy: AXTabGroup/AXTab and AXList/AXRow nesting.
	if err := runAXHierarchyBridgeSmoke(a, w); err != nil {
		return fmt.Errorf("AX hierarchy bridge smoke failed: %w", err)
	}

	// 4h. Two hidden native windows: per-window Engine.Post / Context.Post
	// isolation, per-view native wake and independent Close behavior.
	{
		var ctxA, ctxB *ui.Context
		countA, countB := 0, 0
		wakeCallsA, wakeCallsB := 0, 0
		offMainRuns := 0
		engA := ui.NewEngine(func() { ctxA = ui.CurrentContext() }, 200, 120)
		engB := ui.NewEngine(func() { ctxB = ui.CurrentContext() }, 200, 120)
		engA.SetTheme(ui.DefaultTheme)
		engB.SetTheme(ui.DefaultTheme)
		engA.SetTextMeasurer(TextMeasurer{})
		engB.SetTextMeasurer(TextMeasurer{})
		wa, err := a.NewWindow(WindowOptions{Title: "PostIsoA", Width: 200, Height: 120}, Callbacks{
			OnPaint: func(ctx uintptr, width, height, scale float64) {
				PaintScene(ctx, width, height, engA.Scene(width, height, scale))
			},
			OnWake:  func() { wakeCallsA++; engA.DrainPosted() },
			OnClose: func() { engA.Close() },
		})
		if err != nil {
			return fmt.Errorf("PostIso NewWindow A: %w", err)
		}
		wb, err := a.NewWindow(WindowOptions{Title: "PostIsoB", Width: 200, Height: 120}, Callbacks{
			OnPaint: func(ctx uintptr, width, height, scale float64) {
				PaintScene(ctx, width, height, engB.Scene(width, height, scale))
			},
			OnWake:  func() { wakeCallsB++; engB.DrainPosted() },
			OnClose: func() { engB.Close() },
		})
		if err != nil {
			wa.Close()
			return fmt.Errorf("PostIso NewWindow B: %w", err)
		}
		engA.SetInvalidator(wa.Invalidate)
		engB.SetInvalidator(wb.Invalidate)
		engA.Build()
		engB.Build()
		if ctxA == nil || ctxB == nil || ctxA.Engine() != engA || ctxB.Engine() != engB {
			wb.Close()
			wa.Close()
			return fmt.Errorf("PostIso CurrentContext engine mismatch")
		}

		pumpRunLoop(0.05)
		send(wa.view, "setNeedsDisplay:", 0)
		send(wb.view, "setNeedsDisplay:", 0)
		wakeCallsA, wakeCallsB = 0, 0

		doneA := make(chan struct{})
		go func() {
			defer close(doneA)
			for i := 0; i < 100; i++ {
				ctxA.Post(func() {
					if !isMainThread() {
						offMainRuns++
					}
					countA++
				})
			}
		}()
		<-doneA
		pumpRunLoop(0.2)
		engA.Scene(200, 120, 1)
		if countA != 100 || countB != 0 || wakeCallsB != 0 || offMainRuns != 0 {
			return fmt.Errorf("A-only Context.Post leaked: countA=%d countB=%d wakeB=%d offMain=%d", countA, countB, wakeCallsB, offMainRuns)
		}
		if sendBool(wb.view, "needsDisplay") {
			return fmt.Errorf("A-only Context.Post marked B's native view needsDisplay")
		}
		wakeAAfterPhase1 := wakeCallsA
		if wakeAAfterPhase1 == 0 {
			return fmt.Errorf("A-only Context.Post did not wake A's native view")
		}

		doneB := make(chan struct{})
		go func() {
			defer close(doneB)
			for i := 0; i < 100; i++ {
				ctxB.Post(func() {
					if !isMainThread() {
						offMainRuns++
					}
					countB++
				})
			}
		}()
		<-doneB
		pumpRunLoop(0.2)
		engB.Scene(200, 120, 1)
		if countB != 100 || countA != 100 || wakeCallsA != wakeAAfterPhase1 || offMainRuns != 0 {
			return fmt.Errorf("B-only Context.Post cross-talk: countA=%d countB=%d wakeA=%d want %d offMain=%d", countA, countB, wakeCallsA, wakeAAfterPhase1, offMainRuns)
		}

		// Close A's native window: queued and future posts on A are dropped,
		// while B keeps accepting and running posted work.
		ranStaleA := false
		engA.Post(func() { ranStaleA = true })
		wa.Close()
		engA.Close() // idempotent guard if close path already ran it
		if !wa.closed.Load() || ctxA.Post(func() {}) || engA.Post(func() {}) {
			wb.Close()
			return fmt.Errorf("closed window A still accepted Post")
		}
		pumpRunLoop(0.1)
		engA.DrainPosted()
		if ranStaleA {
			return fmt.Errorf("queued task on A ran after A Close")
		}
		okB := true
		for i := 0; i < 50; i++ {
			if !ctxB.Post(func() { countB++ }) {
				okB = false
			}
		}
		pumpRunLoop(0.2)
		engB.Scene(200, 120, 1)
		wb.Close()
		engB.Close()
		if !okB || countB != 150 {
			return fmt.Errorf("B affected by A close: okB=%v countB=%d want 150", okB, countB)
		}
	}

	// 5. Window close lifecycle, registry cleanup, and OnClosed/OnClose once semantics.
	w.Close()
	if !w.closed.Load() || onCloseCalls != 1 {
		return fmt.Errorf("after Close: closed=%v onCloseCalls=%d, want true/1", w.closed.Load(), onCloseCalls)
	}
	if _, ok := windowStates.Load(uintptr(w.ns)); ok {
		return fmt.Errorf("closed window still present in windowStates registry")
	}
	if _, ok := viewStates.Load(uintptr(w.view)); ok {
		return fmt.Errorf("closed window view still present in viewStates registry")
	}
	w.Close()
	w.Invalidate()
	if onCloseCalls != 1 {
		return fmt.Errorf("second Close triggered extra OnClose calls: %d", onCloseCalls)
	}
	pumpRunLoop(0.05) // drain releaseOnMainThread tasks before exit

	// 6. Real NSOpenPanel and NSSavePanel configuration on main thread (no modal run).
	openPanel := send(class("NSOpenPanel"), "openPanel")
	retain(openPanel)
	defer release(openPanel)
	configureDialogPanel(openPanel, DialogSpec{
		Title: "Pick files", Prompt: "Choose", Directory: "/tmp",
		Extensions: []string{".PNG", "md", ".png"}, FileName: "init.txt",
	})
	send(openPanel, "setCanChooseDirectories:", 1)
	send(openPanel, "setAllowsMultipleSelection:", 1)
	ft := send(openPanel, "allowedFileTypes")
	var exts []string
	for i := 0; i < sendInt(ft, "count"); i++ {
		exts = append(exts, goString(send(ft, "objectAtIndex:", uintptr(i))))
	}
	if len(exts) != 2 || exts[0] != "png" || exts[1] != "md" {
		return fmt.Errorf("open panel allowedFileTypes = %v, want [png md]", exts)
	}
	if goString(send(openPanel, "title")) != "Pick files" {
		return fmt.Errorf("open panel title = %q", goString(send(openPanel, "title")))
	}
	dirURL := send(openPanel, "directoryURL")
	if dirURL == 0 || goString(send(dirURL, "path")) != "/tmp" {
		return fmt.Errorf("open panel directoryURL path mismatch")
	}
	if !sendBool(openPanel, "canChooseDirectories") || !sendBool(openPanel, "allowsMultipleSelection") {
		return fmt.Errorf("open panel flags not applied")
	}

	savePanel := send(class("NSSavePanel"), "savePanel")
	retain(savePanel)
	defer release(savePanel)
	configureDialogPanel(savePanel, DialogSpec{Directory: "/tmp", FileName: "export.md", Extensions: []string{".md"}})
	send(savePanel, "setCanCreateDirectories:", 1)
	if goString(send(savePanel, "nameFieldStringValue")) != "export.md" {
		return fmt.Errorf("save panel default file name = %q", goString(send(savePanel, "nameFieldStringValue")))
	}
	if !sendBool(savePanel, "canCreateDirectories") {
		return fmt.Errorf("save panel canCreateDirectories not enabled")
	}
	if err := runV07NativeShellSmoke(a, pumpRunLoop); err != nil {
		return err
	}
	return nil
}

// callSetMarkedTextSysV sends setMarkedText:selectedRange:replacementRange: via
// explicit SysV/ARM64 argument slots. purego v0.11.1's typed RegisterFunc can split
// a trailing 16B struct across the last GPR (R9) and stack on amd64 instead of
// placing the whole aggregate on the stack per SysV, so we pass slots directly.
func callSetMarkedTextSysV(fn uintptr, obj id, s objc.SEL, text id, selected, replacement NSRange) {
	if runtime.GOARCH == "amd64" {
		// a6 (R9) is intentionally unused: replacement overflows whole to stack.
		purego.SyscallN(fn, uintptr(obj), uintptr(s), uintptr(text), uintptr(selected.Location), uintptr(selected.Length), 0, uintptr(replacement.Location), uintptr(replacement.Length))
		return
	}
	purego.SyscallN(fn, uintptr(obj), uintptr(s), uintptr(text), uintptr(selected.Location), uintptr(selected.Length), uintptr(replacement.Location), uintptr(replacement.Length))
}
