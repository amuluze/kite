---
title: "ColumnResize"
description: "数据交互（data）可选组件 ColumnResize。"
---

`ColumnResize` 来自可选组件包 `github.com/amuluze/kite/ui/data`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/data"

_ = data.ColumnResize
```

返回 [数据交互（data）概览](/components/data/)。

源码：[ui/data/column_resize.go](https://github.com/amuluze/kite/blob/main/ui/data/column_resize.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ColumnResize` | `func ColumnResize(widths *ui.Signal[[]float64], opts ...ColumnResizeOptions) *ui.Node` | ColumnResize renders a table-style row of labeled columns with draggable separators and a widths signal bound to the drag state. Dragging a separator resizes that column and its right neighbor while keeping the pair's total width constant and clamping both columns to at least the configured minimum width; widths are also adjustable with Left/Right when a separator is focused. External writes to widths update the layout immediately. |
