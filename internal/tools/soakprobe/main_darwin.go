//go:build darwin && !ios

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/amuluze/kite/internal/macos"
	"github.com/amuluze/kite/ui"
	"github.com/ebitengine/purego"
)

// rusageInfoV4 mirrors macOS <sys/resource.h> struct rusage_info_v4 exactly
// (296 bytes: 16-byte UUID plus 35 uint64 fields). proc_pid_rusage writes the
// complete struct for the requested flavor, so a partial mirror would overwrite
// adjacent Go stack memory.
type rusageInfoV4 struct {
	UUID                      [16]byte
	UserTime                  uint64
	SystemTime                uint64
	PkgIdleWkups              uint64
	IntrWkups                 uint64
	Pageins                   uint64
	WiredSize                 uint64
	ResidentSize              uint64
	PhysFootprint             uint64
	ProcStartAbstime          uint64
	ProcExitAbstime           uint64
	ChildUserTime             uint64
	ChildSystemTime           uint64
	ChildPkgIdleWkups         uint64
	ChildInterruptWkups       uint64
	ChildPageins              uint64
	ChildElapsedAbstime       uint64
	DiskioBytesRead           uint64
	DiskioBytesWritten        uint64
	CPUTimeQosDefault         uint64
	CPUTimeQosMaintenance     uint64
	CPUTimeQosBackground      uint64
	CPUTimeQosUtility         uint64
	CPUTimeQosLegacy          uint64
	CPUTimeQosUserInitiated   uint64
	CPUTimeQosUserInteractive uint64
	BilledSystemTime          uint64
	ServicedSystemTime        uint64
	LogicalWrites             uint64
	LifetimeMaxPhysFootprint  uint64
	Instructions              uint64
	Cycles                    uint64
	BilledEnergy              uint64
	ServicedEnergy            uint64
	IntervalMaxPhysFootprint  uint64
	RunnableTime              uint64
}

type machTimebaseInfo struct {
	numer uint32
	denom uint32
}

var (
	procPidRusageFn func(pid int32, flavor int32, out unsafe.Pointer) int32
	machTimebaseFn  func(tp *machTimebaseInfo) int32
)

func initRusageFuncs() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY)
	if err != nil {
		panic(err)
	}
	sym, err := purego.Dlsym(lib, "proc_pid_rusage")
	if err != nil {
		panic(err)
	}
	purego.RegisterFunc(&procPidRusageFn, sym)
	mtb, err := purego.Dlsym(lib, "mach_timebase_info")
	if err != nil {
		panic(err)
	}
	purego.RegisterFunc(&machTimebaseFn, mtb)
}

type procSample struct {
	rssMB       float64
	footprintMB float64
}

func sampleProc(pid int) (procSample, error) {
	var ru rusageInfoV4
	if rc := procPidRusageFn(int32(pid), 4 /* RUSAGE_INFO_V4 */, unsafe.Pointer(&ru)); rc != 0 {
		return procSample{}, fmt.Errorf("proc_pid_rusage rc=%d", rc)
	}
	return procSample{
		rssMB:       float64(ru.ResidentSize) / (1024 * 1024),
		footprintMB: float64(ru.PhysFootprint) / (1024 * 1024),
	}, nil
}

func selfCPUMs() float64 {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec)*1000 + float64(ru.Utime.Usec+ru.Stime.Usec)/1000.0
}

