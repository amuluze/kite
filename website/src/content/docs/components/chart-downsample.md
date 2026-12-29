---
title: "ChartDownsample"
description: "图表与图形（chart）可选组件 ChartDownsample。"
---

`ChartDownsample` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.ChartDownsample
```

返回 [图表与图形（chart）概览](/components/package-chart/)。

源码：[ui/chart/downsample.go](https://github.com/amuluze/kite/blob/main/ui/chart/downsample.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ChartDownsample` | `func ChartDownsample(values []float64, target int) []float64` | ChartDownsample reduces a very long numeric series to at most target samples. It is a pure, deterministic function: the first and last input samples are always preserved, and each interior bucket emits its minimum and maximum in original index order so peaks and troughs survive. Finite samples are preferred inside a bucket; NaN or infinite samples are ignored there, and a bucket with no finite sample emits one NaN. When target is 1 only the first sample is returned; target <= 0 or an empty input returns nil. When the input already fits in target, a copy of values is returned unchanged. |
