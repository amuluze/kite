---
title: "ImagePreview"
description: "媒体与内容（media）可选组件 ImagePreview。"
---

`ImagePreview` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/image_preview.go](https://github.com/amuluze/kite/blob/main/ui/media/image_preview.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.ImagePreview
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ImagePreview` | `func ImagePreview(opts ImagePreviewOptions) *ui.Node` | ImagePreview returns a host node that opens a modal image preview dialog bound to opts.Open. The dialog uses the core Dialog overlay (focus trap, Escape and scrim dismissal), shows the image with zoom controls (buttons, slider and percentage readout) and a close button. Button, slider and zoom values are bounded to [MinZoom, MaxZoom]. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [AvatarEditor](/components/avatar-editor/)
- [Attachment](/components/attachment/)
- [Carousel](/components/carousel/)
- [Bubble](/components/bubble/)
- [Message](/components/message/)
- [MessageScroller](/components/message-scroller/)
- [Comment](/components/comment/)
