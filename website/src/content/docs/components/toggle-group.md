---
title: "ToggleGroup"
description: "高级输入（inputs）可选组件 ToggleGroup。"
---

`ToggleGroup` / `ToggleGroupMulti` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/toggle_group.go](https://github.com/amuluze/kite/blob/main/ui/inputs/toggle_group.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.ToggleGroup
_ = inputs.ToggleGroupMulti
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ToggleGroup` | `func ToggleGroup(options []string, selected *ui.Signal[string], opts ToggleGroupOptions) *ui.Node` | ToggleGroup returns a single-select toggle button group bound to selected. Clicking an item selects it; arrows move selection and focus with wrapping, Home/End select the first/last item, and Enter/Space activate the focused item. The group exposes AXRadioGroup/AXRadioButton roles. |
| `ToggleGroupMulti` | `func ToggleGroupMulti(options []string, selected *ui.Signal[[]string], opts ToggleGroupOptions) *ui.Node` | ToggleGroupMulti returns a multi-select toggle button group bound to selected. Activating an item adds or removes it while preserving the order of options; arrow keys and Home/End move focus between items, and Enter/Space toggle the focused item. The group exposes AXGroup and each item exposes AXCheckBox with value "1" or "0". |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form](/components/form/)
- [InputGroup](/components/input-group/)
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
- [SegmentedControl](/components/segmented-control/)
- [SplitButton](/components/split-button/)
- [SliderMarks](/components/slider-marks/)
- [Transfer](/components/transfer/)
- [Upload](/components/upload/)
- [Questionnaire](/components/questionnaire/)
