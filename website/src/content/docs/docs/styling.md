---
title: 样式与主题
description: 类型化样式属性、链式修饰器与明暗主题 token。
---

Kite 的样式不经过 CSS 解析或反射：每个样式都是 Go 值或属性函数，直接修改节点的已解析样式状态。组件默认颜色来自 `ui.Theme` 的语义 token；明暗主题按成对颜色设计。

## 颜色

`ui.Color` 使用 `[0, 1]` 范围的 sRGB 分量 `R、G、B、A`：

```go
ui.RGB(0, 122, 255)          // 不透明 sRGB
ui.RGBA(0, 122, 255, 128)    // 带透明度
ui.Hex("#007aff")            // #RRGGBB 或 #RRGGBBAA
ui.DefaultTheme.Accent       // 直接使用主题 token
ui.DefaultTheme.Accent.WithAlpha(0.5)
```

包级颜色变量有 `ui.ColorClear`、`ui.ColorWhite`、`ui.ColorBlack`。颜色可以绑定到信号或函数：

```go
ok := ui.NewSignal(true)

ui.Text("Status").Foreground(func() ui.Color {
	if ok.Get() {
		return ui.DefaultTheme.Text
	}
	return ui.DefaultTheme.Error
})
```

## 主题 token

`ui.Theme` 定义以下语义颜色；`ui.DefaultTheme` 与 `ui.DarkTheme` 提供明暗两套值：

| Token | Light | Dark | 用途 |
| --- | --- | --- | --- |
| `Background` | `#ffffff` | `#1e1e1e` | 窗口与根背景 |
| `Surface` | `#f5f5f7` | `#2a2a2c` | 次级表面 |
| `SurfaceAlt` | `#e8e8ed` | `#3a3a3c` | 普通按钮背景 |
| `Text` | `#1d1d1f` | `#f5f5f7` | 默认前景色 |
| `Muted` | `#6e6e73` | `#98989d` | 弱化文字 |
| `OnAccent` | `#ffffff` | `#ffffff` | 主色上的文字 |
| `Accent` | `#007aff` | `#0a84ff` | 主操作、选中、滑块 |
| `AccentHover` | `#147efb` | `#409cff` | 主按钮悬停 |
| `AccentPressed` | `#0062cc` | `#006edb` | 主按钮按下 |
| `Border` | `#d2d2d7` | `#48484a` | 边框、分隔线、轨道 |
| `Hover` | `#e5e5ea` | `#3a3a3c` | 普通按钮与其它可点击节点悬停 |
| `Pressed` | `#d1d1d6` | `#48484a` | 普通按钮与其它可点击节点按下 |
| `Field` | `#ffffff` | `#2c2c2e` | 输入框与未选框体 |
| `Track` | `#d2d2d7` | `#48484a` | 滑块轨道背景 |
| `Focus` | `#007aff` | `#0a84ff` | 输入框聚焦边框 |
| `CheckMark` | `#ffffff` | `#ffffff` | 复选框勾线 |
| `Error` | `#d70015` | `#ff453a` | 错误文本与校验提示 |

切换全局主题应在构建视图之前进行；`SetTheme(t)` 会替换 `DefaultTheme`，之后创建的控件使用新默认值：

```go
func main() {
	ui.SetTheme(ui.DarkTheme)

	// 之后调用 kite.Run / App.NewWindow 构建视图
}
```

已有控件在构建时固定整套主题快照（默认色、悬停/按下、聚焦与控件状态色），不会被之后的 `SetTheme` 改变；之后创建的元素使用新主题。如果需要在运行时切换主题，请通过信号控制属性颜色或重建窗口内容。

## 样式属性与链式方法

同一套样式能力有两种写法，彼此等价：

```go
// 链式方法（Viva 风格）
ui.Column().Fill().Pad(24).Gap(12)
ui.PrimaryButton("Save").Radius(8).FontSize(14)

// 可复用属性
page := ui.Style(ui.Width("fill"), ui.Height("fill"), ui.Padding(24), ui.Gap(12))
ui.Column().Style(page...)
```

