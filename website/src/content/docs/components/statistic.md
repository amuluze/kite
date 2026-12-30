---
title: "Statistic 统计数值"
description: "展示与排版（display）可选组件 Statistic 统计数值。"
---

`Statistic` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/display/statistic.go）](https://github.com/amuluze/kite/blob/main/ui/display/statistic.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
)

ui.Column().Children(func() {
	display.Statistic("")
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Statistic` | `func Statistic(value string, opts ...StatisticOptions) *ui.Node` | Statistic renders a prominent numeric value with optional title, units and trend indicator. |

### `StatisticOptions`

StatisticOptions configures Statistic.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` | Title renders an optional muted metric name above the value. |
| `Prefix` | `string` | Prefix renders an optional muted unit prefix before the value. |
| `Suffix` | `string` | Suffix renders an optional muted unit suffix after the value. |
| `Trend` | `string` | Trend renders an optional trend change string; empty hides the trend row. |
| `TrendDirection` | `TrendDirection` | TrendDirection selects the trend glyph and semantic color. |
| `Key` | `string` | Key sets the node key on the statistic container. |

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
- [MetricCard 指标卡](/components/metric-card/)
- [IconHover 图标悬停](/components/icon-hover/)
