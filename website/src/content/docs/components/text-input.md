---
title: "TextInput 输入框"
description: "绑定字符串信号的单行输入框，支持聚焦、编辑与 Enter 提交。"
---

TextInput(value)（别名 TextField）把单行输入框绑定到 *Signal[string]。点击后获得焦点并显示光标；键入、Backspace / Delete、左右方向键、Home / End 会更新信号，布局与绘制自动跟随。按 Enter 触发 OnSubmit。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 双向绑定

输入框与 Textf 读取同一个信号，输入时问候语实时更新。

```go
name := ui.NewSignal("Kite")

ui.Column().Gap(8).Children(func() {
	ui.Text("Name").FontSize(12).Foreground(ui.DefaultTheme.Muted)
	ui.TextInput(name).Key("name").FillWidth()
	ui.Textf("Hello, %s!", name)
})
```

### 按 Enter 提交

OnSubmit 在输入框聚焦时按 Enter 触发；外部按钮也可以读取同一个信号。

```go
query := ui.NewSignal("")
submitted := ui.NewSignal(0)

ui.Column().Gap(10).Children(func() {
	ui.Row().Gap(8).Children(func() {
		ui.TextInput(query).FillWidth().OnSubmit(func() {
			submitted.Update(func(v int) int { return v + 1 })
		})
		ui.Button("Submit").OnClick(func() {
			submitted.Update(func(v int) int { return v + 1 })
		})
	})
	ui.Textf("Submitted %d times", submitted).FontSize(12).Foreground(ui.DefaultTheme.Muted)
})
```

## 键盘与状态

- 点击输入框聚焦并显示光标；Left / Right 移动光标，Home / End 移到首尾，Backspace / Delete 删除字符，Tab 切换焦点，Escape 失焦。
- 值为单个字符串信号；目前没有占位符、禁用、密码掩码、文本选中或滚动长文本 API（当前边界）。
- 多行文本、IME 组合输入与剪贴板快捷键（⌘C / ⌘V）尚未接入；键入内容来自系统 keyDown 的 characters。
- 输入框默认内边距 9×7 pt、6 pt 圆角、Field 背景与 1 pt Border 边框；聚焦时边框变为 Focus。

## API

### 函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| TextInput | `func TextInput(value *Signal[string]) *Node` | 创建绑定到字符串信号的单行输入框。 |
| TextField | `func TextField(value *Signal[string]) *Node` | TextInput 的别名。 |

### 方法与样式

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| OnSubmit | `func (n *Node) OnSubmit(fn func()) *Node` | 设置聚焦状态下按 Enter 的回调。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；无窗口测试可用 Tester.ClickKey 聚焦后 Type。 |
| FillWidth / Width | `func (n *Node) FillWidth() *Node · Width(v any) *Node` | 自然宽度约 200 pt；通常使用 FillWidth() 撑满表单宽度。 |

## 相关组件

- [Text 文本](/components/text/)
- [Checkbox 复选框](/components/checkbox/)
- [Button 按钮](/components/button/)
