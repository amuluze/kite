---
title: "Message 消息"
description: "媒体与内容（media）可选组件 Message 消息。"
---

`Message` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/message.go）](https://github.com/amuluze/kite/blob/main/ui/media/message.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.Message(media.MessageOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Message` | `func Message(opts MessageOptions) *ui.Node` | Message returns a message layout with an optional avatar slot, author and time header, wrapped body and optional action buttons. The root is an AXGroup with an accessible label; Disabled disables the whole message and every action. |

### `MessageOptions`

MessageOptions configures a Message row combining an avatar, author, time, body and actions.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Avatar` | `func() *ui.Node` | Avatar is an optional avatar slot builder invoked inside the message row. |
| `Author` | `string` | Author is the sender name in the header. |
| `Time` | `string` | Time is the header timestamp text. |
| `Body` | `string` | Body is the message body, wrapped with ui.Wrap. |
| `Actions` | `[]MessageAction` | Actions are optional action buttons rendered below the body. |
| `Disabled` | `bool` | Disabled disables the message and all of its actions. |
| `Label` | `string` | Label overrides the accessible label (defaults to "Author: Body"). |
| `Key` | `string` | Key assigns a stable lookup key to the root node and prefixes action keys ("&lt;key&gt;-action-&lt;i&gt;") for actions without their own Key. |

### `MessageAction`

MessageAction describes an action button attached to a Message.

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
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
