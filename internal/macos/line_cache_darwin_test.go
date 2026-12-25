//go:build darwin && !ios

package macos

import (
	"fmt"
	"sync"
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestLineFor500DistinctStringsStaysWarm(t *testing.T) {
	load()
	const n = 500 // larger than the old 256 cap; fits typical dense Diff/table screens
	texts := make([]string, n)
	for i := range texts {
		texts[i] = fmt.Sprintf("unique-cache-warm-probe-%d-%s", i, "line-content")
	}
	first := make([]uintptr, n)
	for i, s := range texts {
		first[i] = lineFor(s, 13, ui.WeightRegular)
		if first[i] == 0 {
			t.Fatalf("lineFor returned 0 for %q", s)
		}
	}
	mismatches := 0
	for i, s := range texts {
		got := lineFor(s, 13, ui.WeightRegular)
		if got != first[i] {
			mismatches++
		}
	}
	if mismatches != 0 {
		t.Fatalf("500-string working set thrashed cache: %d/%d CTLine pointers rebuilt on second pass (want 0)", mismatches, n)
	}
}

func TestLineForConcurrentLRUAccessAndEviction(t *testing.T) {
	load()
	// Working set exceeds maxLineCache so concurrent workers exercise eviction,
	// duplicate-miss resolution and cfRelease while other goroutines draw/read.
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				text := fmt.Sprintf("race-line-%d", (i*13+seed*7)%2600)
				if ptr := lineFor(text, 12, ui.WeightRegular); ptr == 0 {
					t.Errorf("lineFor returned 0 for %q", text)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}
