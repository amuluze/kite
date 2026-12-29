---
title: "Attachment"
description: "媒体与内容（media）可选组件 Attachment。"
---

`Attachment` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/media/attachment.go](https://github.com/amuluze/kite/blob/main/ui/media/attachment.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Attachment
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Attachment` | `func Attachment(opts AttachmentOptions) *ui.Node` | Attachment returns a file or image attachment card showing a name, formatted byte size and a status line mapped to semantic theme tokens (ThemeMuted/ThemeAccent, ThemeSuccess, ThemeWarning, ThemeError). When OnClick is set the card is a focusable AXButton activated by click, Enter, Space or AX press; Disabled blocks all activation and is reflected in AX. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar](/components/avatar/)
- [AvatarEditor](/components/avatar-editor/)
- [Carousel](/components/carousel/)
- [ImagePreview](/components/image-preview/)
- [Bubble](/components/bubble/)
- [Message](/components/message/)
- [MessageScroller](/components/message-scroller/)
- [Comment](/components/comment/)