func runHost(warmup, settle, idleDur, sampleEvery time.Duration) error {
	app, err := macos.NewApp()
	if err != nil {
		return err
	}
	pulse := ui.NewSignal(0)
	var scNode *ui.Node
	eng := ui.NewEngine(func() {
		scNode = ui.Scroll().Width(460).Height(320).ScrollbarAutoHide(true).Children(func() {
			ui.Column().Width(440).Gap(4).Children(func() {
				for i := 0; i < 160; i++ {
					ui.Text(fmt.Sprintf("soak-row-%d", i)).Height(26)
				}
				ui.Text(func() string { return fmt.Sprintf("pulse:%d", pulse.Get()) }).Height(24)
			})
		})
	}, 480, 360)
	eng.SetTextMeasurer(macos.TextMeasurer{})
	eng.SetTheme(ui.DefaultTheme)

	var paints, wakes int
	win, err := app.NewWindow(macos.WindowOptions{
		Title: "Kite Soak Host", Width: 480, Height: 360,
		HasPosition: true, InitialX: 60, InitialY: 60,
	}, macos.Callbacks{
		OnPaint: func(ctx uintptr, w, h, scale float64) {
			paints++
			sc := eng.Scene(w, h, scale)
			macos.PaintScene(ctx, w, h, sc)
		},
		OnWake: func() {
			wakes++
			eng.DrainPosted()
		},
	})
	if err != nil {
		return err
	}
	defer win.Close()
	eng.SetInvalidator(win.Invalidate)
	win.Show()

	slicesPump := func(d, step time.Duration) {
		end := time.Now().Add(d)
		for {
			rem := time.Until(end)
			if rem <= 0 {
				return
			}
			s := step
			if rem < s {
				s = rem
			}
			runLoopSlice(s.Seconds())
		}
	}

	var rows []sampleRow
	idleIdx := 0
	warmStart := time.Now()
	cpuLast := selfCPUMs()
	pLast, wkLast := paints, wakes
	nextWarmSample := warmStart.Add(sampleEvery)
	nextAction := warmStart
	targetScroll := 2400.0
	nextPulse := warmStart.Add(500 * time.Millisecond)

	// Phase 1: warmup exercises smooth-scroll pump, scrollbar reveal/auto-hide timer,
	// and reactive text bindings.
	warmEnd := warmStart.Add(warmup)
	for time.Now().Before(warmEnd) {
		now := time.Now()
		if !now.Before(nextAction) {
			scNode.ScrollToSmooth(targetScroll)
			if targetScroll == 0 {
				targetScroll = 2400
			} else {
				targetScroll = 0
			}
			nextAction = now.Add(1200 * time.Millisecond)
		}
		if !now.Before(nextPulse) {
			pulse.Set(pulse.Peek() + 1)
			nextPulse = now.Add(500 * time.Millisecond)
		}
		runLoopSlice(0.02)
		if !now.Before(nextWarmSample) {
			rows = append(rows, makeRow(len(rows), "warmup", now.Sub(warmStart).Seconds(), &cpuLast, &pLast, &wkLast, paints, wakes, eng, pidSelf()))
			nextWarmSample = nextWarmSample.Add(sampleEvery)
		}
	}

	// Phase 2: settle — no commands; last smooth scroll and scrollbar hide timer finish.
	slicesPump(settle, 50*time.Millisecond)
	diagStart := eng.Diagnostics()
	idleStart := time.Now()
	idleEnd := idleStart.Add(idleDur)
	cpuLast = selfCPUMs()
	pLast, wkLast = paints, wakes
	nextTick := idleStart.Add(sampleEvery)
	maxIdleTrans := 0
	// Pump in <=1s slices between aligned sample ticks so native run loop sleeps normally.
	for {
		now := time.Now()
		if !now.Before(idleEnd) {
			break
		}
		remToTick := nextTick.Sub(now)
		if remToTick > 0 {
			s := time.Second
			if remToTick < s {
				s = remToTick
			}
			runLoopSlice(s.Seconds())
		}
		now = time.Now()
		if !now.Before(nextTick) {
			idleIdx++
			row := makeRow(len(rows), "idle", now.Sub(idleStart).Seconds(), &cpuLast, &pLast, &wkLast, paints, wakes, eng, pidSelf())
			if row.ActiveTrans > maxIdleTrans {
				maxIdleTrans = row.ActiveTrans
			}
			rows = append(rows, row)
			fmt.Printf("SOAK_TICK i=%d phase=idle t=%.0f fp=%.1fMB cpu=%.1fms paints=%d trans=%d\n",
				idleIdx, row.ElapsedSec, row.FootprintMB, row.CPUms, row.Paints, row.ActiveTrans)
			os.Stdout.Sync()
			nextTick = nextTick.Add(sampleEvery)
		}
	}

	diagEnd := eng.Diagnostics()
	idleElapsed := time.Since(idleStart).Seconds()
	// Final functional ping: verify window can still paint after the idle window.
	pBeforePing := paints
	pulse.Set(pulse.Peek() + 1)
	win.Invalidate()
	slicesPump(500*time.Millisecond, 20*time.Millisecond)
	rep := hostReport{
		Rows: rows,
		End: endSummary{
			Owners: diagStart.Owners, Computations: diagStart.Computations,
			Cleanups: diagStart.Cleanups, MountedNodes: diagStart.MountedNodes,
			OwnersEnd: diagEnd.Owners, ComputationsEnd: diagEnd.Computations,
			CleanupsEnd: diagEnd.Cleanups, MountedNodesEnd: diagEnd.MountedNodes,
			FinalPingPainted: paints > pBeforePing,
		},
		TotalSec:       time.Since(warmStart).Seconds(),
		IdleElapsedSec: idleElapsed,
		MaxIdleTrans:   maxIdleTrans,
	}
	b, _ := json.Marshal(rep)
	fmt.Printf("SOAK_REPORT_JSON=%s\n", b)
	os.Stdout.Sync()
	return nil
}

