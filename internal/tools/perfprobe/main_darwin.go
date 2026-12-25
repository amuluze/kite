//go:build darwin && !ios

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type childMetrics struct {
	MainToFirstPaintMS      float64 `json:"main_to_first_paint_ms"`
	WinCreateToFirstPaintMS float64 `json:"win_create_to_first_paint_ms"`
	OffscreenDrawWorked     bool    `json:"offscreen_draw_worked"`
	IdleCPUMS               float64 `json:"idle_cpu_ms"`
	IdleWindowSec           float64 `json:"idle_window_sec"`
	IdlePaints              int     `json:"idle_paints"`
	IdleWakes               int     `json:"idle_wakes"`
	TransitionPaints        int     `json:"transition_paints"`
	TransP50MS              float64 `json:"trans_interval_p50_ms"`
	TransP95MS              float64 `json:"trans_interval_p95_ms"`
	TransMaxMS              float64 `json:"trans_interval_max_ms"`
}

func rusageCPUms() float64 {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec)*1000 + float64(ru.Utime.Usec+ru.Stime.Usec)/1000.0
}

func percentile(vals []float64, p float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	s := append([]float64(nil), vals...)
	sort.Float64s(s)
	idx := int(p * float64(len(s)-1))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(s) {
		idx = len(s) - 1
	}
	return s[idx]
}

func runChild() (childMetrics, error) {
	tStart := time.Now()
	runtime.LockOSThread()
	var m childMetrics

	ptr, err := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
	if err != nil {
		return m, err
	}
	var (
		msgObj   func(o, s uintptr) uintptr
		msgArg   func(o, s uintptr, a uintptr) uintptr
		msgFloat func(o, s uintptr, f float64) uintptr
	)
	purego.RegisterFunc(&msgObj, ptr)
	purego.RegisterFunc(&msgArg, ptr)
	purego.RegisterFunc(&msgFloat, ptr)
	sel := func(s string) uintptr { return uintptr(objc.RegisterName(s)) }
	cls := func(c string) uintptr { return uintptr(objc.GetClass(c)) }
	pump := func(sec float64) {
		if sec <= 0 {
			return
		}
		rl := msgObj(cls("NSRunLoop"), sel("currentRunLoop"))
		d := msgFloat(cls("NSDate"), sel("dateWithTimeIntervalSinceNow:"), sec)
		msgArg(rl, sel("runUntilDate:"), d)
	}

	bg := ui.NewSignal(ui.RGB(30, 60, 120))
	eng := ui.NewEngine(func() {
		ui.Column().Fill().Pad(16).Children(func() {
			ui.Column().Width(180).Height(40).Radius(8).Background(bg).Transition(280*time.Millisecond, ui.TransitionBackground)
			ui.Text("perfprobe window")
		})
	}, 360, 240)
	defer eng.Close()
	eng.SetTextMeasurer(macos.TextMeasurer{})

	a, err := macos.NewApp()
	if err != nil {
		return m, fmt.Errorf("NewApp: %w", err)
	}

	var paints, wakes int
	var paintTimes []time.Time
	capture := false
	firstPaintNS := int64(0)
	var firstPaintAt time.Time
	cb := macos.Callbacks{
		OnPaint: func(ctx uintptr, w, h, scale float64) {
			if firstPaintNS == 0 {
				firstPaintNS = time.Now().UnixNano()
				firstPaintAt = time.Now()
			}
			paints++
			if capture {
				paintTimes = append(paintTimes, time.Now())
			}
			sc := eng.Scene(w, h, scale)
			macos.PaintScene(ctx, w, h, sc)
		},
		OnWake: func() {
			wakes++
			eng.DrainPosted()
		},
	}
	tBeforeWin := time.Now()
	win, err := a.NewWindow(macos.WindowOptions{
		Title: "perfprobe", Width: 360, Height: 240, Resizable: false,
		HasPosition: true, InitialX: -2600, InitialY: 120,
	}, cb)
	if err != nil {
		return m, fmt.Errorf("NewWindow: %w", err)
	}
	eng.SetInvalidator(win.Invalidate)
	defer func() {
		win.Close()
		win.Close()
	}()

	// Pump up to 1s for first paint on offscreen position; fallback onscreen.
	deadline := time.Now().Add(time.Second)
	for firstPaintNS == 0 && time.Now().Before(deadline) {
		pump(0.02)
	}
	m.OffscreenDrawWorked = firstPaintNS != 0
	if firstPaintNS == 0 {
		win.SetPosition(0, 0)
		pump(0.5)
		if firstPaintNS == 0 {
			return m, fmt.Errorf("no first OnPaint within timeout")
		}
	}
	m.MainToFirstPaintMS = float64(firstPaintAt.Sub(tStart).Nanoseconds()) / 1e6
	m.WinCreateToFirstPaintMS = float64(firstPaintAt.Sub(tBeforeWin).Nanoseconds()) / 1e6

	// Settle before idle measurement.
	pump(0.2)
	cpu0 := rusageCPUms()
	p0, wk0 := paints, wakes
	tenStart := time.Now()
	pump(1.0)
	m.IdleWindowSec = time.Since(tenStart).Seconds()
	m.IdleCPUMS = rusageCPUms() - cpu0
	m.IdlePaints = paints - p0
	m.IdleWakes = wakes - wk0

	// WindowServer throttles display-driven drawing for windows positioned
	// outside screens; place the benchmark window briefly onscreen for cadence.
	win.SetPosition(20, 20)
	win.Show()
	pump(0.08)
	capture = true
	bg.Set(ui.RGB(200, 90, 40))
	pump(0.5)
	capture = false
	win.Hide()
	m.TransitionPaints = len(paintTimes)
	var intervals []float64
	for i := 1; i < len(paintTimes); i++ {
		intervals = append(intervals, float64(paintTimes[i].Sub(paintTimes[i-1]).Nanoseconds())/1e6)
	}
	if len(intervals) > 0 {
		m.TransP50MS = percentile(intervals, 0.50)
		m.TransP95MS = percentile(intervals, 0.95)
		maxV := intervals[0]
		for _, v := range intervals {
			if v > maxV {
				maxV = v
			}
		}
		m.TransMaxMS = maxV
	}
	return m, nil
}

