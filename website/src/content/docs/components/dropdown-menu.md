---
title: "DropdownMenu 下拉菜单"
description: "浮层（overlay）可选组件 DropdownMenu 下拉菜单。"
---

`DropdownMenu` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/overlay/dropdown_menu.go）](https://github.com/amuluze/kite/blob/main/ui/overlay/dropdown_menu.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	overlay.DropdownMenu(ui.Text(""), open, overlay.DropdownMenuOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `DropdownMenu` | `func DropdownMenu(trigger *ui.Node, open *ui.Signal[bool], opts DropdownMenuOptions) *ui.Node` | DropdownMenu anchors a menu panel to trigger and returns trigger. If trigger is nil, an inert zero-size anchor node is created and returned for placement; if open is nil, an internal signal is created and trigger clicks toggle the menu. With a caller-supplied open signal, trigger activation is left to the caller unless ToggleOnClick is set. |

### `DropdownMenuOptions`

DropdownMenuOptions configures a DropdownMenu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]DropdownMenuItem` | Items are the selectable rows and separators rendered in order. |
| `Content` | `func()` | Content optionally declares custom menu content rendered below Items. The callback runs once per opened menu instance. |
| `Placement` | `ui.PopoverPlacement` | Placement selects the preferred side of the anchor (default PopoverBottom). |
| `Width` | `float64` | Width is the panel width in points (&lt;= 0 defaults to 220). |
| `Offset` | `float64` | Offset is the gap between anchor and panel in points (0 defaults to 6). |
| `ToggleOnClick` | `bool` | ToggleOnClick makes trigger clicks toggle the menu when a caller-supplied open signal is used. When open is nil the trigger is always a toggle trigger. |
| `Disabled` | `bool` | Disabled disables the trigger and prevents the menu from opening. |
| `DisableOutsideClose` | `bool` | DisableOutsideClose keeps the menu open on presses outside panel/anchor. |
| `DisableEscapeClose` | `bool` | DisableEscapeClose keeps the menu open on Escape. |
| `OnClose` | `func(ui.PopoverCloseReason)` | OnClose receives every popover close reason after the open signal updates. |

### `DropdownMenuItem`

DropdownMenuItem declares one entry in a DropdownMenu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the visible item text. |
| `Key` | `string` | Key optionally assigns a stable lookup key; when empty the menu assigns "ui-dropdown-item-&lt;index&gt;". |
| `Disabled` | `bool` | Disabled marks the row non-interactive and skips it during keyboard navigation. |
| `Separator` | `bool` | Separator renders a horizontal divider instead of a selectable item. |
| `OnSelect` | `func()` | OnSelect runs after the menu closes when the item is activated by click, keyboard, or accessibility action. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog 警告对话框](/components/alert-dialog/)
- [Popconfirm 气泡确认框](/components/popconfirm/)
- [HoverCard 悬停卡片](/components/hover-card/)
- [Tour 引导](/components/tour/)
