---
title: 布局
description: 列、行、网格、换行与叠层容器，尺寸、百分比、内外边距、Flex 与对齐规则。
---

Kite 的布局是声明式的：控件只描述自身尺寸、内外边距、弹性权重与对齐方式，引擎按树结构计算最终位置。布局逻辑全部在平台无关的 `ui` 包中，macOS 后端只负责度量文字与绘制场景。

## 容器与 Children

```go
save := func() {}
cancel := func() {}

ui.Column().Fill().Pad(24).Gap(14).Children(func() {
	ui.Text("Settings").FontSize(26).Bold()
	ui.Row().Gap(10).Children(func() {
		ui.PrimaryButton("Save").OnClick(save)
		ui.Button("Cancel").OnClick(cancel)
	})
})
```

- `ui.Column()`：纵向容器，主轴为高度，交叉轴为宽度。
- `ui.Row()`：横向不换行容器，主轴为宽度，交叉轴为高度；需要横向自动换行时用 `ui.Flow()`。
- `ui.Flow()`：横向换行容器（`.Gap` 同时作为列间距与行间距），适合标签流、色板与自适应按钮组；组件页见 [Flow](/components/flow/)，布局细则见下文「Flow 横向换行」。
- `ui.Grid(columns)`：固定列数等宽网格容器，子项按行优先填入等宽列并自动成行，行高取该行最高子项；`Gap` 同时作为列间距与行间距，详见下文「Grid 等宽网格」与组件页 [Grid](/components/grid/)。
- `ui.Stack()`：叠层容器，子元素按 `Align` / `Justify` 定位，调用 `.Fill()` 可铺满同一区域，后声明的在上层。
- `ui.Splitter(dir, first, second, ratio)`：左右或上下两栏可调整比例分栏容器（Experimental）。两栏主轴尺寸由 `ratio` 与 `.MinPane` 决定（栏自身在分割轴上的固定 `Width` 由分栏几何覆盖，栏内子内容请用 `.Fill()` 填满栏宽/高）；分隔条占 9 pt 命中热区、自绘 1 pt 分隔线且不参与普通子项 flex 分配。详见 [Splitter](/components/splitter/)。
- `.Children(fn)` 将 `fn` 内创建的控件按顺序追加到当前容器；可以嵌套，也可以直接连续调用。
- 顶层没有显式父容器时，控件会追加到窗口的合成根节点；根节点是纵向排列并横向拉伸的容器。
- `ui.Show` 与 `ui.Each` 是**布局透明片段**：它们内部产出的节点直接参与最近的非动态父容器的方向、`Align`/`Justify`/`Gap` 与 Flex 分配，`Margin` 也直接作用于该父容器的子项外占位。`Show`/`Each` 自身的 `Bounds()` 返回当前可见子节点外框的并集（不含自身附加样式盒）。需要独立内边距或内部方向时，请在分支/行内部显式放 `Column()`、`Row()` 或 `Flow()`。

## 尺寸与百分比模型

每个节点都有 `Width` 与 `Height`（均为**不含 Margin 的外框尺寸**，单位 pt），四种模式：

| 模式 | 构造方式 | 行为 |
| --- | --- | --- |
| `DimAuto` | 默认、`Dim{}` | 由内容自然尺寸决定（文本度量、内边距、子元素总和），并受显式 `Min*`/`Max*` 夹取。 |
| `DimFixed` | `.Width(120)`、`.Height(ui.Px(32))` | 固定为指定点数（仍可被显式 Min/Max 夹取；在窄 Flex 主轴上默认不收缩）。 |
| `DimFill` | `.Fill()`、`.FillWidth()`、`.FillHeight()`、`.Width("fill")` | 填充父容器可用空间；在线性容器主轴上作为隐式 `Grow=1` 参与剩余空间分配。 |
| `DimPercent` | `ui.Percent(50)`（表示 50%） | 在确定的父主轴或交叉轴上按父内容区可用宽高的百分比解析；在无界滚动主轴退化为自然尺寸。 |

