---
title: "Comment"
description: "媒体与内容（media）可选组件 Comment。"
---

`Comment` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Comment
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/comment.go](https://github.com/amuluze/kite/blob/main/ui/media/comment.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Comment` | `func Comment(opts CommentOptions) *ui.Node` | Comment returns a recursive comment thread node with avatar, author, time, wrapped body, actions and nested Replies indented beneath the body. Every level is an AXGroup; Disabled disables actions and replies. |
