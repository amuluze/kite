---
title: "ImagePreview 图片预览"
description: "媒体与内容（media）可选组件 ImagePreview 图片预览。"
---

`ImagePreview` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/image_preview.go）](https://github.com/amuluze/kite/blob/main/ui/media/image_preview.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.ImagePreview(media.ImagePreviewOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ImagePreview` | `func ImagePreview(opts ImagePreviewOptions) *ui.Node` | ImagePreview returns a host node that opens a modal image preview dialog bound to opts.Open. The dialog uses the core Dialog overlay (focus trap, Escape and scrim dismissal), shows the image with zoom controls (buttons, slider and percentage readout) and a close button. Button, slider and zoom values are bounded to [MinZoom, MaxZoom]. |

### `ImagePreviewOptions`

ImagePreviewOptions configures an ImagePreview dialog.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Image` | `*ui.Image` | Image is the image to preview. |
| `Open` | `*ui.Signal[bool]` | Open controls the preview dialog visibility; required for interactive opening. When nil the preview cannot be opened. |
| `Title` | `string` | Title is the dialog title; non-empty titles also add a header close button (key "ui-dialog-close"). |
| `Zoom` | `*ui.Signal[float64]` | Zoom is an optional zoom signal; a private signal is used when nil. |
| `MinZoom` | `float64` | MinZoom and MaxZoom clamp the zoom factor (defaults 0.5 and 4). |
| `MaxZoom` | `float64` | MinZoom and MaxZoom clamp the zoom factor (defaults 0.5 and 4). |
| `Disabled` | `bool` | Disabled prevents the dialog from opening and disables its controls. |
| `Width` | `float64` | Width is the dialog card width in points (defaults 560). |
| `ViewportHeight` | `float64` | ViewportHeight is the image viewport height in points (defaults 320). |
| `OnClose` | `func(ui.DialogCloseReason)` | OnClose runs when the preview closes (Escape, close button, scrim or programmatic close) with the dialog close reason. |
| `Key` | `string` | Key prefixes the keys of the viewport ("&lt;key&gt;-viewport"), zoom controls ("&lt;key&gt;-zoom-out", "&lt;key&gt;-zoom", "&lt;key&gt;-zoom-in") and close button ("&lt;key&gt;-close"), and assigns the root host key. |
| `Label` | `string` | Label overrides the accessible label ("Image preview" by default). |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
