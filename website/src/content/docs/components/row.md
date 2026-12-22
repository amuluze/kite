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
	ui.Text("Volume").Foreground(ui.DefaultTheme.Muted)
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

- 主轴（宽度）上的 .FillWidth() 子元素与 Spacer() 均分剩余宽度；JustifySpaceBetween 也可以在子元素之间分配空隙。
- 交叉轴对齐默认 AlignStart；常用 .Align(ui.AlignCenter) 做垂直居中，.FillHeight() 让子元素占满行高。
- 行内子元素宽度默认为自然尺寸；文本长度变化时布局会在下一帧重新测量。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Row | `func Row() *Node` | 创建一个横向容器节点，子元素从左到右排列。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Children | `func (n *Node) Children(fn func()) *Node` | 在当前容器上下文内创建子元素。 |
| Gap | `func (n *Node) Gap(v float64) *Node` | 设置子元素之间的水平间距。 |
| Align / Justify | `func (n *Node) Align(a AlignMode) *Node · Justify(j JustifyMode) *Node` | 设置交叉轴（垂直）对齐与主轴分布。 |
| Width / Height / FillWidth | `func (n *Node) Width(v any) *Node · Height(v any) *Node · FillWidth() *Node` | 设置固定尺寸或填充；Width 接受 float64、int、Dim 或字符串 "fill"。 |

## 相关组件

- [Column 列](/components/column/)
- [Spacer 弹性留白](/components/spacer/)
- [Stack 叠层](/components/stack/)
