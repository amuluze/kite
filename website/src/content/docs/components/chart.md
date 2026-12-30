---
title: "Chart 图表"
description: "图表与图形（chart）可选组件 Chart 图表。"
---

`Chart` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/chart/chart.go）](https://github.com/amuluze/kite/blob/main/ui/chart/chart.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/chart"
)

ui.Column().Children(func() {
	chart.Chart(chart.ChartData{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Chart` | `func Chart(data ChartData, opts ...ChartOptions) *ui.Node` | Chart returns a line chart node rendered with the public Canvas, Path and Rect API. Axes, a horizontal grid, a legend, a hover/click tooltip and keyboard sample inspection are built in. All colors come from the active ui.Theme tokens and update with light/dark theme changes. |

### `ChartData`

ChartData bundles the typed labels and series rendered by a chart. Labels align with sample positions for line/area charts and with category groups for bar charts; missing labels fall back to numeric indices and extra labels are ignored.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Labels` | `[]string` | — |
| `Series` | `[]Series` | — |

### `ChartOptions`

ChartOptions configures chart size, title, accessibility label and optional chrome. Zero Width/Height selects 360x200; sizes below the 240x140 minimum are clamped to it. HideLegend, HideGrid and HideTooltip remove the corresponding chrome while keeping the chart interactive.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Width` | `float64` | — |
| `Height` | `float64` | — |
| `Title` | `string` | — |
| `Label` | `string` | — |
| `HideLegend` | `bool` | — |
| `HideGrid` | `bool` | — |
| `HideTooltip` | `bool` | — |

### `Series`

Series is one named numeric series in a chart. Values are plotted in index order; NaN and infinite samples create gaps instead of lines, area fills, or bars.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `string` | — |
| `Values` | `[]float64` | — |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [ChartArea 面积图](/components/chart-area/)
- [ChartBar 柱状图](/components/chart-bar/)
- [ChartDownsample 图表降采样](/components/chart-downsample/)
- [Graph 关系图谱](/components/graph/)
