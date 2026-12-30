---
title: "Item 列表项"
description: "展示与排版（display）可选组件 Item 列表项。"
---

`Item` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

[页面 API 源码（ui/display/item.go）](https://github.com/amuluze/kite/blob/main/ui/display/item.go)

## 示例

以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
)

ui.Column().Children(func() {
	display.Item("")
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `Item` | `func Item(title string, opts ...ItemOptions) *ui.Node` | Item renders a focusable, selectable list row with optional description, leading/trailing text and constructors. |

### `ItemOptions`

ItemOptions configures Item.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` | Key sets the node key on the item row. |
| `Description` | `string` | Description renders an optional muted secondary line. |
| `Leading` | `string` | Leading renders an optional leading text glyph. |
| `Trailing` | `string` | Trailing renders an optional trailing muted text glyph. |
| `Selected` | `bool` | Selected sets the initial selected state when SelectedSignal is nil. |
| `SelectedSignal` | `*ui.Signal[bool]` | SelectedSignal binds and reacts to external selection state; activation writes true. |
| `Disabled` | `bool` | Disabled disables pointer, keyboard and AX activation. |
| `OnClick` | `func()` | OnClick is invoked after a pointer, keyboard or AX activation. |

## 相关组件

- [展示与排版（display）概览](/components/display/)
- [Label 标签](/components/label/)
- [Card 卡片](/components/card/)
- [Badge 徽章](/components/badge/)
- [Tag 标签](/components/tag/)
- [Kbd 键帽](/components/kbd/)
- [AspectRatio 宽高比](/components/aspect-ratio/)
- [LabeledDivider 带文字分隔线](/components/labeled-divider/)
- [Marker 标记](/components/marker/)
- [Typography 排版](/components/typography/)
- [ExpandableText 可展开文本](/components/expandable-text/)
- [ColorSwatch 颜色色块](/components/color-swatch/)
- [ButtonGroup 按钮组](/components/button-group/)
- [Descriptions 描述列表](/components/descriptions/)
- [Statistic 统计数值](/components/statistic/)
- [MetricCard 指标卡](/components/metric-card/)
- [IconHover 图标悬停](/components/icon-hover/)
