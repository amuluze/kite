---
title: "Stack 叠层"
description: "子元素共享同一区域重叠绘制，按声明顺序后者在上。"
---

Stack() 是 Overlay 方向的容器：所有子元素放置在父容器的内容区域内，默认从左上角开始，可用 Align / Justify 控制位置。未设置 .Fill() 的子元素保持自然尺寸。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 文字叠加在卡片上

底层 Column 填满区域提供背景与圆角，上层内容居中显示。

```go
ui.Stack().Width(240).Height(120).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Children(func() {
	ui.Column().Fill().Background(ui.ThemeSurface).Radius(12)
	ui.Column().Align(ui.AlignCenter).Gap(4).Children(func() {
		ui.Text("v0.1.0").FontSize(26).Bold()
		ui.Text("Kite").Foreground(ui.ThemeMuted)
	})
})
```

## 布局与规则

- 子元素按声明顺序依次绘制，最后的元素在最上层；点击命中测试同样优先最上层的可交互控件。
- Stack 不会自动为子元素分配剩余空间；需要铺满某层时显式调用 .Fill()。
- 适合做角标、加载遮罩与背景叠加；需要复杂相对定位时可在子层内嵌套 Column / Row 并设置 Padding。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Stack | `func Stack() *Node` | 创建一个叠层容器节点。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Width / Height / Fill | `func (n *Node) Width(v any) *Node · Height(v any) *Node · Fill() *Node` | 指定叠层区域尺寸；也可用 .Fill() 占据父容器的可用空间。 |
| Align / Justify | `func (n *Node) Align(a AlignMode) *Node · Justify(j JustifyMode) *Node` | 控制子元素在叠层区域内的交叉与主轴位置。 |
| 叠层项 Margin / Min / Percent | `func (n *Node) Margin(v float64) *Node · MinWidth(v any) *Node · AlignSelf(a AlignMode) *Node` | 叠层子项支持 `Margin` 偏移、`Width(ui.Percent(...))`/`Height(ui.Percent(...))` 百分比尺寸、`Min/Max` 夹取与 `AlignSelf` 覆盖对齐；Stack 主轴不做 Grow/Shrink。 |

## 相关组件

- [Column 列](/components/column/)
- [Row 行](/components/row/)
