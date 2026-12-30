---
title: "HoverCard 悬停卡片"
description: "浮层（overlay）可选组件 HoverCard 悬停卡片。"
---

`HoverCard` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/overlay/hover_card.go）](https://github.com/amuluze/kite/blob/main/ui/overlay/hover_card.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	overlay.HoverCard(ui.Text(""), open, overlay.HoverCardOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `HoverCard` | `func HoverCard(trigger *ui.Node, open *ui.Signal[bool], opts HoverCardOptions) *ui.Node` | HoverCard opens an anchored card while the pointer hovers the trigger or the card itself, and returns trigger. If open is nil, an internal signal is used; a caller-supplied open signal is still kept in sync with hover and close events. |

### `HoverCardOptions`

HoverCardOptions configures a hover-triggered anchored card.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Content` | `func()` | Content declares the card body. It runs once per opened card instance. |
| `Placement` | `ui.PopoverPlacement` | Placement selects the preferred side of the anchor (default PopoverBottom). |
| `Width` | `float64` | Width is the card width in points (&lt;= 0 defaults to 260). |
| `Height` | `float64` | Height optionally fixes the card height; &lt;= 0 sizes to natural content. |
| `Offset` | `float64` | Offset is the gap between anchor and card in points (0 defaults to 6). |
| `Disabled` | `bool` | Disabled disables the trigger and prevents the card from opening. |
| `DisableOutsideClose` | `bool` | DisableOutsideClose keeps the card open on presses outside panel/anchor. |
| `DisableEscapeClose` | `bool` | DisableEscapeClose keeps the card open on Escape. |
| `OnClose` | `func(ui.PopoverCloseReason)` | OnClose receives every popover close reason after the open signal updates. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog 警告对话框](/components/alert-dialog/)
- [DropdownMenu 下拉菜单](/components/dropdown-menu/)
- [Popconfirm 气泡确认框](/components/popconfirm/)
- [Tour 引导](/components/tour/)
