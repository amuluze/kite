---
title: "Bubble"
description: "媒体与内容（media）可选组件 Bubble。"
---

`Bubble` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/bubble.go](https://github.com/amuluze/kite/blob/main/ui/media/bubble.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Bubble
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Bubble` | `func Bubble(opts BubbleOptions) *ui.Node` | Bubble returns a read-only chat bubble aligned to either side with default/accent/muted variants, optional wrapping and an optional response line or content slot. The root is an AXGroup carrying the accessible label, and Disabled is reflected in accessibility. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [AvatarEditor](/components/avatar-editor/)
- [Attachment](/components/attachment/)
- [Carousel](/components/carousel/)
- [ImagePreview](/components/image-preview/)
- [Message](/components/message/)
- [MessageScroller](/components/message-scroller/)
- [Comment](/components/comment/)