```go
name := ui.NewSignal("")

ui.Column().Width(320).Height(200).Children(func() {
	ui.TextInput(name).FillWidth()                // 横向填满内容区
	ui.Wrap("Half width hint").Width(ui.Percent(50)) // 宽度为父内容区宽度的 50%
	ui.Text("Footer").FillHeight()                // 在列主轴上分配剩余高度
})
```

尺寸解析边界：

- `Percent(p)` 的 `p` 是百分数（`Percent(50)` = 50%，不是 `0.5`）。交叉轴上按“父内容区扣除该子项交叉轴 Margin 后的可用尺寸”解析；非滚动线性主轴仅在父主轴模式非 `DimAuto`（或合成根节点）时按父内容主轴尺寸解析。
- 在 `Scroll()` 主轴（垂直）与 `HorizontalScroll()` 主轴（水平）中，主轴尺寸无界，`Percent` 与主轴 `Fill` 一样退化为自然尺寸；交叉轴 `Percent` 仍按视口尺寸解析。在 `Stack` 中宽高都按叠层内容区尺寸解析。
- 字符串宽度只接受 `"fill"`；写 `.Width("50%")` 会 panic，请改用 `.Width(ui.Percent(50))`（顶层 `ui.Width` / 链式 `.Width` 一致）。

### Min/Max 约束

- 顶层泛型 `ui.MinWidth` / `ui.MaxWidth` / `ui.MinHeight` / `ui.MaxHeight` 接受 `LengthValue`（`Dim`、`int`、`float64` 或对应函数/`Signal`/`Memo`），链式 `.MinWidth(v any)` 等同。常用 `ui.Px(64)`、数字、`ui.Percent(25)`，传 `Dim{}` 清除显式约束。
- Min/Max 不接受 `"fill"` / `DimFill`：传入会 fail-fast panic（无歧义百分比请写 `Percent(100)`）。后声明的静态或响应式约束通过 `styleOwners` 覆盖更早绑定；`Min` 大于 `Max` 时 **`Min` 优先**。
- `Width`/`Height` 与 `MinWidth`/`MaxWidth`/`MinHeight`/`MaxHeight` 均为外框（border-box）尺寸，不含 Margin。

## 内边距、外边距与响应式间距

```go
ui.Column().Pad(24).Gap(12)                     // 链式：保持 float64 参数
ui.Column().PadXY(16, 8)
ui.Column().Style(ui.PaddingLTRB(16, 8, 24, 8)) // 顶层 Attr

gap := ui.NewSignal(8.0) // 推断为 *Signal[float64]
ui.Row().Style(ui.Gap(gap), ui.Padding(gap)).Children(func() {}) // 响应式：顶层 Attr 接受 NumberValue
```

- 链式 `.Pad(v)`、`.PadXY(x, y)`、`.Gap(v)` 参数仍为 `float64`（内边距 LTRB 用顶层 `ui.PaddingLTRB`）。
- 顶层 `ui.Padding` / `ui.PaddingXY` / `ui.PaddingLTRB` / `ui.Gap` 接受 `NumberValue`（`int`、`float64`、`func() int/float64`、`Signal[int/float64]`、`Memo[int/float64]`）。同一信号变化只触发一次布局更新；属性所有权按边（或按 `Gap`）分别登记，后声明的静态边覆盖旧响应式边，未声明的边仍跟随信号。
- `Margin` 在节点 `Bounds()` **之外**：顶层 `ui.Margin(v)` / `ui.MarginXY(x, y)` / `ui.MarginLTRB(l, t, r, b)` 同样接受 `NumberValue`，链式 `.Margin(v)` / `.MarginXY(x, y)` / `.MarginLTRB(l, t, r, b)` 接受 `float64`。
- 外层 Flex/Flow 计算、父容器自然尺寸、滚动内容高度/宽度与 `Stack` 定位都会计入 Margin 外占位：相邻节点的 `Bounds()` 不会因各自正 Margin 而重叠，`Justify` 与 `Gap` 在 Margin 外占位之间生效。

## 对齐与分布

```go
ui.Column().Align(ui.AlignCenter).Justify(ui.JustifySpaceBetween)
ui.Row().Align(ui.AlignCenter).Children(func() {
	ui.Text("Top").AlignSelf(ui.AlignStart)
	ui.Button("Bottom").AlignSelf(ui.AlignEnd)
})
```

