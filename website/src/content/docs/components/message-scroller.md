---
title: "MessageScroller"
description: "媒体与内容（media）可选组件 MessageScroller。"
---

`MessageScroller` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.MessageScroller
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/message_scroller.go](https://github.com/amuluze/kite/blob/main/ui/media/message_scroller.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MessageScroller` | `func MessageScroller(opts MessageScrollerOptions) *ui.Node` | MessageScroller returns a scrollable message window built on the core Scroll container, with optional external offset binding via opts.Offset and Top/Bottom jump buttons. Item content stays clickable (the scroll container does not swallow child clicks); disabled state blocks both item clicks and jump buttons and is reflected in AX. |
