---
title: "HoverCard"
description: "浮层（overlay）可选组件 HoverCard。"
---

`HoverCard` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/overlay"

_ = overlay.HoverCard
```

返回 [浮层（overlay）概览](/components/overlay/)。

源码：[ui/overlay/hover_card.go](https://github.com/amuluze/kite/blob/main/ui/overlay/hover_card.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `HoverCard` | `func HoverCard(trigger *ui.Node, open *ui.Signal[bool], opts HoverCardOptions) *ui.Node` | HoverCard opens an anchored card while the pointer hovers the trigger or the card itself, and returns trigger. If open is nil, an internal signal is used; a caller-supplied open signal is still kept in sync with hover and close events. |
