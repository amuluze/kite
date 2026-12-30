---
title: "Tour 引导"
description: "浮层（overlay）可选组件 Tour 引导。"
---

`Tour` 来自可选组件包 `github.com/amuluze/kite/ui/overlay`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/overlay/tour.go）](https://github.com/amuluze/kite/blob/main/ui/overlay/tour.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [浮层（overlay）概览](/components/overlay/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/overlay"
)

open := ui.NewSignal(false)

ui.Column().Children(func() {
	overlay.Tour(open, overlay.TourOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Tour` | `func Tour(open *ui.Signal[bool], opts TourOptions) *ui.Node` | Tour mounts a modal multi-step guide bound to open and returns the host node to place in the layout. The host renders no visible content itself; the dialog card appears above page content while open is true. |

### `TourOptions`

TourOptions configures a Tour.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Steps` | `[]TourStep` | Steps are the ordered tour steps. An empty slice makes Tour inert. |
| `NextLabel` | `string` | NextLabel is the next button label (default "Next"). |
| `DoneLabel` | `string` | DoneLabel is the final-step confirm label (default "Done"). |
| `BackLabel` | `string` | BackLabel is the back button label (default "Back"). |
| `SkipLabel` | `string` | SkipLabel is the skip button label (default "Skip"). Use HideSkip to omit the skip button. |
| `HideSkip` | `bool` | HideSkip omits the skip button. |
| `StartStep` | `int` | StartStep is the zero-based step shown when the tour opens (clamped to the valid range; &lt; 0 defaults to 0). |
| `Width` | `float64` | Width is the dialog card width in points (&lt;= 0 defaults to 460). |
| `CloseOnScrim` | `bool` | CloseOnScrim closes the tour when pressing the dimmed scrim outside the card. |
| `DisableEscape` | `bool` | DisableEscape prevents Escape from closing the tour. |
| `OnStepChange` | `func(index int)` | OnStepChange runs after the active step index changes (forward or back). |
| `OnDone` | `func()` | OnDone runs when the final step's done button is activated, before closing. |
| `OnSkip` | `func()` | OnSkip runs when the skip button is activated, before closing. |
| `OnClose` | `func(ui.DialogCloseReason)` | OnClose receives every dialog close reason after the open signal updates. |

### `TourStep`

TourStep describes one step of a Tour.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title is the step heading rendered in bold. |
| `Description` | `string` | Description is supporting text rendered below Title. |
| `Content` | `func()` | Content optionally declares custom step content built while the step is active and disposed when leaving it. |

## 相关组件

- [浮层（overlay）概览](/components/overlay/)
- [AlertDialog 警告对话框](/components/alert-dialog/)
- [DropdownMenu 下拉菜单](/components/dropdown-menu/)
- [Popconfirm 气泡确认框](/components/popconfirm/)
- [HoverCard 悬停卡片](/components/hover-card/)
