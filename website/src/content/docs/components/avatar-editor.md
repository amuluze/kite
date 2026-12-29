---
title: "AvatarEditor"
description: "媒体与内容（media）可选组件 AvatarEditor。"
---

`AvatarEditor` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.AvatarEditor
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/avatar_editor.go](https://github.com/amuluze/kite/blob/main/ui/media/avatar_editor.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AvatarEditor` | `func AvatarEditor(opts AvatarEditorOptions) *ui.Node` | AvatarEditor returns an interactive square image cropper built on public Image, Canvas and pointer capture APIs. Dragging pans the image, the zoom slider or +/- keys adjust zoom, arrow keys pan, Home resets, and pan/zoom are clamped so the crop window stays inside the source image. Pointer capture is released on pointer up, Escape, disable or detach through the core engine. CropRect values are reported in source pixels on each user-driven change. |
