//go:build darwin && !ios

package macos

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/amuluze/kite/ui"
)

// axIPCChildEnv is also driven through mainThreadUnitEnv selector
// "ax-system-client-ipc-host" in TestMain so the host window lives on the
// process's initial OS main thread.

func runAXSystemClientHostIPC() error {
	a, err := NewApp()
	if err != nil {
		return err
	}
	tabSel := ui.NewSignal("AX-Two")
	listSel := ui.NewSignal(0)
	eng := ui.NewEngine(func() {
		ui.Column().Pad(12).Gap(10).Children(func() {
			ui.Button("AX-Press-Me").Key("axbtn").Width(140).Height(30)
			ui.Tabs([]string{"AX-One", "AX-Two", "AX-Three"}, tabSel).Width(400).Height(36).Key("axtabs")
			ui.List([]string{"row-apple", "row-banana", "row-cherry"}, func(s string) string { return s }, func(r ui.ListRow[string]) {
				ui.Text(r.Item()).Height(24)
			}).RowHeight(24).Height(110).Width(380).Selection(listSel)
		})
	}, 460, 360)
	eng.SetTextMeasurer(TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	w, err := a.NewWindow(WindowOptions{
		Title: "AX-IPC-Host", Width: 460, Height: 360,
		HasPosition: true, InitialX: 120, InitialY: 120,
	}, Callbacks{
		OnPaint: func(ctx uintptr, ww, hh, scale float64) {
			sc := eng.Scene(ww, hh, scale)
			PaintScene(ctx, ww, hh, sc)
		},
		OnWake: func() { eng.DrainPosted() },
	})
	if err != nil {
		return err
	}
	eng.SetInvalidator(w.Invalidate)
	w.state.callbacks.OnAXSnapshot = eng.AccessibilitySnapshot
	w.state.callbacks.OnAXAction = eng.AccessibilityAction
	w.state.callbacks.OnAXNodeAction = func(n *ui.Node, action, val string) bool {
		return eng.AccessibilityNodeAction(n, action, val)
	}
	w.state.callbacks.OnAXFocusedNode = func() *ui.Node { return eng.Focused() }

	// App.Run calls -[NSApplication run] (which calls finishLaunching); because
	// this host manually pumps NSRunLoop slices so it can exit after a bounded
	// lifetime, call finishLaunching explicitly so AppKit registers its AX server
	// (without it external AXUIElement queries fail with kAXErrorCannotComplete).
	send(a.app, "finishLaunching")
	send(a.app, "activateIgnoringOtherApps:", boolArg(true))
	w.Show()
	send(w.ns, "makeKeyAndOrderFront:", 0)
	w.state.axCacheValid = false
	_ = viewAXChildren(w.view)

	endPump(0.5)
	fmt.Println("AX_IPC_HOST_READY")
	os.Stdout.Sync()
	end := time.Now().Add(60 * time.Second)
	for time.Now().Before(end) {
		endPump(0.03)
		eng.DrainPosted()
	}
	return nil
}

func endPump(sec float64) {
	ptr := mustSym(purego.RTLD_DEFAULT, "objc_msgSend")
	var msgF func(uintptr, uintptr, float64) uintptr
	purego.RegisterFunc(&msgF, ptr)
	var msgI func(uintptr, uintptr, uintptr) uintptr
	purego.RegisterFunc(&msgI, ptr)
	rl := msgI(uintptr(class("NSRunLoop")), uintptr(sel("currentRunLoop")), 0)
	d := msgF(uintptr(class("NSDate")), uintptr(sel("dateWithTimeIntervalSinceNow:")), sec)
	msgI(rl, uintptr(sel("runUntilDate:")), d)
}

// Minimal purego bindings for macOS HIServices AX client APIs (external client
// perspective, identical to what VoiceOver queries) and CoreFoundation values.
type axClientC struct {
	createApp   func(int32) uintptr
	createSys   func() uintptr
	copyAttr    func(uintptr, uintptr, *uintptr) int32
	setAttr     func(uintptr, uintptr, uintptr) int32
	performAct  func(uintptr, uintptr) int32
	copyAtPos   func(uintptr, float32, float32, *uintptr) int32
	axValGet    func(uintptr, int, unsafe.Pointer) bool
	obsCreate   func(int32, uintptr, *uintptr) int32
	obsAdd      func(uintptr, uintptr, uintptr, uintptr) int32
	obsGetRLSrc func(uintptr) uintptr

	cfStr        func(uintptr, *byte, uint32) uintptr
	cfRetain     func(uintptr) uintptr
	cfRelease    func(uintptr)
	cfEqual      func(uintptr, uintptr) bool
	cfArrCount   func(uintptr) int64
	cfArrAt      func(uintptr, int64) uintptr
	cfGetTypeID  func(uintptr) uintptr
	cfStrTypeID  func() uintptr
	cfBoolTypeID func() uintptr
	cfNumTypeID  func() uintptr
	cfStrGet     func(uintptr, *byte, int64, uint32) bool
	cfBoolGet    func(uintptr) bool
	cfRLGetCur   func() uintptr
	cfRLAddSrc   func(uintptr, uintptr, uintptr)
	cfRLRemSrc   func(uintptr, uintptr, uintptr)
	cfRLRunMode  func(uintptr, float64, bool) int32
	boolTrue     uintptr
	commonMode   uintptr
}

func newAXClientC(t *testing.T) *axClientC {
	t.Helper()
	as, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	c := &axClientC{}
	purego.RegisterLibFunc(&c.createApp, as, "AXUIElementCreateApplication")
	purego.RegisterLibFunc(&c.createSys, as, "AXUIElementCreateSystemWide")
	purego.RegisterLibFunc(&c.copyAttr, as, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&c.setAttr, as, "AXUIElementSetAttributeValue")
	purego.RegisterLibFunc(&c.performAct, as, "AXUIElementPerformAction")
	purego.RegisterLibFunc(&c.copyAtPos, as, "AXUIElementCopyElementAtPosition")
	purego.RegisterLibFunc(&c.axValGet, as, "AXValueGetValue")
	purego.RegisterLibFunc(&c.obsCreate, as, "AXObserverCreate")
	purego.RegisterLibFunc(&c.obsAdd, as, "AXObserverAddNotification")
	purego.RegisterLibFunc(&c.obsGetRLSrc, as, "AXObserverGetRunLoopSource")

	purego.RegisterLibFunc(&c.cfStr, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&c.cfRetain, cf, "CFRetain")
	purego.RegisterLibFunc(&c.cfRelease, cf, "CFRelease")
	purego.RegisterLibFunc(&c.cfEqual, cf, "CFEqual")
	purego.RegisterLibFunc(&c.cfArrCount, cf, "CFArrayGetCount")
	purego.RegisterLibFunc(&c.cfArrAt, cf, "CFArrayGetValueAtIndex")
	purego.RegisterLibFunc(&c.cfGetTypeID, cf, "CFGetTypeID")
	purego.RegisterLibFunc(&c.cfStrTypeID, cf, "CFStringGetTypeID")
	purego.RegisterLibFunc(&c.cfBoolTypeID, cf, "CFBooleanGetTypeID")
	purego.RegisterLibFunc(&c.cfNumTypeID, cf, "CFNumberGetTypeID")
	purego.RegisterLibFunc(&c.cfStrGet, cf, "CFStringGetCString")
	purego.RegisterLibFunc(&c.cfBoolGet, cf, "CFBooleanGetValue")
	purego.RegisterLibFunc(&c.cfRLGetCur, cf, "CFRunLoopGetCurrent")
	purego.RegisterLibFunc(&c.cfRLAddSrc, cf, "CFRunLoopAddSource")
	purego.RegisterLibFunc(&c.cfRLRemSrc, cf, "CFRunLoopRemoveSource")
	purego.RegisterLibFunc(&c.cfRLRunMode, cf, "CFRunLoopRunInMode")

	c.boolTrue = uintptr(frameworkConst(cf, "kCFBooleanTrue"))
	c.commonMode = uintptr(frameworkConst(cf, "kCFRunLoopDefaultMode"))
	if c.boolTrue == 0 || c.commonMode == 0 {
		t.Fatal("missing kCFBooleanTrue or kCFRunLoopDefaultMode global")
	}
	return c
}

func (c *axClientC) cfstr(s string) uintptr {
	b := append([]byte(s), 0)
	return c.cfStr(0, &b[0], 0x08000100) // kCFStringEncodingUTF8
}

func (c *axClientC) cstr(v uintptr) string {
	if v == 0 {
		return ""
	}
	switch c.cfGetTypeID(v) {
	case c.cfStrTypeID():
		buf := make([]byte, 512)
		if c.cfStrGet(v, &buf[0], int64(len(buf)), 0x08000100) {
			if i := strings.IndexByte(string(buf), 0); i >= 0 {
				return string(buf[:i])
			}
		}
		return ""
	case c.cfBoolTypeID():
		if c.cfBoolGet(v) {
			return "true"
		}
		return "false"
	default:
		return "<non-string-cf>"
	}
}

func (c *axClientC) attrStr(el uintptr, key string) (string, int32) {
	k := c.cfstr(key)
	defer c.cfRelease(k)
	var v uintptr
	err := c.copyAttr(el, k, &v)
	if err != 0 || v == 0 {
		return "", err
	}
	defer c.cfRelease(v)
	return c.cstr(v), 0
}

func (c *axClientC) attrBool(el uintptr, key string) bool {
	s, err := c.attrStr(el, key)
	return err == 0 && s == "true"
}

func (c *axClientC) children(el uintptr) []uintptr {
	k := c.cfstr("AXChildren")
	defer c.cfRelease(k)
	var arr uintptr
	if err := c.copyAttr(el, k, &arr); err != 0 || arr == 0 {
		return nil
	}
	defer c.cfRelease(arr)
	n := int(c.cfArrCount(arr))
	out := make([]uintptr, 0, n)
	for i := 0; i < n; i++ {
		p := c.cfArrAt(arr, int64(i))
		if p != 0 {
			c.cfRetain(p)
			out = append(out, p)
		}
	}
	return out
}

// findRoleLabel returns a +1 CF-retained AXUIElement matching role and AXDescription
// (Kite's accessibilityLabel maps to AXDescription on these custom elements).
func (c *axClientC) findRoleLabel(root uintptr, role, label string) uintptr {
	if root == 0 {
		return 0
	}
	c.cfRetain(root)
	defer c.cfRelease(root)
	r, _ := c.attrStr(root, "AXRole")
	if r == role {
		if label == "" {
			c.cfRetain(root)
			return root
		}
		d, _ := c.attrStr(root, "AXDescription")
		if d == label {
			c.cfRetain(root)
			return root
		}
	}
	kids := c.children(root)
	defer func() {
		for _, k := range kids {
			c.cfRelease(k)
		}
	}()
	for _, ch := range kids {
		if hit := c.findRoleLabel(ch, role, label); hit != 0 {
			return hit
		}
	}
	return 0
}

func (c *axClientC) press(el uintptr) int32 {
	ka := c.cfstr("AXPress")
	defer c.cfRelease(ka)
	return c.performAct(el, ka)
}

func (c *axClientC) frameXY(el uintptr) (x, y, w, h float64) {
	var pt, sz [2]float64
	kp := c.cfstr("AXPosition")
	var pv uintptr
	if c.copyAttr(el, kp, &pv) == 0 && pv != 0 {
		c.axValGet(pv, 1, unsafe.Pointer(&pt[0])) // kAXValueTypeCGPoint
		c.cfRelease(pv)
	}
	c.cfRelease(kp)
	ks := c.cfstr("AXSize")
	var sv uintptr
	if c.copyAttr(el, ks, &sv) == 0 && sv != 0 {
		c.axValGet(sv, 2, unsafe.Pointer(&sz[0])) // kAXValueTypeCGSize
		c.cfRelease(sv)
	}
	c.cfRelease(ks)
	return pt[0], pt[1], sz[0], sz[1]
}

type axNotifEvent struct {
	name, role, desc string
}

// TestAXSystemClientIPC verifies Kite's native AppKit accessibility bridge from
// an external AX client process using AXUIElement / AXObserver C APIs over Mach
// IPC (the same interface VoiceOver uses), rather than in-process ObjC selector
// calls. Skips cleanly when the host lacks Accessibility trust (e.g. CI runners).
func TestAXSystemClientIPC(t *testing.T) {
	// CFRunLoopGetCurrent and CFRunLoopRunInMode must target one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	c := newAXClientC(t)
	trustLib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	var trusted func() bool
	purego.RegisterLibFunc(&trusted, trustLib, "AXIsProcessTrusted")
	if !trusted() {
		t.Skip("host lacks macOS Accessibility trust (AXIsProcessTrusted=false); cross-process AX IPC test skipped")
	}
	if cgSessionScreenLocked() {
		t.Skip("console screen is locked (CGSSessionScreenIsLocked=true); macOS WindowServer deliberately hides all app windows from cross-process AX while locked")
	}

	ctxChild := exec.Command(os.Args[0], "-test.run=^$")
	ctxChild.Env = append(os.Environ(), mainThreadUnitEnv+"=ax-system-client-ipc-host")
	outPipe, err := ctxChild.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	ctxChild.Stderr = ctxChild.Stdout
	if err := ctxChild.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = ctxChild.Process.Kill()
		_ = ctxChild.Wait()
	})

	sc := bufio.NewScanner(outPipe)
	readyCh := make(chan error, 1)
	go func() {
		found := false
		for sc.Scan() {
			line := sc.Text()
			if strings.Contains(line, "AX_IPC_HOST_READY") {
				found = true
				readyCh <- nil
				// Keep draining so child stdout pipe never blocks.
				continue
			}
			if strings.Contains(line, "FAIL") || strings.Contains(line, "panic") {
				fmt.Println("[ax-ipc-host]", line)
			}
		}
		if !found {
			readyCh <- fmt.Errorf("child exited before AX_IPC_HOST_READY")
		}
	}()
	if err := <-readyCh; err != nil {
		t.Fatal(err)
	}

	app := c.createApp(int32(ctxChild.Process.Pid))
	if app == 0 {
		t.Fatal("AXUIElementCreateApplication returned nil")
	}
	defer c.cfRelease(app)
	var winsArr uintptr
	kc := c.cfstr("AXChildren")
	copyErr := int(c.copyAttr(app, kc, &winsArr))
	c.cfRelease(kc)
	if copyErr != 0 || winsArr == 0 {
		t.Fatalf("external AXUIElement could not read application AXChildren (AXError=%d); finishLaunching/AX bridge not visible over IPC", copyErr)
	}
	c.cfRelease(winsArr)

	// 1. Tree structure and hierarchy over real AX IPC.
	groupEl := c.findRoleLabel(app, "AXTabGroup", "")
	listEl := c.findRoleLabel(app, "AXList", "")
	btnEl := c.findRoleLabel(app, "AXButton", "AX-Press-Me")
	if groupEl == 0 || listEl == 0 || btnEl == 0 {
		t.Fatalf("missing elements over system AX: group=%x list=%x btn=%x", groupEl, listEl, btnEl)
	}
	defer c.cfRelease(groupEl)
	defer c.cfRelease(listEl)
	defer c.cfRelease(btnEl)

	// Top-level view children must contain containers, not loose AXTab/AXRow.
	viewRoot := c.findRoleLabel(app, "AXGroup", "")
	if viewRoot != 0 {
		for _, ch := range c.children(viewRoot) {
			r, _ := c.attrStr(ch, "AXRole")
			c.cfRelease(ch)
			if r == "AXTab" || r == "AXRow" {
				t.Fatalf("loose %s found at top-level KiteView system AXChildren", r)
			}
		}
		c.cfRelease(viewRoot)
	}

	// Read AXTab children and AXRow children directly from containers' AXChildren.
	tabsKids := c.children(groupEl)
	defer func() {
		for _, el := range tabsKids {
			c.cfRelease(el)
		}
	}()
	if len(tabsKids) != 3 {
		t.Fatalf("AXTabGroup system AXChildren count = %d, want 3", len(tabsKids))
	}
	wantTabs := []string{"AX-One", "AX-Two", "AX-Three"}
	for i, el := range tabsKids {
		r, _ := c.attrStr(el, "AXRole")
		lbl, _ := c.attrStr(el, "AXDescription")
		if r != "AXTab" || lbl != wantTabs[i] {
			t.Fatalf("AXTab[%d] role/label = %s/%q, want AXTab/%q", i, r, lbl, wantTabs[i])
		}
		// AXParent must equal groupEl.
		kp := c.cfstr("AXParent")
		var par uintptr
		pe := c.copyAttr(el, kp, &par)
		c.cfRelease(kp)
		if pe != 0 || par == 0 {
			t.Fatalf("AXTab[%d] AXParent read failed: %d", i, pe)
		}
		eq := c.cfEqual(par, groupEl)
		c.cfRelease(par)
		if !eq {
			t.Fatalf("AXTab[%d] AXParent does not point to its AXTabGroup", i)
		}
	}

	// Hold system element handles BEFORE press and verify in-place live updates.
	tabOne, tabTwo, tabThree := tabsKids[0], tabsKids[1], tabsKids[2]
	if !c.attrBool(tabTwo, "AXSelected") || c.attrBool(tabThree, "AXSelected") {
		t.Fatalf("initial system AXSelected wrong: Two=%v Three=%v", c.attrBool(tabTwo, "AXSelected"), c.attrBool(tabThree, "AXSelected"))
	}
	if err := c.press(tabThree); err != 0 {
		t.Fatalf("AXUIElementPerformAction(AXPress) on AX-Three failed: AXError=%d", err)
	}
	if !c.waitFor(func() bool { return c.attrBool(tabThree, "AXSelected") && !c.attrBool(tabTwo, "AXSelected") }) {
		t.Fatalf("held AXTab AXSelected did not update after system AXPress: Three=%v Two=%v",
			c.attrBool(tabThree, "AXSelected"), c.attrBool(tabTwo, "AXSelected"))
	}
	if gv, _ := c.attrStr(groupEl, "AXValue"); gv != "AX-Three" {
		t.Fatalf("held AXTabGroup AXValue after system AXPress = %q, want AX-Three", gv)
	}

	// Row press through system AXPress inside AXList.
	rowsKids := c.children(listEl)
	if len(rowsKids) < 2 {
		for _, el := range rowsKids {
			c.cfRelease(el)
		}
		t.Fatalf("AXList system AXChildren count = %d, want >= 2 rows", len(rowsKids))
	}
	defer func() {
		for _, el := range rowsKids {
			c.cfRelease(el)
		}
	}()
	if err := c.press(rowsKids[1]); err != 0 {
		t.Fatalf("AXPress on AXRow[1] failed: AXError=%d", err)
	}
	if !c.waitFor(func() bool { return c.attrBool(rowsKids[1], "AXSelected") && !c.attrBool(rowsKids[0], "AXSelected") }) {
		t.Fatalf("AXRow AXSelected after system AXPress wrong: row0=%v row1=%v",
			c.attrBool(rowsKids[0], "AXSelected"), c.attrBool(rowsKids[1], "AXSelected"))
	}

	// 2. System hit test (AXUIElementCopyElementAtPosition) routes to Kite's view hit test.
	sysWide := c.createSys()
	defer c.cfRelease(sysWide)
	px, py, pw, ph := c.frameXY(tabOne)
	var hit uintptr
	if herr := c.copyAtPos(sysWide, float32(px+pw/2), float32(py+ph/2), &hit); herr != 0 || hit == 0 {
		t.Fatalf("AXUIElementCopyElementAtPosition failed: AXError=%d", herr)
	}
	hr, _ := c.attrStr(hit, "AXRole")
	hl, _ := c.attrStr(hit, "AXDescription")
	c.cfRelease(hit)
	if hr != "AXTab" || hl != "AX-One" {
		t.Fatalf("system AX hit test returned role=%q label=%q, want AXTab/AX-One", hr, hl)
	}

	// 3. Cross-process AXObserver notifications (AXValueChanged + AXFocusedUIElementChanged).
	notifCh := make(chan axNotifEvent, 32)
	cbFn := func(observer uintptr, element uintptr, notification uintptr, refcon uintptr) {
		// Keep callback non-reentrant (no AXUIElement queries inside runloop callback).
		ev := axNotifEvent{name: c.cstr(notification)}
		select {
		case notifCh <- ev:
		default:
		}
	}
	cbPtr := purego.NewCallback(cbFn)
	defer runtime.KeepAlive(cbFn)

	var obs uintptr
	if err := c.obsCreate(int32(ctxChild.Process.Pid), cbPtr, &obs); err != 0 || obs == 0 {
		t.Fatalf("AXObserverCreate failed: %d", err)
	}
	rl := c.cfRLGetCur()
	src := c.obsGetRLSrc(obs)
	c.cfRLAddSrc(rl, src, c.commonMode)
	defer func() {
		c.cfRLRemSrc(rl, src, c.commonMode)
		c.cfRelease(obs)
	}()

	addNotif := func(target uintptr, name string) {
		kn := c.cfstr(name)
		defer c.cfRelease(kn)
		if err := c.obsAdd(obs, target, kn, 0); err != 0 {
			t.Fatalf("AXObserverAddNotification(%s) failed: AXError=%d", name, err)
		}
	}
	addNotif(groupEl, "AXValueChanged")
	addNotif(app, "AXFocusedUIElementChanged")

	// Give AX server a moment to finish observer registration.
	c.pumpCF(0.2)

	// Drain any pending events.
	drainNotifs := func() []axNotifEvent {
		var out []axNotifEvent
		for {
			select {
			case ev := <-notifCh:
				out = append(out, ev)
			default:
				return out
			}
		}
	}
	drainNotifs()

	// (a) Press AX-One -> Tabs value changes from AX-Three to AX-One and emits AXValueChanged.
	if err := c.press(tabOne); err != 0 {
		t.Fatalf("AXPress on AX-One for observer test failed: %d", err)
	}
	gotValue := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !gotValue {
		c.pumpCF(0.1)
		for _, ev := range drainNotifs() {
			if ev.name == "AXValueChanged" {
				gotValue = true
			}
		}
	}
	if !gotValue {
		t.Fatal("external AXObserver did not receive AXValueChanged over IPC after AXPress value change")
	}

	// (b) Focus change to button via system AXFocused -> AXFocusedUIElementChanged to app observer,
	// and AXFocused readback / app AXFocusedUIElement must point to button.
	kfoc := c.cfstr("AXFocused")
	if serr := c.setAttr(btnEl, kfoc, c.boolTrue); serr != 0 {
		c.cfRelease(kfoc)
		t.Fatalf("AXUIElementSetAttributeValue(AXFocused) failed: %d", serr)
	}
	c.cfRelease(kfoc)

	gotFocus := false
	var focusPayload axNotifEvent
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		c.pumpCF(0.1)
		for _, ev := range drainNotifs() {
			if ev.name == "AXFocusedUIElementChanged" {
				gotFocus = true
				focusPayload = ev
			}
		}
		if gotFocus {
			break
		}
	}
	if !c.attrBool(btnEl, "AXFocused") {
		t.Fatal("AXFocused readback on button after system AXFocused set is false")
	}
	// App-level AXFocusedUIElement must be CFEqual to held btnEl.
	ku := c.cfstr("AXFocusedUIElement")
	var fui uintptr
	fuiErr := c.copyAttr(app, ku, &fui)
	c.cfRelease(ku)
	if fuiErr != 0 || fui == 0 || !c.cfEqual(fui, btnEl) {
		if fui != 0 {
			c.cfRelease(fui)
		}
		t.Fatalf("app AXFocusedUIElement does not equal focused button (err=%d fui=%x btn=%x)", fuiErr, fui, btnEl)
	}
	c.cfRelease(fui)
	if !gotFocus {
		t.Fatalf("external AXObserver on app did not receive AXFocusedUIElementChanged over IPC (last payload=%+v)", focusPayload)
	}
}