type sampleRow struct {
	Index       int     `json:"i"`
	Phase       string  `json:"phase"`
	ElapsedSec  float64 `json:"t_sec"` // elapsed seconds since phase start
	FootprintMB float64 `json:"footprint_mb"`
	RSSMB       float64 `json:"rss_mb"`
	CPUms       float64 `json:"cpu_ms"` // CPU delta over window
	Paints      int     `json:"paints"`
	Wakes       int     `json:"wakes"`
	ActiveTrans int     `json:"active_trans"`
	StepP95Ms   float64 `json:"step_p95_ms,omitempty"`
}

type endSummary struct {
	Owners           int  `json:"owners"`
	Computations     int  `json:"computations"`
	Cleanups         int  `json:"cleanups"`
	MountedNodes     int  `json:"mounted_nodes"`
	OwnersEnd        int  `json:"owners_end"`
	ComputationsEnd  int  `json:"computations_end"`
	CleanupsEnd      int  `json:"cleanups_end"`
	MountedNodesEnd  int  `json:"mounted_nodes_end"`
	FinalPingPainted bool `json:"final_ping_painted"`
}

type hostReport struct {
	Rows           []sampleRow      `json:"rows"`
	End            endSummary       `json:"end"`
	TotalSec       float64          `json:"total_sec"`
	IdleElapsedSec float64          `json:"idle_elapsed_sec"`
	MaxIdleTrans   int              `json:"max_idle_trans"`
	Mode           string           `json:"mode,omitempty"`
	Interactive    *interactiveMeta `json:"interactive,omitempty"`
}

func makeRow(idx int, phase string, tSec float64, cpuLast *float64, pLast, wkLast *int, paints, wakes int, eng *ui.Engine, pid int) sampleRow {
	nowCPU := selfCPUMs()
	dCPU := nowCPU - *cpuLast
	*cpuLast = nowCPU
	dp := paints - *pLast
	dw := wakes - *wkLast
	*pLast, *wkLast = paints, wakes
	ps, _ := sampleProc(pid)
	return sampleRow{
		Index: idx, Phase: phase, ElapsedSec: tSec,
		FootprintMB: ps.footprintMB, RSSMB: ps.rssMB,
		CPUms: dCPU, Paints: dp, Wakes: dw,
		ActiveTrans: eng.Diagnostics().ActiveTransitions,
	}
}

