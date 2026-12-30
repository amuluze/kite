---
title: "Rate 评分"
description: "高级输入（inputs）可选组件 Rate 评分。"
---

`Rate` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/rate.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/rate.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

value := ui.NewSignal(0)

ui.Column().Children(func() {
	inputs.Rate(value, inputs.RateOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Rate` | `func Rate[V ~int \| ~float64](value *ui.Signal[V], opts RateOptions) *ui.Node` | Rate returns a star rating bound to an int or float64 signal. Clicking, dragging and arrow keys change the rating clamped to [0, Max]; Home and End jump to the minimum and maximum. ReadOnly and Disabled prevent changes. |

### `RateOptions`

RateOptions configures a Rate control.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Max` | `int` | Max is the number of stars. Values &lt;= 0 default to 5. |
| `ReadOnly` | `bool` | ReadOnly keeps the rating visible and focusable but blocks value changes. |
| `Disabled` | `bool` | Disabled disables pointer and keyboard interaction and removes focus. |
| `StarSize` | `float64` | StarSize is the star font size and cell width in points. Values &lt;= 0 use a size derived from the theme body and SpaceXS metrics. |
| `Label` | `string` | Label is the accessible name for the rating slider. |
| `OnChange` | `func(int)` | OnChange runs after a user action changes the rating. |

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
- [Toggle 切换按钮](/components/toggle/)
- [ToggleGroup / ToggleGroupMulti 切换按钮组](/components/toggle-group/)
- [SegmentedControl 分段控制器](/components/segmented-control/)
- [SplitButton 分离按钮](/components/split-button/)
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
