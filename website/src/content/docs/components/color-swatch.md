---
title: "ColorSwatch"
description: "展示与排版（display）可选组件 ColorSwatch。"
---

`ColorSwatch` 来自可选组件包 `github.com/amuluze/kite/ui/display`，需显式 import 后才参与构建；导出符号已纳入 G8 稳定面。

源码：[ui/display/colorswatch.go](https://github.com/amuluze/kite/blob/main/ui/display/colorswatch.go)

## 示例

### 导入与构造器引用

以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [展示与排版（display）概览](/components/display/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。

```go
import "github.com/amuluze/kite/ui/display"

_ = display.ColorSwatch
```

## API

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `ColorSwatch` | `func ColorSwatch(color ui.Color, value *ui.Signal[ui.Color], opts ...ColorSwatchOptions) *ui.Node` | ColorSwatch renders a selectable color tile bound to a *ui.Signal[ui.Color] with keyboard activation and a selected ring. |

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
- [ButtonGroup](/components/button-group/)
- [Descriptions](/components/descriptions/)
- [Statistic](/components/statistic/)
- [MetricCard](/components/metric-card/)
- [IconHover](/components/icon-hover/)
