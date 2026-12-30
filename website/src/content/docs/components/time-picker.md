---
title: "TimePicker 时间选择器"
description: "日历与时间（calendar）可选组件 TimePicker 时间选择器。"
---

`TimePicker` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/calendar/time_picker.go）](https://github.com/amuluze/kite/blob/main/ui/calendar/time_picker.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
)

value := ui.NewSignal("")

ui.Column().Children(func() {
	calendar.TimePicker(value)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `TimePicker` | `func TimePicker(value *ui.Signal[string], opts ...TimePickerOptions) *ui.Node` | TimePicker edits an HH:MM time bound to a string signal using hour and minute fields, stepper buttons, and keyboard stepping. External valid values update the fields; invalid values keep the inline error and are not overwritten until the user edits a field. Empty values are allowed unless Required is set. this opt-in component style and API surface may change. |

### `TimePickerOptions`

TimePickerOptions configures TimePicker. this option type belongs to the opt-in calendar package and may change.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `string` | Min and Max are optional inclusive HH:MM bounds. Malformed bounds or Min after Max panic at construction. |
| `Max` | `string` | — |
| `Required` | `bool` | Required marks the empty value as invalid. |
| `MinuteStep` | `int` | MinuteStep is the amount added or subtracted by minute steppers and arrow keys (default 1; must be between 1 and 59). |
| `Disabled` | `bool` | Disabled disables the whole time picker. |
| `InvalidMessage` | `string` | InvalidMessage is the inline error message for invalid input (default "Invalid time (HH:MM)"). |
| `Label` | `string` | Label is the accessibility label of the time picker group (default "Time"). |
| `KeyPrefix` | `string` | KeyPrefix prefixes test/automation keys (default "time-picker"). |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [Calendar / CalendarString 日历](/components/calendar/)
- [DatePicker 日期选择器](/components/date-picker/)
