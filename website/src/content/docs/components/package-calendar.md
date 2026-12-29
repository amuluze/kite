---
title: "可选组件包：日历与时间（calendar）"
description: "Kite 可选日历组件包 ui/calendar：Calendar、DatePicker、TimePicker，支持键盘导航、范围与校验。"
---

`ui/calendar` 提供按需引入的月历与日期/时间选择组件，使用纯 Go 时间计算与公开 `ui` API；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/calendar/doc.go](https://github.com/amuluze/kite/blob/main/ui/calendar/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Calendar | `Calendar`、`CalendarOptions`、`CalendarString` | 月历网格、日期选择与键盘导航 |
| DatePicker | `DatePicker`、`DatePickerOptions` | 组合 `DateInput` 与 Calendar 的日期选择 |
| TimePicker | `TimePicker`、`TimePickerOptions` | `HH:MM` 时间输入、步进、范围与校验 |