| 枚举 | 值 | 作用 |
| --- | --- | --- |
| `ui.AlignStart` | 0 | 交叉轴从起点对齐（默认）。 |
| `ui.AlignCenter` | 1 | 交叉轴居中。 |
| `ui.AlignEnd` | 2 | 交叉轴靠终点。 |
| `ui.AlignStretch` | 3 | 交叉轴拉伸 `Auto` 子元素到内容区可用尺寸（扣除交叉 Margin）。 |
| `ui.JustifyStart` | 0 | 主轴从起点排列（默认）。 |
| `ui.JustifyCenter` | 1 | 主轴居中。 |
| `ui.JustifyEnd` | 2 | 主轴靠终点。 |
| `ui.JustifySpaceBetween` | 3 | 主轴剩余空间平均加到基准 `Gap` 上（首尾贴边）。 |
| `ui.JustifyAround` | 4 | 每个子项两侧各分到相等的半间距（首尾间距为子项间距的一半）。 |
| `ui.JustifyEvenly` | 5 | 首尾与子项之间的所有间距完全相等（含 `Gap` 基准间距叠加）。 |

- `Align` 只控制交叉轴，`Justify` 控制主轴；`AlignSelf(a)` / `.AlignSelf(a)` 覆盖单个子项的交叉轴对齐（例如父 `Row` 默认 `AlignStart` 时让某一个按钮贴底）。`Stack` 中单个子项同样支持 `AlignSelf`、Margin、Min/Max 与 `Percent`。
- 主轴负溢出（已按 min 冻结仍放不下）时 `Justify` 从起点排列（offset 夹取为非负）。

## 线性 Flex 分配

主轴 `Row`/`Column` 使用两阶段线性 Flex 与 min/max 冻结迭代。设 `definite` 为“父容器主轴 `Dim` 模式非 `DimAuto`（或合成根节点）”：

1. **基础主轴尺寸（base）**：显式 `Basis(dim)`（非 `DimAuto`）优先（`Px` 取点、`Percent` 取可用主轴百分比、`FillDim` 取可用主轴宽）；否则 `DimFixed` 取固定值；`DimFill` 在 `definite` 时 base 记为 **0**（无显式 `Basis` 时默认 Grow 权重 1，保证 Fill/Spacer 均分剩余空间），非 `definite` 时取自然尺寸；`DimPercent` 在 `definite` 时按百分比取 base，否则自然尺寸；其余 `DimAuto` 取自然尺寸（横向 `Wrap` 取未折行内容宽作为收缩基准）。显式 Min/Max 会先夹取初始 main。
2. **Grow**：显式 `Grow(w)`（无参 `Grow()` 为 1）优先；未显式声明时 `DimFill` 与 `Spacer` 的隐式权重为 1，其余为 0。仅当 `definite` 且扣除子项 base 与 Margin 外占位后仍有剩余空间时按权重正分配，遇到 Min/Max 上限冻结该项并迭代分配余量（最多 `n` 轮收敛）。
3. **Shrink**：显式 `Shrink(w)` 优先（`Shrink()` 为 1，`Shrink(0)` 或 `NoShrink()` 为 0，`NoShrink(false)` 清除显式覆盖恢复默认）；未显式声明时 **`DimFixed` 默认权重 0（保持固定尺寸不收缩），其它非固定项默认权重 1**。当总占位超出可用主轴宽度/高度时按 `ShrinkWeight × base` 负分配，触及最小值冻结并继续重分配（最多 `n+1` 轮）。
4. **横向自动最小宽（`min-width:auto`）**：在水平 `Row` 收缩阶段，若未声明显式 `MinWidth`（显式 `MinWidth` 覆盖自动下限，因此 `MinWidth(0)` 允许压缩到内容宽以下）：`Button` 与单行 `Text` 取内容文字宽+水平内边距、`Wrap` 取最长单词宽（CJK 逐字断点）+水平内边距、`Scroll` 取 **0**、其它节点取 0。纵向 `Column` 主轴只应用显式 `MinHeight`（默认 0）。