func median(vals []float64) float64 { return percentile(vals, 0.5) }

func main() {
	runs := flag.Int("runs", 8, "number of independent child launches")
	child := flag.Bool("child", false, "internal: run single child measurement")
	flag.Parse()

	if *child {
		m, err := runChild()
		if err != nil {
			fmt.Fprintf(os.Stderr, "perfprobe child error: %v\n", err)
			os.Exit(1)
		}
		b, _ := json.Marshal(m)
		fmt.Println("P2PERF_JSON=" + string(b))
		return
	}

	fmt.Printf("perfprobe (runs=%d, %s/%s, %s)\n", *runs, runtime.GOOS, runtime.GOARCH, runtime.Version())
	var metrics []childMetrics
	var walls []float64
	for i := 0; i < *runs; i++ {
		cmd := exec.Command(os.Args[0], "-child")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		t0 := time.Now()
		out, err := cmd.Output()
		wallMS := float64(time.Since(t0).Nanoseconds()) / 1e6
		walls = append(walls, wallMS)
		if err != nil {
			fmt.Fprintf(os.Stderr, "child %d failed: %v\n%s\n", i, err, stderr.String())
			os.Exit(1)
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "P2PERF_JSON=") {
				var cm childMetrics
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "P2PERF_JSON=")), &cm); err != nil {
					fmt.Fprintf(os.Stderr, "bad child JSON: %v\n", err)
					os.Exit(1)
				}
				metrics = append(metrics, cm)
			}
		}
	}
	if len(metrics) == 0 {
		fmt.Fprintln(os.Stderr, "no child metrics collected")
		os.Exit(1)
	}
	col := func(f func(childMetrics) float64) []float64 {
		s := make([]float64, len(metrics))
		for i, m := range metrics {
			s[i] = f(m)
		}
		return s
	}
	summ := func(name string, vals []float64, unit string) {
		fmt.Printf("%-34s median=%8.3f min=%8.3f max=%8.3f %s\n", name, median(vals), percentile(vals, 0), percentile(vals, 1), unit)
	}
	summ("subprocess_total_wall", walls, "ms (incl. teardown)")
	summ("main_entry_to_first_paint", col(func(m childMetrics) float64 { return m.MainToFirstPaintMS }), "ms")
	summ("window_create_to_first_paint", col(func(m childMetrics) float64 { return m.WinCreateToFirstPaintMS }), "ms")
	summ("idle_cpu_per_idle_window", col(func(m childMetrics) float64 { return m.IdleCPUMS }), "ms (window ~1s)")
	summ("transition_frame_interval_p50", col(func(m childMetrics) float64 { return m.TransP50MS }), "ms")
	summ("transition_frame_interval_p95", col(func(m childMetrics) float64 { return m.TransP95MS }), "ms")
	summ("transition_frame_interval_max", col(func(m childMetrics) float64 { return m.TransMaxMS }), "ms")
	idleP, idleW, offOK := 0, 0, true
	for _, m := range metrics {
		idleP += m.IdlePaints
		idleW += m.IdleWakes
		if !m.OffscreenDrawWorked {
			offOK = false
		}
	}
	fmt.Printf("idle paints total=%d, idle wakes total=%d across %d runs; transition paints median=%.1f; offscreen visible draw worked=%v\n",
		idleP, idleW, len(metrics), median(col(func(m childMetrics) float64 { return float64(m.TransitionPaints) })), offOK)
}
