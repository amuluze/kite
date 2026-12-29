---
title: "ChartBar"
description: "图表与图形（chart）可选组件 ChartBar。"
---

`ChartBar` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.ChartBar
```

返回 [图表与图形（chart）概览](/components/package-chart/)。

源码：[ui/chart/chart.go](https://github.com/amuluze/kite/blob/main/ui/chart/chart.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ChartBar` | `func ChartBar(data ChartData, opts ...ChartOptions) *ui.Node` | ChartBar returns a grouped bar chart node with the same axes, grid, legend, tooltip and keyboard navigation as Chart. Each category group places one bar per series side by side; the bar baseline is value zero and NaN/invalid samples omit that bar. |