`Spacer()` 无自然尺寸且隐式 `Grow=1`，与 `.Fill()` 兄弟共享主轴剩余空间；多个弹性子项的无 `Basis` `Fill` 仍等分剩余空间，显式 `.Grow(1)` / `.Grow(2)` 权重 1:2 分配。

## Grid 等宽网格

```go
ui.Grid(2).Width(320).Gap(12).Align(ui.AlignStretch).Children(func() {
	ui.Text("Name")
	ui.TextInput(ui.NewSignal(""))
	ui.Text("Email")
	ui.TextInput(ui.NewSignal(""))
})
```

- `Grid(columns)` 要求 `columns >= 1`（否则构造期 panic）；受限宽度下按内容区可用宽度扣除 `Gap × (columns-1)` 后等分列宽，横向 `Scroll` 等无界主轴按最宽子项自然外宽定列宽。
- 子项按 row-major 顺序填入；每行高度取该行子项外框高度（含上下 Margin）最大值，末尾不完整行只由已有子项决定。`Show`/`Each` 为布局透明片段，分支变化会重排后续子项。
- `Align`/`AlignSelf` 控制子项在单元格内的水平对齐（`AlignStretch` 拉伸 `Width` 为 `Auto` 的子项）；`Height` 的 `Fill`/`Percent` 相对行内可用高度解析；网格有额外高度时 `Justify*` 分配行间距。`Gap` 同时用于列与行，`Padding` 作用在网格外沿，子项 `Margin` 在单元格内占用空间。
- 非目标：跨列/跨行、按列单独设宽与响应式列数；网格不虚拟化，大量行使用 `Scroll`/`List`。完整规则与示例见 [Grid 组件页](/components/grid/)。

## Flow 横向换行

```go
ui.Flow().Width(280).Gap(8).Align(ui.AlignCenter).Children(func() {
	ui.Button("Filter A").Margin(2)
	ui.Button("Filter B").Margin(2)
	ui.PrimaryButton("Apply").Margin(2)
})
```

- `Flow()` 返回水平方向、开启换行标志的容器节点；`.Flow(on ...bool)` 可在普通 `Column`/`Row` 等 box 容器上开启或关闭水平换行（开启时方向切为水平），`Row()` 本身永不隐式换行。
- **换行规则**：从左到右按子项“自身宽 + 左右 Margin”的外宽依次排入当前行；加入下一项外宽与前面 `Gap` 后超过内容区宽度 `cr.W` 且当前行非空时另起一行（宽于整行的单项独占一行，允许横向溢出由外层裁剪/滚动）。交叉轴 `Percent` 高度仅在 Flow 自身高度模式非 `Auto` 时按可用高度解析，否则取自然高度。
- **尺寸与间距**：Flow 行内子项宽度取自身 Fixed、`Percent`（相对 Flow 内容宽）或自然宽度，并经 Min/Max 夹取；Flow 行内不做 Grow 分配（需要伸缩请用普通 `Row`）。`Gap` 同时用作同一行内的水平间距和相邻行之间的垂直间距。
- **对齐与行高**：每行高度取该行各子项外高（`Height` + 上下 Margin）的最大值。`Align`（或单项 `AlignSelf`）决定行内垂直对齐，`AlignStretch` 会把 `Height` 为 `Auto` 的子项拉伸到“行高 − 上下 Margin”；`JustifyStart/Center/End` 决定每行整体在内容区水平方向上的起点。Flow 的 `Auto` 自然高度包含所有折行后的行高与行间距，不会只按单行高度计算。

## v0.1.0 → v0.2.0 迁移要点

