---
title: "Form 表单"
description: "高级输入（inputs）可选组件 Form 表单。"
---

`Form` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/form.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/form.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

ui.Column().Children(func() {
	inputs.Form(inputs.FormOptions{}, func() {})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Form` | `func Form(opts FormOptions, children func()) *ui.Node` | Form returns a vertical form container using Column and FormField spacing, optional padding, an optional submit button and submit semantics. |

### `FormOptions`

FormOptions configures a Form container.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Gap` | `float64` | Gap is the vertical spacing between form items. Values &lt;= 0 fall back to the active theme's SpaceMD metric at build time. |
| `Padding` | `float64` | Padding adds inner padding around the form. Values &lt;= 0 add no padding. |
| `SubmitLabel` | `string` | SubmitLabel, when non-empty, renders a primary submit button at the end of the form. |
| `OnSubmit` | `func()` | OnSubmit runs when the submit button is pressed or when a submit key chord is handled. It is optional. |
| `SubmitOnEnter` | `bool` | SubmitOnEnter makes a plain Enter key submit the form. Cmd/Ctrl+Enter always submits when OnSubmit is set. Leave this false when the form may contain multi-line text areas so Enter keeps inserting newlines. |
| `Disabled` | `bool` | Disabled disables the form container and all of its descendants. |
| `Label` | `string` | Label is the accessible name announced for the form group. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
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
- [ToggleGroup / ToggleGroupMulti 切换按钮组](/components/toggle-group/)
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
