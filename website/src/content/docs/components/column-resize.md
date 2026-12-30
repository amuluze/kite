---
title: "ColumnResize 列宽调整"
description: "数据交互（data）可选组件 ColumnResize 列宽调整。"
---

`ColumnResize` 来自可选组件包 `github.com/amuluze/kite/ui/data`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/data/column_resize.go）](https://github.com/amuluze/kite/blob/main/ui/data/column_resize.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [数据交互（data）概览](/components/data/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/data"
)

widths := ui.NewSignalFunc([]float64{}, nil)

ui.Column().Children(func() {
	data.ColumnResize(widths)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ColumnResize` | `func ColumnResize(widths *ui.Signal[[]float64], opts ...ColumnResizeOptions) *ui.Node` | ColumnResize renders a table-style row of labeled columns with draggable separators and a widths signal bound to the drag state. Dragging a separator resizes that column and its right neighbor while keeping the pair's total width constant and clamping both columns to at least the configured minimum width; widths are also adjustable with Left/Right when a separator is focused. External writes to widths update the layout immediately. |

### `ColumnResizeOptions`

ColumnResizeOptions configures a ColumnResize control.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Labels` | `[]string` | Labels optionally supplies a header label for each column. Labels beyond the current width count are ignored; columns without a label render empty. |
| `MinWidth` | `float64` | MinWidth is the minimum width in points a column is clamped to while resizing. Values &lt;= 0 default to 48. |
| `Step` | `float64` | Step is the points a focused separator moves a column pair on each Left/Right key press. Values &lt;= 0 default to DefaultTheme.Metrics.SpaceSM. |
| `Height` | `float64` | Height is the header strip height in points. Values &lt;= 0 default to DefaultTheme.Metrics.ControlHeight. |
| `Disabled` | `any` | Disabled disables pointer and keyboard resizing, excludes separators from the Tab chain and marks them disabled in the accessibility tree. It accepts a bool, func() bool, ui.Condition, *ui.Signal[bool] or *ui.Memo[bool]. |
| `OnResize` | `func(widths []float64)` | OnResize is called with a copy of the column widths after each change. It is not called for no-op drags or key presses already at the clamp. |
| `Label` | `string` | Label overrides the accessibility label of the resize group. An empty label uses "Column resize". |

## 相关组件

- [数据交互（data）概览](/components/data/)
- [ReorderList 排序列表](/components/reorder-list/)
- [ReorderGrid 排序网格](/components/reorder-grid/)
