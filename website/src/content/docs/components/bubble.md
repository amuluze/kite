---
title: "Bubble"
description: "媒体与内容（media）可选组件 Bubble。"
---

`Bubble` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Bubble
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/bubble.go](https://github.com/amuluze/kite/blob/main/ui/media/bubble.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Bubble` | `func Bubble(opts BubbleOptions) *ui.Node` | Bubble returns a read-only chat bubble aligned to either side with default/accent/muted variants, optional wrapping and an optional response line or content slot. The root is an AXGroup carrying the accessible label, and Disabled is reflected in accessibility. |
