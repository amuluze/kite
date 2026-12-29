---
title: "Chart"
description: "图表与图形（chart）可选组件 Chart。"
---

`Chart` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/chart/chart.go](https://github.com/amuluze/kite/blob/main/ui/chart/chart.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.Chart
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Chart` | `func Chart(data ChartData, opts ...ChartOptions) *ui.Node` | Chart returns a line chart node rendered with the public Canvas, Path and Rect API. Axes, a horizontal grid, a legend, a hover/click tooltip and keyboard sample inspection are built in. All colors come from the active ui.Theme tokens and update with light/dark theme changes. |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [ChartArea](/components/chart-area/)
- [ChartBar](/components/chart-bar/)
- [ChartDownsample](/components/chart-downsample/)
- [Graph](/components/graph/)
