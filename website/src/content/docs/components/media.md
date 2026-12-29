---
title: "可选组件包：媒体与内容（media）"
description: "Kite 可选媒体组件包 ui/media：Avatar、AvatarEditor、Attachment、Carousel、ImagePreview、Bubble、Message、MessageScroller、Comment。"
---

`ui/media` 提供按需引入的头像、附件、轮播、图片预览与对话内容组件；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/media/doc.go](https://github.com/amuluze/kite/blob/main/ui/media/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/media"
)

ui.Row().Align(ui.AlignCenter).Gap(12).Children(func() {
	media.Avatar(media.AvatarOptions{Name: "Kite User", Size: 36})
	media.Bubble(media.BubbleOptions{Text: "按需引入的对话气泡", Variant: media.BubbleAccent})
})
```

## 使用边界

- `Avatar` 在无图像时使用名称首字母；`AvatarEditor` 针对已加载的 `ui.Image` 做平移/缩放裁剪，不负责网络下载或系统相册选取。
- `Carousel` 是有限页轮播导航，`ImagePreview` 是窗口内预览对话框组合，均不引入额外渲染管线。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Avatar | `Avatar`、`AvatarOptions` | 首字母/图像头像 |
| AvatarEditor | `AvatarEditor`、`AvatarEditorOptions`、`CropRect` | 基于 `ui.Image` 的平移/缩放裁剪编辑 |
| Attachment | `Attachment`、`AttachmentStatus`、`AttachmentOptions` | 文件/图片附件卡片与状态 |
| Carousel | `Carousel`、`CarouselItem`、`CarouselOptions` | 有限页轮播导航 |
| ImagePreview | `ImagePreview`、`ImagePreviewOptions` | 预览对话框、缩放与关闭 |
| Bubble | `Bubble`、`BubbleSide`、`BubbleVariant`、`BubbleOptions` | 聊天气泡 |
| Message | `Message`、`MessageAction`、`MessageOptions` | 消息组合（头像/名称/时间/正文/动作） |
| MessageScroller | `MessageScrollerOptions` | 可滚动消息窗口与偏移跳转 |
| Comment | `Comment`、`CommentAction`、`CommentOptions` | 评论与递归回复 |

## 相关组件

- [Avatar](/components/avatar/) · [Attachment](/components/attachment/) · [Carousel](/components/carousel/) · [Bubble](/components/bubble/) · [Message](/components/message/)
- 核心图像基础：[ImageView](/components/image-view/) · [Icon](/components/icon/)
