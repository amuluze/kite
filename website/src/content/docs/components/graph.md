---
title: "Graph 关系图谱"
description: "图表与图形（chart）可选组件 Graph 关系图谱。"
---

`Graph` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/chart/graph.go）](https://github.com/amuluze/kite/blob/main/ui/chart/graph.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/chart"
)

ui.Column().Children(func() {
	chart.Graph([]chart.GraphNode{}, []chart.GraphEdge{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Graph` | `func Graph(nodes []GraphNode, edges []GraphEdge, opts ...GraphOptions) *ui.Node` | Graph returns a static-layout node-link graph node with deterministic positions. It draws edges, node circles and labels using the public Canvas/Path API, highlights hovered nodes, selects nodes on click or arrow keys, and reports selections through OnSelect and an optional Selected signal. Empty graphs render a factual "No nodes" message. There is no random layout or idle animation loop. |

### `GraphNode`

GraphNode is one node in a Graph. X and Y are normalized positions in [0, 1] across the graph plotting area (out-of-range and non-finite coordinates are clamped to the nearest valid position). An empty ID falls back to Label; duplicate IDs and nodes without either are ignored.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | — |
| `Label` | `string` | — |
| `X` | `float64` | — |
| `Y` | `float64` | — |

### `GraphEdge`

GraphEdge connects two GraphNode IDs. Edges referencing an unknown or empty endpoint, and self edges, are ignored.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `From` | `string` | — |
| `To` | `string` | — |

### `GraphOptions`

GraphOptions configures Graph size, title, accessibility label, optional controlled selection and the selection callback. Zero Width/Height selects 360x220; sizes below the 240x160 minimum are clamped to it.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Width` | `float64` | — |
| `Height` | `float64` | — |
| `Title` | `string` | — |
| `Label` | `string` | — |
| `Selected` | `*ui.Signal[string]` | — |
| `OnSelect` | `func(GraphNode)` | — |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [Chart 图表](/components/chart/)
- [ChartArea 面积图](/components/chart-area/)
- [ChartBar 柱状图](/components/chart-bar/)
- [ChartDownsample 图表降采样](/components/chart-downsample/)
