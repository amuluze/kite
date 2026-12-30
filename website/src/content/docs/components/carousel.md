---
title: "Carousel 走马灯"
description: "媒体与内容（media）可选组件 Carousel 走马灯。"
---

`Carousel` 来自可选组件包 `github.com/amuluze/kite/ui/media`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/media/carousel.go）](https://github.com/amuluze/kite/blob/main/ui/media/carousel.go)

## 示例

以下为可编译的使用示例；完整组件组合与交互边界以 [媒体与内容（media）概览](/components/media/) 与源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

page := ui.NewSignal(0)
selected := ui.NewSignal(1)

ui.Column().Gap(12).Children(func() {
	media.Carousel(media.CarouselOptions{
		Items: []media.CarouselItem{
			{Label: "视图只运行一次"},
			{Label: "纯 Go · 无 cgo"},
			{Label: "CoreGraphics 原生绘制"},
		},
		Index: page,
		OnChange: func(index int) {
			selected.Set(index + 1)
		},
	})
	ui.Textf("当前页：%d / 3", selected)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Carousel` | `func Carousel(opts CarouselOptions) *ui.Node` | Carousel returns a finite page switcher with previous/next buttons, numbered index buttons, and Left/Right/Home/End keyboard navigation clamped to the page bounds. It mounts only the active page and uses no timers or infinite animations. Disabled blocks all input and is reflected in AX. |

### `CarouselOptions`

CarouselOptions configures a finite Carousel.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]CarouselItem` | Items are the finite pages; an empty list renders no page content. |
| `Index` | `*ui.Signal[int]` | Index is an optional selected-page signal; out-of-range values are clamped for display and navigation. A private signal is used when nil. |
| `Width` | `float64` | Width and Height set the root dimensions in points when &gt; 0. |
| `Height` | `float64` | Width and Height set the root dimensions in points when &gt; 0. |
| `Disabled` | `bool` | Disabled disables navigation buttons, keyboard navigation and clicks. |
| `OnChange` | `func(int)` | OnChange runs after the selected page index changes through user action. |
| `Label` | `string` | Label overrides the accessible label ("Carousel" by default). |
| `Key` | `string` | Key prefixes child keys ("&lt;key&gt;-prev", "&lt;key&gt;-next", "&lt;key&gt;-page-&lt;i&gt;") and assigns the root node key. |

### `CarouselItem`

CarouselItem describes one finite page of a Carousel.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is shown when Content is nil and is used for accessible labels. |
| `Content` | `func() *ui.Node` | Content builds the page UI inside the page branch when non-nil. |

## 相关组件

- [媒体与内容（media）概览](/components/media/)
- [Avatar 头像](/components/avatar/)
- [AvatarEditor 头像编辑器](/components/avatar-editor/)
- [Attachment 附件](/components/attachment/)
- [ImagePreview 图片预览](/components/image-preview/)
- [Bubble 气泡](/components/bubble/)
- [Message 消息](/components/message/)
- [MessageScroller 消息滚动](/components/message-scroller/)
- [Comment 评论](/components/comment/)
