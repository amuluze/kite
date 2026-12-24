---
title: "Column 列"
description: "纵向排列子元素，支持间距、内边距、对齐与填充剩余高度。"
---

Column() 创建纵向容器，子元素通过 .Children(func(){ ... }) 添加。宽度与高度默认 Auto（由内容决定），调用 .Fill() 可以占满父容器；主轴（高度）上的 Fill 子元素会与 Spacer 一起均分剩余空间。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 基础纵向布局

标题、说明、分隔线与操作按钮从上到下排列，间距由 Gap 控制。

```go
ui.Column().Pad(20).Gap(10).Children(func() {
	ui.Text("Account").Bold()
	ui.Text("Signed in as Kite").Foreground(ui.ThemeMuted)
	ui.Divider()
	ui.PrimaryButton("Sign out").OnClick(func() {
		// 处理退出登录
	})
})
```

### 占满窗口并拉伸子元素

页面容器使用 Fill()；输入框与按钮使用 FillWidth() 横向铺满。

```go
name := ui.NewSignal("Kite")

ui.Column().Fill().Pad(24).Gap(14).Children(func() {
	ui.Text("Settings").FontSize(26).Bold()
	ui.Text("Update your display name.").FontSize(12).Foreground(ui.ThemeMuted)
	ui.TextInput(name).FillWidth()
	ui.PrimaryButton("Save").FillWidth()
})
```

## 布局与规则

- 默认交叉轴对齐为 AlignStart，子元素保持自身宽度；使用 .Align(ui.AlignStretch) 或 .FillWidth() 可让子元素横向撑满。
- 子元素的 .Fill() / .FillHeight()（无 `Basis` 时隐式 Grow=1）与 Spacer() 一起分配主轴剩余空间；容器主轴模式非 `DimAuto`（或为合成根节点）时弹性子项才扩展。`Grow`/`Shrink`/`Basis`/`NoShrink` 与 `Min*`/`Max*` 参与两阶段 Flex；`DimFixed` 高度默认不收缩，垂直主轴只受显式 `MinHeight` 夹取。`Margin` 在子项外框之外计入总高。详见 [布局](/docs/layout/)。
- 作为视图顶层元素时，Column 会被根容器拉伸到窗口宽度；只有调用 .Fill() 才会同时占满高度。
- 默认内边距与间距为 0；未显式 `.FontSize` 的字号取 `Theme.Metrics.FontSizeBody`（14 pt），前景色取主题 Text token。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Column | `func Column() *Node` | 创建一个纵向容器节点，子元素从上到下排列。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Children | `func (n *Node) Children(fn func()) *Node` | 在当前容器上下文内执行 fn，期间创建的控件自动按顺序追加为子元素。 |
| Pad / PadXY | `func (n *Node) Pad(v float64) *Node · PadXY(x, y float64) *Node` | 设置四边内边距或水平/垂直内边距。 |
| Gap | `func (n *Node) Gap(v float64) *Node` | 设置相邻子元素之间的间距。 |
| Align / Justify | `func (n *Node) Align(a AlignMode) *Node · Justify(j JustifyMode) *Node` | 设置交叉轴对齐与主轴分布。 |
| Fill / FillWidth / FillHeight | `func (n *Node) Fill() *Node · FillWidth() *Node · FillHeight() *Node` | 设置尺寸为填充父容器；Fill 同时设置宽高并带隐式主轴 Grow=1。 |
| Min/Max 约束 | `func (n *Node) MinWidth(v any) *Node · MaxWidth(v any) *Node · MinHeight(v any) *Node · MaxHeight(v any) *Node` | 设置外框最小/最大尺寸（含 `ui.Percent` 或响应式值），`Dim{}` 清除。 |
| Margin | `func (n *Node) Margin(v float64) *Node · MarginXY(x, y float64) *Node · MarginLTRB(l, t, r, b float64) *Node` | 设置外框之外的 Margin（外占位推进，避免相邻重叠）。 |
| Flex 权重与单项对齐 | `func (n *Node) Grow(weight ...float64) *Node · Shrink(weight ...float64) *Node · NoShrink(on ...bool) *Node · Basis(v Dim) *Node · AlignSelf(a AlignMode) *Node` | 链式 Flex 基础尺寸与伸缩权重、单项交叉轴对齐覆盖。 |

## 相关组件

- [Row 行](/components/row/)
- [Stack 叠层](/components/stack/)
- [Spacer 弹性留白](/components/spacer/)
