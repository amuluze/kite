//go:build darwin && !ios

package macos

import (
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

// BenchmarkLineCacheDistinctWorkingSet measures steady-state lineFor lookups over
// a working set of 100%-unique strings (like Diff lines or table cells), testing
// cache sizes below and above eviction thresholds instead of repeating labels.
func BenchmarkLineCacheDistinctWorkingSet(b *testing.B) {
	load()
	for _, distinct := range []int{200, 500, 1200} {
		b.Run(fmt.Sprintf("distinct=%d", distinct), func(b *testing.B) {
			texts := make([]string, distinct)
			for i := range texts {
				texts[i] = fmt.Sprintf("commit diff unique line #%04d return value", i)
			}
			// Warm the cache once outside timer so steady-state behavior is measured.
			for _, s := range texts {
				lineFor(s, 12, ui.WeightRegular)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				for _, s := range texts {
					lineFor(s, 12, ui.WeightRegular)
				}
			}
		})
	}
}
