---
title: "可选组件包：图表与图形（chart）"
description: "Kite 可选图表组件包 ui/chart：Chart、ChartArea、ChartBar、ChartDownsample、Graph，使用公开 Canvas/Path 与主题 token 绘制。"
---

`ui/chart` 基于公开 `ui.Canvas`/`ui.Path` 绘制折线图、面积图、柱状图与节点关系图，并提供确定性的序列降采样；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/chart/doc.go](https://github.com/amuluze/kite/blob/main/ui/chart/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Chart | `Chart`、`ChartData`、`Series`、`ChartOptions` | 折线图，含坐标轴、网格、图例、提示与键盘检查 |
| ChartArea | `ChartArea` | 面积图（多系列、NaN 断点） |
| ChartBar | `ChartBar` | 分组柱状图 |
| ChartDownsample | `ChartDownsample` | 保留首尾与峰谷的确定性降采样函数 |
| Graph | `Graph`、`GraphNode`、`GraphEdge`、`GraphOptions` | 节点/边图，支持选择与键盘导航 |
