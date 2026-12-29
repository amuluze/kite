---
title: "AspectRatio"
description: "展示与排版（display）可选组件 AspectRatio。"
---

`AspectRatio` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.AspectRatio
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/aspectdivider.go](https://github.com/amuluze/kite/blob/main/ui/display/aspectdivider.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AspectRatio` | `func AspectRatio(width, ratio float64, content func()) *ui.Node` | AspectRatio renders a themed box with a fixed width and a height derived from width/ratio. |
