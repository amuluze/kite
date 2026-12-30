---
title: "ToggleGroup 切换按钮组"
description: "高级输入（inputs）可选组件 ToggleGroup 切换按钮组。"
---

`ToggleGroup` / `ToggleGroupMulti` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/toggle_group.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/toggle_group.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

### `ToggleGroup`

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

selected := ui.NewSignal("")

ui.Column().Children(func() {
	inputs.ToggleGroup([]string{}, selected, inputs.ToggleGroupOptions{})
})
```

### `ToggleGroupMulti`

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

selected := ui.NewSignalFunc([]string{}, nil)

ui.Column().Children(func() {
	inputs.ToggleGroupMulti([]string{}, selected, inputs.ToggleGroupOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ToggleGroup` | `func ToggleGroup(options []string, selected *ui.Signal[string], opts ToggleGroupOptions) *ui.Node` | ToggleGroup returns a single-select toggle button group bound to selected. Clicking an item selects it; arrows move selection and focus with wrapping, Home/End select the first/last item, and Enter/Space activate the focused item. The group exposes AXRadioGroup/AXRadioButton roles. |
| `ToggleGroupMulti` | `func ToggleGroupMulti(options []string, selected *ui.Signal[[]string], opts ToggleGroupOptions) *ui.Node` | ToggleGroupMulti returns a multi-select toggle button group bound to selected. Activating an item adds or removes it while preserving the order of options; arrow keys and Home/End move focus between items, and Enter/Space toggle the focused item. The group exposes AXGroup and each item exposes AXCheckBox with value "1" or "0". |

### `ToggleGroupOptions`

ToggleGroupOptions configures a single- or multi-select ToggleGroup.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Disabled` | `bool` | Disabled disables all items in the group. |
| `AllowEmpty` | `bool` | AllowEmpty lets a single-select group clear its selection by activating or clicking the already-selected item. |
| `Label` | `string` | Label is the accessible name for the group. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputGroup 输入框组](/components/input-group/)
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
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
