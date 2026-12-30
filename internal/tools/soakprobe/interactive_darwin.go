//go:build darwin && !ios

package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sync/atomic"
	"time"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
	"github.com/ebitengine/purego"
)

// interactiveMeta carries interactive-workload-only counters. Nil in idle mode.
type interactiveMeta struct {
	CooldownSec            float64          `json:"cooldown_sec"`
	ActionsTotal           int64            `json:"actions_total"`
	EventsDispatched       int64            `json:"events_dispatched"`
	PaintPassesTotal       int64            `json:"paint_passes_total"`
	AchievedActionsPerSec  float64          `json:"achieved_actions_per_sec"`
	TargetActionsPerSec    float64          `json:"target_actions_per_sec"`
	StepP95FirstWindowMs   float64          `json:"step_p95_first_window_ms"`
	StepP95LastWindowMs    float64          `json:"step_p95_last_window_ms"`
	StepP95MaxWindowMs     float64          `json:"step_p95_max_window_ms"`
	PostCooldownTrans      int              `json:"post_cooldown_active_transitions"`
	PostCooldownNativeDraw int              `json:"post_cooldown_native_paints_in_3s"`
	PostCooldownFootprint  float64          `json:"post_cooldown_footprint_mb"`
	ActionCounts           map[string]int64 `json:"action_counts"`

	MetalNativeFrames                int64  `json:"metal_native_frames,omitempty"`
	CGNativeFrames                   int64  `json:"cg_native_frames,omitempty"`
	MetalFallbackFrames              int64  `json:"metal_fallback_frames,omitempty"`
	MetalToggleCount                 int64  `json:"metal_toggle_count,omitempty"`
	MetalToggleFailures              int64  `json:"metal_toggle_failures,omitempty"`
	RetainedPartialFrames            int    `json:"retained_partial_frames,omitempty"`
	DisplayClockRawTicks             uint64 `json:"display_clock_raw_ticks,omitempty"`
	QuietDisplayClockTicks           uint64 `json:"quiet_display_clock_ticks,omitempty"`
	DisplayClockRunningAfterCooldown bool   `json:"display_clock_running_after_cooldown"`
}

// bitmapTarget owns a CGBitmapContext with a CoreGraphics-allocated backing
// store (data=NULL): CoreGraphics owns the pixel buffer for the context lifetime
// rather than retaining a Go heap pointer. Only touched on the main thread.
type bitmapTarget struct {
	ctx   uintptr
	space uintptr
}

func newBitmapTarget(w, h int) *bitmapTarget {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
	if err != nil {
		panic(err)
	}
	var colorSpaceCreate func() uintptr
	purego.RegisterLibFunc(&colorSpaceCreate, cg, "CGColorSpaceCreateDeviceRGB")
	var bitmapCreate func(data uintptr, width, height, bitsPerComponent, bytesPerRow, space uintptr, bitmapInfo uint32) uintptr
	purego.RegisterLibFunc(&bitmapCreate, cg, "CGBitmapContextCreate")
	space := colorSpaceCreate()
	const bitmapInfo = uint32(4<<12 | 1) // kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast
	ctx := bitmapCreate(0, uintptr(w), uintptr(h), 8, uintptr(w*4), space, bitmapInfo)
	if ctx == 0 {
		panic("CGBitmapContextCreate returned nil for interactive soak")
	}
	return &bitmapTarget{ctx: ctx, space: space}
}

func (b *bitmapTarget) close() {
	if b == nil || b.ctx == 0 {
		return
	}
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
	if err == nil {
		var rel func(uintptr)
		purego.RegisterLibFunc(&rel, cg, "CGContextRelease")
		rel(b.ctx)
	}
	b.ctx = 0
}

type soakTreeNode struct {
	id    string
	label string
	kids  []soakTreeNode
}

