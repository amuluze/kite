---
title: "Switch 开关"
description: "绑定布尔信号的胶囊开关，支持点击、空格切换、焦点环与禁用态。"
---

`Switch(value, label?)` 返回绑定到 `*Signal[bool]` 的胶囊开关。点击轨道或标签区域会在指针于控件内释放时切换信号；可选参数 `label` 为普通字符串，不需要标签时调用 `Switch(value)`。外部调用 `value.Set(...)` 会直接更新开关外观而不重建视图。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

```go
wifi := ui.NewSignal(true)

ui.Column().Gap(12).Children(func() {
	ui.Switch(wifi, "Wi-Fi").Key("wifi")
	ui.Switch(ui.NewSignal(false)) // 无标签紧凑开关
})
```

## 键盘与状态

| 状态 / 操作 | 行为 |
| --- | --- |
| 鼠标点击 / 拖拽释放 | 指针在控件外框内按下并释放时切换信号并获得焦点；移出后释放不切换。 |
| `Tab` / `Shift+Tab` | 在焦点链中前移 / 后移并聚焦 Switch；禁用的 Switch 跳过。 |
| `Space` | 聚焦时切换信号；按住产生的重复按键不会重复切换。 |
| 关闭轨道 | 填充 `Field`，1 pt `Border` 描边，白色 `OnAccent` 滑块，滑块在左端。 |
| 开启轨道 | 填充 `Accent`（悬停 `AccentHover`、按下 `AccentPressed`），滑块在右端。 |
| 焦点环 | 围绕轨道绘制 2 pt `Focus` 描边。 |
| `.Disabled()` / `Disabled(sig)` | 忽略点击、键盘与焦点；轨道使用 `SurfaceAlt`/`Track`、滑块与标签使用 `Muted`。 |

## 行为与边界

- 无标签时自然内容尺寸为 38×22 pt（加自定义内边距后为外框尺寸）；带标签宽度为轨道 + `Theme.Metrics.SpaceSM` 间距（默认 8 pt，随 `SetTheme` 的 Metrics 变化更新）+ 标签文字宽度，高度取轨道高度与字行高度的较大者；默认字号取 `FontSizeBody`（14 pt）。
- 轨道与滑块使用 `Theme` 的 `Field`、`Accent`、`AccentHover`、`AccentPressed`、`Track`、`OnAccent` 等语义令牌，主题切换时自动重绘。
- 标签参数当前为静态字符串；需要响应式长标签时可在行内并排 `Switch(value)` 与 `Text(labelSignal)`。开关切换不做滑动补间动画。需要自绘开关外观时使用 `SwitchBase(value)`（无障碍角色为 `AXSwitch`，见 [自定义组件](/docs/custom-components/)）。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Switch | `func Switch(value *Signal[bool], label ...string) *Node` | 创建绑定布尔信号的开关；`label` 首个字符串可选作为静态标签。 |

## 相关组件

- [Checkbox 复选框](/components/checkbox/)
- [Slider 滑块](/components/slider/)
- [Button 按钮](/components/button/)
