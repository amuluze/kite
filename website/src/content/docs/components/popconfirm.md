---
title: "Popconfirm 气泡确认框"
description: "浮层（overlay）可选组件 Popconfirm 气泡确认框。"
---

`Popconfirm` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/overlay/popconfirm.go）](https://github.com/amuluze/kite/blob/main/ui/overlay/popconfirm.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	overlay.Popconfirm(ui.Text(""), open, overlay.PopconfirmOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Popconfirm` | `func Popconfirm(trigger *ui.Node, open *ui.Signal[bool], opts PopconfirmOptions) *ui.Node` | Popconfirm anchors a confirmation bubble to trigger and returns trigger. If trigger is nil, an inert zero-size anchor node is created and returned for placement; if open is nil, an internal signal is created and trigger clicks toggle the bubble. With a caller-supplied open signal, trigger activation is left to the caller unless ToggleOnClick is set. |

### `PopconfirmOptions`

PopconfirmOptions configures an anchored Popconfirm bubble.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is the bold prompt text rendered when non-empty. |
| `Description` | `string` | Description is supporting text rendered when non-empty. |
| `ConfirmLabel` | `string` | ConfirmLabel is the confirm button label (default "Confirm"). |
| `CancelLabel` | `string` | CancelLabel is the cancel button label (default "Cancel"). |
| `Destructive` | `bool` | Destructive styles the confirm button with the ThemeError token. |
| `ConfirmDisabled` | `bool` | ConfirmDisabled disables the confirm button while keeping the bubble open. |
| `Placement` | `ui.PopoverPlacement` | Placement selects the preferred side of the anchor (default PopoverBottom). |
| `Width` | `float64` | Width is the bubble width in points (&lt;= 0 defaults to 280). |
| `Offset` | `float64` | Offset is the gap between anchor and bubble in points (0 defaults to 6). |
| `ToggleOnClick` | `bool` | ToggleOnClick makes trigger clicks toggle the bubble when a caller-supplied open signal is used. When open is nil the trigger is always a toggle trigger. |
| `Disabled` | `bool` | Disabled disables the trigger and prevents the bubble from opening. |
| `DisableOutsideClose` | `bool` | DisableOutsideClose keeps the bubble open on presses outside panel/anchor. |
| `DisableEscapeClose` | `bool` | DisableEscapeClose keeps the bubble open on Escape. |
| `OnConfirm` | `func()` | OnConfirm runs when the confirm button is activated. The bubble then closes unless the callback already closed it. |
| `OnCancel` | `func()` | OnCancel runs when the cancel button, Escape, or an outside press closes the bubble. Programmatic external closes do not invoke OnCancel. |
| `OnClose` | `func(ui.PopoverCloseReason)` | OnClose receives every popover close reason after the open signal updates. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog 警告对话框](/components/alert-dialog/)
- [DropdownMenu 下拉菜单](/components/dropdown-menu/)
- [HoverCard 悬停卡片](/components/hover-card/)
- [Tour 引导](/components/tour/)