type interactiveState struct {
	tab       *ui.Signal[string]
	pkgSel    *ui.Signal[string]
	treeSel   *ui.Signal[string]
	inputA    *ui.Signal[string]
	notes     *ui.Signal[string]
	city      *ui.Signal[string]
	choice    *ui.Signal[string]
	cbA       *ui.Signal[bool]
	slider    *ui.Signal[float64]
	showExtra *ui.Signal[bool]
	dlgOpen   *ui.Signal[bool]
	extraRows *ui.Signal[[]string]
	pulse     *ui.Signal[int]
}

func makeExtraRows(n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = fmt.Sprintf("extra-row-%03d", i)
	}
	return out
}

// buildInteractiveView creates a one-time 4-tab workload view. Closures inside
// ui.Show re-run on mount; callers must check Bounds() != zero before using refs
// because detached nodes report zero bounds.
func buildInteractiveView(st *interactiveState, refs map[string]*ui.Node) func() {
	tableRows := make([]string, 400)
	for i := range tableRows {
		tableRows[i] = fmt.Sprintf("item-%03d", i)
	}
	cols := []ui.TableColumn[string]{
		{Title: "Name", Weight: 2, Value: func(s string) string { return s }},
		{Title: "Code", Weight: 1, Value: func(s string) string { return "N-" + s }},
	}
	roots := make([]soakTreeNode, 24)
	for r := range roots {
		kids := make([]soakTreeNode, 4)
		for k := range kids {
			kids[k] = soakTreeNode{id: fmt.Sprintf("root-%d-leaf-%d", r, k), label: fmt.Sprintf("leaf-%d-%d", r, k)}
		}
		roots[r] = soakTreeNode{id: fmt.Sprintf("root-%d", r), label: fmt.Sprintf("branch-%02d", r), kids: kids}
	}

	return func() {
		root := ui.Column().Width(940).Height(660).Gap(8).Key("soak-root")
		root.Children(func() {
			ui.Tabs([]string{"data", "form", "scroll", "tree"}, st.tab).Key("soak-tabs").Width(940).Height(34)
			ui.Column().Width(220).Height(6).Radius(3).
				Background(func() ui.Color {
					if st.pulse.Get()%2 == 0 {
						return ui.Hex("#007AFF")
					}
					return ui.Hex("#34C759")
				}).Transition(150*time.Millisecond, ui.TransitionBackground)

			ui.Show(func() bool { return st.tab.Get() == "data" }, func() {
				ui.Column().Width(940).Height(590).Gap(8).Children(func() {
					refs["inputA"] = ui.TextInput(st.inputA).Key("soak-input-a").Width(320).Height(32)
					ui.Button("Open Modal").Key("soak-dlg-btn").OnClick(func() { st.dlgOpen.Set(true) })
					refs["cbA"] = ui.Checkbox(st.cbA, "data flag").Key("soak-cb-a")
					refs["table"] = ui.Table(cols, tableRows, func(s string) string { return s }, st.pkgSel).
						Key("soak-table").Width(920).Height(360).RowHeight(24).Typeahead(true)
					ui.Textf("sel=%s pulse=%d", st.pkgSel, st.pulse).FontSize(12)
				})
			})

			ui.Show(func() bool { return st.tab.Get() == "form" }, func() {
				ui.Column().Width(940).Height(590).Gap(6).Children(func() {
					ui.FormField("Name", ui.TextInput(st.inputA).Key("soak-input-a").Width(300).Height(32))
					refs["notes"] = ui.TextArea(st.notes).Key("soak-notes").Width(360).Height(64)
					refs["combo"] = ui.Combobox([]string{"Shanghai", "Shenzhen", "Suzhou", "Hangzhou", "Beijing", "Chengdu"}, st.city).Key("soak-combo").Width(260)
					refs["select"] = ui.Select([]string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"}, st.choice).Key("soak-select").Width(220)
					refs["slider"] = ui.Slider(st.slider, 0, 100).Key("soak-slider").Width(300)
					ui.Button("Toggle Extra").Key("soak-extra-btn").OnClick(func() { st.showExtra.Set(!st.showExtra.Peek()) })
					ui.Show(st.showExtra, func() {
						ui.Column().Width(880).Gap(3).Children(func() {
							for i := 0; i < 8; i++ {
								ui.Text(fmt.Sprintf("mounted-extra-%d", i)).Height(20)
							}
						})
					})
					ui.Each(st.extraRows, func(s string) string { return s }, func(s string) {
						ui.Text(s).Height(18)
					})
				})
			})

			ui.Show(func() bool { return st.tab.Get() == "scroll" }, func() {
				ui.Column().Width(940).Height(590).Children(func() {
					refs["scroll"] = ui.Scroll().Key("soak-scroll").Width(900).Height(540).ScrollbarAutoHide(true).Children(func() {
						ui.Column().Width(860).Gap(4).Children(func() {
							for i := 0; i < 220; i++ {
								ui.Text(fmt.Sprintf("scroll-line-%03d", i)).Height(24)
							}
							ui.Textf("pulse=%d", st.pulse).Height(24)
						})
					})
				})
			})

			ui.Show(func() bool { return st.tab.Get() == "tree" }, func() {
				ui.Column().Width(940).Height(590).Children(func() {
					refs["tree"] = ui.Tree(roots, func(n soakTreeNode) []soakTreeNode { return n.kids },
						func(n soakTreeNode) string { return n.id }, func(n soakTreeNode) string { return n.label },
						st.treeSel).Key("soak-tree").Width(880).Height(540).RowHeight(24).Typeahead(true)
				})
			})

			root.Dialog(st.dlgOpen, ui.DialogOptions{Title: "Soak Modal", Width: 380, CloseOnScrim: true}, func() {
				ui.Column().Gap(10).Children(func() {
					ui.Text("Modal content for interactive churn").Height(24)
					ui.Button("Dismiss").OnClick(func() { st.dlgOpen.Set(false) })
				})
			})
		})
	}
}

func resetCanonicalState(st *interactiveState, refs map[string]*ui.Node, eng *ui.Engine) {
	for k := range refs {
		delete(refs, k)
	}
	st.dlgOpen.Set(false)
	st.tab.Set("data")
	st.showExtra.Set(false)
	st.extraRows.Set(makeExtraRows(24))
	st.inputA.Set("")
	st.notes.Set("")
	st.cbA.Set(false)
	st.slider.Set(40)
	st.city.Set("Shanghai")
	st.choice.Set("Alpha")
	st.pkgSel.Set("pkg-000")
	eng.HandleFocusLoss()
	eng.DrainPosted()
}

// stepStats is only accessed on the main thread (inside eng.Post tasks).
type stepStats struct{ durs []float64 }

func (r *stepStats) reset()                 { r.durs = r.durs[:0] }
func (r *stepStats) record(d time.Duration) { r.durs = append(r.durs, float64(d.Nanoseconds())/1e6) }
func (r *stepStats) p95() float64           { return percentile(r.durs, 0.95) }

// metalCycleWantsOn returns desired Metal state on a 30s cycle (20s on, 10s off).
func metalCycleWantsOn(elapsed time.Duration) bool {
	return elapsed%(30*time.Second) < 20*time.Second
}

// runInteractiveHost runs on the main OS thread and enters production NSApp.run
// via app.Run(). All workload actions, sampling and diagnostics run on the main
// thread as Engine.Post tasks drained from native runloop wakeups (never from
// Go stack slices interleaved with NSRunLoop runUntilDate: slices).
func runInteractiveHost(warmup, settle, workDur, cooldown, sampleEvery time.Duration, rateHz float64, seed int64, metalSoak bool) error {
	app, err := macos.NewApp()
	if err != nil {
		return err
	}
	st := &interactiveState{
		tab:       ui.NewSignal("data"),
		pkgSel:    ui.NewSignal("pkg-000"),
		treeSel:   ui.NewSignal("branch-00"),
		inputA:    ui.NewSignal(""),
		notes:     ui.NewSignal(""),
		city:      ui.NewSignal("Shanghai"),
		choice:    ui.NewSignal("Alpha"),
		cbA:       ui.NewSignal(false),
		slider:    ui.NewSignal(40.0),
		showExtra: ui.NewSignal(false),
		dlgOpen:   ui.NewSignal(false),
		extraRows: ui.ListValueFunc(makeExtraRows(24)),
		pulse:     ui.NewSignal(0),
	}
	refs := make(map[string]*ui.Node)
	eng := ui.NewEngine(buildInteractiveView(st, refs), 960, 680)
	eng.SetTextMeasurer(macos.TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)
	bt := newBitmapTarget(960, 680)

	var nativePaints, nativeWakes atomic.Int64
	var paintPasses atomic.Int64
	var win *macos.Window
	var metalNativeFrames, cgNativeFrames, metalFallbackFrames, metalToggleCount, metalToggleFailures atomic.Int64
	var useMetal atomic.Bool
	win, err = app.NewWindow(macos.WindowOptions{
		Title: "Kite Interactive Soak Host", Width: 960, Height: 680,
		HasPosition: true, InitialX: 40, InitialY: 40,
	}, macos.Callbacks{
		OnPaint: func(ctx uintptr, w, h, scale float64) {
			nativePaints.Add(1)
			sc := eng.Scene(w, h, scale)
			if useMetal.Load() {
				if win.TryPaintSceneMetal(w, h, scale, sc) {
					metalNativeFrames.Add(1)
					return
				}
				metalFallbackFrames.Add(1)
			}
			win.PaintScene(ctx, w, h, scale, sc)
			cgNativeFrames.Add(1)
		},
		OnWake: func() {
			nativeWakes.Add(1)
			eng.DrainPosted()
		},
	})
	if err != nil {
		return err
	}
	eng.SetInvalidator(win.Invalidate)
	win.Show()
	if metalSoak {
		// P3 production wiring (mirrors app.NewWindow) + initial P4 opt-in.
		win.EnableDisplayClock(eng)
		if win.SetMetalRendererEnabled(true) {
			useMetal.Store(true)
			metalToggleCount.Add(1)
		} else {
			metalToggleFailures.Add(1)
		}
	}

	paintNow := func() { // main thread only
		paintPasses.Add(1)
		sc := eng.Scene(960, 680, 1.0)
		macos.PaintScene(bt.ctx, 960, 680, sc)
	}

	rng := rand.New(rand.NewPCG(uint64(seed), uint64(seed)^0x9e3779b97f4a7c15))
	words := []string{"ban", "app", "che", "ite", "up", "shi", "北", "京", "main", "fix"}
	navKeys := []string{"Down", "Up", "PageDown", "PageUp", "Home", "End"}

	// Main-thread-only mutable accumulators (accessed inside eng.Post closures).
	actionCounts := make(map[string]int64)
	eventsTotal := int64(0)
	rec := &stepStats{}
	var rows []sampleRow
	cpuLast := selfCPUMs()
	var pLast, wkLast int64 = nativePaints.Load(), nativeWakes.Load()
	var diagBase, diagEnd ui.Diagnostics
	var transAfterCooldown int
	var actionsBeforeWork, workActionsDone int64

	runTick := func() { // main thread only (drained via OnWake -> DrainPosted)
		t0 := time.Now()
		cat := "misc"
		clickOp := func(x, y float64) {
			eng.HandleMouseMove(x, y)
			eng.HandleMouseDown(x, y, 0)
			eng.HandleMouseUp(x, y, 0)
			eventsTotal += 3
		}
		pressKey := func(k string, mods ui.Modifiers) {
			ev := ui.KeyEvent{Mods: mods}
			if len([]rune(k)) == 1 {
				ev.Text = k
			} else {
				ev.Key = k
			}
			eng.HandleKey(ev)
			eventsTotal++
		}
		usable := func(n *ui.Node) bool {
			if n == nil {
				return false
			}
			b := n.Bounds()
			return b.W > 0 && b.H > 0
		}
		clickNodeCenter := func(key string) bool {
			n := refs[key]
			if !usable(n) {
				return false
			}
			b := n.Bounds()
			clickOp(b.X+b.W/2, b.Y+b.H/2)
			return true
		}
		clearRefs := func() {
			for k := range refs {
				delete(refs, k)
			}
		}
		setTabNow := func(name string) {
			if st.tab.Peek() != name {
				clearRefs()
				st.tab.Set(name)
			}
			eng.DrainPosted()
			paintNow()
		}
		focusInnerByClick := func(key string) bool {
			n := refs[key]
			if !usable(n) {
				return false
			}
			b := n.Bounds()
			clickOp(b.X+b.W/2, b.Y+52)
			return true
		}

		if st.dlgOpen.Peek() {
			switch rng.IntN(4) {
			case 0:
				st.dlgOpen.Set(false)
				cat = "dialog-close-signal"
			case 1:
				clickOp(20, 640)
				cat = "dialog-outside-click"
			default:
				pressKey("Escape", 0)
				cat = "dialog-escape"
			}
		} else {
			switch rng.IntN(12) {
			case 0:
				nextTab := []string{"data", "form", "scroll", "tree"}[rng.IntN(4)]
				if st.tab.Peek() != nextTab {
					clearRefs()
					st.tab.Set(nextTab)
				}
				cat = "tab-switch"
			case 1:
				setTabNow("data")
				focusInnerByClick("table")
				for i := 0; i < 3; i++ {
					pressKey(navKeys[rng.IntN(len(navKeys))], 0)
				}
				for _, ch := range "item" {
					pressKey(string(ch), 0)
				}
				cat = "table-nav-typeahead"
			case 2:
				st.dlgOpen.Set(true)
				pressKey("Tab", 0)
				cat = "dialog-open"
			case 3:
				setTabNow("data")
				if n := refs["inputA"]; usable(n) {
					n.RequestFocus()
					eng.HandleText(words[rng.IntN(len(words))])
					eventsTotal++
					pressKey("Backspace", 0)
					if rng.IntN(3) == 0 {
						st.inputA.Set("")
					}
					cat = "textinput-edit"
				}
			case 4:
				setTabNow("form")
				if n := refs["notes"]; usable(n) {
					n.RequestFocus()
					eng.SetMarkedText("拼")
					eng.SetMarkedText("拼音")
					if rng.IntN(3) == 0 {
						eng.UnmarkText()
					} else {
						eng.HandleText("拼")
					}
					eventsTotal += 3
					if st.notes.Peek() != "" && rng.IntN(4) == 0 {
						st.notes.Set("")
					}
					cat = "ime-marked-commit"
				}
			case 5:
				setTabNow("form")
				switch rng.IntN(4) {
				case 0:
					if !clickNodeCenter("cbA") {
						st.cbA.Set(!st.cbA.Peek())
					}
					cat = "checkbox"
				case 1:
					if n := refs["slider"]; usable(n) {
						n.RequestFocus()
						pressKey("Left", 0)
						pressKey("Right", 0)
					}
					cat = "slider"
				case 2:
					if clickNodeCenter("combo") {
						eng.HandleText([]string{"sh", "sz", "be", "su"}[rng.IntN(4)])
						eventsTotal++
						pressKey("Enter", 0)
						pressKey("Escape", 0)
					}
					cat = "combobox"
				default:
					if clickNodeCenter("select") {
						pressKey("Down", 0)
						pressKey("Up", 0)
						if rng.IntN(2) == 0 {
							pressKey("Enter", 0)
						} else {
							pressKey("Escape", 0)
						}
					}
					cat = "select"
				}
			case 6:
				setTabNow("form")
				st.showExtra.Set(!st.showExtra.Peek())
				st.extraRows.Set(makeExtraRows(8 + rng.IntN(96)))
				cat = "show-each-churn"
			case 7:
				setTabNow("scroll")
				if n := refs["scroll"]; usable(n) {
					if rng.IntN(2) == 0 {
						n.ScrollToSmooth(float64(rng.IntN(3600)))
					} else {
						n.ScrollTo(float64(rng.IntN(3000)))
					}
				}
				eng.HandleScroll(450, 300, float64(rng.IntN(120)-60))
				eventsTotal += 2
				cat = "scroll-smooth-interrupt"
			case 8:
				setTabNow("tree")
				focusInnerByClick("tree")
				pressKey("Right", 0)
				pressKey("Down", 0)
				pressKey("Left", 0)
				if rng.IntN(3) == 0 {
					pressKey("b", 0)
					pressKey("r", 0)
				}
				cat = "tree-expand-typeahead"
			case 9:
				st.pulse.Set(st.pulse.Peek() + 1)
				cat = "signal-pulse"
			case 10:
				setTabNow("data")
				focusInnerByClick("table")
				pressKey("a", ui.ModCmd)
				pressKey("c", ui.ModCmd)
				cat = "clipboard-selectall"
			default:
				sc := eng.Scene(960, 680, 1)
				x, y, ok := 0.0, 0.0, false
				for _, op := range sc.Ops {
					if op.Kind == ui.OpText && op.Text == "item-010" {
						x, y, ok = op.X+4, op.Y-4, true
						break
					}
				}
				if ok {
					clickOp(x, y)
				} else {
					pressKey("Tab", 0)
				}
				cat = "row-click-traversal"
			}
		}
		actionCounts[cat]++
		paintNow()
		rec.record(time.Since(t0))
	}

	makeRowOnMain := func(phase string, tSec float64) {
		nCPU := selfCPUMs()
		dCPU := nCPU - cpuLast
		cpuLast = nCPU
		np := nativePaints.Load()
		nw := nativeWakes.Load()
		ps, _ := sampleProc(pidSelf())
		r := sampleRow{
			Index: len(rows), Phase: phase, ElapsedSec: tSec,
			FootprintMB: ps.footprintMB, RSSMB: ps.rssMB,
			CPUms: dCPU, Paints: int(np - pLast), Wakes: int(nw - wkLast),
			ActiveTrans: eng.Diagnostics().ActiveTransitions,
			StepP95Ms:   rec.p95(),
		}
		pLast, wkLast = np, nw
		rows = append(rows, r)
		rec.reset()
		fmt.Printf("SOAK_TICK i=%d phase=%s t=%.0f fp=%.1fMB cpu=%.1fms paints=%d p95step=%.2fms\n",
			len(rows), phase, tSec, r.FootprintMB, r.CPUms, r.Paints, r.StepP95Ms)
		os.Stdout.Sync()
	}

	// runOnMain posts fn to Engine main queue and blocks the timeline goroutine
	// (never the main thread) until fn has executed on the main thread.
	runOnMain := func(fn func()) {
		done := make(chan struct{})
		eng.Post(func() {
			fn()
			close(done)
		})
		<-done
	}

	stopToggle := make(chan struct{})
	toggleDone := make(chan struct{})
	if metalSoak {
		go func() {
			defer close(toggleDone)
			tk := time.NewTicker(2 * time.Second)
			defer tk.Stop()
			start := time.Now()
			for {
				select {
				case <-stopToggle:
					return
				case <-tk.C:
					// 30s cycle: 20s Metal on, 10s CG RetainedPainter on.
					wantMetal := metalCycleWantsOn(time.Since(start))
					if wantMetal == useMetal.Load() {
						continue
					}
					runOnMain(func() {
						if wantMetal {
							if win.SetMetalRendererEnabled(true) {
								useMetal.Store(true)
								metalToggleCount.Add(1)
							} else {
								metalToggleFailures.Add(1)
							}
						} else {
							win.SetMetalRendererEnabled(false)
							useMetal.Store(false)
							metalToggleCount.Add(1)
						}
					})
				}
			}
		}()
	} else {
		close(toggleDone)
	}

	interval := time.Duration(float64(time.Second) / rateHz)
	if interval < time.Millisecond {
		interval = time.Millisecond
	}
	var ticking atomic.Bool
	var workStartNano atomic.Int64
	var pendingTicks atomic.Int64

	// Ticker goroutine only enqueues closures via eng.Post; bounded in-flight
	// count keeps backpressure on the main runloop.
	go func() {
		tk := time.NewTicker(interval)
		defer tk.Stop()
		for range tk.C {
			if !ticking.Load() {
				continue
			}
			if pendingTicks.Load() >= 4 {
				continue
			}
			pendingTicks.Add(1)
			eng.Post(func() {
				runTick()
				pendingTicks.Add(-1)
			})
		}
	}()

	doneCh := make(chan error, 1)
	go func() { // timeline goroutine: never touches ui state directly, only eng.Post
		// Phase 1: warmup with ticks + aligned warmup samples.
		runOnMain(func() {
			cpuLast = selfCPUMs()
			pLast, wkLast = nativePaints.Load(), nativeWakes.Load()
			rec.reset()
		})
		warmStart := time.Now()
		ticking.Store(true)
		nWarmSamples := int(warmup / sampleEvery)
		for k := 1; k <= nWarmSamples; k++ {
			nextAt := warmStart.Add(time.Duration(k) * sampleEvery)
			if d := time.Until(nextAt); d > 0 {
				time.Sleep(d)
			}
			runOnMain(func() { makeRowOnMain("warmup", time.Since(warmStart).Seconds()) })
		}
		ticking.Store(false)
		if d := time.Until(warmStart.Add(warmup)); d > 0 {
			time.Sleep(d)
		}

		// Phase 2: canonical reset + settle -> diagBase.
		runOnMain(func() {
			resetCanonicalState(st, refs, eng)
			paintNow()
		})
		time.Sleep(settle)
		runOnMain(func() {
			resetCanonicalState(st, refs, eng)
			paintNow()
		})
		time.Sleep(200 * time.Millisecond)

		// Phase 3: workDur measurement window with exact aligned 30s samples.
		workStartCh := make(chan time.Time, 1)
		runOnMain(func() {
			diagBase = eng.Diagnostics()
			cpuLast = selfCPUMs()
			pLast, wkLast = nativePaints.Load(), nativeWakes.Load()
			rec.reset()
			actionsBeforeWork = sumActionCounts(actionCounts)
			now := time.Now()
			workStartNano.Store(now.UnixNano())
			workStartCh <- now
		})
		workStart := <-workStartCh
		ticking.Store(true)
		nWorkSamples := int(workDur / sampleEvery)
		for k := 1; k <= nWorkSamples; k++ {
			nextAt := workStart.Add(time.Duration(k) * sampleEvery)
			if d := time.Until(nextAt); d > 0 {
				time.Sleep(d)
			}
			tSec := nextAt.Sub(workStart).Seconds()
			runOnMain(func() { makeRowOnMain("work", tSec) })
		}
		ticking.Store(false)
		if d := time.Until(workStart.Add(workDur)); d > 0 {
			time.Sleep(d)
		}
		runOnMain(func() {
			workActionsDone = sumActionCounts(actionCounts) - actionsBeforeWork
		})

		// Phase 4: canonical reset + cooldown drain + 3s quiet native paint check.
		runOnMain(func() {
			resetCanonicalState(st, refs, eng)
			paintNow()
		})
		time.Sleep(cooldown)
		runOnMain(func() {
			paintNow()
		})
		time.Sleep(500 * time.Millisecond)
		runOnMain(func() {
			diagEnd = eng.Diagnostics()
			transAfterCooldown = diagEnd.ActiveTransitions
		})

		// Stop Metal toggling and leave window in Metal-enabled state for cooldown checks.
		close(stopToggle)
		<-toggleDone
		var retainedPartial int
		var dcTicks, quietDCBefore, quietDCAfter uint64
		var dcRunningAfter bool
		runOnMain(func() {
			if metalSoak && !useMetal.Load() {
				if win.SetMetalRendererEnabled(true) {
					useMetal.Store(true)
					metalToggleCount.Add(1)
				} else {
					metalToggleFailures.Add(1)
				}
			}
		})
		time.Sleep(1500 * time.Millisecond) // allow any forced re-enable state to settle before quiet window

		npBeforeQuiet := nativePaints.Load()
		quietDCBefore = win.DisplayClockRawTicks()
		time.Sleep(3 * time.Second)
		quietDCAfter = win.DisplayClockRawTicks()
		quietNativePaints := int(nativePaints.Load() - npBeforeQuiet)
		runOnMain(func() {
			retainedPartial = win.RetainedPartialFrames()
			dcRunningAfter = win.DisplayClockIsRunning()
		})
		dcTicks = quietDCAfter

		npBeforePing := nativePaints.Load()
		runOnMain(func() {
			st.pulse.Set(st.pulse.Peek() + 1)
			win.Invalidate()
		})
		time.Sleep(500 * time.Millisecond)
		finalPainted := nativePaints.Load() > npBeforePing

		runOnMain(func() {
			ps, _ := sampleProc(pidSelf())
			im := &interactiveMeta{
				CooldownSec:            cooldown.Seconds(),
				ActionsTotal:           workActionsDone,
				EventsDispatched:       eventsTotal,
				PaintPassesTotal:       paintPasses.Load(),
				AchievedActionsPerSec:  float64(workActionsDone) / workDur.Seconds(),
				TargetActionsPerSec:    rateHz,
				PostCooldownTrans:      transAfterCooldown,
				PostCooldownNativeDraw: quietNativePaints,
				PostCooldownFootprint:  ps.footprintMB,
				ActionCounts:           actionCounts,

				MetalNativeFrames:                metalNativeFrames.Load(),
				CGNativeFrames:                   cgNativeFrames.Load(),
				MetalFallbackFrames:              metalFallbackFrames.Load(),
				MetalToggleCount:                 metalToggleCount.Load(),
				MetalToggleFailures:              metalToggleFailures.Load(),
				RetainedPartialFrames:            retainedPartial,
				DisplayClockRawTicks:             dcTicks,
				QuietDisplayClockTicks:           quietDCAfter - quietDCBefore,
				DisplayClockRunningAfterCooldown: dcRunningAfter,
			}
			var workRows []sampleRow
			for _, r := range rows {
				if r.Phase == "work" {
					workRows = append(workRows, r)
				}
			}
			decileN := len(workRows) / 10
			if decileN < 1 {
				decileN = 1
			}
			if decileN > len(workRows) {
				decileN = len(workRows)
			}
			var firstP, lastP []float64
			for i, r := range workRows {
				if i < decileN {
					firstP = append(firstP, r.StepP95Ms)
				}
				if i >= len(workRows)-decileN {
					lastP = append(lastP, r.StepP95Ms)
				}
				if r.StepP95Ms > im.StepP95MaxWindowMs {
					im.StepP95MaxWindowMs = r.StepP95Ms
				}
			}
			im.StepP95FirstWindowMs = median(firstP)
			im.StepP95LastWindowMs = median(lastP)

			rep := hostReport{
				Rows: rows,
				End: endSummary{
					Owners: diagBase.Owners, Computations: diagBase.Computations,
					Cleanups: diagBase.Cleanups, MountedNodes: diagBase.MountedNodes,
					OwnersEnd: diagEnd.Owners, ComputationsEnd: diagEnd.Computations,
					CleanupsEnd: diagEnd.Cleanups, MountedNodesEnd: diagEnd.MountedNodes,
					FinalPingPainted: finalPainted,
				},
				TotalSec:       warmup.Seconds() + settle.Seconds() + workDur.Seconds() + cooldown.Seconds(),
				IdleElapsedSec: workDur.Seconds(),
				Mode:           "interactive",
				Interactive:    im,
			}
			b, _ := json.Marshal(rep)
			fmt.Printf("SOAK_REPORT_JSON=%s\n", b)
			os.Stdout.Sync()
			bt.close()
			win.Close()
			os.Exit(0)
		})
		doneCh <- nil
	}()

	err = app.Run()
	<-doneCh
	return err
}

func sumActionCounts(m map[string]int64) int64 {
	var s int64
	for _, v := range m {
		s += v
	}
	return s
}
