---
title: "MessageScroller"
description: "媒体与内容（media）可选组件 MessageScroller。"
---

`MessageScroller` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/message_scroller.go](https://github.com/amuluze/kite/blob/main/ui/media/message_scroller.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.MessageScroller
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MessageScroller` | `func MessageScroller(opts MessageScrollerOptions) *ui.Node` | MessageScroller returns a scrollable message window built on the core Scroll container, with optional external offset binding via opts.Offset and Top/Bottom jump buttons. Item content stays clickable (the scroll container does not swallow child clicks); disabled state blocks both item clicks and jump buttons and is reflected in AX. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [AvatarEditor](/components/avatar-editor/)
- [Attachment](/components/attachment/)
- [Carousel](/components/carousel/)
- [ImagePreview](/components/image-preview/)
- [Bubble](/components/bubble/)
- [Message](/components/message/)
- [Comment](/components/comment/)
