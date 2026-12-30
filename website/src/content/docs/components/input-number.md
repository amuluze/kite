---
title: "InputNumber 数字输入框"
description: "高级输入（inputs）可选组件 InputNumber 数字输入框。"
---

`InputNumber` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/input_number.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/input_number.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

value := ui.NewSignal(0.0)

ui.Column().Children(func() {
	inputs.InputNumber(value, inputs.InputNumberOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputNumber` | `func InputNumber(value *ui.Signal[float64], opts InputNumberOptions) *ui.Node` | InputNumber returns a numeric input bound to value with validation, stepper buttons and Up/Down key handling. Valid edits are written to value after clamping to [Min, Max]; invalid text leaves value untouched, marks the field with the error border, reports OnInvalid, and reverts on Enter or Escape. |

### `InputNumberOptions`

InputNumberOptions configures an InputNumber.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `float64` | Min and Max bound user edits when Max &gt; Min; edits outside the range are clamped. When Max &lt;= Min no bounds are applied. |
| `Max` | `float64` | — |
| `Step` | `float64` | Step is the amount added or subtracted by the stepper buttons and the Up/Down keys. Values &lt;= 0 or non-finite use 1. |
| `Placeholder` | `string` | Placeholder is the hint drawn while the field is empty. |
| `Disabled` | `bool` | Disabled disables the field and its stepper buttons. |
| `Label` | `string` | Label is the accessible name for the numeric field. |
| `OnInvalid` | `func(value string)` | OnInvalid runs when the typed text cannot be parsed as a finite number. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputGroup 输入框组](/components/input-group/)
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
