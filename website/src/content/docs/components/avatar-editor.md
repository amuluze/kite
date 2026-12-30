---
title: "AvatarEditor 头像编辑器"
description: "媒体与内容（media）可选组件 AvatarEditor 头像编辑器。"
---

`AvatarEditor` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/avatar_editor.go）](https://github.com/amuluze/kite/blob/main/ui/media/avatar_editor.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [媒体与内容（media）概览](/components/media/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Column().Children(func() {
	media.AvatarEditor(media.AvatarEditorOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AvatarEditor` | `func AvatarEditor(opts AvatarEditorOptions) *ui.Node` | AvatarEditor returns an interactive square image cropper built on public Image, Canvas and pointer capture APIs. Dragging pans the image, the zoom slider or +/- keys adjust zoom, arrow keys pan, Home resets, and pan/zoom are clamped so the crop window stays inside the source image. Pointer capture is released on pointer up, Escape, disable or detach through the core engine. CropRect values are reported in source pixels on each user-driven change. |

### `AvatarEditorOptions`

AvatarEditorOptions configures an AvatarEditor.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Image` | `*ui.Image` | Image is the source image being cropped; nil renders an inert viewport. |
| `Size` | `float64` | Size is the square viewport side in points (&lt;= 0 defaults to 200). |
| `Zoom` | `*ui.Signal[float64]` | Zoom is an optional zoom-factor signal (1 covers the viewport, higher values crop a smaller source region). A private signal is used when nil. |
| `MinZoom` | `float64` | MinZoom and MaxZoom clamp the zoom factor. MinZoom is at least 1; defaults are 1 and 4. |
| `MaxZoom` | `float64` | MinZoom and MaxZoom clamp the zoom factor. MinZoom is at least 1; defaults are 1 and 4. |
| `Crop` | `*ui.Signal[CropRect]` | Crop receives each user-driven source crop update when non-nil. |
| `OnCrop` | `func(CropRect)` | OnCrop runs after each user-driven crop change when non-nil. |
| `Disabled` | `bool` | Disabled disables pointer, keyboard and slider editing. |
| `Key` | `string` | Key prefixes the stable lookup keys for the viewport ("&lt;key&gt;-viewport") and zoom slider ("&lt;key&gt;-zoom"). |
| `Label` | `string` | Label overrides the accessible label ("Avatar crop" by default). |

### `CropRect`

CropRect is a source-pixel crop region computed by AvatarEditor. X and Y are the top-left source pixel coordinates, W and H are the crop dimensions in source pixels.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `X` | `float64` | — |
| `Y` | `float64` | — |
| `W` | `float64` | — |
| `H` | `float64` | — |

#### 方法

| 方法 | 签名 | 说明 |
| --- | --- | --- |
| `Empty` | `func (c CropRect) Empty() bool` | Empty reports whether the crop rectangle has no positive area or contains non-finite coordinates. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [Attachment 附件](/components/attachment/)
- [Carousel 走马灯](/components/carousel/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
