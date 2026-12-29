---
title: "可选组件包：图表与图形（chart）"
description: "Kite 可选图表组件包 ui/chart：Chart、ChartArea、ChartBar、ChartDownsample、Graph，使用公开 Canvas/Path 与主题 token 绘制。"
---

`ui/chart` 基于公开 `ui.Canvas`/`ui.Path` 绘制折线图、面积图、柱状图与节点关系图，并提供确定性的序列降采样；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/chart/doc.go](https://github.com/amuluze/kite/blob/main/ui/chart/doc.go)

## 示例

```go
import "github.com/amuluze/kite/ui/chart"

chart.ChartArea(chart.ChartData{
	Labels: []string{"Mon", "Tue", "Wed"},
	Series: []chart.Series{{Name: "Load", Values: []float64{2, 5, 3}}},
}, chart.ChartOptions{Title: "负载趋势", Width: 360, Height: 180})
```

## 使用边界

- 图表通过核心 `Canvas`/`Path` 绘制，走既有 CoreGraphics CPU 路径，不引入 Metal/GPU 图表管线；NaN 数据点在面积/折线中作为断点处理。
- `ChartDownsample` 是纯函数降采样工具（保留首尾与峰谷），不返回 `ui.Node`；需要把百万级点集降到像素宽度以内时可先调用它再传给图表。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Chart | `Chart`、`ChartData`、`Series`、`ChartOptions` | 折线图，含坐标轴、网格、图例、提示与键盘检查 |
| ChartArea | `ChartArea` | 面积图（多系列、NaN 断点） |
| ChartBar | `ChartBar` | 分组柱状图 |
| ChartDownsample | `ChartDownsample` | 保留首尾与峰谷的确定性降采样函数 |
| Graph | `Graph`、`GraphNode`、`GraphEdge`、`GraphOptions` | 节点/边图，支持选择与键盘导航 |

## 相关组件

- [Chart](/components/chart/) · [ChartArea](/components/chart-area/) · [ChartBar](/components/chart-bar/) · [ChartDownsample](/components/chart-downsample/) · [Graph](/components/graph/)
