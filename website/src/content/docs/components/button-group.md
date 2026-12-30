---
title: "ButtonGroup 按钮组"
description: "展示与排版（display）可选组件 ButtonGroup 按钮组。"
---

`ButtonGroup` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/display/buttongroup.go）](https://github.com/amuluze/kite/blob/main/ui/display/buttongroup.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
)

ui.Column().Children(func() {
	display.ButtonGroup(func() {})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ButtonGroup` | `func ButtonGroup(content func(), opts ...ButtonGroupOptions) *ui.Node` | ButtonGroup renders a horizontal or vertical group container for related buttons. |

### `ButtonGroupOptions`

ButtonGroupOptions configures ButtonGroup.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Vertical` | `bool` | Vertical stacks buttons in a column instead of a row. |
| `Label` | `string` | Label is the group accessible label; empty uses "Button group". |
| `Disabled` | `bool` | Disabled disables every button in the group. |
| `Key` | `string` | Key sets the node key on the group container. |

## 相关组件

- [展示与排版（display）概览](/components/display/)
- [Label 标签](/components/label/)
- [Card 卡片](/components/card/)
- [Badge 徽章](/components/badge/)
- [Tag 标签](/components/tag/)
- [Kbd 键帽](/components/kbd/)
- [Item 列表项](/components/item/)
- [AspectRatio 宽高比](/components/aspect-ratio/)
- [LabeledDivider 带文字分隔线](/components/labeled-divider/)
- [Marker 标记](/components/marker/)
- [Typography 排版](/components/typography/)
- [ExpandableText 可展开文本](/components/expandable-text/)
- [ColorSwatch 颜色色块](/components/color-swatch/)
- [Descriptions 描述列表](/components/descriptions/)
- [Statistic 统计数值](/components/statistic/)
- [MetricCard 指标卡](/components/metric-card/)
- [IconHover 图标悬停](/components/icon-hover/)
