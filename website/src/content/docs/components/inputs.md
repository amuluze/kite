---
title: "可选组件包：高级输入与选择（inputs）"
description: "Kite 可选表单输入组件包 ui/inputs：Form、InputGroup、InputNumber、InputOTP、InputTag、Rate、Toggle、ToggleGroup、SegmentedControl、SplitButton、SliderMarks、SingleSelect、MultiSelect、SelectGroups、Autocomplete、Mentions、Transfer、Upload、Questionnaire。"
---

`ui/inputs` 提供按需引入的高级表单、选择与上传组件，全部基于公开 `ui` API 和主题 token；本包导出符号已纳入 G8 稳定面（经可重放测试与 gallery 验证）。

源码：[ui/inputs/doc.go](https://github.com/amuluze/kite/blob/main/ui/inputs/doc.go)

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Form | `Form`、`FormOptions` | 表单容器、提交按钮与提交键语义 |
| InputGroup | `InputGroup`、`InputGroupOptions` | 输入框前后缀/附加控件组合 |
| InputNumber | `InputNumber`、`InputNumberOptions` | 数值输入、步进、范围夹取与非法值回退 |
| InputOTP | `InputOTP`、`InputOTPOptions`、`OTPMode` | 定长逐位验证码，支持数字/字母与粘贴分发 |
| InputTag | `InputTag`、`InputTagOptions` | 标签输入，绑定 `[]string` 信号 |
| Rate | `Rate`、`RateOptions` | 星级评分，支持整数/浮点信号与只读/禁用 |
| Toggle / ToggleGroup | `Toggle`、`ToggleOptions`、`ToggleGroup`、`ToggleGroupMulti`、`ToggleGroupOptions` | 布尔切换按钮与单选/多选切换组 |
| SegmentedControl | `SegmentedControl`、`SegmentedControlOptions` | 分段选择控件，支持方向键/Home/End |
| SplitButton | `SplitButton`、`SplitButtonAction`、`SplitButtonOptions` | 主操作+下拉菜单按钮 |
| SliderMarks | `SliderMarks`、`SliderMark`、`SliderMarksOptions` | 带刻度与标签的滑块 |
| SingleSelect / MultiSelect | `SingleSelect`、`SingleSelectOptions`、`MultiSelect`、`MultiSelectOptions` | 单选/多选列表控件 |
| SelectGroups | `SelectGroups`、`SelectGroup`、`SelectGroupsOptions` | 分组选项弹层选择器 |
| Autocomplete | `Autocomplete`、`AutocompleteOptions` | 带过滤建议的自动补全输入 |
| Mentions | `Mentions`、`MentionsOptions` | `@` 提及输入与用户建议 |
| Transfer | `Transfer`、`TransferOptions` | 双栏穿梭选择 |
| Upload | `Upload`、`UploadOptions` | 文件拖放区域与浏览回调 |
| Questionnaire | `Questionnaire`、`QuestionnaireQuestion`、`QuestionnaireOptions` | 问卷表单与必答提交控制 |
