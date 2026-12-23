---
title: 布局
description: 列、行与叠层容器，尺寸、间距与对齐规则。
---

Kite 的布局是声明式的：控件只描述自身尺寸、内边距、间距与对齐方式，引擎按树结构计算最终位置。布局逻辑全部在平台无关的 `ui` 包中，macOS 后端只负责度量文字与绘制场景。

## 容器与 Children

```go
ui.Column().Fill().Pad(24).Gap(14).Children(func() {
	ui.Text("Settings").FontSize(26).Bold()
	ui.Row().Gap(10).Children(func() {
		ui.PrimaryButton("Save").OnClick(save)
		ui.Button("Cancel").OnClick(cancel)
	})
})
```

- `ui.Column()`：纵向容器，主轴为高度，交叉轴为宽度。
- `ui.Row()`：横向容器，主轴为宽度，交叉轴为高度。
- `ui.Stack()`：叠层容器，子元素按 `Align` / `Justify` 定位，调用 `.Fill()` 可铺满同一区域，后声明的在上层。
- `.Children(fn)` 将 `fn` 内创建的控件按顺序追加到当前容器；可以嵌套，也可以直接连续调用。
- 顶层没有显式父容器时，控件会追加到窗口的合成根节点；根节点是纵向排列并横向拉伸的容器。
- `ui.Show` 与 `ui.Each` 是**布局透明片段**：它们内部产出的节点直接参与最近的非动态父容器的方向、`Align`/`Justify` 与 `Gap`，父容器主轴自然尺寸与滚动内容尺寸同样按展平后的子项计算（隐藏分支不占空间也不产生额外 `Gap`）。`Show`/`Each` 自身的 `Bounds()` 返回当前可见子节点外框的并集。需要独立内边距或内部方向时，请在分支/行内部显式放 `Column()` 或 `Row()`。

## 尺寸模型

每个节点都有 `Width` 与 `Height`，取值为三种模式：

| 模式 | 构造方式 | 行为 |
| --- | --- | --- |
| `DimAuto` | 默认 | 由内容自然尺寸决定（文本度量、内边距、子元素总和）。 |
| `DimFixed` | `.Width(120)`、`.Height(ui.Px(32))` | 固定为指定点数。 |
| `DimFill` | `.Fill()`、`.FillWidth()`、`.FillHeight()`、`.Width("fill")` | 填充父容器可用空间；在线性容器主轴上参与剩余空间分配。 |

```go
ui.Column().Width(320).Height(200).Children(func() {
	ui.TextInput(name).FillWidth()   // 横向填满内容区
	ui.Text("Footer").FillHeight()   // 在列主轴上分配剩余高度
})
```

尺寸解析规则：

- **交叉轴**：`Fill` 直接取父容器内容区对应尺寸；`Auto` 在 `AlignStretch` 下也拉伸到内容区；`Fixed` 保持固定值。
- **主轴**：`Fill` 子元素与 `Spacer()` 均分父容器剩余空间；`Fixed` 取固定值；其余取自然尺寸。
- 父容器主轴必须有确定尺寸（通常来自自身 `.Fill()` 或固定高度/宽度），否则没有剩余空间可分配，`Fill` 子元素退化为自然尺寸。
- 多个弹性子元素平分剩余空间，不按内容比例分配。

## 内边距与间距

```go
ui.Column().Pad(24).Gap(12)                     // 四边 24、相邻元素间距 12
ui.Column().PadXY(16, 8)                        // 水平 16、垂直 8
ui.Column().Style(ui.PaddingLTRB(16, 8, 24, 8)) // 左、上、右、下（属性形式）
```

对应的样式属性为 `ui.Padding`、`ui.PaddingXY`、`ui.PaddingLTRB` 与 `ui.Gap`。节点内容区（`contentRect`）是外框扣除内边距后的区域，子元素与文本绘制都基于内容区。

## 对齐与分布

```go
ui.Column().Align(ui.AlignCenter).Justify(ui.JustifySpaceBetween)
ui.Row().Align(ui.AlignCenter).Justify(ui.JustifyEnd)
```

