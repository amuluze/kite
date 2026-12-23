---
title: "Progress 进度条"
description: "绑定数值信号的只读水平进度条，自动夹取值域并支持主题令牌与禁用态。"
---

`Progress(value, min, max)` 创建只读水平进度条，`value` 接受 `NumberValue`（`int`、`float64`、函数、`*Signal[float64]` 或 `*Memo[float64]`）。值会夹取到 `[min, max]`（`min > max` 时自动交换上下界）并按 `(value-min)/(max-min)` 计算填充比例。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

```go
progress := ui.NewSignal(0.35)

ui.Column().Gap(8).Children(func() {
	ui.Progress(progress, 0, 1).FillWidth()
	ui.Textf("%d%%", int(progress.Get()*100)).FontSize(12).Foreground(ui.ThemeMuted)
})
```

## 布局与绘制

- 自然内容宽度为 180 pt、自然内容高度为 8 pt；通过 `.Width(...)` / `.FillWidth()` 调整宽度，通过 `.Height(...)` 调整进度条粗细。
- 背景轨道铺满内容区，圆角为高度的一半；当比例大于 0 时按 `内容宽度 × 比例` 绘制填充矩形，圆角同样为高度的一半（后端会将圆角限制在半宽以内，因此窄进度自然呈现胶囊形）。
- 默认轨道颜色取主题 `Track` 令牌，填充取 `Accent`；`Disabled` 时轨道改取 `SurfaceAlt`、填充改取 `Muted`，主题切换后自动重绘。

## 行为与边界

- `Progress` 不可聚焦（`Tab` 会跳过），鼠标点击或拖拽不会改变数值；修改数值请写绑定的 Signal。
- `min == max` 时分母为零按 0% 处理（不画填充，仅画轨道）；超出 `[min, max]` 的输入值在写入节点前夹取。
- 不内置百分比文字、不定进度（indeterminate）动画或进度过渡动画；百分比标签可用 `Textf` 组合，与进度绑定同一 Signal 时只重算受影响绑定。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Progress | `func Progress[V NumberValue](value V, min, max float64) *Node` | 创建绑定数值信号的进度条；范围自动夹取，`min > max` 自动交换。 |

## 相关组件

- [Slider 滑块](/components/slider/)
- [Switch 开关](/components/switch/)
- [Text 文本](/components/text/)