- **`JustifySpaceBetween` 叠加在原 `Gap` 上**：v0.1.0 间距为 `max(Gap, slack/(n-1))`，v0.2.0 起为 `Gap + slack/(n-1)`（等价于每段子间基准 `Gap` 再均分剩余空隙）。如果原先靠 `Gap` 叠加 `JustifySpaceBetween` 且希望空隙不叠加，显式把 `Gap` 设为 0 或改由 `Margin` 承担基础间隔。
- **收缩默认值**：非 `DimFixed`（`Auto` 自然宽/高、`Fill`、`Percent`、`Basis`）主轴子项默认 `Shrink=1`（`Basis` 设置时按 `Shrink×Basis` 权重），并受横向 `min-width:auto` 内容下限保护；固定 `Width`/`Height`（`DimFixed`）默认 `Shrink=0` 保持固定尺寸。如需禁止某个弹性子项收缩，使用 `.NoShrink()` 或 `.Style(ui.Shrink(0))`。
- **换行选择**：`Row()` 继续保持不隐式换行；原先手动分行的标签/按钮组可改用 `ui.Flow()`。
- **Flex 预算**：Grow/Shrink 仅在父容器主轴为确定宽度/高度（`DimFixed`、`DimFill` 或根节点）时分配剩余空间；`DimAuto` 主轴只做自然测量与 Min/Max 夹取。详见 [Flow 横向换行](/components/flow/) 与 [Column](/components/column/)。

## 滚动容器

`ui.Scroll()` 沿垂直方向滚动，`ui.HorizontalScroll()` 沿水平方向滚动。两者都把超出视口的内容裁剪到内容区，超出部分的指针命中与 Tab 焦点会被跳过。垂直容器需要固定高度或 `.FillHeight()` 作为视口高度，横向容器需要固定宽度或 `.FillWidth()` 作为视口宽度；主轴上的 `Fill` 与 `Percent` 子项退化为自然尺寸（Flex `Grow`/`Shrink` 不在滚动主轴上分配）。

滚轮增量按方向路由到指针下可移动的同类滚动容器：纵向滚轮交给垂直容器，触控板横向增量交给横向容器；内层容器在该轴无溢出或已到对应方向边界时向外层容器传递。`ScrollTo` / `ScrollOffset` / `ScrollToBottom` 控制垂直偏移，`ScrollToX` / `ScrollXOffset` 控制横向偏移。对应轴溢出时会在右缘或底缘显示叠加滚动条：滑块可拖动、轨道点击可跳转，滚动条事件不穿透到下层可点击控件；它覆盖在内容之上而不改变布局尺寸，不做闲置自动隐藏或惯性回弹。

## Stack 叠层

```go
ui.Stack().Width(240).Height(120).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Children(func() {
	ui.Column().Fill().Background(ui.ThemeSurface).Radius(12)
	ui.Column().Align(ui.AlignCenter).Gap(4).Children(func() {
		ui.Text("v0.2 layout").FontSize(26).Bold()
		ui.Text("Kite").Foreground(ui.ThemeMuted)
	})
})
```

- 自然尺寸的子元素按 `Align`（水平）与 `Justify`（垂直）定位，支持 `Margin`、`Percent`、`Min/Max` 与 `AlignSelf`。
- 需要铺满某一层的子元素显式调用 `.Fill()`。
- 绘制顺序与命中测试顺序一致：后声明的子元素在上层。

## 文本度量与行高

- 原生后端使用 CoreText 测量单行文本的宽度、ascent 与 descent；布局与绘制共用同一度量结果。
- 无窗口 `Tester` 使用确定性的启发式度量，保证测试在不同机器上结果一致。
- 单行 `Text` 默认字号来自 `Theme.Metrics.FontSizeBody`（14 pt），自然行高为 `ceil(ascent + descent)`。多行 `Wrap` 与 `TextArea` 的行高取 `max(ceil(ascent+descent), Theme.Metrics.LineHeight)`（`LineHeight` 默认 0，即完全由字体度量决定），自然高度、绘制、滚动范围、光标/选区与 IME 命中矩形共用同一行高。

## 根节点规则

窗口的合成根节点总是占据整个窗口内容区，并纵向排列顶层控件。作为视图唯一的顶层元素时：

- `ui.Column()`、`ui.Flow()` 默认会被拉伸到窗口宽度（交叉轴 `AlignStretch`）；显式 `.Width(v)` 或 `Percent` 宽度以自身宽度设置为准。
- 顶层容器的高度仍由自然高度或显式 `Height` 决定；只有调用 `.Fill()` / `.FillHeight()` 或固定高度才占满窗口高度。
- `ui.Stack()` 在根节点下同样会被横向拉伸，需要显式设置 `.Width()` 或 `.Height()` 时以自身设置为准。
