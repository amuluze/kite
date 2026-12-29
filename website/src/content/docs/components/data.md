---
title: "可选组件包：数据交互（data）"
description: "Kite 可选数据组件包 ui/data：ColumnResize、ReorderList、ReorderGrid，支持列宽拖拽与列表/网格重排。"
---

`ui/data` 提供按需引入的数据交互组件，支持指针与键盘操作并保持禁用/边界语义；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/data/doc.go](https://github.com/amuluze/kite/blob/main/ui/data/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| ColumnResize | `ColumnResize`、`ColumnResizeOptions` | 表格列宽拖拽分隔与夹取 |
| ReorderList | `ReorderList`、`ReorderItem`、`ReorderListOptions` | 可重排列表（拖拽与键盘） |
| ReorderGrid | `ReorderGrid`、`ReorderGridOptions` | 可重排网格 |
