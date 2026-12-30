---
title: "SplitButton 分离按钮"
description: "高级输入（inputs）可选组件 SplitButton 分离按钮。"
---

`SplitButton` 来自可选组件包 `github.com/amuluze/kite/ui/inputs`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/inputs/split_button.go）](https://github.com/amuluze/kite/blob/main/ui/inputs/split_button.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [高级输入（inputs）概览](/components/inputs/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/inputs"
)

ui.Column().Children(func() {
	inputs.SplitButton("", func() {}, []inputs.SplitButtonAction{}, inputs.SplitButtonOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `SplitButton` | `func SplitButton(label string, onAction func(), actions []SplitButtonAction, opts SplitButtonOptions) *ui.Node` | SplitButton returns a primary action button joined to a dropdown trigger. The menu is rendered with the public Popover contract; activating an enabled item closes the menu and runs its callback. The trigger opens the menu on click, Enter/Space or Down arrow, and Escape/outside presses close it. |

### `SplitButtonAction`

SplitButtonAction describes one dropdown item in a SplitButton menu.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` | Label is the menu item text. |
| `Disabled` | `bool` | Disabled disables this menu item. |
| `Separator` | `bool` | Separator renders a divider instead of a clickable item. |
| `OnClick` | `func()` | OnClick runs when the item is activated. |

### `SplitButtonOptions`

SplitButtonOptions configures a SplitButton.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Disabled` | `bool` | Disabled disables the main action and the menu trigger. |
| `MenuLabel` | `string` | MenuLabel is the accessible name of the dropdown trigger. Empty defaults to "More actions". |
| `MenuWidth` | `float64` | MenuWidth is the popover panel width. Values &lt;= 0 derive a width from the theme body font metric. |
| `Placement` | `ui.PopoverPlacement` | Placement selects the preferred popover side (default PopoverBottom). |
| `Open` | `*ui.Signal[bool]` | Open is an optional externally owned open signal for the popover. |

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
- [SliderMarks 滑块刻度](/components/slider-marks/)
- [Transfer 穿梭框](/components/transfer/)
- [Upload 文件上传](/components/upload/)
- [Questionnaire 问卷](/components/questionnaire/)
