---
title: "Bubble 气泡"
description: "媒体与内容（media）可选组件 Bubble 气泡。"
---

`Bubble` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/bubble.go）](https://github.com/amuluze/kite/blob/main/ui/media/bubble.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.Bubble(media.BubbleOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Bubble` | `func Bubble(opts BubbleOptions) *ui.Node` | Bubble returns a read-only chat bubble aligned to either side with default/accent/muted variants, optional wrapping and an optional response line or content slot. The root is an AXGroup carrying the accessible label, and Disabled is reflected in accessibility. |

### `BubbleOptions`

BubbleOptions configures a chat Bubble.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` | Text is the bubble body text. |
| `Side` | `BubbleSide` | Side aligns the bubble left or right within the full-width row. |
| `Variant` | `BubbleVariant` | Variant selects the background/foreground theme token pair. |
| `Wrap` | `bool` | Wrap wraps Text with ui.Wrap when true; otherwise a single-line Text is used. |
| `Response` | `string` | Response is optional muted response text rendered below the bubble. |
| `ResponseContent` | `func() *ui.Node` | ResponseContent is an optional response slot built below the bubble; it runs inside the slot's builder context and takes precedence over Response. |
| `Disabled` | `bool` | Disabled disables the node and marks it disabled in accessibility. |
| `Label` | `string` | Label overrides the accessible label (Text by default). |
| `Key` | `string` | Key assigns a stable lookup key to the root node. |

### `BubbleSide`

BubbleSide selects which side of the row a Bubble sits on.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `BubbleSide` | `type BubbleSide int` | BubbleSide selects which side of the row a Bubble sits on. |

### `BubbleVariant`

BubbleVariant selects a Bubble color variant.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `BubbleVariant` | `type BubbleVariant int` | BubbleVariant selects a Bubble color variant. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
