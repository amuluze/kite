package chart

import (
	"math"
)

// ChartDownsample reduces a very long numeric series to at most target
// samples. It is a pure, deterministic function: the first and last input
// samples are always preserved, and each interior bucket emits its minimum and
// maximum in original index order so peaks and troughs survive. Finite samples
// are preferred inside a bucket; NaN or infinite samples are ignored there,
// and a bucket with no finite sample emits one NaN. When target is 1 only the
// first sample is returned; target <= 0 or an empty input returns nil. When
// the input already fits in target, a copy of values is returned unchanged.
//
// ChartDownsample provides deterministic min/max decimation for
// chart series that are too long to render point by point.
func ChartDownsample(values []float64, target int) []float64 {
	if target <= 0 || len(values) == 0 {
		return nil
	}
	if target == 1 {
		return []float64{values[0]}
	}
	n := len(values)
	if n <= target {
		return append([]float64(nil), values...)
	}
	out := make([]float64, 0, target)
	out = append(out, values[0])
	budget := target - 2
	if budget > 0 {
		interior := n - 2
		buckets := (budget + 1) / 2
		if buckets > interior {
			buckets = interior
		}
		oddQuota := budget%2 == 1
		for b := 0; b < buckets; b++ {
			start := 1 + b*interior/buckets
			end := 1 + (b+1)*interior/buckets
			if end <= start {
				continue
			}
			quota := 2
			if oddQuota && b == buckets-1 {
				quota = 1
			}
			minIdx, maxIdx := -1, -1
			for i := start; i < end; i++ {
				v := values[i]
				if math.IsNaN(v) || math.IsInf(v, 0) {
					continue
				}
				if minIdx < 0 || v < values[minIdx] {
					minIdx = i
				}
				if maxIdx < 0 || v > values[maxIdx] {
					maxIdx = i
				}
			}
			if minIdx < 0 {
				out = append(out, math.NaN())
				continue
			}
			if quota == 1 {
				if math.Abs(values[maxIdx]) > math.Abs(values[minIdx]) {
					out = append(out, values[maxIdx])
				} else {
					out = append(out, values[minIdx])
				}
				continue
			}
			if minIdx == maxIdx {
				out = append(out, values[minIdx])
				continue
			}
			if minIdx < maxIdx {
				out = append(out, values[minIdx], values[maxIdx])
			} else {
				out = append(out, values[maxIdx], values[minIdx])
			}
		}
	}
	out = append(out, values[n-1])
	return out
}
