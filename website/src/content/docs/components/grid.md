---
title: "Grid 等宽网格"
description: "固定列数、等宽列与隐式自动行的二维网格容器，适合表单、设置项与按钮面板。"
---

`Grid(columns)` 创建固定列数的等宽网格容器：子项按源码顺序逐行填入单元格，列宽相等、行高由该行最高子项决定。需要线性排列或横向换行时使用 [Row](/components/row/)、[Column](/components/column/) 或 [Flow](/components/flow/)。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 两列表单

```go
ui.Grid(2).Gap(12).Children(func() {
	ui.Text("Name")
	ui.TextInput(ui.NewSignal(""))
	ui.Text("Email")
	ui.TextInput(ui.NewSignal(""))
})
```

### 三等宽按钮（拉伸到单元格宽度）

```go
ui.Grid(3).Width(360).Gap(8).Align(ui.AlignStretch).Children(func() {
	ui.Button("New").OnClick(func() {})
	ui.Button("Open").OnClick(func() {})
	ui.Button("Save").OnClick(func() {})
})
```

## 布局与规则

- **等宽列与自动行**：`columns` 必须 ≥ 1（否则构造期 panic）。在受限宽度下，内容区宽度扣除 `Gap × (columns − 1)` 后均分给各列；子项按行优先（row-major）填入，`行数 = ⌈子项数 / columns⌉`。每行高度取该行子项外框高度（含上下 `Margin`）的最大值；不存在空行的额外高度，末尾不完整行只由已有子项决定高度。
- **可用宽度**：受限宽度下 `Grid` 按父内容区可用宽度等分列（默认铺满可用宽度，可用 `Width`/`MinWidth`/`MaxWidth` 约束）；在横向 `Scroll` 等无界主轴上，列宽取最宽子项的自然外宽。
- **间距与边距**：`Gap` 同时是列间距与行间距；`Padding` 作用于网格内容区外沿；子项 `Margin` 占用各自单元格内部空间，单元格可用宽高分别扣除左右/上下 Margin。
- **对齐与填充**：`Align` / 子项 `AlignSelf` 控制子项在单元格内的水平对齐；`AlignStretch` 会把 `Width` 为 `Auto` 的子项拉伸到单元格可用宽度（显式 `Width`、`Percent` 或 `FillWidth` 优先）。`Height` 的 `Fill` / `Percent` 相对所在行可用高度解析，`Auto` 高度保持自然高度。网格自身获得额外高度时，`JustifyStart` / `JustifyCenter` / `JustifyEnd` / `JustifySpaceBetween` / `JustifyAround` / `JustifyEvenly` 用于分配行与行之间的剩余空间。
- **动态片段**：`Show` / `Each` 是布局透明片段，内部子项直接参与网格单元格计数；分支显隐或行数变化后会立即重新按顺序填空格。
- **非目标**：不支持跨列/跨行单元格、按列单独设宽、自动 `auto-fit`/响应式列数；网格不是虚拟化容器，大量行应使用 `Scroll` 与 [List](/components/list/)。
- **性能**：布局只遍历子项两次（行高测量与放置），复用节点测量缓存与父容器布局脏标记路径，不引入额外堆分配或常驻定时器。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Grid | `func Grid(columns int) *Node` | 创建固定列数的等宽网格容器；`columns < 1` 时构造期 panic。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Gap | `func (n *Node) Gap(v float64) *Node` | 设置列间距与行间距；响应式间距用 `.Style(ui.Gap(sig))`。 |
| Align / AlignSelf / Justify | `func (n *Node) Align(a AlignMode) *Node · func (n *Node) AlignSelf(a AlignMode) *Node · func (n *Node) Justify(j JustifyMode) *Node` | 单元格内水平对齐、单项覆盖与网格额外高度时行的垂直分配。 |
| Width / Height / Fill | `func (n *Node) Width(v any) *Node · func (n *Node) Height(v any) *Node · func (n *Node) Fill() *Node` | 设置网格容器尺寸；`Grid` 默认按可用宽度均分列。 |

## 相关组件

- [Column 列](/components/column/)
- [Row 行](/components/row/)
- [Flow 横向换行](/components/flow/)
- [Stack 叠层](/components/stack/)
