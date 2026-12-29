---
title: "InputNumber"
description: "高级输入（inputs）可选组件 InputNumber。"
---

`InputNumber` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/input_number.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_number.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputNumber
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputNumber` | `func InputNumber(value *ui.Signal[float64], opts InputNumberOptions) *ui.Node` | InputNumber returns a numeric input bound to value with validation, stepper buttons and Up/Down key handling. Valid edits are written to value after clamping to [Min, Max]; invalid text leaves value untouched, marks the field with the error border, reports OnInvalid, and reverts on Enter or Escape. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form](/components/form/)
- [InputGroup](/components/input-group/)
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
