---
title: "Graph"
description: "图表与图形（chart）可选组件 Graph。"
---

`Graph` 来自可选组件包 `github.com/amuluze/kite/ui/chart`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/chart"

_ = chart.Graph
```

返回 [图表与图形（chart）概览](/components/package-chart/)。

源码：[ui/chart/graph.go](https://github.com/amuluze/kite/blob/main/ui/chart/graph.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Graph` | `func Graph(nodes []GraphNode, edges []GraphEdge, opts ...GraphOptions) *ui.Node` | Graph returns a static-layout node-link graph node with deterministic positions. It draws edges, node circles and labels using the public Canvas/Path API, highlights hovered nodes, selects nodes on click or arrow keys, and reports selections through OnSelect and an optional Selected signal. Empty graphs render a factual "No nodes" message. There is no random layout or idle animation loop. |
