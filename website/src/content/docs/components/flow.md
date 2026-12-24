---
title: "Flow 横向换行"
description: "横向排列子元素并在宽度不足时自动折行，适合标签流、筛选按钮组与自适应选项区。"
---

Flow() 创建横向换行容器：子元素从左到右排列，当前行放不下下一项外宽（含左右 Margin）与 `Gap` 时另起一行。需要单行不折行时使用 [Row](/components/row/)。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 自动折行的按钮组

```go
ui.Flow().Width(280).Gap(8).Children(func() {
	ui.Button("All").Margin(2)
	ui.Button("Active").Margin(2)
	ui.Button("Archived").Margin(2)
	ui.PrimaryButton("Apply").Margin(2)
})
```

### 行内垂直居中对齐

同一行内较高的子项决定该行高度，较矮的子项按 `Align` 或自身 `AlignSelf` 在行内对齐。

```go
ui.Flow().Width(240).Gap(10).Align(ui.AlignCenter).Children(func() {
	ui.Button("Small").Height(28)
	ui.Button("Tall control").Height(40)
	ui.Wrap("Short tag").AlignSelf(ui.AlignEnd)
})
```

## 布局与规则

- **换行规则**：按子项 `Width`（固定点、`Percent` 相对 Flow 内容宽、或自然宽，经 `MinWidth`/`MaxWidth` 夹取）加上左右 `Margin` 计算外宽；加入下一项外宽与前面 `Gap` 后超过内容区宽度且当前行非空时换行。宽于整行的单项独占一行。
- **`Row` 与 `.Flow(on)` 的区别**：`Row()` 永不隐式换行；`Flow()` 直接开启换行；普通 `Column`/`Row` 等容器可用链式 `.Flow(true)` 开启或用 `.Flow(false)` 关闭水平换行（开启时方向切为水平）。
- **间距与尺寸**：`Gap` 同时作为同一行内的列间距和相邻行之间的垂直间距；子项 `Margin` 在 `Bounds()` 外框之外计入占位，相邻正 Margin 不重叠。Flow 的 `Auto` 自然高度包含全部折行后的行高与行间距。
- **对齐与分布**：每行高度取该行子项外高的最大值；`Align`（或单项 `AlignSelf`）控制行内垂直对齐，`AlignStretch` 会把 `Height` 为 `Auto` 的子项拉伸到行高减上下 Margin。`JustifyStart` / `JustifyCenter` / `JustifyEnd` 决定每行整体在内容区水平方向上的起点。
- **非目标**：Flow 行内不做 `Grow` 剩余空间分配（需要伸缩请用普通 `Row`），也不做虚拟化回收；超大量列表应使用滚动容器并在后续虚拟列表版本评估。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Flow | `func Flow() *Node` | 创建水平方向、开启换行的容器节点，默认字号取 `Theme.Metrics.FontSizeBody`。 |
| Node.Flow | `func (n *Node) Flow(on ...bool) *Node` | 在 box 容器上开启（无参或 `true`）或关闭（`false`）水平换行；开启时方向设为水平并触发布局重排。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Gap | `func (n *Node) Gap(v float64) *Node` | 同时设置行内列间距与行间垂直间距；响应式间距用 `.Style(ui.Gap(sig))`。 |
| Align / Justify | `func (n *Node) Align(a AlignMode) *Node · Justify(j JustifyMode) *Node` | 设置行内交叉对齐与行水平起点（JustifyStart/Center/End 定位行整体）。 |
| Width / Height / Fill | `func (n *Node) Width(v any) *Node · Height(v any) *Node · Fill() *Node` | 设置 Flow 容器尺寸；宽度为 Auto 时作为根节点子项会被横向拉伸到窗口宽度。 |
| 子项 Margin / Min / Percent | `func (n *Node) Margin(v float64) *Node · MinWidth(v any) *Node · Width(v any) *Node` | 子项外边距、最小宽度约束与宽度百分比作用于 Flow 折行计算。 |

## 相关组件

- [Row 行（不换行）](/components/row/)
- [Column 列](/components/column/)
- [Spacer 弹性留白](/components/spacer/)
