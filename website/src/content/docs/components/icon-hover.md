---
title: "IconHover"
description: "展示与排版（display）可选组件 IconHover。"
---

`IconHover` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/display/iconhover.go](https://github.com/amuluze/kite/blob/main/ui/display/iconhover.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.IconHover
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `IconHover` | `func IconHover(icon string, content func(), opts ...IconHoverOptions) *ui.Node` | IconHover renders a focusable icon trigger that reveals content while hovered or focused, with click/AX pinning. |

## 相关组件

- [展示与排版（display）概览](/components/display/)
- [Label](/components/label/)
- [Card](/components/card/)
- [Badge](/components/badge/)
- [Tag](/components/tag/)
- [Kbd](/components/kbd/)
- [Item](/components/item/)
- [AspectRatio](/components/aspect-ratio/)
- [LabeledDivider](/components/labeled-divider/)
- [Marker](/components/marker/)
- [Typography](/components/typography/)
- [ExpandableText](/components/expandable-text/)
- [ColorSwatch](/components/color-swatch/)
- [ButtonGroup](/components/button-group/)
- [Descriptions](/components/descriptions/)
- [Statistic](/components/statistic/)
- [MetricCard](/components/metric-card/)
