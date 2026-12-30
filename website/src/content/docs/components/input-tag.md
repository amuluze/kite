---
title: "InputTag 标签输入"
description: "高级输入（inputs）可选组件 InputTag 标签输入。"
---

`InputTag` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/input_tag.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/input_tag.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

value := ui.NewSignalFunc([]string{}, nil)

ui.Column().Children(func() {
	inputs.InputTag(value, inputs.InputTagOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `InputTag` | `func InputTag(value *ui.Signal[[]string], opts InputTagOptions) *ui.Node` | InputTag returns a tag editor bound to value. Pressing Enter in the draft field adds the trimmed text when it is valid; each chip has a remove button. Blank input is cleared without adding a tag and invalid additions leave the bound value unchanged. |

### `InputTagOptions`

InputTagOptions configures an InputTag.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Placeholder` | `string` | Placeholder is the hint drawn while the draft field is empty. |
| `Disabled` | `bool` | Disabled disables the draft field and chip removal buttons. |
| `AllowDuplicates` | `bool` | AllowDuplicates allows adding the same tag more than once. |
| `MaxTags` | `int` | MaxTags limits the number of tags when &gt; 0. |
| `Label` | `string` | Label is the accessible name for the tag group and draft input. |
| `OnInvalid` | `func(tag string)` | OnInvalid runs when a submitted tag is blank, a duplicate (when duplicates are disabled), or rejected by MaxTags. |

## 相关组件

- [高级输入（inputs）概览](/components/inputs/)
- [Form 表单](/components/form/)
- [InputGroup 输入框组](/components/input-group/)
- [InputNumber 数字输入框](/components/input-number/)
- [InputOTP 验证码输入](/components/input-otp/)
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
