---
title: ColorPicker 颜色选择器
description: 绑定 Color 信号的 HSV 内联颜色选择器，支持饱和度/明度色板、色相条、可选透明度、预设色板与键盘子区域操作。
---

`ColorPicker` 是绑定 `*ui.Signal[ui.Color]` 的内联 HSV 颜色选择控件：拖动色板或色相条立即把颜色写入绑定信号，外部修改信号也会同步回显到色板游标与预览。控件外框、文字、焦点环、滑块和棋盘格底色全部来自当前 `ui.Theme` 令牌，仅色带与预设色板使用颜色数据本身。

[页面 API 源码（ui/color_picker.go）](https://github.com/amuluze/kite/blob/main/ui/color_picker.go)

## 示例

```go
accent := ui.NewSignal(ui.Hex("#007AFF"))

ui.ColorPicker(accent).
	Swatches(
		ui.Hex("#007AFF"), ui.Hex("#34C759"), ui.Hex("#FF9500"), ui.Hex("#FF3B30"),
		ui.Hex("#AF52DE"), ui.Hex("#5AC8FA"), ui.Hex("#FFFFFF"), ui.Hex("#1D1D1F"),
	)
```

启用透明度（增加 Alpha 条并把预览文本切换为 `#RRGGBBAA`）：

```go
overlay := ui.NewSignal(ui.RGBA(10, 132, 255, 128))
ui.ColorPicker(overlay).Alpha(true)
```

## 交互与键盘

- **色板区域（SV）**：水平方向为饱和度（左 0 → 右 1），垂直方向为明度（底 0 → 顶 1）；点击或拖动立即更新。鼠标点击手柄位置直接取鼠标所在点值，不做步进吸附。
- **色相条（Hue）**：0°–360° 连续色相；拖到右端点为 360°（色值等同 0° 红，游标停留在右端而不跳回左端）。拖动色相时保留当前饱和度与明度。
- **Alpha 条（仅 `.Alpha(true)`）**：在主题棋盘格上叠加当前色相颜色的透明度渐变，拖动范围 `[0, 1]`。
- **预设色板（`.Swatches(colors...)`）**：按宽度自动折行的 16 pt 色块网格；点击色块立即选中并同步 HSV/游标/预览。空参数 `.Swatches()` 清空预设色板并回收对应自然高度。

键盘焦点模型与 `Tabs` 类似：**ColorPicker 整体作为一个节点进入 `Tab` 焦点链**，进入后默认聚焦第一个子区域（`SV`）；在内部用 `Tab` / `Shift+Tab` 在子区域之间切换，从最后一个子区域继续按 `Tab` 离开到下一个可聚焦控件，从第一个子区域按 `Shift+Tab` 回到上一个可聚焦控件；`Escape` 直接失焦。

| 当前子区域 | 键位与行为 |
| --- | --- |
| SV 色板 | `Left`/`Right` 调饱和度 ±0.01（`Shift` ±0.1），`Down`/`Up` 调明度 ±0.01（`Shift` ±0.1）；`Home` 设为纯白（S=0, V=1），`End` 设为纯黑（S=1, V=0）。 |
| Hue 色相条 | `Left`/`Down` 减色相 2°（`Shift` 10°），`Right`/`Up` 加色相 2°（`Shift` 10°）；`Home` 跳到 0°，`End` 跳到 360°。 |
| Alpha 透明度条 | `Left`/`Down` 减透明度 0.01（`Shift` 0.1），`Right`/`Up` 加透明度 0.01（`Shift` 0.1）；`Home` 全透明，`End` 完全不透明。 |
| 预设色板 | `Left`/`Right` 前后移动 1 项并立即应用色值，`Up`/`Down` 按网格列数上下移动并立即应用，`Home`/`End` 跳首尾色板；`Enter` 或空格再次应用当前色板。 |

辅助功能：`Engine.AccessibilitySnapshot` 以 `AXColorWell` 角色输出 ColorPicker（默认标签 `"Color picker"`，可用 `.AccessibilityLabel(...)` 覆盖；值为十六进制颜色字符串，启用态如实报告）。`AccessibilityAction(index, "press")` 聚焦控件，`"increment"`/`"decrement"` 调整色相 ±2°。

## 状态与信号约定

- 控件在内部保存 HSVA 状态。**用户拖动或键盘修改**写入 `Signal[Color]` 时带有重入保护：例如把饱和度拖到 0 后颜色变成灰色，但内部色相保持不变，再次调大饱和度会回到原色相；外部调用 `sig.Set(...)` 则重新从外部 RGB 计算 HSV 并移动游标，但**不会**在被动回显时把显示夹取值写回信号（与 `Slider` 的“外部写入不改写信号”规则一致）。
- 未开启 `.Alpha(true)` 时，**用户交互写出的颜色 alpha 恒为 1**；外部信号若传入 `Color{}`（`A=0`），回显按不透明处理，直到用户交互前不会改写 `sig` 原值。开启 `.Alpha(true)` 后，用户交互保留并修改当前 alpha。
- `.Disabled(true)` 时：跳过 `Tab` 遍历，忽略鼠标按下/拖动与键盘修改，`AccessibilitySnapshot` 报告 `Enabled: false`，色带与文字弱化绘制。拖拽中途节点被禁用、移出树（`Show` 分支切换）或 `Engine.Close()` 会立即清理拖拽状态，后续 `HandleMouseMove` 不会继续写信号。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| ColorPicker | `func ColorPicker(value *Signal[Color]) *Node` | 创建绑定颜色信号的 HSV 选择器；`value` 为 nil 时不绑定信号，仍可正常交互与绘制内部预览色。自然尺寸约为 196 pt 宽（含内边距），高度随是否启用 Alpha、预设色板行数自适应。 |
| Alpha | `func (n *Node) Alpha(on ...bool) *Node` | 开启或关闭透明度条与 8 位十六进制预览；无参数调用等价于 `Alpha(true)`。非 ColorPicker 节点忽略。 |
| Swatches | `func (n *Node) Swatches(colors ...Color) *Node` | 设置预设色板（拷贝切片，与调用方切片后续修改解耦）；可在运行时重复调用更新色板并触发重新测量。非 ColorPicker 节点忽略。 |

## 相关组件

- [Slider 滑块](/components/slider/)
- [Tabs 标签页切换](/components/tabs/)
- [Checkbox 复选框](/components/checkbox/)
