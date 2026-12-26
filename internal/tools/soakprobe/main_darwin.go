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

// rusageInfoV4 mirrors macOS <sys/resource.h> rusage_info_v4 leading fields
// (size 144 bytes total; layout verified against ps RSS and proc_pid_rusage rc).
type rusageInfoV4 struct {
	UUID          [16]byte
	UserTime      uint64
	SystemTime    uint64
	PkgIdleWkups  uint64
	IntrWkups     uint64
	Pageins       uint64
	WiredSize     uint64
	ResidentSize  uint64
	PhysFootprint uint64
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
	Rows           []sampleRow `json:"rows"`
	End            endSummary  `json:"end"`
	TotalSec       float64     `json:"total_sec"`
	IdleElapsedSec float64     `json:"idle_elapsed_sec"`
	MaxIdleTrans   int         `json:"max_idle_trans"`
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
}

func runParent(warmup, settle, duration, sampleEvery time.Duration, outDir string) error {
	if outDir == "" {
		return fmt.Errorf("-out directory required")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	initRusageFuncs()
	totalBudget := warmup + settle + duration + 120*time.Second
	caf := exec.Command("/usr/bin/caffeinate", "-dimsu", "-t", fmt.Sprintf("%.0f", totalBudget.Seconds()))
	if err := caf.Start(); err != nil {
		return fmt.Errorf("start caffeinate: %w", err)
	}
	defer caf.Process.Kill()

	cmd := exec.Command(os.Args[0], "-child",
		"-duration="+duration.String(), "-warmup="+warmup.String(),
		"-settle="+settle.String(), "-sample="+sampleEvery.String())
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

	s := runSummary{
		OK:                 true,
		SampleSec:          sampleEvery.Seconds(),
		SamplesTotal:       len(rep.Rows),
		IdleElapsedSec:     rep.IdleElapsedSec,
		MaxIdleTransitions: rep.MaxIdleTrans,
		FinalPingPainted:   rep.End.FinalPingPainted,
	}
	var cpuVals, paintVals, fpAll, rssFirst, rssLast []float64
	fpFirst, fpEnd, rssLastAll := []float64{}, []float64{}, []float64{}
	_ = rssLastAll
	var idleRows []sampleRow
	for _, r := range rep.Rows {
		if r.Phase == "idle" {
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
	for _, r := range idleRows {
		cpuVals = append(cpuVals, r.CPUms)
		paintVals = append(paintVals, float64(r.Paints))
		fpAll = append(fpAll, r.FootprintMB)
		if r.ElapsedSec <= winSec {
			fpFirst = append(fpFirst, r.FootprintMB)
			rssFirst = append(rssFirst, r.RSSMB)
		}
		if r.ElapsedSec >= duration.Seconds()-winSec {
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
	s.Limits = map[string]float64{
		"max_fp_growth_median_mb":   32.0,
		"max_median_cpu_ms_per_win": maxMedianCPU,
		"max_median_idle_paints":    0,
	}
	addFail := func(cond bool, msg string) {
		if cond {
			s.OK = false
			s.FailReasons = append(s.FailReasons, msg)
		}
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

	// Write CSV and JSON artifacts.
	csvF, err := os.Create(filepath.Join(outDir, "soak-samples.csv"))
	if err != nil {
		return err
	}
	fmt.Fprintln(csvF, "index,phase,elapsed_sec,footprint_mb,rss_mb,cpu_ms_delta,paints_delta,wakes_delta,active_transitions")
	for _, r := range rep.Rows {
		fmt.Fprintf(csvF, "%d,%s,%.3f,%.3f,%.3f,%.2f,%d,%d,%d\n",
			r.Index, r.Phase, r.ElapsedSec, r.FootprintMB, r.RSSMB, r.CPUms, r.Paints, r.Wakes, r.ActiveTrans)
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
	warmup := flag.Duration("warmup", 30*time.Second, "warmup duration (scroll pump / hide timer exercise)")
	settle := flag.Duration("settle", 5*time.Second, "settle duration between warmup and idle measurement")
	duration := flag.Duration("duration", 2*time.Hour, "idle soak duration")
	sample := flag.Duration("sample", 30*time.Second, "sampling interval")
	outDir := flag.String("out", "", "output directory for soak CSV/JSON (parent mode)")
	flag.Parse()

	runtimeLock()
	if *child {
		initRusageFuncs()
		if err := runHost(*warmup, *settle, *duration, *sample); err != nil {
			fmt.Fprintln(os.Stderr, "soak host error:", err)
			os.Exit(1)
		}
		return
	}
	if err := runParent(*warmup, *settle, *duration, *sample, *outDir); err != nil {
		fmt.Fprintln(os.Stderr, "soak failed:", err)
		os.Exit(1)
	}
}
