---
title: "Show 条件渲染"
description: "按布尔条件选择分支；条件变化时重建分支并释放旧绑定。"
---

Show(cond, then, otherwise...) 只在条件选中的分支创建子元素，是一个**布局透明片段**（类似 CSS `display: contents`）：分支子节点直接参与最近的非动态父容器（Row / Column / Stack / Scroll 等）的主轴方向与 `Gap`。cond 可以是 bool、*Signal[bool]、*Memo[bool] 或 func() bool。条件变化时先释放旧分支的 Effect、Memo、订阅与 `OnCleanup` 回调，再运行新分支的构建函数并触发布局重算。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### if / else 分支

复选框控制下方显示启用说明还是禁用说明。

```go
enabled := ui.NewSignal(false)

ui.Column().Gap(10).Children(func() {
	ui.Checkbox(enabled, "Enable extra option")
	ui.Show(enabled, func() {
		ui.Text("Extra option is enabled.").Foreground(ui.ThemeAccent)
	}, func() {
		ui.Text("Extra option is disabled.").Foreground(ui.ThemeMuted)
	})
})
```

### 只有 then 分支

省略 otherwise 时，条件为假会让容器保持为空、高度为 0。

```go
showError := ui.NewSignal(true)

ui.Column().Gap(10).Children(func() {
	ui.Button(func() string {
		if showError.Get() {
			return "Hide error"
		}
		return "Show error"
	}).OnClick(func() {
		showError.Update(func(v bool) bool { return !v })
	})
	ui.Show(showError, func() {
		ui.Text("Please check the form and try again.").Foreground(ui.ThemeError)
	})
})
```

## 键盘与状态

- 条件变化会重建整个分支：分支内创建的绑定、Memo、Effect 与 `OnCleanup` 回调会被释放；需要跨切换保留的状态请在视图函数外创建信号。
- 初始条件为 false 且未提供 otherwise 时，Show 不产出布局子项；在父容器中既不占高度/宽度，也不额外占用父 `Gap`。
- Show 的返回节点 `Bounds()` 是当前分支所有可见子节点外框的并集（无子节点时为零值矩形），`.Key(k)` 可用于 Tester 查找该节点；分支内的多个子元素各自平铺进父布局，不会为它们额外建立一层纵向排列盒。
- **v0.1.0 行为变更与迁移**：早期快照曾把 Show 当作一个纵向包裹容器。v0.1.0 起改为布局透明片段：若之前依赖 `Show(...).Gap(...)` 或 `Show(...).Pad(...)` 在分支内部排布，请把 `Column()`/`Row()` 显式放进 `then` 分支内部并设置样式；若之前在 `Row` 中放含多个子项的 `Show` 导致子项竖排，v0.1.0 起会自然横向平铺。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Show | `func Show[V BoolValue](cond V, then func(), otherwise ...func()) *Node` | 创建条件容器；cond 为 true 时运行 then，否则运行可选的 otherwise。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Key / Style（通用节点方法） | `func (n *Node) Key(k string) *Node · Style(attrs ...Attr) *Node` | Key 可用于 Tester 查找片段节点；分支的 Padding/Gap/Width/Height 等布局样式请设在分支内部的显式容器上，而非依赖 Show 外层包裹盒。 |

## 相关组件

- [Checkbox 复选框](/components/checkbox/)
- [Button 按钮](/components/button/)
- 按键动态子树与异步分支构建说明见 [编程模型](/docs/programming-model/)
