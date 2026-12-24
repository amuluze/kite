---
title: "TextInput 输入框"
description: "绑定字符串信号的单行输入框，支持聚焦、编辑与 Enter 提交。"
---

TextInput(value)（别名 TextField）把单行输入框绑定到 *Signal[string]。点击后在指针最近的字符边界放置光标并显示插入光标，按住拖动可扩展选区；双击选中单词、三击选中整行，从双击或三击状态拖动会按词或按行扩展选区；键入、Backspace / Delete、左右方向键、Home / End 会更新信号，布局与绘制自动跟随。固定宽度或拉伸后的窄宽度下，超出内容区的文本会被裁剪，聚焦时随光标与 IME 预编辑自动水平滚动。按 Enter 触发 OnSubmit。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go)

## 示例

### 双向绑定

输入框与 Textf 读取同一个信号，输入时问候语实时更新。

```go
name := ui.NewSignal("Kite")

ui.Column().Gap(8).Children(func() {
	ui.Text("Name").FontSize(12).Foreground(ui.ThemeMuted)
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
	ui.Textf("Submitted %d times", submitted).FontSize(12).Foreground(ui.ThemeMuted)
})
```

## 键盘与状态

- 点击输入框聚焦并在指针最近的字符边界放置光标，按住拖动扩展选区；双击选词，三击选整行，继续拖动按对应粒度扩展；Left / Right 移动光标，Home / End 移到首尾，Backspace / Delete 删除字符，Tab 切换焦点，Escape 失焦。
- 按住 Shift 加 Left / Right / Home / End 或 **Shift+点击** 扩展选区；选区绘制 `Accent` 25% 透明高亮，输入或删除会替换选区。
- Cmd/Ctrl+A 全选；Cmd/Ctrl+C / X / V 复制、剪切、粘贴（通过 `Engine.SetClipboard` 注入，macOS 使用 NSPasteboard）。单行输入框粘贴时把换行规范为空格。
- Option+Left/Right 按词移动光标，Option+Backspace/Delete 按词删除；Cmd+Left/Right 移到首尾，Cmd+Backspace/Delete 删除到光标前/后的全部内容；以上移动键与 Shift 组合扩展选区。
- Cmd/Ctrl+Z 撤销文本编辑，Shift+Cmd+Z、Cmd+Y 或 Ctrl+Y 重做（含 IME 提交；每个输入框最多保留 100 次文本变更）。外部代码直接写入绑定的 Signal 会清空撤销/重做历史并开始新分支。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时忽略点击、键盘与焦点，文本与边框绘制为 Muted 灰化样式，并级联到后代。
- 文本绘制、选区高亮、光标与预编辑下划线都裁剪在内容区内；聚焦时 `FocusedCaretRect` 同步扣除水平滚动偏移，失焦后滚动复位到开头显示文本首部。
- `.Placeholder("…")` 在值为空时绘制 `Muted` 提示文字，输入或外部写入非空文本后自动隐藏；它与正文共用内容区裁剪，失焦或聚焦时空值均可显示。
- `.Password()`（或 `.Password(true)`）启用圆点掩码并禁止复制/剪切密码到剪贴板，粘贴、撤销/重做与 IME 输入仍可用；`.Password(false)` 关闭掩码。掩码下点选、光标、水平滚动与候选窗位置均按圆点宽度计算，预编辑也不会泄露原始字符。
- 值为单个字符串信号；不需要手动维护横向滚动 API。需要透明背景、无边框的基底输入框自行加样式（如 `StyleWhen(Focused(), BorderWidth(...), ...)`）时使用 `TextFieldBase(value)`，它完整复用本页文本编辑与 IME 行为（见 [自定义组件](/docs/custom-components/)）。
- 多行编辑使用 [TextArea](/components/textarea/)；IME 组合输入通过 `NSTextInputClient` 显示预编辑文本并在提交时替换选区；键入内容来自系统 keyDown / IME。
- 输入框默认内边距 9×7 pt、默认圆角取 `Theme.Metrics.RadiusControl`（6 pt）、默认字号取 `FontSizeBody`（14 pt）、Field 背景与 1 pt Border 边框；聚焦时边框变为 Focus。显式 `.Radius`/`.FontSize` 不被 `SetTheme` 覆盖。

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
| Placeholder | `func (n *Node) Placeholder(text string) *Node` | 设置空值时显示的提示文本（TextInput 与 TextArea 通用）。 |
| Password | `func (n *Node) Password(mask ...bool) *Node` | 开启或关闭圆点掩码；无参数等价于 true。开启时禁用复制与剪切，保留粘贴与撤销/重做。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；无窗口测试可用 Tester.ClickKey 聚焦后 Type。 |
| FillWidth / Width | `func (n *Node) FillWidth() *Node · Width(v any) *Node` | 自然外宽固定 200 pt，不随输入文本、占位符或密码圆点宽度增长；超宽内容在内部水平滚动，通常使用 FillWidth() 撑满表单宽度。 |

## 相关组件

- [Text 文本](/components/text/)
- [Checkbox 复选框](/components/checkbox/)
- [Button 按钮](/components/button/)
