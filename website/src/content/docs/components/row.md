---
title: "Row 行"
description: "横向排列子元素，支持间距、垂直居中与两端对齐。"
---

Row() 创建横向容器，主轴为宽度。子元素从左到右排列；FillWidth() 或 Spacer() 会分配剩余宽度，Align 控制子元素在交叉轴（高度）上的对齐方式。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 按钮与标签成行

标签、输入控件与数值在一行内垂直居中排列。

```go
volume := ui.NewSignal(40.0)

ui.Row().Gap(10).Align(ui.AlignCenter).Children(func() {
	ui.Text("Volume").Foreground(ui.ThemeMuted)
	ui.Slider(volume, 0, 100).Width(160)
	ui.Textf("%.0f", volume).Width(32)
})
```

### 两端对齐

Spacer() 占据剩余宽度，把操作控件推到行末尾。

```go
autoSave := ui.NewSignal(true)

ui.Row().FillWidth().Align(ui.AlignCenter).Children(func() {
	ui.Text("Auto-save")
	ui.Spacer()
	ui.Checkbox(autoSave, "Enabled")
})
```

## 布局与规则

- 主轴（宽度）上的 .FillWidth() 子元素（无 `Basis` 时）与 Spacer() 均分剩余宽度；`JustifySpaceBetween`/`JustifyAround`/`JustifyEvenly` 按 slack 分配子项间距。
- `Row()` **不隐式换行**：空间不足时弹性项按 `Shrink×Basis` 收缩，`DimFixed` 默认保持宽度；需要标签流/自适应多行时使用 [Flow 横向换行](/components/flow/)（规则亦见 [布局](/docs/layout/)）。横向收缩自动最小宽（`min-width:auto`）对 Button/单行 Text 取内容宽、Wrap 取最长单词宽、Scroll 取 0（显式 `MinWidth` 覆盖该自动下限）。
- 子项支持 `Margin`（外占位不重叠）、`Percent` 宽度（有界主轴）、`Min/Max` 与 `AlignSelf`（覆盖行内单项的垂直对齐）。
- 交叉轴对齐默认 AlignStart；常用 .Align(ui.AlignCenter) 做垂直居中，.FillHeight() 让子元素占满行高。
- 行内子元素宽度默认为自然尺寸；文本长度变化时布局会在下一帧重新测量。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Row | `func Row() *Node` | 创建一个横向不换行容器节点，子元素从左到右排列。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Children | `func (n *Node) Children(fn func()) *Node` | 在当前容器上下文内创建子元素。 |
| Gap | `func (n *Node) Gap(v float64) *Node` | 设置子元素之间的水平间距。 |
| Align / Justify | `func (n *Node) Align(a AlignMode) *Node · Justify(j JustifyMode) *Node` | 设置交叉轴（垂直）对齐与主轴分布。 |
| Width / Height / FillWidth | `func (n *Node) Width(v any) *Node · Height(v any) *Node · FillWidth() *Node` | 设置固定尺寸、填充或 `Percent` 百分比；Width 字符串仅接受 `"fill"`。 |
| Min/Max 与 Margin | `func (n *Node) MinWidth(v any) *Node · MaxWidth(v any) *Node · Margin(v float64) *Node · MarginXY(x, y float64) *Node` | 设置外框最小/最大宽度与外占位 Margin。 |
| Flex 与 AlignSelf | `func (n *Node) Grow(weight ...float64) *Node · Shrink(weight ...float64) *Node · Basis(v Dim) *Node · AlignSelf(a AlignMode) *Node` | 弹性伸缩权重、Basis 与单项交叉轴对齐。 |

## 相关组件

- [Column 列](/components/column/)
- [Flow 横向换行](/components/flow/)
- [Spacer 弹性留白](/components/spacer/)
- [Stack 叠层](/components/stack/)
