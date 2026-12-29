---
title: "InputTag"
description: "高级输入（inputs）可选组件 InputTag。"
---

`InputTag` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/input_tag.go](https://github.com/amuluze/kite/blob/main/ui/inputs/input_tag.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.InputTag
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputTag` | `func InputTag(value *ui.Signal[[]string], opts InputTagOptions) *ui.Node` | InputTag returns a tag editor bound to value. Pressing Enter in the draft field adds the trimmed text when it is valid; each chip has a remove button. Blank input is cleared without adding a tag and invalid additions leave the bound value unchanged. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form](/components/form/)
- [InputGroup](/components/input-group/)
- [InputNumber](/components/input-number/)
- [InputOTP](/components/input-otp/)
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
