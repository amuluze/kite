---
title: "DatePicker"
description: "日历与时间（calendar）可选组件 DatePicker。"
---

`DatePicker` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/calendar/date_picker.go](https://github.com/amuluze/kite/blob/main/ui/calendar/date_picker.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/calendar"

_ = calendar.DatePicker
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `DatePicker` | `func DatePicker(value *ui.Signal[string], opts ...DatePickerOptions) *ui.Node` | DatePicker combines DateInput with a Calendar in a Popover anchored beside the field. Selecting a date in the calendar writes it to value and closes the popover; Escape or an outside press also closes it. Invalid text remains in DateInput with its inline validation error and never creates a calendar selection. this opt-in component style and API surface may change. |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [Calendar / CalendarString](/components/calendar/)
- [TimePicker](/components/time-picker/)
