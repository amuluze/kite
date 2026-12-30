---
title: "MetricCard 指标卡"
description: "展示与排版（display）可选组件 MetricCard 指标卡。"
---

`MetricCard` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/display/card.go）](https://github.com/amuluze/kite/blob/main/ui/display/card.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
)

ui.Column().Children(func() {
	display.MetricCard(display.MetricCardOptions{})
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `MetricCard` | `func MetricCard(opts MetricCardOptions) *ui.Node` | MetricCard renders a card that combines a statistic, optional subtitle, trend and footer. |

### `MetricCardOptions`

MetricCardOptions configures MetricCard.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` | Key sets the node key on the outer card. |
| `Title` | `string` | Title is the metric name. |
| `Value` | `string` | Value is the formatted primary metric value. |
| `Prefix` | `string` | Prefix is an optional unit prefix rendered before Value. |
| `Suffix` | `string` | Suffix is an optional unit suffix rendered after Value. |
| `Subtitle` | `string` | Subtitle is an optional muted explanation below the value. |
| `Trend` | `string` | Trend is an optional formatted change string; empty hides the trend row. |
| `TrendDirection` | `TrendDirection` | TrendDirection selects the trend glyph and semantic color. |
| `Footer` | `string` | Footer is an optional muted footer shown below a divider. |
| `Padding` | `float64` | Padding overrides the card inner padding; &lt;= 0 uses the card default. |
| `Radius` | `float64` | Radius overrides the card corner radius; &lt;= 0 uses the card default. |
| `Disabled` | `bool` | Disabled disables the card subtree and exposes it as disabled in AX. |

### `TrendDirection`

TrendDirection selects the arrow glyph and semantic color of a Statistic trend.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `TrendDirection` | `type TrendDirection uint8` | TrendDirection selects the arrow glyph and semantic color of a Statistic trend. |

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
- [ButtonGroup 按钮组](/components/button-group/)
- [Descriptions 描述列表](/components/descriptions/)
- [Statistic 统计数值](/components/statistic/)
- [IconHover 图标悬停](/components/icon-hover/)
