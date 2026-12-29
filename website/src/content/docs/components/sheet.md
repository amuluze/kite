---
title: Sheet 边缘面板
description: 模态窗口边缘面板 Sheet：可选右/左/上/下边缘定位、标题与关闭按钮、遮罩拦截、Escape 策略与关闭后焦点恢复。
---

`(*Node).Sheet(open, opts, content)` 把一块模态边缘面板挂到 `n.owner` 下的窗口级浮层层，复用核心 Dialog 的焦点圈定、Escape/遮罩处理、焦点恢复与 owner 释放语义。`Sheet`、`Drawer`、`SheetOptions`、`SheetPlacement`、`SheetRight`/`SheetLeft`/`SheetTop`/`SheetBottom` 已纳入 G8 稳定 API 基线。

源码：[ui/sheet.go](https://github.com/amuluze/kite/blob/main/ui/sheet.go)

## 示例

```go
open := ui.NewSignal(false)
host := ui.Button("打开详情").Key("sheet-trigger")
host.Sheet(open, ui.SheetOptions{
	Placement:     ui.SheetRight,
	Title:         "仓库详情",
	Width:         320,
	CloseOnScrim:  true,
	OnClose:       func(reason ui.DialogCloseReason) {},
}, func() {
	ui.Text("main · working tree clean").Foreground(ui.ThemeText)
})
```

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| SheetPlacement | `type SheetPlacement uint8` | 边缘定位枚举：`SheetRight`、`SheetLeft`、`SheetTop`、`SheetBottom`（`Sheet` 默认 `SheetRight`，`Drawer` 固定 `SheetBottom`）。 |
| SheetOptions | `type SheetOptions struct { Placement SheetPlacement; Title string; Width float64; Height float64; DisableEscape bool; CloseOnScrim bool; HideCloseButton bool; OnClose func(reason DialogCloseReason) }` | 面板配置；左右边缘使用 `Width`（默认 360），上下边缘使用 `Height`（默认 320）。 |
| Sheet | `func (n *Node) Sheet(open *Signal[bool], opts SheetOptions, content func()) *Node` | 绑定 `open` 的边缘模态面板；`content` 每次打开执行一次，归挂载 owner 所有。 |
| Drawer | `func (n *Node) Drawer(open *Signal[bool], opts SheetOptions, content func()) *Node` | 底部抽屉变体（强制 `SheetBottom`），其余语义与 `Sheet` 一致。 |

## 相关组件

- [Dialog 模态对话框](/components/dialog/)
- [Drawer 底部抽屉](/components/drawer/)
- [Popover 非模态浮层](/components/popover/)
