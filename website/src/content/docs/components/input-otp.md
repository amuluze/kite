---
title: "InputOTP 验证码输入"
description: "高级输入（inputs）可选组件 InputOTP 验证码输入。"
---

`InputOTP` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/input_otp.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/input_otp.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

value := ui.NewSignal("")

ui.Column().Children(func() {
	inputs.InputOTP(value, inputs.InputOTPOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputOTP` | `func InputOTP(value *ui.Signal[string], opts InputOTPOptions) *ui.Node` | InputOTP returns a fixed-length one-time-code input bound to value. Each cell holds one filtered character; typing or pasting multiple characters distributes them across the following cells, and focus advances as cells are filled. Backspace on an empty cell clears and returns to the previous cell, while arrow keys and Home/End move between cells. External writes to value synchronize cells without moving focus. |

### `InputOTPOptions`

InputOTPOptions configures an InputOTP.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Length` | `int` | Length is the number of single-character cells. Values &lt;= 0 default to 6. |
| `Mode` | `OTPMode` | Mode selects numeric-only or alphanumeric filtering. The zero value is OTPNumeric. |
| `Disabled` | `bool` | Disabled disables every cell. |
| `Label` | `string` | Label is the accessible name for the code group and cell labels. |
| `OnComplete` | `func(string)` | OnComplete runs when user input fills the final cell. |

### `OTPMode`

OTPMode selects the characters accepted by an InputOTP cell.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `OTPMode` | `type OTPMode int` | OTPMode selects the characters accepted by an InputOTP cell. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputGroup 输入框组](/components/input-group/)
- [InputNumber 数字输入框](/components/input-number/)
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
