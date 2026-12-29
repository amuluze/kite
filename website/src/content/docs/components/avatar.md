---
title: "Avatar"
description: "媒体与内容（media）可选组件 Avatar。"
---

`Avatar` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Avatar
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/avatar.go](https://github.com/amuluze/kite/blob/main/ui/media/avatar.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Avatar` | `func Avatar(opts AvatarOptions) *ui.Node` | Avatar returns a read-only rounded or circular avatar that shows initials derived from opts.Name (or opts.Initials) or opts.Image. The node exposes an AXStaticText role with an accessible label and reflects the disabled state through its enabled flag. |
