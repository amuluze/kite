---
title: "Calendar 日历"
description: "日历与时间（calendar）可选组件 Calendar 日历。"
---

`Calendar` / `CalendarString` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/calendar/calendar.go）](https://github.com/amuluze/kite/blob/main/ui/calendar/calendar.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

### `Calendar`

```go
import (
	"time"
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
)

value := ui.NewSignal(time.Time{})

ui.Column().Children(func() {
	calendar.Calendar(value)
})
```

### `CalendarString`

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
)

value := ui.NewSignal("")

ui.Column().Children(func() {
	calendar.CalendarString(value)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Calendar` | `func Calendar(value *ui.Signal[time.Time], opts ...CalendarOptions) *ui.Node` | Calendar renders a month grid bound to a time.Time signal. this opt-in component style and API surface may change. |
| `CalendarString` | `func CalendarString(value *ui.Signal[string], opts ...CalendarOptions) *ui.Node` | CalendarString renders a month grid bound to a YYYY-MM-DD string signal. Empty or invalid values are treated as no selected date. Selecting a day writes its zero-padded YYYY-MM-DD value to value. this opt-in component style and API surface may change. |

### `CalendarOptions`

CalendarOptions configures Calendar and CalendarString. this option type belongs to the opt-in calendar package and may change.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `string` | Min and Max are optional inclusive YYYY-MM-DD bounds. Malformed bounds or Min after Max panic at construction. |
| `Max` | `string` | — |
| `InitialMonth` | `string` | InitialMonth is an optional YYYY-MM month ("2006-01") shown when the bound value is empty, invalid, or outside Min/Max. Malformed values panic. |
| `FirstWeekday` | `time.Weekday` | FirstWeekday selects the first column of the grid (default Sunday). |
| `Disabled` | `bool` | Disabled disables the entire calendar. |
| `Label` | `string` | Label is the accessibility label of the calendar grid (default "Calendar"). |
| `KeyPrefix` | `string` | KeyPrefix prefixes test/automation keys (default "calendar"). |
| `OnSelect` | `func(date string)` | OnSelect runs after a date is chosen by pointer, keyboard, or AX press. |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [DatePicker 日期选择器](/components/date-picker/)
- [TimePicker 时间选择器](/components/time-picker/)
