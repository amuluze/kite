---
title: "ReorderGrid 排序网格"
description: "数据交互（data）可选组件 ReorderGrid 排序网格。"
---

`ReorderGrid` 来自可选组件包 `github.com/amuluze/kite/ui/data`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/data/reorder_grid.go）](https://github.com/amuluze/kite/blob/main/ui/data/reorder_grid.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [数据交互（data）概览](/components/data/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/data"
)

order := ui.NewSignalFunc([]string{}, nil)

ui.Column().Children(func() {
	data.ReorderGrid([]data.ReorderItem{}, order)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ReorderGrid` | `func ReorderGrid(items []ReorderItem, order *ui.Signal[[]string], opts ...ReorderGridOptions) *ui.Node` | ReorderGrid renders a fixed-column grid whose entries can be reordered by dragging with pointer capture or by moving the focused cell with the keyboard: Left/Right/Up/Down swaps it with the adjacent cell in that direction, staying within row and grid bounds. The order signal stores item IDs and updates on every reorder; a nil order signal lets the control keep an internal order while still reporting changes through OnReorder. External writes to order update the rendered order immediately. Unknown or duplicate IDs in order are ignored and missing catalog items are appended in Items order, so every item is shown once. |

### `ReorderItem`

ReorderItem describes one entry rendered by ReorderList or ReorderGrid. ID is the stable identity stored in the order signal; Label is the visible text and accessibility label (an empty Label falls back to ID).

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | — |
| `Label` | `string` | — |

### `ReorderGridOptions`

ReorderGridOptions configures a ReorderGrid.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Columns` | `int` | Columns is the number of grid columns. Values &lt;= 0 default to 3; negative values panic. |
| `CellWidth` | `float64` | CellWidth is the preferred width of each cell in points, used to size the default grid width. Values &lt;= 0 default to four times DefaultTheme.Metrics.ControlHeight. |
| `CellHeight` | `float64` | CellHeight is the height of each cell in points. Values &lt;= 0 default to twice DefaultTheme.Metrics.RowHeight. |
| `Disabled` | `any` | Disabled disables pointer and keyboard reordering, excludes items from the Tab chain and marks them disabled in the accessibility tree. It accepts a bool, func() bool, ui.Condition, *ui.Signal[bool] or *ui.Memo[bool]. |
| `OnReorder` | `func(order []string)` | OnReorder is called with a copy of the new ID order after each pointer or keyboard reorder. |
| `Label` | `string` | Label overrides the accessibility label of the grid group. An empty label uses "Reorder grid". |

## 相关组件

- [数据交互（data）概览](/components/data/)
- [ColumnResize 列宽调整](/components/column-resize/)
- [ReorderList 排序列表](/components/reorder-list/)
