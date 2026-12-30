---
title: "SliderMarks 滑块刻度"
description: "高级输入（inputs）可选组件 SliderMarks 滑块刻度。"
---

`SliderMarks` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/slider_marks.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/slider_marks.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

value := ui.NewSignal(0.0)

ui.Column().Children(func() {
	inputs.SliderMarks(value, 0, 0, []inputs.SliderMark{}, inputs.SliderMarksOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SliderMarks` | `func SliderMarks(value *ui.Signal[float64], min, max float64, marks []SliderMark, opts SliderMarksOptions) *ui.Node` | SliderMarks returns a core Slider bound to value with drawn tick marks at the given values and optional labels below the track. Marks outside [min, max] and non-finite values are ignored. Signal binding, keyboard, pointer and Disabled behavior are inherited from the public Slider control. |

### `SliderMark`

SliderMark describes one tick mark on a SliderMarks track.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `float64` | Value is the mark position in the slider's [min, max] range. |
| `Label` | `string` | Label, when non-empty, is rendered under the track with the other mark labels. |

### `SliderMarksOptions`

SliderMarksOptions configures a SliderMarks control.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Step` | `float64` | Step sets the core Slider step increment. Values &lt;= 0 keep the core continuous range behavior. |
| `Disabled` | `bool` | Disabled disables the slider. |
| `Label` | `string` | Label is the accessible name for the slider. Empty defaults to "Slider with marks". |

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
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
