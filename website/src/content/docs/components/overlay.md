---
title: "可选组件包：浮层（overlay）"
description: "Kite 可选浮层组件包 ui/overlay：AlertDialog、DropdownMenu、Popconfirm、HoverCard、Tour，基于核心 Dialog/Popover 的聚焦、Escape 与外部关闭契约。"
---

`ui/overlay` 通过核心公开的 `Dialog`/`Popover` 组合浮层交互，不自建第二套 overlay/焦点状态机；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/overlay/doc.go](https://github.com/amuluze/kite/blob/main/ui/overlay/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| AlertDialog | `AlertDialog`、`AlertDialogOptions` | 模态确认/警示对话框，支持确认取消回调与 Escape/遮罩策略 |
| DropdownMenu | `DropdownMenu`、`DropdownMenuItem`、`DropdownMenuOptions` | 锚定触发器的下拉菜单，支持禁用项、分隔符、键盘操作 |
| Popconfirm | `Popconfirm`、`PopconfirmOptions` | 锚定确认气泡，支持确认/取消回调 |
| HoverCard | `HoverCard`、`HoverCardOptions` | 悬停展开的锚定卡片 |
| Tour | `Tour`、`TourStep`、`TourOptions` | 分步引导浮层，支持前进/后退/完成/跳过 |

核心边缘面板能力见 `(*ui.Node).Sheet` 与 `(*ui.Node).Drawer`（`SheetOptions`、`SheetPlacement`、`DialogCloseReason`）。
