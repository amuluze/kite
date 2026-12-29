---
title: "可选组件包：展示与排版（display）"
description: "Kite 可选展示组件包 ui/display：Label、Card、Badge、Tag、Kbd、Item、AspectRatio、LabeledDivider、Marker、Typography、ExpandableText、ColorSwatch、ButtonGroup、Descriptions、Statistic、MetricCard、IconHover。"
---

`ui/display` 是按需引入的可选组件包，使用公开 `ui` API 和主题语义 token 组合展示与排版组件。只 import 核心 `ui` 的应用不会链接本包；本包导出符号已纳入 G8 稳定面（经可重放测试、gallery 与 RepoLens dogfooding 验证）。

源码：[ui/display/doc.go](https://github.com/amuluze/kite/blob/main/ui/display/doc.go)

## 示例

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/display"
)

ui.Row().Align(ui.AlignCenter).Gap(8).Children(func() {
	display.Badge("Stable")
	display.Tag("opt-in")
	display.Kbd("⌘", "K")
	display.LabeledDivider("display")
})
```

## 使用边界

- 本包提供展示与排版组合件，不新增第二套配色；状态色与表面色均解析 `ui.Theme*` token。
- 单组件明细页由清单生成，侧重导入与构造器签名；需要同时组合多个组件时参考上方代码与 [gallery 可选组件页](https://github.com/amuluze/kite/blob/main/examples/gallery/optional.go)。

## API

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| Label | `Label` | 绑定字符串值的标签文本 |
| Card / MetricCard | `Card`、`CardOptions`、`MetricCard`、`MetricCardOptions` | 卡片容器与指标卡 |
| Badge / Tag | `Badge`、`Tag`、`BadgeTone`、`TagOptions` | 状态徽章与标签 |
| Kbd | `Kbd` | 键盘快捷键提示 |
| Item | `Item`、`ItemOptions` | 通用列表项容器 |
| AspectRatio | `AspectRatio` | 固定宽高比内容容器 |
| LabeledDivider | `LabeledDivider`、`LabeledDividerOptions` | 带标签分隔线 |
| Marker | `Marker`、`MarkerOptions` | 行内标记 |
| Typography | `Typography`、`TypographyOptions`、`TypographyVariant` | 排版层级文本 |
| ExpandableText | `ExpandableText`、`ExpandableTextOptions` | 可展开/折叠长文本 |
| ColorSwatch | `ColorSwatch`、`ColorSwatchOptions` | 绑定颜色信号的选择色块 |
| ButtonGroup | `ButtonGroup`、`ButtonGroupOptions` | 按钮组容器 |
| Descriptions | `Descriptions`、`DescriptionItem`、`DescriptionsOptions` | 键值描述列表 |
| Statistic | `Statistic`、`StatisticOptions`、`TrendDirection` | 指标数值与趋势 |
| IconHover | `IconHover`、`IconHoverOptions` | 悬停显示内容的图标 |

## 相关组件

- [Label](/components/label/) · [Card](/components/card/) · [Badge](/components/badge/) · [Tag](/components/tag/) · [Typography](/components/typography/)
- 核心文本基础：[Text](/components/text/) · [RichText](/components/rich-text/)