| 枚举 | 值 | 作用 |
| --- | --- | --- |
| `ui.AlignStart` | 0 | 交叉轴从起点对齐（默认）。 |
| `ui.AlignCenter` | 1 | 交叉轴居中。 |
| `ui.AlignEnd` | 2 | 交叉轴靠终点。 |
| `ui.AlignStretch` | 3 | 交叉轴拉伸 `Auto` 子元素到内容区尺寸。 |
| `ui.JustifyStart` | 0 | 主轴从起点排列（默认）。 |
| `ui.JustifyCenter` | 1 | 主轴居中。 |
| `ui.JustifyEnd` | 2 | 主轴靠终点。 |
| `ui.JustifySpaceBetween` | 3 | 主轴剩余空间分配到子元素之间。 |

对于 `Column`，交叉轴是水平方向；对于 `Row`，交叉轴是垂直方向。`Stack` 使用同一组 `Align` / `Justify` 控制层内元素位置。

## 弹性分配与 Spacer

`Spacer()` 没有自然尺寸，在 `Row` 中占用剩余宽度，在 `Column` 中占用剩余高度：

```go
ui.Row().FillWidth().Align(ui.AlignCenter).Children(func() {
	ui.Text("Auto-save")
	ui.Spacer()
	ui.Checkbox(autoSave, "Enabled")
})
```

```go
ui.Column().Fill().Pad(24).Gap(12).Children(func() {
	ui.Text("Preferences").FontSize(26).Bold()
	ui.Text("Changes are saved automatically.")
	ui.Spacer()
	ui.Text("Kite v0.1.0").FontSize(11).Foreground(ui.ThemeMuted)
})
```

`Spacer` 与主轴上使用 `Fill` 的兄弟元素共享剩余空间：若一个列容器里有 1 个 `Spacer` 和 1 个 `.FillHeight()` 子元素，二者各分到一半剩余高度。

## 滚动容器

`ui.Scroll()` 沿垂直方向滚动，`ui.HorizontalScroll()` 沿水平方向滚动。两者都把超出视口的内容裁剪到内容区，超出部分的指针命中与 Tab 焦点会被跳过。垂直容器需要固定高度或 `.FillHeight()` 作为视口高度，横向容器需要固定宽度或 `.FillWidth()` 作为视口宽度；主轴上的 `Fill` 子项退化为自然尺寸。

```go
ui.HorizontalScroll().Key("strip").Width(360).Height(100).Gap(8).Children(func() {
	ui.Column().Width(120).Height(80)
	ui.Column().Width(120).Height(80)
})
```

滚轮增量按方向路由到指针下可移动的同类滚动容器：纵向滚轮交给垂直容器，触控板横向增量交给横向容器；内层容器在该轴无溢出或已到对应方向边界时向外层容器传递。`ScrollTo` / `ScrollOffset` / `ScrollToBottom` 控制垂直偏移，`ScrollToX` / `ScrollXOffset` 控制横向偏移。对应轴溢出时会在右缘或底缘显示叠加滚动条：滑块可拖动、轨道点击可跳转，滚动条事件不穿透到下层可点击控件；它覆盖在内容之上而不改变布局尺寸，不做闲置自动隐藏或惯性回弹。

## Stack 叠层

```go
ui.Stack().Width(240).Height(120).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Children(func() {
	ui.Column().Fill().Background(ui.ThemeSurface).Radius(12)
	ui.Column().Align(ui.AlignCenter).Gap(4).Children(func() {
		ui.Text("v0.1.0").FontSize(26).Bold()
		ui.Text("Kite").Foreground(ui.ThemeMuted)
	})
})
```

- 自然尺寸的子元素按 `Align`（水平）与 `Justify`（垂直）定位。
- 需要铺满某一层的子元素显式调用 `.Fill()`。
- 绘制顺序与命中测试顺序一致：后声明的子元素在上层。

## 文本度量与行高

- 原生后端使用 CoreText 测量单行文本的宽度、ascent 与 descent；布局与绘制共用同一度量结果。
- 无窗口 `Tester` 使用确定性的启发式度量，保证测试在不同机器上结果一致。
- 文本节点是单行，不自动换行；行高为 `ceil(ascent + descent)`，默认字号 14 pt。

## 根节点规则

窗口的合成根节点总是占据整个窗口内容区，并纵向排列顶层控件。作为视图唯一的顶层元素时：

- `ui.Column()` 默认会被拉伸到窗口宽度（交叉轴 `AlignStretch`）。
- 图片中列的高度仍是自然高度；只有调用 `.Fill()` 或设置固定高度才会占满窗口高度。
- `ui.Stack()` 在根节点下同样会被横向拉伸，需要显式设置 `.Width()` 或 `.Height()` 时以自身设置为准。
