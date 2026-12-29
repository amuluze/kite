---
title: "SplitButton"
description: "高级输入（inputs）可选组件 SplitButton。"
---

`SplitButton` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/split_button.go](https://github.com/amuluze/kite/blob/main/ui/inputs/split_button.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SplitButton
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SplitButton` | `func SplitButton(label string, onAction func(), actions []SplitButtonAction, opts SplitButtonOptions) *ui.Node` | SplitButton returns a primary action button joined to a dropdown trigger. The menu is rendered with the public Popover contract; activating an enabled item closes the menu and runs its callback. The trigger opens the menu on click, Enter/Space or Down arrow, and Escape/outside presses close it. |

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
- [ToggleGroup / ToggleGroupMulti](/components/toggle-group/)
- [SegmentedControl](/components/segmented-control/)
- [SliderMarks](/components/slider-marks/)
- [Transfer](/components/transfer/)
- [Upload](/components/upload/)
- [Questionnaire](/components/questionnaire/)
