---
title: "Anchor"
description: "导航（navigation）可选组件 Anchor。"
---

`Anchor` 来自可选组件包 `github.com/amuluze/kite/ui/navigation`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/navigation"

_ = navigation.Anchor
```

返回 [导航（navigation）概览](/components/navigation/)。

源码：[ui/navigation/anchor.go](https://github.com/amuluze/kite/blob/main/ui/navigation/anchor.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Anchor` | `func Anchor(opts AnchorOptions) *ui.Node` | Anchor renders a page table-of-contents navigation list whose active entry is tracked by index. The active entry is marked by a filled glyph, heavier weight and accent styling, and exposes an accessibility value of "current". Pointer click, Enter/Space and Up/Down/Home/End select entries. |
