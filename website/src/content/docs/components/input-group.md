---
title: "InputGroup 输入框组"
description: "高级输入（inputs）可选组件 InputGroup 输入框组。"
---

`InputGroup` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/input_group.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/input_group.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

ui.Column().Children(func() {
	inputs.InputGroup(inputs.InputGroupOptions{}, func() *ui.Node { return ui.Text("") })
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputGroup` | `func InputGroup(opts InputGroupOptions, control func() *ui.Node, addons ...func()) *ui.Node` | InputGroup frames an input control with optional prefix/suffix text and trailing addon controls (typically buttons). control builds the main input inside the group builder so it participates in normal focus and editing. Clicking the prefix or suffix text returns focus to the control without disturbing its value or caret. |

### `InputGroupOptions`

InputGroupOptions configures an InputGroup.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Prefix` | `string` | Prefix is optional muted text rendered before the control. |
| `Suffix` | `string` | Suffix is optional muted text rendered after the control and addons. |
| `Disabled` | `bool` | Disabled disables the group and its descendants. |
| `Label` | `string` | Label is the accessible name for the input group container. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputNumber 数字输入框](/components/input-number/)
- [InputOTP 验证码输入](/components/input-otp/)
- [InputTag 标签输入](/components/input-tag/)
- [Autocomplete 自动补全](/components/autocomplete/)
- [Mentions 提及](/components/mentions/)
- [MultiSelect 多选](/components/multi-select/)
- [SelectGroups 分组选择](/components/select-groups/)
- [SingleSelect 单选](/components/single-select/)
- [Rate 评分](/components/rate/)
- [Toggle 切换按钮](/components/toggle/)
- [ToggleGroup / ToggleGroupMulti 切换按钮组](/components/toggle-group/)
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
