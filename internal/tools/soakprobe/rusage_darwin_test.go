//go:build darwin && !ios

package main

import (
	"testing"
	"unsafe"
)

// proc_pid_rusage writes the full C struct for the requested flavor. The Go
// struct must be at least as large as C's struct rusage_info_v4, otherwise the
// kernel overwrites adjacent Go stack memory.
func TestSampleProcDoesNotOverflowStruct(t *testing.T) {
	initRusageFuncs()
	const canaryByte = byte(0xA5)
	type guarded struct {
		ru    rusageInfoV4
		guard [512]byte
	}
	var g guarded
	for i := range g.guard {
		g.guard[i] = canaryByte
	}
	pid := int32(pidSelf())
	if rc := procPidRusageFn(pid, 4 /* RUSAGE_INFO_V4 */, unsafe.Pointer(&g.ru)); rc != 0 {
		t.Fatalf("proc_pid_rusage rc=%d", rc)
	}
	size := int(unsafe.Sizeof(g.ru))
	for i, b := range g.guard {
		if b != canaryByte {
			t.Fatalf("proc_pid_rusage wrote past rusageInfoV4 at offset %d into guard byte %d (struct size %d)", size, i, size)
		}
	}
	ps, err := sampleProc(int(pid))
	if err != nil {
		t.Fatalf("sampleProc: %v", err)
	}
	if ps.rssMB <= 0 || ps.footprintMB <= 0 {
		t.Fatalf("sampleProc returned invalid values: rss=%.2f footprint=%.2f", ps.rssMB, ps.footprintMB)
	}
}
