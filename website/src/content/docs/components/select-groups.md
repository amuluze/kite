---
title: "SelectGroups"
description: "高级输入（inputs）可选组件 SelectGroups。"
---

`SelectGroups` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/select_components.go](https://github.com/amuluze/kite/blob/main/ui/inputs/select_components.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.SelectGroups
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SelectGroups` | `func SelectGroups(groups []SelectGroup, selected *ui.Signal[string], opts SelectGroupsOptions) *ui.Node` | SelectGroups renders a grouped dropdown bound to selected. The trigger opens a Popover panel listing group headings and selectable rows; Up/Down/Home/End move the active row and Enter chooses it while the trigger keeps focus. |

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
