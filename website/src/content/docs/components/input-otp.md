---
title: "InputOTP"
description: "高级输入（inputs）可选组件 InputOTP。"
---

`InputOTP` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/input_otp.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_otp.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputOTP
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputOTP` | `func InputOTP(value *ui.Signal[string], opts InputOTPOptions) *ui.Node` | InputOTP returns a fixed-length one-time-code input bound to value. Each cell holds one filtered character; typing or pasting multiple characters distributes them across the following cells, and focus advances as cells are filled. Backspace on an empty cell clears and returns to the previous cell, while arrow keys and Home/End move between cells. External writes to value synchronize cells without moving focus. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form](/components/form/)
- [InputGroup](/components/input-group/)
- [InputNumber](/components/input-number/)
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
