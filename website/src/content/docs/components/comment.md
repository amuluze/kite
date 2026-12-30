---
title: "Comment 评论"
description: "媒体与内容（media）可选组件 Comment 评论。"
---

`Comment` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/comment.go）](https://github.com/amuluze/kite/blob/main/ui/media/comment.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.Comment(media.CommentOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Comment` | `func Comment(opts CommentOptions) *ui.Node` | Comment returns a recursive comment thread node with avatar, author, time, wrapped body, actions and nested Replies indented beneath the body. Every level is an AXGroup; Disabled disables actions and replies. |

### `CommentOptions`

CommentOptions configures a Comment with optional nested Replies.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Avatar` | `func() *ui.Node` | Avatar is an optional avatar slot builder invoked inside the comment row. |
| `Author` | `string` | Author is the comment author name in the header. |
| `Time` | `string` | Time is the header timestamp text. |
| `Body` | `string` | Body is the comment body, wrapped with ui.Wrap. |
| `Actions` | `[]CommentAction` | Actions are optional action buttons rendered below the body. |
| `Replies` | `[]CommentOptions` | Replies are optional nested comments rendered recursively with an indentation bar, preserving depth ordering. |
| `Disabled` | `bool` | Disabled disables the comment, its actions and nested replies. |
| `Label` | `string` | Label overrides the accessible label (defaults to "Author: Body"). |
| `Key` | `string` | Key assigns the root key and prefixes action keys ("&lt;key&gt;-action-&lt;i&gt;"). |

### `CommentAction`

CommentAction describes an action button attached to a Comment.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the button text. |
| `Key` | `string` | Key optionally assigns a stable lookup key to the action button. |
| `Disabled` | `bool` | Disabled disables this action button. |
| `OnClick` | `func()` | OnClick runs when the action is activated by click, keyboard or AX. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
