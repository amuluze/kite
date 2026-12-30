---
title: "Attachment 附件"
description: "媒体与内容（media）可选组件 Attachment 附件。"
---

`Attachment` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/attachment.go）](https://github.com/amuluze/kite/blob/main/ui/media/attachment.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.Attachment(media.AttachmentOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Attachment` | `func Attachment(opts AttachmentOptions) *ui.Node` | Attachment returns a file or image attachment card showing a name, formatted byte size and a status line mapped to semantic theme tokens (ThemeMuted/ThemeAccent, ThemeSuccess, ThemeWarning, ThemeError). When OnClick is set the card is a focusable AXButton activated by click, Enter, Space or AX press; Disabled blocks all activation and is reflected in AX. |

### `AttachmentOptions`

AttachmentOptions configures an Attachment card.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `string` | Name is the file name shown in the card and used in the accessible label. |
| `Size` | `int64` | Size is the file size in bytes, formatted for display. |
| `Status` | `AttachmentStatus` | Status controls the status text and its semantic theme color. |
| `Image` | `*ui.Image` | Image, when non-nil, is drawn as a square cover thumbnail. |
| `OnClick` | `func()` | OnClick makes the card actionable and keyboard focusable when non-nil. |
| `Disabled` | `bool` | Disabled disables clicks, keyboard activation and accessibility actions. |
| `Label` | `string` | Label overrides the accessible label. |
| `Key` | `string` | Key assigns a stable lookup key to the root node. |

### `AttachmentStatus`

AttachmentStatus describes the lifecycle state shown by an Attachment card.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `AttachmentStatus` | `type AttachmentStatus int` | AttachmentStatus describes the lifecycle state shown by an Attachment card. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
