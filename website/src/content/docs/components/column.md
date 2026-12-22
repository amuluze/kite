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
	ui.Text("Signed in as Kite").Foreground(ui.DefaultTheme.Muted)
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
	ui.Text("Update your display name.").FontSize(12).Foreground(ui.DefaultTheme.Muted)
	ui.TextInput(name).FillWidth()
	ui.PrimaryButton("Save").FillWidth()
})
```

## 布局与规则

- 默认交叉轴对齐为 AlignStart，子元素保持自身宽度；使用 .Align(ui.AlignStretch) 或 .FillWidth() 可让子元素横向撑满。
- 子元素的 .Fill() / .FillHeight() 与 Spacer() 一起参与主轴剩余空间分配；容器自身需要确定高度（.Fill() 或固定高度）后才有多余空间。
- 作为视图顶层元素时，Column 会被根容器拉伸到窗口宽度；只有调用 .Fill() 才会同时占满高度。
- 默认内边距与间距为 0；字号默认 14 pt，前景色取主题 Text token。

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
| Fill / FillWidth / FillHeight | `func (n *Node) Fill() *Node · FillWidth() *Node · FillHeight() *Node` | 设置尺寸为填充父容器；Fill 同时设置宽高。 |

## 相关组件

- [Row 行](/components/row/)
- [Stack 叠层](/components/stack/)
- [Spacer 弹性留白](/components/spacer/)
