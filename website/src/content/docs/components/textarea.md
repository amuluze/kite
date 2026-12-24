---
title: "TextArea 多行输入"
description: "绑定字符串信号的多行输入框，支持换行编辑、上下行光标移动、内部滚动与 Cmd/Ctrl+Enter 提交。"
---

`TextArea(value)` 把多行输入框绑定到 `*Signal[string]`。通过键盘聚焦时光标位于文本末尾；点击会在指针所在行与最近字符边界放置光标，按住拖动可跨行扩展选区。键入字符、Backspace / Delete、左右方向键与上下行移动会更新信号。`Enter` 插入换行，`Cmd+Enter` / `Ctrl+Enter`（macOS 上也可用控制键）触发 `OnSubmit`；长行按内容区域裁剪，固定高度下内容随光标自动纵向滚动。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go) · [编辑逻辑（ui/engine.go）](https://github.com/amuluze/kite/blob/main/ui/engine.go)

## 示例

```go
draft := ui.NewSignal("第一行\n第二行")
sent := ui.NewSignal(0)

ui.Column().Gap(8).Children(func() {
	ui.TextArea(draft).Key("draft").Width(320).Height(96).OnSubmit(func() {
		sent.Update(func(v int) int { return v + 1 })
	})
	ui.Textf("提交次数: %d", sent).FontSize(12)
})
```

不设置宽高时，`TextArea` 的自然外宽固定为 220 pt（长行裁剪在内容区，不会因长文本横向撑宽并挤压兄弟控件），自然高度随行数增加（最小内容高度 60 pt）。需要表单宽度时使用 `FillWidth()` 或 `Width(...)`；设置 `Height(...)` 或 `.FillHeight()` 后，超出内容区域的行会在输入区内部滚动，支持**纵向与横向滚轮/触控板滚动**以及程序化 `ScrollTo` / `ScrollToX`。手动滚动只移动视口、不移动光标也不会被布局弹回；当焦点移动、键入、点击定位或输入法预编辑需要显示光标时，会自动重新滚动到光标可见位置。需要同时换行并显示大量文本时优先使用 `TextArea` 编辑，展示静态长文本请用 `Wrap`。

## 键盘与状态

| 按键 | 行为 |
| --- | --- |
| 可打印字符 | 插入到光标位置并更新绑定的信号。 |
| `Enter` | 插入 `\n`。 |
| `Cmd/Ctrl + Enter` | 触发 `OnSubmit`，不插入换行。 |
| `Backspace` / `Delete` | 删除光标前 / 后的字符（包括换行）。 |
| `Left` / `Right` | 跨行移动光标一个 rune。 |
| `Up` / `Down` | 移到上一行 / 下一行并尽量保持列。 |
| `Home` / `End` | 移到当前行首 / 行尾。 |
| `Option + Left/Right` | 按词移动光标。 |
| `Cmd + Left/Right` | 移到当前行首 / 行尾。 |
| `Cmd + Up/Down` | 移到文档开头 / 末尾。 |
| `Option + Backspace/Delete` | 按词删除光标前 / 后的文本。 |
| `Cmd + Backspace/Delete` | 删除到当前行首 / 行尾。 |
| `Shift` 加方向 / 行首尾 / 词移动键，或 `Shift+点击` | 扩展或收缩选区（Shift+点击从当前锚点扩展到点击位置，随后按住拖动保持锚点）；选区跨行高亮。 |
| `Cmd/Ctrl + Z` | 撤销文本编辑（含 IME 提交，最多 100 步）。 |
| `Shift + Cmd + Z`、`Cmd/Ctrl + Y` | 重做文本编辑。 |
| `Cmd/Ctrl + A` | 全选。 |
| `Cmd/Ctrl + C / X / V` | 复制、剪切、粘贴选区或光标位置；通过 `Engine.SetClipboard` 注入。 |
| 点击 / 拖拽 | 单击在对应行与字符边界放置光标，双击选词、三击选整行（含换行符）；按住拖动或双击/三击后继续拖动按字符、词、行粒度扩展选区；拖出内容区会夹紧到首尾行。 |
| `Tab` | 焦点在 Button、TextInput、TextArea、Checkbox、Switch、Select、Tabs、Slider 之间移动（Progress 不参与焦点链）。 |
| `Escape` | 失焦。 |
| 点击空白区域 | 清除焦点。 |

## 占位提示

调用 `.Placeholder("请输入内容…")` 后，当文本为空且没有正在进行的输入法预编辑时，在内容区首行起用 `Muted` 令牌颜色绘制提示文字；多行提示逐行排列并遵循 `TextAlign`。提示文字固定在内容区顶部（即使视口此前手动滚过也不随滚动偏移移出），位于内容区 `OpClip` 裁剪内，并随主题切换立即更新颜色。输入任意字符、写入非空信号或进入 IME 预编辑都会隐藏提示，清空后恢复；提示文字不参与自然尺寸计算，也不会改写文本信号。

## 行为与边界

- 没有软换行：每行对应显式 `\n`，超宽行被内容区域裁剪但可通过横向滚轮、触控板横滑或 `ScrollToX` 查看；不绘制 `TextArea` 内部可见滚动条（外层 `Scroll` 的叠加滚动条不受影响）。手动滚轮在内容到顶/到底或对应方向无溢出后会向祖先可滚动容器传递；`ScrollTo` / `ScrollToX` 只改偏移不移动光标，下一次光标导航（含在边界重复按方向键）会重新把光标滚入视口。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时忽略点击、键盘、提交与焦点，文本与边框绘制为 Muted 灰化样式。
- 支持选区、Cmd/Ctrl+A/C/X/V 剪贴板快捷键与 IME 预编辑/提交；原生层已支持 `replacementRange` 精确区间替换与预编辑内部局部子选区（UTF-16 组合文本坐标，经 `SetMarkedTextRange`/`CommitTextRange` 进入引擎），无窗口测试可直接调用对应 `Engine` 方法验证；支持空值占位提示 `.Placeholder(text)`。
- 输入框默认内边距 9×7 pt、默认圆角取 `Theme.Metrics.RadiusControl`（6 pt）、默认字号取 `FontSizeBody`（14 pt）、Field 背景与 1 pt Border 边框；聚焦时边框变为 Focus。多行行高为 `max(ceil(ascent+descent), Theme.Metrics.LineHeight)`（`LineHeight` 默认 0 自动），自然高度、绘制、滚动范围、光标/选区与 IME 候选定位矩形共用同一行高。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| TextArea | `func TextArea(value *Signal[string]) *Node` | 创建绑定字符串信号的多行输入框。 |
| ScrollTo / ScrollOffset | `func (n *Node) ScrollTo(offset float64) *Node · ScrollOffset() float64` | 设置（夹取到纵向滚动范围）或读取 TextArea 的纵向滚动偏移，不移动光标。 |
| ScrollToX / ScrollXOffset | `func (n *Node) ScrollToX(offset float64) *Node · ScrollXOffset() float64` | 设置（夹取到横向滚动范围）或读取 TextArea 的横向滚动偏移，不移动光标。 |
| Placeholder | `func (n *Node) Placeholder(text string) *Node` | 设置内容为空且没有输入法预编辑时绘制的 `Muted` 提示文字（支持多行与 TextAlign，固定在内容区顶部，随内容区裁剪；不影响 TextArea 自然尺寸；其他类型节点忽略）。 |
| OnSubmit | `func (n *Node) OnSubmit(fn func()) *Node` | 设置 Cmd/Ctrl+Enter 提交回调。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；Tester 可用 ClickKey 聚焦后 Type / Press。 |

## 相关组件

- [TextInput 输入框](/components/text-input/)
- [Wrap 自动换行文本](/components/wrap/)
- [Scroll 滚动容器](/components/scroll/)
