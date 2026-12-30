---
title: "Questionnaire 问卷"
description: "高级输入（inputs）可选组件 Questionnaire 问卷。"
---

`Questionnaire` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/collection.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/collection.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

ui.Column().Children(func() {
	inputs.Questionnaire([]inputs.QuestionnaireQuestion{}, inputs.QuestionnaireOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Questionnaire` | `func Questionnaire(questions []QuestionnaireQuestion, opts QuestionnaireOptions) *ui.Node` | Questionnaire renders questions with single-choice or multi-choice answers and a submit button. Required unanswered questions keep submit disabled; on submit the collected answers are passed to OnSubmit with copied slices. |

### `QuestionnaireQuestion`

QuestionnaireQuestion declares one question in a Questionnaire.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ID` | `string` | ID is the answer key passed to OnSubmit. |
| `Prompt` | `string` | Prompt is the visible question text. |
| `Options` | `[]string` | Options are the selectable answers. |
| `Multiple` | `bool` | Multiple allows selecting more than one option. |
| `Required` | `bool` | Required requires at least one answer before submission succeeds. |

### `QuestionnaireOptions`

QuestionnaireOptions configures a Questionnaire.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the accessible name of the questionnaire group. |
| `SubmitLabel` | `string` | SubmitLabel is the submit button label (default "Submit"). |
| `Disabled` | `bool` | Disabled disables questions and submission. |
| `Key` | `string` | Key optionally assigns a stable key prefix to questions and submit. |
| `OnSubmit` | `func(map[string][]string)` | OnSubmit receives a map from question ID to selected option labels. |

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
- [ToggleGroup / ToggleGroupMulti 切换按钮组](/components/toggle-group/)
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