| 属性函数 | 链式方法 | 说明 |
| --- | --- | --- |
| `ui.Width(v)` / `ui.Height(v)` | `.Width(v)` / `.Height(v)` | 接受 `float64`、`int`、`Dim` 或 `"fill"`。 |
| `ui.Fill()` / `ui.FillWidth()` / `ui.FillHeight()` | `.Fill()` 等 | 设置 `DimFill` 尺寸。 |
| `ui.Padding(v)` / `ui.PaddingXY(x, y)` / `ui.PaddingLTRB(l, t, r, b)` | `.Pad(v)` / `.PadXY(x, y)` | 内边距。 |
| `ui.Gap(v)` | `.Gap(v)` | 线性子元素间距。 |
| `ui.Align(a)` / `ui.Justify(j)` | `.Align(a)` / `.Justify(j)` | 交叉轴对齐与主轴分布。 |
| `ui.Background(v)` / `ui.Foreground(v)` | `.Background(v)` / `.Foreground(v)` | 背景色与前景色（可响应式）。 |
| `ui.Border(width, color)` | `.Border(width, color)` | 边框宽度与颜色。 |
| `ui.BorderWidth(w)` / `ui.BorderColor(v)` | — | 单独设置边框宽度或颜色。 |
| `ui.Radius(v)` | `.Radius(v)` | 圆角半径（pt）。 |
| `ui.FontSize(v)` | `.FontSize(v)` | 字号（pt）；可接受 `int`、`float64`、函数、信号或 memo。 |
| `ui.FontWeightOf(w)` | `.Bold()` | 字重；`.Bold()` 是 `WeightBold` 快捷方式。 |
| `ui.TextAlignment(a)` | `.TextAlign(a)` | `TextStart` / `TextCenter` / `TextEnd`。 |

值约束定义：

- 颜色：`Color | func() Color | *Signal[Color] | *Memo[Color]`
- 字号：`int | float64 | func() float64 | *Signal[float64] | *Memo[float64]`
- 字重：`ui.WeightRegular`（0）、`ui.WeightMedium`（1）、`ui.WeightSemibold`（2）、`ui.WeightBold`（3）

## 尺寸类型

```go
ui.Px(120)        // Dim{Mode: ui.DimFixed, Value: 120}
ui.FillDim        // Dim{Mode: ui.DimFill}
ui.Dim{}          // Dim{Mode: ui.DimAuto}
```

链式 `.Width(120)`、`.Width("fill")`、`.Width(ui.Px(120))` 都会转换为 `Dim`。布局如何解析这些模式见 [布局](/docs/layout/)。

## 默认样式

| 属性 | 默认值 |
| --- | --- |
| 宽 / 高 | `ui.Dim{}`（Auto） |
| 内边距 / 间距 | 0 |
| 对齐 / 分布 | `AlignStart` / `JustifyStart` |
| 背景 | 透明（`ColorClear`）；根节点为 `DefaultTheme.Background` |
| 前景 | `DefaultTheme.Text` |
| 边框 | 宽 0、颜色零值 |
| 圆角 | 0 |
| 字号 / 字重 | 14 / `WeightRegular` |
| 文本对齐 | `TextStart` |

组件会在构造时设置自己的默认样式，例如按钮内边距 14×7、圆角 7、Medium 字重；输入框内边距 9×7、圆角 6、1 pt 边框；复选框方框 18×18、圆角 4。需要覆盖时直接链式调用 `.Pad(...)`、`.Radius(...)`、`.Background(...)` 等。

## 不可变与复用

`ui.Style(attrs...)` 返回 `[]ui.Attr`，可被多个节点复用；传给节点时用展开写法 `.Style(page...)`。`Attr` 是声明式函数：应用时把值或绑定写入节点。相同 `Style` 用于多个节点不会共享可变状态。

```go
section := ui.Style(ui.Padding(16), ui.Background(ui.DefaultTheme.Surface), ui.Radius(10))

ui.Column().Gap(10).Children(func() {
	ui.Column().Style(section...).Children(func() {
		ui.Text("Section A").Bold()
	})
	ui.Column().Style(section...).Children(func() {
		ui.Text("Section B").Bold()
	})
})
```

## 设计约束

组件视觉遵循仓库的 `DESIGN.md`：主色只用于主操作、选中态、滑块填充与焦点；不引入渐变、发光或重投影；新颜色必须在明暗主题中成对登记。当前没有阴影、透明度、渐变或变换样式 API。