func (c *axClientC) pumpCF(sec float64) {
	c.cfRLRunMode(c.commonMode, sec, false)
}

func (c *axClientC) waitFor(cond func() bool) bool {
	deadline := time.Now().Add(2 * time.Second)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		c.pumpCF(0.05)
	}
}

// cgSessionScreenLocked reports CGSSessionScreenIsLocked from CoreGraphics'
// session dictionary (plus false when on-console info is unavailable).
func cgSessionScreenLocked() bool {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
	if err != nil {
		return false
	}
	var copyDict func() uintptr
	purego.RegisterLibFunc(&copyDict, cg, "CGSessionCopyCurrentDictionary")
	d := copyDict()
	if d == 0 {
		return false
	}
	defer cfReleaseGlobal(d)
	cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if err != nil {
		return false
	}
	ks := newClientCFString(cfLib, "CGSSessionScreenIsLocked")
	defer cfReleaseGlobal(ks)
	var getVal func(uintptr, uintptr) uintptr
	purego.RegisterLibFunc(&getVal, cfLib, "CFDictionaryGetValue")
	v := getVal(d, ks)
	if v == 0 {
		return false
	}
	var boolVal func(uintptr) bool
	purego.RegisterLibFunc(&boolVal, cfLib, "CFBooleanGetValue")
	return boolVal(v)
}

func newClientCFString(cfLib uintptr, s string) uintptr {
	sym, err := purego.Dlsym(cfLib, "CFStringCreateWithCString")
	if err != nil || sym == 0 {
		return 0
	}
	var f func(uintptr, *byte, uint32) uintptr
	purego.RegisterFunc(&f, sym)
	b := append([]byte(s), 0)
	return f(0, &b[0], 0x08000100)
}

func cfReleaseGlobal(p uintptr) {
	if p == 0 {
		return
	}
	cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if err != nil {
		return
	}
	var rel func(uintptr)
	purego.RegisterLibFunc(&rel, cfLib, "CFRelease")
	rel(p)
}
