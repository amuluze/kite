---
title: "TimePicker"
description: "日历与时间（calendar）可选组件 TimePicker。"
---

`TimePicker` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/calendar/time_picker.go](https://github.com/amuluze/kite/blob/main/ui/calendar/time_picker.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/calendar"

_ = calendar.TimePicker
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `TimePicker` | `func TimePicker(value *ui.Signal[string], opts ...TimePickerOptions) *ui.Node` | TimePicker edits an HH:MM time bound to a string signal using hour and minute fields, stepper buttons, and keyboard stepping. External valid values update the fields; invalid values keep the inline error and are not overwritten until the user edits a field. Empty values are allowed unless Required is set. this opt-in component style and API surface may change. |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [Calendar / CalendarString](/components/calendar/)
- [DatePicker](/components/date-picker/)
