---
title: "Calendar"
description: "日历与时间（calendar）可选组件 Calendar。"
---

`Calendar` / `CalendarString` 来自可选组件包 `github.com/amuluze/kite/ui/calendar`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/calendar/calendar.go](https://github.com/amuluze/kite/blob/main/ui/calendar/calendar.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [日历与时间（calendar）概览](/components/package-calendar/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/calendar"

_ = calendar.Calendar
_ = calendar.CalendarString
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Calendar` | `func Calendar(value *ui.Signal[time.Time], opts ...CalendarOptions) *ui.Node` | Calendar renders a month grid bound to a time.Time signal. this opt-in component style and API surface may change. |
| `CalendarString` | `func CalendarString(value *ui.Signal[string], opts ...CalendarOptions) *ui.Node` | CalendarString renders a month grid bound to a YYYY-MM-DD string signal. Empty or invalid values are treated as no selected date. Selecting a day writes its zero-padded YYYY-MM-DD value to value. this opt-in component style and API surface may change. |

## 相关组件

- [日历与时间（calendar）概览](/components/package-calendar/)
- [DatePicker](/components/date-picker/)
- [TimePicker](/components/time-picker/)
