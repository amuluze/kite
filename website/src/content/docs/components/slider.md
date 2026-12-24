---
title: "Slider 滑块"
description: "绑定浮点信号的水平滑块，点击轨道或拖动滑块更新数值。"
---

Slider(value, min, max) 绘制 4 pt 轨道与 16 pt 圆形滑块，数值线性映射到 [min, max]。点击轨道会立即跳转，按住拖动持续更新；外部 Set 也会立即反映到滑块位置与读数。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 音量

0–100 的整数读数由同一个信号驱动，滑块与文本保持同步。

```go
volume := ui.NewSignal(40.0)

ui.Column().Gap(8).Width(260).Children(func() {
	ui.Text("Volume").FontSize(12).Foreground(ui.ThemeMuted)
	ui.Slider(volume, 0, 100).Key("volume").FillWidth()
	ui.Textf("Volume: %.0f", volume).FontSize(12).Foreground(ui.ThemeMuted)
})
```

### 自定义范围与小数

min / max 可以是任意浮点范围；显示格式由 Textf 决定。

```go
zoom := ui.NewSignal(1.0)

ui.Row().Gap(10).Align(ui.AlignCenter).Children(func() {
	ui.Text("Zoom")
	ui.Slider(zoom, 0.5, 2.0).Key("zoom").Width(180)
	ui.Textf("%.2fx", zoom).Width(48)
})
```

## 键盘与状态

- 点击轨道立刻跳转到对应比例并聚焦滑块；按住滑块拖动时持续写入信号，释放后结束拖拽。
- 滑块参与 `Tab` / `Shift+Tab` 焦点遍历，聚焦时在滑块外绘制 2 pt `Focus` 焦点环。
- 聚焦后 `Left` / `Down` 减少 1% 量程，`Right` / `Up` 增加 1% 量程，`PageDown` / `PageUp` 减少/增加 10% 量程，`Home` / `End` 跳到最小/最大值；配置 `.Step(step)` 后方向键移动到严格高于/低于当前值的最近步进网格点（网格以 `min` 为锚点，外部非网格值如 `2.3` 按 `0.5` 步进先落到 `2.5` 再到 `2.0`），`PageUp`/`PageDown` 移动 10 个步进并夹取/吸附到网格，`Home`/`End` 仍精确落到 `min`/`max`（下次方向键回到网格）。
- 写入与显示都会把值限制在 `[min, max]`（`min > max` 自动交换上下界，与 `Progress` 一致）；外部信号超界时仅显示夹取值、不改写信号。`.Step` 只对用户输入（点击、拖动、键盘）做吸附，外部 `signal.Set` 写入的非网格值保持原值显示。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时点击与拖动不改变数值，轨道填充与滑块绘制为 Track/Border 灰化样式，并级联到后代。
- 默认水平方向；链式 `.Vertical()` 可切为垂直滑块（值越大越靠上，自然尺寸为宽 22、高 180 pt，点击/拖动按纵向比例换算），没有刻度（Marks）API。要自绘滑块外观可用 `SliderBase(value, min, max)`（无子节点画最小轨道与旋钮，有 `Children` 只画自定义子内容，见 [自定义组件](/docs/custom-components/)）。
- 滑块区域高度 22 pt，轨道左右各留 8 pt 给圆形滑块；建议设置宽度（默认 180 pt）或使用 FillWidth()。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Slider | `func Slider(value *Signal[float64], min, max float64) *Node` | 创建绑定到 *Signal[float64] 的滑块（默认水平，`min > max` 自动交换）。 |
| Vertical / Horizontal | `func (n *Node) Vertical(on ...bool) *Node · Horizontal(on ...bool) *Node` | 切换垂直或水平方向（垂直时最大值在上端）。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Step | `func (n *Node) Step(step float64) *Node` | 设置步进增量（方向键、PageUp/PageDown、点击轨道与拖动吸附到以 min 为锚点的步进网格）；传 `<= 0`、`NaN` 或无穷值恢复连续滑动。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；Tester.Drag 可模拟拖动。 |
| Width / FillWidth | `func (n *Node) Width(v any) *Node · FillWidth() *Node` | 设置滑块宽度；默认自然宽度 180 pt。 |

## 相关组件

- [Checkbox 复选框](/components/checkbox/)
- [TextInput 输入框](/components/text-input/)
- [Row 行](/components/row/)
