---
title: "Graph"
description: "图表与图形（chart）可选组件 Graph。"
---

`Graph` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/chart/graph.go](https://github.com/amuluze/kite/blob/main/ui/chart/graph.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [图表与图形（chart）概览](/components/package-chart/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.Graph
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Graph` | `func Graph(nodes []GraphNode, edges []GraphEdge, opts ...GraphOptions) *ui.Node` | Graph returns a static-layout node-link graph node with deterministic positions. It draws edges, node circles and labels using the public Canvas/Path API, highlights hovered nodes, selects nodes on click or arrow keys, and reports selections through OnSelect and an optional Selected signal. Empty graphs render a factual "No nodes" message. There is no random layout or idle animation loop. |

## 相关组件

- [图表与图形（chart）概览](/components/package-chart/)
- [Chart](/components/chart/)
- [ChartArea](/components/chart-area/)
- [ChartBar](/components/chart-bar/)
- [ChartDownsample](/components/chart-downsample/)
