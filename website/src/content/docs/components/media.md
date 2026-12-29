---
title: "可选组件包：媒体与内容（media）"
description: "Kite 可选媒体组件包 ui/media：Avatar、AvatarEditor、Attachment、Carousel、ImagePreview、Bubble、Message、MessageScroller、Comment。"
---

`ui/media` 提供按需引入的头像、附件、轮播、图片预览与对话内容组件；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/media/doc.go](https://github.com/amuluze/kite/blob/main/ui/media/doc.go)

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
