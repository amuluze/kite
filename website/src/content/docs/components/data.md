---
title: "可选组件包：数据交互（data）"
description: "Kite 可选数据组件包 ui/data：ColumnResize、ReorderList、ReorderGrid，支持列宽拖拽与列表/网格重排。"
---

`ui/data` 提供按需引入的数据交互组件，支持指针与键盘操作并保持禁用/边界语义；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/data/doc.go](https://github.com/amuluze/kite/blob/main/ui/data/doc.go)

## 示例

```go
import "github.com/amuluze/kite/ui/data"

data.ReorderList([]data.ReorderItem{
	{ID: "a", Label: "Alpha"},
	{ID: "b", Label: "Beta"},
	{ID: "c", Label: "Gamma"},
}, nil, data.ReorderListOptions{Label: "重排示例"})
```

## 使用边界

- `ReorderList`/`ReorderGrid` 与 `ColumnResize` 是独立的交互组合件；核心虚拟 `List` 的固定行高虚拟化与核心 `Table` 的列模型仍由核心组件自身提供（核心 `Table` 列宽调整用 `TableColumn.Resizable`）。
- 重排回调与列宽变化由调用方应用到自身数据源；组件不替应用持久化顺序或列宽。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| ColumnResize | `ColumnResize`、`ColumnResizeOptions` | 表格列宽拖拽分隔与夹取 |
| ReorderList | `ReorderList`、`ReorderItem`、`ReorderListOptions` | 可重排列表（拖拽与键盘） |
| ReorderGrid | `ReorderGrid`、`ReorderGridOptions` | 可重排网格 |

## 相关组件

- [ColumnResize](/components/column-resize/) · [ReorderList](/components/reorder-list/) · [ReorderGrid](/components/reorder-grid/)
- 核心数据视图：[Table](/components/table/) · [List](/components/list/)
