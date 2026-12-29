---
title: "IconHover"
description: "展示与排版（display）可选组件 IconHover。"
---

`IconHover` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.IconHover
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/iconhover.go](https://github.com/amuluze/kite/blob/main/ui/display/iconhover.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `IconHover` | `func IconHover(icon string, content func(), opts ...IconHoverOptions) *ui.Node` | IconHover renders a focusable icon trigger that reveals content while hovered or focused, with click/AX pinning. |
