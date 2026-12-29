---
title: Drawer 底部抽屉
description: 底部边缘模态抽屉 Drawer：复用核心 Sheet/Dialog 的遮罩、Escape、焦点圈定、关闭按钮与 owner 清理契约。
---

`(*Node).Drawer(open, opts, content)` 是 `Sheet` 的底部边缘变体，强制使用 `SheetBottom` 定位，适合底部操作面板与详情抽屉。`Drawer`、`SheetOptions`、`SheetPlacement` 已纳入 G8 稳定 API 基线。

源码：[ui/sheet.go](https://github.com/amuluze/kite/blob/main/ui/sheet.go)

## 示例

```go
open := ui.NewSignal(false)
host := ui.Button("打开抽屉")
host.Drawer(open, ui.SheetOptions{
	Title:         "操作面板",
	Height:        220,
	CloseOnScrim:  true,
	DisableEscape: false,
}, func() {
	ui.Text("Drawer content").Foreground(ui.ThemeText)
})
```

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Drawer | `func (n *Node) Drawer(open *Signal[bool], opts SheetOptions, content func()) *Node` | 底部抽屉；忽略传入的 `Placement` 并固定为 `SheetBottom`，`Height` 默认 320。 |
| SheetOptions | `type SheetOptions struct` | 与 `Sheet` 共用配置：标题、宽高、`DisableEscape`、`CloseOnScrim`、`HideCloseButton` 与 `OnClose func(DialogCloseReason)`。 |

## 相关组件

- [Sheet 边缘面板](/components/sheet/)
- [Dialog 模态对话框](/components/dialog/)
