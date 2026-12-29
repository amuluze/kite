---
title: "ColorSwatch"
description: "展示与排版（display）可选组件 ColorSwatch。"
---

`ColorSwatch` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.ColorSwatch
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/colorswatch.go](https://github.com/amuluze/kite/blob/main/ui/display/colorswatch.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ColorSwatch` | `func ColorSwatch(color ui.Color, value *ui.Signal[ui.Color], opts ...ColorSwatchOptions) *ui.Node` | ColorSwatch renders a selectable color tile bound to a *ui.Signal[ui.Color] with keyboard activation and a selected ring. |
