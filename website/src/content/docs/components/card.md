---
title: "Card"
description: "展示与排版（display）可选组件 Card。"
---

`Card` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.Card
```

返回 [展示与排版（display）概览](/components/display/)。

源码：[ui/display/card.go](https://github.com/amuluze/kite/blob/main/ui/display/card.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Card` | `func Card(content func(), opts ...CardOptions) *ui.Node` | Card renders a themed surface container with optional header text and arbitrary content. |
