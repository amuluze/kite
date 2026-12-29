---
title: "Transfer"
description: "高级输入（inputs）可选组件 Transfer。"
---

`Transfer` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/inputs/collection.go](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/inputs"

_ = inputs.Transfer
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Transfer` | `func Transfer(items []string, target *ui.Signal[[]string], opts TransferOptions) *ui.Node` | Transfer renders a two-pane transfer control bound to target. Clicking a source or target row selects it; the move buttons transfer the selected item on click or Enter/Space. Target order follows the order of moves. |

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
- [SplitButton](/components/split-button/)
- [SliderMarks](/components/slider-marks/)
- [Upload](/components/upload/)
- [Questionnaire](/components/questionnaire/)
