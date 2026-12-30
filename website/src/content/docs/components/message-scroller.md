---
title: "MessageScroller 消息滚动"
description: "媒体与内容（media）可选组件 MessageScroller 消息滚动。"
---

`MessageScroller` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/message_scroller.go）](https://github.com/amuluze/kite/blob/main/ui/media/message_scroller.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.MessageScroller(media.MessageScrollerOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MessageScroller` | `func MessageScroller(opts MessageScrollerOptions) *ui.Node` | MessageScroller returns a scrollable message window built on the core Scroll container, with optional external offset binding via opts.Offset and Top/Bottom jump buttons. Item content stays clickable (the scroll container does not swallow child clicks); disabled state blocks both item clicks and jump buttons and is reflected in AX. |

### `MessageScrollerOptions`

MessageScrollerOptions configures a MessageScroller.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]func() *ui.Node` | Items are item builders invoked in order inside the scroll viewport. |
| `Height` | `float64` | Height is the scroll viewport height in points (&lt;= 0 defaults to 240). |
| `Offset` | `*ui.Signal[float64]` | Offset is an optional external vertical scroll-offset signal. Changing it scrolls the viewport to the requested offset (clamped by core Scroll). |
| `JumpToTopLabel` | `string` | JumpToTopLabel and JumpToBottomLabel override the jump button labels ("Top" and "Bottom" by default). |
| `JumpToBottomLabel` | `string` | — |
| `Disabled` | `bool` | Disabled disables item interaction and jump buttons. |
| `Label` | `string` | Label overrides the accessible label ("Messages" by default). |
| `Key` | `string` | Key prefixes child keys ("&lt;key&gt;-viewport", "&lt;key&gt;-top", "&lt;key&gt;-bottom") and assigns the root node key. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [Comment 评论](/components/comment/)
