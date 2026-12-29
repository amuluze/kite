---
title: "可选组件包：日历与时间（calendar）"
description: "Kite 可选日历组件包 ui/calendar：Calendar、DatePicker、TimePicker，支持键盘导航、范围与校验。"
---

`ui/calendar` 提供按需引入的月历与日期/时间选择组件，使用纯 Go 时间计算与公开 `ui` API；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/calendar/doc.go](https://github.com/amuluze/kite/blob/main/ui/calendar/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/calendar"
)

date := ui.NewSignal("2026-01-15")
calendar.CalendarString(date, calendar.CalendarOptions{
	InitialMonth: "2026-01", Label: "选择日期",
})
ui.Textf("已选日期: %s", date).FontSize(12)
```

## 使用边界

- 月历与选择弹层由纯 Go 日期计算和 `ui` 绘制完成，**不是**原生 `NSDatePicker` 桥接；需要原生面板语义的日期输入不在当前原生桥范围内。
- 核心 `ui` 包另有单行 `YYYY-MM-DD` 文本输入 `DateInput`（无月历弹层）；`CalendarString` 直接绑定字符串信号，`Calendar` 使用对应日期值契约（详见 API 参考）。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Calendar | `Calendar`、`CalendarOptions`、`CalendarString` | 月历网格、日期选择与键盘导航 |
| DatePicker | `DatePicker`、`DatePickerOptions` | 组合 `DateInput` 与 Calendar 的日期选择 |
| TimePicker | `TimePicker`、`TimePickerOptions` | `HH:MM` 时间输入、步进、范围与校验 |

## 相关组件

- [Calendar（组件条目）](/components/calendar/) · [DatePicker](/components/date-picker/) · [TimePicker](/components/time-picker/)
- 核心日期输入：[DateInput](/components/date-input/)
