---
title: "AvatarEditor"
description: "媒体与内容（media）可选组件 AvatarEditor。"
---

`AvatarEditor` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/avatar_editor.go](https://github.com/amuluze/kite/blob/main/ui/media/avatar_editor.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.AvatarEditor
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AvatarEditor` | `func AvatarEditor(opts AvatarEditorOptions) *ui.Node` | AvatarEditor returns an interactive square image cropper built on public Image, Canvas and pointer capture APIs. Dragging pans the image, the zoom slider or +/- keys adjust zoom, arrow keys pan, Home resets, and pan/zoom are clamped so the crop window stays inside the source image. Pointer capture is released on pointer up, Escape, disable or detach through the core engine. CropRect values are reported in source pixels on each user-driven change. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [Attachment](/components/attachment/)
- [Carousel](/components/carousel/)
- [ImagePreview](/components/image-preview/)
- [Bubble](/components/bubble/)
- [Message](/components/message/)
- [MessageScroller](/components/message-scroller/)
- [Comment](/components/comment/)
