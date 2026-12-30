---
title: "Avatar 头像"
description: "媒体与内容（media）可选组件 Avatar 头像。"
---

`Avatar` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/avatar.go）](https://github.com/amuluze/kite/blob/main/ui/media/avatar.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.Avatar(media.AvatarOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Avatar` | `func Avatar(opts AvatarOptions) *ui.Node` | Avatar returns a read-only rounded or circular avatar that shows initials derived from opts.Name (or opts.Initials) or opts.Image. The node exposes an AXStaticText role with an accessible label and reflects the disabled state through its enabled flag. |

### `AvatarOptions`

AvatarOptions configures an Avatar.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `string` | Name is used to derive initials and as the default accessible label. |
| `Initials` | `string` | Initials overrides the initials derived from Name when non-empty. |
| `Image` | `*ui.Image` | Image, when non-nil, is drawn as a cover-cropped avatar image. |
| `Size` | `float64` | Size is the avatar width and height in points (&lt;= 0 defaults to 40). |
| `Radius` | `float64` | Radius is the corner radius in points; &lt;= 0 draws a circle (Size/2). |
| `Color` | `ui.ThemeColor` | Color is the background theme token; zero defaults to ui.ThemeAccent. |
| `Foreground` | `ui.ThemeColor` | Foreground is the initials text theme token; zero defaults to ui.ThemeOnAccent. |
| `Disabled` | `bool` | Disabled disables the node and marks it disabled in accessibility. |
| `Label` | `string` | Label overrides the accessible label. |
| `Key` | `string` | Key assigns a stable lookup key to the root node. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
