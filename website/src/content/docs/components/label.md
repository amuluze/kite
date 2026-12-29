---
title: "Label"
description: "展示与排版（display）可选组件 Label。"
---

`Label` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.Label[string]
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/badge.go](https://github.com/amuluze/kite/blob/main/ui/display/badge.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Label` | `func Label[V ui.StringValue](text V) *ui.Node` | Label renders a themed single-line label bound to text. |
