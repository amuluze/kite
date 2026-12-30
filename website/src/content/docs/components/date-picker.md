---
title: "DatePicker 日期选择器"
description: "日历与时间（calendar）可选组件 DatePicker 日期选择器。"
---

`DatePicker` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/calendar/date_picker.go）](https://github.com/amuluze/kite/blob/main/ui/calendar/date_picker.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
)

value := ui.NewSignal("")

ui.Column().Children(func() {
	calendar.DatePicker(value)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `DatePicker` | `func DatePicker(value *ui.Signal[string], opts ...DatePickerOptions) *ui.Node` | DatePicker combines DateInput with a Calendar in a Popover anchored beside the field. Selecting a date in the calendar writes it to value and closes the popover; Escape or an outside press also closes it. Invalid text remains in DateInput with its inline validation error and never creates a calendar selection. this opt-in component style and API surface may change. |

### `DatePickerOptions`

DatePickerOptions configures DatePicker. this option type belongs to the opt-in calendar package and may change.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Placeholder` | `string` | Placeholder, Min, Max, Required and InvalidMessage are forwarded to the inner DateInput. Non-empty Min/Max must be strict YYYY-MM-DD dates and Min must not be after Max. |
| `Min` | `string` | — |
| `Max` | `string` | — |
| `Required` | `bool` | — |
| `InvalidMessage` | `string` | — |
| `InitialMonth` | `string` | InitialMonth is forwarded to the calendar shown in the popover. |
| `Disabled` | `bool` | Disabled disables both the date field and the calendar toggle. |
| `Placement` | `ui.PopoverPlacement` | Placement selects the preferred popover placement. |
| `ToggleLabel` | `string` | ToggleLabel is the accessibility label of the calendar toggle button (default "Open calendar"). |
| `Label` | `string` | Label is the accessibility label of the calendar grid (default "Calendar"). |
| `KeyPrefix` | `string` | KeyPrefix prefixes test/automation keys (default "date-picker"). |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [Calendar / CalendarString 日历](/components/calendar/)
- [TimePicker 时间选择器](/components/time-picker/)
