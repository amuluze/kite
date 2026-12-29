---
title: "Item"
description: "展示与排版（display）可选组件 Item。"
---

`Item` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.Item
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/item.go](https://github.com/amuluze/kite/blob/main/ui/display/item.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Item` | `func Item(title string, opts ...ItemOptions) *ui.Node` | Item renders a focusable, selectable list row with optional description, leading/trailing text and constructors. |
