---
title: "ImagePreview"
description: "媒体与内容（media）可选组件 ImagePreview。"
---

`ImagePreview` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.ImagePreview
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/image_preview.go](https://github.com/amuluze/kite/blob/main/ui/media/image_preview.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ImagePreview` | `func ImagePreview(opts ImagePreviewOptions) *ui.Node` | ImagePreview returns a host node that opens a modal image preview dialog bound to opts.Open. The dialog uses the core Dialog overlay (focus trap, Escape and scrim dismissal), shows the image with zoom controls (buttons, slider and percentage readout) and a close button. Button, slider and zoom values are bounded to [MinZoom, MaxZoom]. |
