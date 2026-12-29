---
title: "ChartBar"
description: "图表与图形（chart）可选组件 ChartBar。"
---

`ChartBar` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/chart/chart.go](https://github.com/amuluze/kite/blob/main/ui/chart/chart.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.ChartBar
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ChartBar` | `func ChartBar(data ChartData, opts ...ChartOptions) *ui.Node` | ChartBar returns a grouped bar chart node with the same axes, grid, legend, tooltip and keyboard navigation as Chart. Each category group places one bar per series side by side; the bar baseline is value zero and NaN/invalid samples omit that bar. |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [Chart](/components/chart/)
- [ChartArea](/components/chart-area/)
- [ChartDownsample](/components/chart-downsample/)
- [Graph](/components/graph/)
