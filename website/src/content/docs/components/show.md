---
title: "Show 条件渲染"
description: "按布尔条件选择分支；条件变化时重建分支并释放旧绑定。"
---

Show(cond, then, otherwise...) 只在条件选中的分支创建子元素。cond 可以是 bool、*Signal[bool]、*Memo[bool] 或 func() bool。条件变化时销毁旧分支的绑定与效果，再运行新分支的构建函数并触发布局重算。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### if / else 分支

复选框控制下方显示启用说明还是禁用说明。

```go
enabled := ui.NewSignal(false)

ui.Column().Gap(10).Children(func() {
	ui.Checkbox(enabled, "Enable extra option")
	ui.Show(enabled, func() {
		ui.Text("Extra option is enabled.").Foreground(ui.DefaultTheme.Accent)
	}, func() {
		ui.Text("Extra option is disabled.").Foreground(ui.DefaultTheme.Muted)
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
		ui.Text("Please check the form and try again.").Foreground(ui.DefaultTheme.Error)
	})
})
```

## 键盘与状态

- 条件变化会重建整个分支：分支内创建的绑定与 Memo 会被释放；需要跨切换保留的状态请在视图函数外创建信号。
- 初始条件为 false 且未提供 otherwise 时，Show 不创建子元素，布局高度为 0。
- 分支构建函数内使用 .Children 风格的控件构造即可自动挂到 Show 容器；分支重建后布局脏标记会触发下一次绘制重算。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Show | `func Show[V BoolValue](cond V, then func(), otherwise ...func()) *Node` | 创建条件容器；cond 为 true 时运行 then，否则运行可选的 otherwise。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Key / Style（通用节点方法） | `func (n *Node) Key(k string) *Node · Style(attrs ...Attr) *Node` | Show 返回普通容器节点，可继续设置 Gap、Padding 等布局样式；注意重新渲染分支不会重置容器自身样式。 |

## 相关组件

- [Checkbox 复选框](/components/checkbox/)
- [Button 按钮](/components/button/)
