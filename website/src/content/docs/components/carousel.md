---
title: "Carousel"
description: "媒体与内容（media）可选组件 Carousel。"
---

`Carousel` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/carousel.go](https://github.com/amuluze/kite/blob/main/ui/media/carousel.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Carousel
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Carousel` | `func Carousel(opts CarouselOptions) *ui.Node` | Carousel returns a finite page switcher with previous/next buttons, numbered index buttons, and Left/Right/Home/End keyboard navigation clamped to the page bounds. It mounts only the active page and uses no timers or infinite animations. Disabled blocks all input and is reflected in AX. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [AvatarEditor](/components/avatar-editor/)
- [Attachment](/components/attachment/)
- [ImagePreview](/components/image-preview/)
- [Bubble](/components/bubble/)
- [Message](/components/message/)
- [MessageScroller](/components/message-scroller/)
- [Comment](/components/comment/)
