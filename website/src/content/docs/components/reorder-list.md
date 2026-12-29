---
title: "ReorderList"
description: "数据交互（data）可选组件 ReorderList。"
---

`ReorderList` 来自可选组件包 `github.com/amuluze/kite/ui/data`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/data/reorder_list.go](https://github.com/amuluze/kite/blob/main/ui/data/reorder_list.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [数据交互（data）概览](/components/data/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/data"

_ = data.ReorderList
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ReorderList` | `func ReorderList(items []ReorderItem, order *ui.Signal[[]string], opts ...ReorderListOptions) *ui.Node` | ReorderList renders a vertical list whose entries can be reordered by dragging with pointer capture or by moving the focused item with the keyboard: Up/Left moves it earlier and Down/Right moves it later. The order signal stores item IDs and updates on every reorder; a nil order signal lets the control keep an internal order while still reporting changes through OnReorder. External writes to order update the rendered order immediately. Unknown or duplicate IDs in order are ignored and missing catalog items are appended in Items order, so every item is shown once. |

## 相关组件

- [数据交互（data）概览](/components/data/)
- [ColumnResize](/components/column-resize/)
- [ReorderGrid](/components/reorder-grid/)
