---
title: "InputGroup"
description: "高级输入（inputs）可选组件 InputGroup。"
---

`InputGroup` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/input_group.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_group.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputGroup
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputGroup` | `func InputGroup(opts InputGroupOptions, control func() *ui.Node, addons ...func()) *ui.Node` | InputGroup frames an input control with optional prefix/suffix text and trailing addon controls (typically buttons). control builds the main input inside the group builder so it participates in normal focus and editing. Clicking the prefix or suffix text returns focus to the control without disturbing its value or caret. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form](/components/form/)
- [InputNumber](/components/input-number/)
- [InputOTP](/components/input-otp/)
- [InputTag](/components/input-tag/)
- [Autocomplete](/components/autocomplete/)
- [Mentions](/components/mentions/)
- [MultiSelect](/components/multi-select/)
- [SelectGroups](/components/select-groups/)
- [SingleSelect](/components/single-select/)
- [Rate](/components/rate/)
- [Toggle](/components/toggle/)
- [ToggleGroup / ToggleGroupMulti](/components/toggle-group/)
- [SegmentedControl](/components/segmented-control/)
- [SplitButton](/components/split-button/)
- [SliderMarks](/components/slider-marks/)
- [Transfer](/components/transfer/)
- [Upload](/components/upload/)
- [Questionnaire](/components/questionnaire/)
