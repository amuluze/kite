---
title: "Message"
description: "媒体与内容（media）可选组件 Message。"
---

`Message` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Message
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/message.go](https://github.com/amuluze/kite/blob/main/ui/media/message.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Message` | `func Message(opts MessageOptions) *ui.Node` | Message returns a message layout with an optional avatar slot, author and time header, wrapped body and optional action buttons. The root is an AXGroup with an accessible label; Disabled disables the whole message and every action. |
