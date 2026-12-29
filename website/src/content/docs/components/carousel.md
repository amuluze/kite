---
title: "Carousel"
description: "媒体与内容（media）可选组件 Carousel。"
---

`Carousel` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

```go
import "github.com/amuluze/kite/ui/media"

_ = media.Carousel
```

返回 [媒体与内容（media）概览](/components/media/)。

源码：[ui/media/carousel.go](https://github.com/amuluze/kite/blob/main/ui/media/carousel.go)

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Carousel` | `func Carousel(opts CarouselOptions) *ui.Node` | Carousel returns a finite page switcher with previous/next buttons, numbered index buttons, and Left/Right/Home/End keyboard navigation clamped to the page bounds. It mounts only the active page and uses no timers or infinite animations. Disabled blocks all input and is reflected in AX. |
