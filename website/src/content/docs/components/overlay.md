---
title: "可选组件包：浮层（overlay）"
description: "Kite 可选浮层组件包 ui/overlay：AlertDialog、DropdownMenu、Popconfirm、HoverCard、Tour，基于核心 Dialog/Popover 的聚焦、Escape 与外部关闭契约。"
---

`ui/overlay` 通过核心公开的 `Dialog`/`Popover` 组合浮层交互，不自建第二套 overlay/焦点状态机；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/overlay/doc.go](https://github.com/amuluze/kite/blob/main/ui/overlay/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)
ui.Button("打开确认框").OnClick(func() { open.Set(true) })
overlay.AlertDialog(open, overlay.AlertDialogOptions{
	Title:        "确认操作",
	Description:  "复用核心 Dialog 的焦点圈定与 Escape 契约。",
	ConfirmLabel: "确认",
})
```

## 使用边界

- 浮层的打开/关闭状态由调用方 `Signal[bool]` 驱动；`AlertDialog` 等复用核心 `Dialog` 的焦点圈定、LIFO Escape 与外部点击规则。
- 核心边缘面板 `(*ui.Node).Sheet` 与 `(*ui.Node).Drawer`（`SheetOptions`、`SheetPlacement`）位于核心 `ui` 包，不在本包；组件页见 [Sheet](/components/sheet/) 与 [Drawer](/components/drawer/)。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| AlertDialog | `AlertDialog`、`AlertDialogOptions` | 模态确认/警示对话框，支持确认取消回调与 Escape/遮罩策略 |
| DropdownMenu | `DropdownMenu`、`DropdownMenuItem`、`DropdownMenuOptions` | 锚定触发器的下拉菜单，支持禁用项、分隔符、键盘操作 |
| Popconfirm | `Popconfirm`、`PopconfirmOptions` | 锚定确认气泡，支持确认/取消回调 |
| HoverCard | `HoverCard`、`HoverCardOptions` | 悬停展开的锚定卡片 |
| Tour | `Tour`、`TourStep`、`TourOptions` | 分步引导浮层，支持前进/后退/完成/跳过 |

## 相关组件

- [AlertDialog](/components/alert-dialog/) · [DropdownMenu](/components/dropdown-menu/) · [Popconfirm](/components/popconfirm/) · [Tour](/components/tour/)
- 核心弹层：[Dialog](/components/dialog/) · [Popover](/components/popover/) · [Sheet](/components/sheet/)
