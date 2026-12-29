---
title: "Chart"
description: "图表与图形（chart）可选组件 Chart。"
---

`Chart` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.Chart
```

返回 [图表与图形（chart）概览](/components/package-chart/)。

源码：[ui/chart/chart.go](https://github.com/amuluze/kite/blob/main/ui/chart/chart.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Chart` | `func Chart(data ChartData, opts ...ChartOptions) *ui.Node` | Chart returns a line chart node rendered with the public Canvas, Path and Rect API. Axes, a horizontal grid, a legend, a hover/click tooltip and keyboard sample inspection are built in. All colors come from the active ui.Theme tokens and update with light/dark theme changes. |
