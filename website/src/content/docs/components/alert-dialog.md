---
title: "AlertDialog 警告对话框"
description: "浮层（overlay）可选组件 AlertDialog 警告对话框。"
---

`AlertDialog` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/overlay/alert_dialog.go）](https://github.com/amuluze/kite/blob/main/ui/overlay/alert_dialog.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	overlay.AlertDialog(open, overlay.AlertDialogOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `AlertDialog` | `func AlertDialog(open *ui.Signal[bool], opts AlertDialogOptions) *ui.Node` | AlertDialog mounts a modal confirmation or warning dialog bound to open and returns the host node to place in the layout. The host renders no visible content itself; the modal card appears above page content while open is true. |

### `AlertDialogOptions`

AlertDialogOptions configures a modal AlertDialog.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is rendered as the dialog heading when non-empty. |
| `Description` | `string` | Description is rendered as the main body text when non-empty. Long text wraps inside the dialog card. |
| `Body` | `func()` | Body optionally declares custom content rendered below Description. |
| `ConfirmLabel` | `string` | ConfirmLabel is the confirm button label (default "Confirm"). |
| `CancelLabel` | `string` | CancelLabel is the cancel button label (default "Cancel"). |
| `Destructive` | `bool` | Destructive styles the confirm button with the ThemeError token. |
| `HideCancel` | `bool` | HideCancel omits the cancel button. Escape and scrim policies still apply. |
| `Width` | `float64` | Width is the dialog card width in points (&lt;= 0 defaults to 420). |
| `DisableEscape` | `bool` | DisableEscape prevents Escape from closing the dialog. |
| `CloseOnScrim` | `bool` | CloseOnScrim closes the dialog when pressing the dimmed scrim outside the card. The scrim is always modal and swallows background presses. |
| `OnConfirm` | `func()` | OnConfirm runs when the confirm button is activated. The dialog then closes unless the callback already closed it. |
| `OnCancel` | `func()` | OnCancel runs when the cancel button, Escape, or the closing scrim is used. |
| `OnClose` | `func(ui.DialogCloseReason)` | OnClose receives every dialog close reason after the open signal has been updated. Programmatic closes do not invoke OnCancel. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [DropdownMenu 下拉菜单](/components/dropdown-menu/)
- [Popconfirm 气泡确认框](/components/popconfirm/)
- [HoverCard 悬停卡片](/components/hover-card/)
- [Tour 引导](/components/tour/)