func median(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	s := append([]float64(nil), vals...)
	sort.Float64s(s)
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return 0.5 * (s[m-1] + s[m])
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

type runSummary struct {
	OK                 bool               `json:"ok"`
	FailReasons        []string           `json:"fail_reasons"`
	IdleWindowSec      float64            `json:"idle_window_sec"`
	SampleSec          float64            `json:"sample_sec"`
	SamplesTotal       int                `json:"samples_total"`
	SamplesIdle        int                `json:"samples_idle"`
	IdleElapsedSec     float64            `json:"idle_elapsed_sec"`
	FirstWindowSec     float64            `json:"compare_window_sec"`
	FPStartMedianMB    float64            `json:"fp_start_median_mb"`
	FPEndMedianMB      float64            `json:"fp_end_median_mb"`
	FPGrowthMedianMB   float64            `json:"fp_growth_median_mb"`
	FPMinMB            float64            `json:"fp_min_mb"`
	FPMaxMB            float64            `json:"fp_max_mb"`
	FPLastMinusFirstMB float64            `json:"fp_last_minus_first_mb"`
	RSSStartMedianMB   float64            `json:"rss_start_median_mb"`
	RSSEndMedianMB     float64            `json:"rss_end_median_mb"`
	IdleCPUMedianMs    float64            `json:"idle_cpu_median_ms_per_win"`
	IdleCPUP95Ms       float64            `json:"idle_cpu_p95_ms_per_win"`
	IdleCPUMaxMs       float64            `json:"idle_cpu_max_ms_per_win"`
	IdlePaintsMedian   float64            `json:"idle_paints_median_per_win"`
	IdlePaintsMax      int                `json:"idle_paints_max_per_win"`
	MaxIdleTransitions int                `json:"max_idle_active_transitions"`
	FinalPingPainted   bool               `json:"final_ping_painted"`
	DiagStable         bool               `json:"diagnostics_stable"`
	Limits             map[string]float64 `json:"limits"`

	Mode                   string           `json:"mode"`
	ActionsTotal           int64            `json:"actions_total,omitempty"`
	PaintPassesTotal       int64            `json:"paint_passes_total,omitempty"`
	AchievedActionsPerSec  float64          `json:"achieved_actions_per_sec,omitempty"`
	StepP95FirstWindowMs   float64          `json:"step_p95_first_window_ms,omitempty"`
	StepP95LastWindowMs    float64          `json:"step_p95_last_window_ms,omitempty"`
	StepP95MaxWindowMs     float64          `json:"step_p95_max_window_ms,omitempty"`
	PostCooldownTrans      int              `json:"post_cooldown_active_transitions"`
	PostCooldownNativeDraw int              `json:"post_cooldown_native_paints_in_3s"`
	ActionCounts           map[string]int64 `json:"action_counts,omitempty"`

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

func runParent(warmup, settle, duration, cooldown, sampleEvery time.Duration, outDir, mode string, rate float64, seed int64, metalSoak bool) error {
	if outDir == "" {
		return fmt.Errorf("-out directory required")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	initRusageFuncs()
	totalBudget := warmup + settle + duration + cooldown + 120*time.Second
	caf := exec.Command("/usr/bin/caffeinate", "-dimsu", "-t", fmt.Sprintf("%.0f", totalBudget.Seconds()))
	if err := caf.Start(); err != nil {
		return fmt.Errorf("start caffeinate: %w", err)
	}
	defer caf.Process.Kill()

	cmd := exec.Command(os.Args[0], "-child",
		"-duration="+duration.String(), "-warmup="+warmup.String(),
		"-settle="+settle.String(), "-sample="+sampleEvery.String(),
		"-mode="+mode, "-cooldown="+cooldown.String(),
		"-rate="+fmt.Sprintf("%.2f", rate), "-seed="+fmt.Sprintf("%d", seed), "-metal="+fmt.Sprintf("%t", metalSoak))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr syncBuffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	reportCh := make(chan string, 1)
	tickCh := make(chan string, 32)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 256*1024), 8*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "SOAK_REPORT_JSON=") {
				reportCh <- strings.TrimPrefix(line, "SOAK_REPORT_JSON=")
			} else if strings.HasPrefix(line, "SOAK_TICK") {
				select {
				case tickCh <- strings.TrimPrefix(line, "SOAK_TICK "):
				default:
				}
			}
		}
	}()

	doneCh := make(chan error, 1)
	go func() { doneCh <- cmd.Wait() }()

	t0 := time.Now()
	timeout := time.NewTimer(totalBudget)
	defer timeout.Stop()
	var payload string
	var childErr error
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	lastTickMsg := "(warmup)"
loop:
	for {
		select {
		case childErr = <-doneCh:
			break loop
		case <-timeout.C:
			_ = cmd.Process.Kill()
			childErr = <-doneCh
			return fmt.Errorf("child timed out after %v: err=%v stderr=%s", totalBudget, childErr, stderr.String())
		case <-ticker.C:
			fmt.Printf("[soak] running wall=%.1fmin latest sample: %s\n", time.Since(t0).Minutes(), lastTickMsg)
		case msg := <-tickCh:
			lastTickMsg = msg
		}
	}
	select {
	case payload = <-reportCh:
	default:
	}
	if payload == "" {
		// Give reader goroutine a moment to flush last line after exit.
		select {
		case payload = <-reportCh:
		case <-time.After(2 * time.Second):
		}
	}
	wallSec := time.Since(t0).Seconds()
	if childErr != nil || payload == "" {
		return fmt.Errorf("soak child failed: err=%v wall=%.1fs hasReport=%v stderr=%s", childErr, wallSec, payload != "", stderr.String())
	}
	var rep hostReport
	if err := json.Unmarshal([]byte(payload), &rep); err != nil {
		return err
	}

	measPhase := "idle"
	if mode == "interactive" {
		measPhase = "work"
	}
	s := runSummary{
		OK:                 true,
		Mode:               mode,
		SampleSec:          sampleEvery.Seconds(),
		SamplesTotal:       len(rep.Rows),
		IdleElapsedSec:     rep.IdleElapsedSec,
		MaxIdleTransitions: rep.MaxIdleTrans,
		FinalPingPainted:   rep.End.FinalPingPainted,
	}
	if im := rep.Interactive; im != nil {
		s.MetalNativeFrames = im.MetalNativeFrames
		s.CGNativeFrames = im.CGNativeFrames
		s.MetalFallbackFrames = im.MetalFallbackFrames
		s.MetalToggleCount = im.MetalToggleCount
		s.MetalToggleFailures = im.MetalToggleFailures
		s.RetainedPartialFrames = im.RetainedPartialFrames
		s.DisplayClockRawTicks = im.DisplayClockRawTicks
		s.QuietDisplayClockTicks = im.QuietDisplayClockTicks
		s.DisplayClockRunningAfterCooldown = im.DisplayClockRunningAfterCooldown
	}
	if mode == "interactive" && rep.Interactive != nil {
		im := rep.Interactive
		s.ActionsTotal = im.ActionsTotal
		s.PaintPassesTotal = im.PaintPassesTotal
		s.AchievedActionsPerSec = im.AchievedActionsPerSec
		s.StepP95FirstWindowMs = im.StepP95FirstWindowMs
		s.StepP95LastWindowMs = im.StepP95LastWindowMs
		s.StepP95MaxWindowMs = im.StepP95MaxWindowMs
		s.PostCooldownTrans = im.PostCooldownTrans
		s.PostCooldownNativeDraw = im.PostCooldownNativeDraw
		s.ActionCounts = im.ActionCounts
	}
	var cpuVals, paintVals, fpAll, rssFirst, rssLast []float64
	fpFirst, fpEnd, rssLastAll := []float64{}, []float64{}, []float64{}
	_ = rssLastAll
	var idleRows []sampleRow
	for _, r := range rep.Rows {
		if r.Phase == measPhase {
			idleRows = append(idleRows, r)
		}
	}
	s.SamplesIdle = len(idleRows)
	s.IdleWindowSec = rep.IdleElapsedSec
	winSec := math.Min(600, duration.Seconds()/4)
	if winSec < sampleEvery.Seconds() {
		winSec = sampleEvery.Seconds()
	}
	s.FirstWindowSec = winSec
	// Compare first and last deciles of measurement samples (>=1 each) so
	// short windows never produce an empty slice and a bogus 0 baseline.
	decileN := len(idleRows) / 10
	if decileN < 1 {
		decileN = 1
	}
	if decileN > len(idleRows) {
		decileN = len(idleRows)
	}
	for i, r := range idleRows {
		cpuVals = append(cpuVals, r.CPUms)
		paintVals = append(paintVals, float64(r.Paints))
		fpAll = append(fpAll, r.FootprintMB)
		if i < decileN {
			fpFirst = append(fpFirst, r.FootprintMB)
			rssFirst = append(rssFirst, r.RSSMB)
		}
		if i >= len(idleRows)-decileN {
			fpEnd = append(fpEnd, r.FootprintMB)
			rssLast = append(rssLast, r.RSSMB)
		}
	}
	s.FPStartMedianMB = median(fpFirst)
	s.FPEndMedianMB = median(fpEnd)
	s.FPGrowthMedianMB = s.FPEndMedianMB - s.FPStartMedianMB
	s.FPMinMB, s.FPMaxMB = math.Inf(1), 0
	for _, v := range fpAll {
		if v < s.FPMinMB {
			s.FPMinMB = v
		}
		if v > s.FPMaxMB {
			s.FPMaxMB = v
		}
	}
	if len(fpAll) == 0 {
		s.FPMinMB = 0
	}
	if len(rssFirst) > 0 {
		s.RSSStartMedianMB = median(rssFirst)
	}
	if len(idleRows) > 0 {
		s.FPLastMinusFirstMB = idleRows[len(idleRows)-1].FootprintMB - idleRows[0].FootprintMB
	}
	s.RSSEndMedianMB = median(rssLast)
	s.IdleCPUMedianMs = median(cpuVals)
	s.IdleCPUP95Ms = percentile(cpuVals, 0.95)
	maxCPU, maxP := 0.0, 0
	for i, v := range cpuVals {
		if v > maxCPU {
			maxCPU = v
		}
		if int(paintVals[i]) > maxP {
			maxP = int(paintVals[i])
		}
	}
	s.IdleCPUMaxMs = maxCPU
	s.IdlePaintsMedian = median(paintVals)
	s.IdlePaintsMax = maxP
	s.DiagStable = rep.End.Owners == rep.End.OwnersEnd &&
		rep.End.Computations == rep.End.ComputationsEnd &&
		rep.End.Cleanups == rep.End.CleanupsEnd &&
		rep.End.MountedNodes == rep.End.MountedNodesEnd

	// Limits scale CPU budget proportionally to sample window size (0.5% median CPU).
	maxMedianCPU := 150.0 * (sampleEvery.Seconds() / 30.0)
	addFail := func(cond bool, msg string) {
		if cond {
			s.OK = false
			s.FailReasons = append(s.FailReasons, msg)
		}
	}
	if mode == "interactive" {
		// Interactive mode runs heavy layout+CoreText work intentionally during
		// work windows. Criteria target leaks, post-work pump drain and sustained
		// throughput/latency stability rather than zero work CPU or zero paints.
		maxWorkCPU := 10500.0 * (sampleEvery.Seconds() / 30.0) // <= 35% of one core
		s.Limits = map[string]float64{
			"max_fp_growth_median_mb":               64.0,
			"max_median_work_cpu_ms_per_win":        maxWorkCPU,
			"min_achieved_action_ratio":             0.85,
			"max_step_p95_ms":                       50.0,
			"max_step_p95_last_ms_floor":            15.0,
			"max_step_p95_last_to_first_ratio":      1.5,
			"max_post_cooldown_native_paints_in_3s": 2,
			"max_post_cooldown_transitions":         0,
		}
		addFail(rep.IdleElapsedSec < duration.Seconds()-2*sampleEvery.Seconds(),
			fmt.Sprintf("work elapsed %.1fs < requested %.1fs", rep.IdleElapsedSec, duration.Seconds()))
		addFail(s.SamplesIdle < int(duration.Seconds()/sampleEvery.Seconds())-2,
			fmt.Sprintf("work samples %d too few", s.SamplesIdle))
		addFail(s.FPGrowthMedianMB > 64.0,
			fmt.Sprintf("work footprint median growth %.2f MB > 64 MB", s.FPGrowthMedianMB))
		addFail(s.IdleCPUMedianMs > maxWorkCPU,
			fmt.Sprintf("median work CPU %.2f ms/window > %.2f ms limit (runaway pump?)", s.IdleCPUMedianMs, maxWorkCPU))
		if rep.Interactive == nil {
			s.FailReasons = append(s.FailReasons, "missing interactive metadata")
		} else {
			im := rep.Interactive
			addFail(im.AchievedActionsPerSec < 0.85*rate,
				fmt.Sprintf("achieved action rate %.2f/s < %.2f/s", im.AchievedActionsPerSec, 0.85*rate))
			addFail(im.StepP95MaxWindowMs > 50.0,
				fmt.Sprintf("max window p95 step latency %.2f ms > 50 ms", im.StepP95MaxWindowMs))
			limitLast := 15.0
			if 1.5*im.StepP95FirstWindowMs > limitLast {
				limitLast = 1.5 * im.StepP95FirstWindowMs
			}
			addFail(im.StepP95LastWindowMs > limitLast,
				fmt.Sprintf("last window p95 step latency %.2f ms > %.2f ms (progressive slowdown)", im.StepP95LastWindowMs, limitLast))
			addFail(im.PostCooldownTrans != 0,
				fmt.Sprintf("active transitions after cooldown = %d, want 0", im.PostCooldownTrans))
			// <=2 allows a single coalesced AppKit display flush; a real residual
			// frame pump (60Hz) produces ~180 native paints in 3 seconds.
			addFail(im.PostCooldownNativeDraw > 2,
				fmt.Sprintf("native window paints in 3s quiet window after cooldown = %d, want <= 2 (residual pump)", im.PostCooldownNativeDraw))
		}
		addFail(!s.DiagStable, "Diagnostics owners/computations/cleanups/nodes did not return to baseline after cooldown")
		addFail(!s.FinalPingPainted, "final post-cooldown paint ping did not produce a native OnPaint")
		if metalSoak {
			s.Limits["min_metal_native_frames"] = 1
			s.Limits["min_cg_retained_native_frames"] = 1
			s.Limits["min_retained_partial_frames"] = 1
			s.Limits["max_quiet_display_clock_ticks"] = 0
			addFail(s.MetalNativeFrames == 0, "Metal opt-in produced 0 native Metal-presented frames")
			addFail(s.CGNativeFrames == 0, "Metal soak cycle produced 0 native CG RetainedPainter frames")
			addFail(s.RetainedPartialFrames == 0, "P2 RetainedPainter completed 0 partial-damage repaints on native window")
			addFail(s.DisplayClockRawTicks == 0, "P3 CVDisplayLink delivered 0 vsync callbacks during soak")
			addFail(s.MetalToggleCount < 2, fmt.Sprintf("Metal toggles too few: %d, want >=2", s.MetalToggleCount))
			addFail(s.MetalToggleFailures != 0, fmt.Sprintf("Metal enable failed %d times", s.MetalToggleFailures))
			addFail(s.QuietDisplayClockTicks != 0, fmt.Sprintf("CVDisplayLink fired %d ticks during 3s post-cooldown quiet window (idle pump leak?)", s.QuietDisplayClockTicks))
			addFail(s.DisplayClockRunningAfterCooldown, "CVDisplayLink still running after cooldown quiet window")
		}
	} else {
		s.Limits = map[string]float64{
			"max_fp_growth_median_mb":   32.0,
			"max_median_cpu_ms_per_win": maxMedianCPU,
			"max_median_idle_paints":    0,
		}
		addFail(rep.IdleElapsedSec < duration.Seconds()-2*sampleEvery.Seconds(),
			fmt.Sprintf("idle elapsed %.1fs < requested %.1fs", rep.IdleElapsedSec, duration.Seconds()))
		addFail(s.SamplesIdle < int(duration.Seconds()/sampleEvery.Seconds())-2,
			fmt.Sprintf("idle samples %d too few", s.SamplesIdle))
		addFail(s.FPGrowthMedianMB > 32.0,
			fmt.Sprintf("footprint median growth %.2f MB > 32 MB", s.FPGrowthMedianMB))
		addFail(s.IdleCPUMedianMs > maxMedianCPU,
			fmt.Sprintf("median idle CPU %.2f ms/window > %.2f ms limit", s.IdleCPUMedianMs, maxMedianCPU))
		addFail(s.IdlePaintsMedian > 0,
			fmt.Sprintf("median idle paints per window = %.1f > 0 (residual redraw pump?)", s.IdlePaintsMedian))
		addFail(s.MaxIdleTransitions != 0, fmt.Sprintf("max active transitions in idle = %d, want 0", s.MaxIdleTransitions))
		addFail(!s.DiagStable, "Diagnostics owners/computations/cleanups/nodes changed across idle window")
		addFail(!s.FinalPingPainted, "final post-idle paint ping did not produce a native OnPaint")
	}

	// Write CSV and JSON artifacts.
	csvF, err := os.Create(filepath.Join(outDir, "soak-samples.csv"))
	if err != nil {
		return err
	}
	fmt.Fprintln(csvF, "index,phase,elapsed_sec,footprint_mb,rss_mb,cpu_ms_delta,paints_delta,wakes_delta,active_transitions,step_p95_ms")
	for _, r := range rep.Rows {
		fmt.Fprintf(csvF, "%d,%s,%.3f,%.3f,%.3f,%.2f,%d,%d,%d,%.3f\n",
			r.Index, r.Phase, r.ElapsedSec, r.FootprintMB, r.RSSMB, r.CPUms, r.Paints, r.Wakes, r.ActiveTrans, r.StepP95Ms)
	}
	csvF.Close()

	sBytes, _ := json.MarshalIndent(s, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "soak-summary.json"), sBytes, 0o644); err != nil {
		return err
	}
	fmt.Printf("SOAK_VERDICT ok=%v wall=%.1fs idle_elapsed=%.1fs samples_idle=%d fp_growth_median=%.2fMB fp_min/max=%.1f/%.1fMB cpu_median/p95/max=%.1f/%.1f/%.1fms/w paints_median/max=%.1f/%d diag_stable=%v final_ping=%v reasons=%v\n",
		s.OK, wallSec, s.IdleElapsedSec, s.SamplesIdle, s.FPGrowthMedianMB, s.FPMinMB, s.FPMaxMB,
		s.IdleCPUMedianMs, s.IdleCPUP95Ms, s.IdleCPUMaxMs, s.IdlePaintsMedian, s.IdlePaintsMax,
		s.DiagStable, s.FinalPingPainted, s.FailReasons)
	if !s.OK {
		return fmt.Errorf("soak criteria failed: %v", s.FailReasons)
	}
	return nil
}

type syncBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < 65536 {
		b.buf = append(b.buf, p...)
	}
	return len(p), nil
}
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}

func main() {
	child := flag.Bool("child", false, "internal: run native soak host window")
	warmup := flag.Duration("warmup", 30*time.Second, "warmup duration")
	settle := flag.Duration("settle", 5*time.Second, "settle duration between warmup and measurement window")
	duration := flag.Duration("duration", 2*time.Hour, "measurement window duration")
	cooldown := flag.Duration("cooldown", 20*time.Second, "post-measurement cooldown duration (interactive mode)")
	sample := flag.Duration("sample", 30*time.Second, "sampling interval")
	outDir := flag.String("out", "", "output directory for soak CSV/JSON (parent mode)")
	mode := flag.String("mode", "idle", "workload mode: idle | interactive")
	rate := flag.Float64("rate", 25, "target mixed actions per second (interactive mode)")
	seed := flag.Int64("seed", 20261228, "deterministic PRNG seed (interactive mode)")
	metalSoak := flag.Bool("metal", false, "stress P1-P4 integrated pipeline (vsync display clock + Retained + periodic Metal on/off)")
	flag.Parse()

	lockMainThread()
	if *child {
		// Orphan watchdog: if parent dies and child gets reparented to launchd
		// (PID 1), exit so tests never leak background native windows.
		go func() {
			for {
				time.Sleep(5 * time.Second)
				if os.Getppid() == 1 {
					os.Exit(2)
				}
			}
		}()
		initRusageFuncs()
		var err error
		if *mode == "interactive" {
			err = runInteractiveHost(*warmup, *settle, *duration, *cooldown, *sample, *rate, *seed, *metalSoak)
		} else {
			err = runHost(*warmup, *settle, *duration, *sample)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "soak host error:", err)
			os.Exit(1)
		}
		return
	}
	if *mode != "idle" && *mode != "interactive" {
		fmt.Fprintln(os.Stderr, "invalid -mode (want idle or interactive):", *mode)
		os.Exit(2)
	}
	if *metalSoak && *mode != "interactive" {
		fmt.Fprintln(os.Stderr, "-metal is supported with -mode interactive")
		os.Exit(2)
	}
	if err := runParent(*warmup, *settle, *duration, *cooldown, *sample, *outDir, *mode, *rate, *seed, *metalSoak); err != nil {
		fmt.Fprintln(os.Stderr, "soak failed:", err)
		os.Exit(1)
	}
}
