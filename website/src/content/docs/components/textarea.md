---
title: "TextArea 多行输入"
description: "绑定字符串信号的多行输入框，默认软换行（.NoWrap() 切回不折行）、grapheme 簇光标移动、视口内行绘制与 Cmd/Ctrl+Enter 提交。"
---

`TextArea(value)` 把多行输入框绑定到 `*Signal[string]`。**从 v0.5.0 起默认开启软换行**（与 macOS `NSTextView` 默认一致）：超宽内容按内容区宽度自动折成视觉行，显式 `\n` 段落边界保留；调用 `.NoWrap()`（或 `.WrapLines(false)`）可切回不折行模式，超宽行按内容区裁剪并支持横向滚动。通过键盘聚焦时光标位于文本末尾；点击会在对应视觉行与最近 grapheme 簇边界放置光标，按住拖动可跨行扩展选区。`Enter` 插入换行，`Cmd+Enter` / `Ctrl+Enter` 触发 `OnSubmit`；固定高度下内容随光标自动纵向滚动。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go) · [软换行与视觉行映射（ui/textarea_wrap.go）](https://github.com/amuluze/kite/blob/main/ui/textarea_wrap.go) · [编辑逻辑（ui/engine.go）](https://github.com/amuluze/kite/blob/main/ui/engine.go)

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

不设置宽高时，`TextArea` 的自然外宽固定为 220 pt（不会横向撑宽挤压兄弟控件），自然高度按当前行高与视觉行数计算（最小内容高度 60 pt；软换行开启时包含折行产生的视觉行，`.NoWrap()` 时只计显式 `\n` 行数）。需要表单宽度时使用 `FillWidth()` 或 `Width(...)`；设置 `Height(...)` 或 `.FillHeight()` 后超出视口的内容在输入区内部滚动。`.NoWrap()` 模式下支持**纵向与横向滚轮/触控板滚动**与 `ScrollToX`；软换行开启且所有视觉行宽不超过内容宽时 `scrollXMax == 0` 不做横向滚动。手动滚动只移动视口、不移动光标也不会被布局弹回；当光标移动、键入、点击定位或输入法预编辑需要显示光标时，会自动按光标所在视觉行重新滚入视口。绘制场景只为视口内的视觉行生成 `OpText` 与可见选区矩形（长文档滚动时 `OpText` 数量只与视口高度相关）。展示只读静态长文本请用 `Wrap`。

## 键盘与状态

| 按键 | 行为 |
| --- | --- |
| 可打印字符 | 插入到光标位置并更新绑定的信号。 |
| `Enter` | 插入 `\n`。 |
| `Cmd/Ctrl + Enter` | 触发 `OnSubmit`，不插入换行。 |
| `Backspace` / `Delete` | 删除光标前 / 后的一个 **grapheme 簇**（UAX #29 扩展字素簇：emoji ZWJ 序列、旗帜对、组合音标整体删除，不会留下半个代理对或孤立组合符；无选中时也可删除换行）。 |
| `Left` / `Right` | 跨视觉行移动光标一个 grapheme 簇（不会停在组合音标或 ZWJ 序列内部）。 |
| `Up` / `Down` | 移到上一条 / 下一条**视觉行**并尽量保持行内横向位置（连续按上下方向键保持目标 X 位置）；在首尾视觉行停在行首/行尾。 |
| `Home` / `End` | 移到当前逻辑段落行首 / 行尾（`Cmd+Up`/`Cmd+Down` 或 `Cmd+Home`/`End` 移到文档首/尾）。 |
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
| `Tab` | 焦点在 Button、TextInput、TextArea、Checkbox、Switch、Select、Tabs、Slider、ColorPicker、List、含可点击链接的 RichText 链接组之间移动（Progress 不参与焦点链）。 |
| `Escape` | 失焦。 |
| 点击空白区域 | 清除焦点。 |

## 占位提示

调用 `.Placeholder("请输入内容…")` 后，当文本为空且没有正在进行的输入法预编辑时，在内容区首行起用 `Muted` 令牌颜色绘制提示文字；多行提示逐行排列并遵循 `TextAlign`。提示文字固定在内容区顶部（即使视口此前手动滚过也不随滚动偏移移出），位于内容区 `OpClip` 裁剪内，并随主题切换立即更新颜色。输入任意字符、写入非空信号或进入 IME 预编辑都会隐藏提示，清空后恢复；提示文字不参与自然尺寸计算，也不会改写文本信号。

## 行为与边界

- **软换行与行缓存**：软换行默认开启，按 grapheme 簇边界与优先空格断行贪心折行（不在 emoji 或组合序列中间断行），共享单一视觉行映射供绘制、点击定位、上下方向键、`Home`/`End`、IME 坐标与光标 reveal 使用，保证 caret `Y` 与绘制文本行 `top`（baseline 减 ascent）一致。行缓存按 `(段落宽度, 段落文本)` 记忆折行结果并缓存最近两种文档宽度（测量宽与布局宽），**编辑单个段落只重排该段落**，未改动段落直接复用；内容宽度或字号/字重变化时按新宽度缓存键重新折行。`.NoWrap()` 切回显式 `\n` 分行，长行可横向滚动（此时滚轮横向偏移同样参与点击与绘制基准）。
- 手动滚轮在内容到顶/到底或对应方向无溢出后会向祖先可滚动容器传递；`ScrollTo` / `ScrollToX` 只改偏移不移动光标，下一次光标导航（含在边界重复按方向键）会重新把光标滚入视口。不绘制 `TextArea` 内部可见滚动条（外层 `Scroll` 的叠加滚动条不受影响）。
- 可通过 `.Disabled()` 或 `.Style(ui.Disabled(sig))` 禁用；禁用时忽略点击、键盘、提交与焦点，文本与边框绘制为 Muted 灰化样式。
- 支持选区、Cmd/Ctrl+A/C/X/V 剪贴板快捷键与 IME 预编辑/提交；原生层已支持 `replacementRange` 精确区间替换与预编辑内部局部子选区（UTF-16 组合文本坐标，经 `SetMarkedTextRange`/`CommitTextRange` 进入引擎），无窗口测试可直接调用对应 `Engine` 方法验证；支持空值占位提示 `.Placeholder(text)`。
- 输入框默认内边距 9×7 pt、默认圆角取 `Theme.Metrics.RadiusControl`（6 pt）、默认字号取 `FontSizeBody`（14 pt）、Field 背景与 1 pt Border 边框；聚焦时边框变为 Focus。多行行高为 `max(ceil(ascent+descent), Theme.Metrics.LineHeight)`（`LineHeight` 默认 0 自动），自然高度、绘制、滚动范围、光标/选区与 `FocusedCaretRect`（IME 候选定位矩形）共用同一行高与视觉行序号。
- 坐标单位：内部光标与选区（`FocusedTextState`）始终是 `n.text` 的 **rune 索引**并保持在 grapheme 簇边界；IME `TextRange` / `CharacterIndexForPoint` 是含预编辑组合文本的 **UTF-16 码元索引**（只在边界用 `UTF16IndexFromRuneIndex` / `RuneIndexFromUTF16Index` 互转）；多方向混排（UAX #9 BiDi）支持范围见 [输入与事件](/docs/input/)。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| TextArea | `func TextArea(value *Signal[string]) *Node` | 创建绑定字符串信号的多行输入框（默认软换行开启）。 |
| WrapLines | `func (n *Node) WrapLines(enable ...bool) *Node` | 设置 TextArea 软换行开关（无参或 `true` 开启，`false` 关闭）；只作用于 TextArea，调用时使旧视觉行缓存失效并重排。 |
| NoWrap | `func (n *Node) NoWrap() *Node` | 关闭 TextArea 软换行（等价 `WrapLines(false)`），恢复显式 `\n` 行与横向滚动。 |
| LineHeight | `func (n *Node) LineHeight(h float64) *Node` | 设置 TextArea 最小行高（pt，大于默认行高或主题 `Metrics.LineHeight` 时生效，`<= 0` 清除），改变自然高度与视觉行高。 |
| ScrollTo / ScrollOffset | `func (n *Node) ScrollTo(offset float64) *Node · ScrollOffset() float64` | 设置（夹取到纵向滚动范围）或读取 TextArea 的纵向滚动偏移，不移动光标。 |
| ScrollToX / ScrollXOffset | `func (n *Node) ScrollToX(offset float64) *Node · ScrollXOffset() float64` | 设置（夹取到横向滚动范围）或读取 TextArea 的横向滚动偏移，不移动光标。 |
| Placeholder | `func (n *Node) Placeholder(text string) *Node` | 设置内容为空且没有输入法预编辑时绘制的 `Muted` 提示文字（支持多行与 TextAlign，固定在内容区顶部，随内容区裁剪；不影响 TextArea 自然尺寸；其他类型节点忽略）。 |
| OnSubmit | `func (n *Node) OnSubmit(fn func()) *Node` | 设置 Cmd/Ctrl+Enter 提交回调。 |
| Key | `func (n *Node) Key(k string) *Node` | 设置查找键；Tester 可用 ClickKey 聚焦后 Type / Press。 |

## 相关组件

- [TextInput 输入框](/components/text-input/)
- [Wrap 自动换行文本](/components/wrap/)
- [Scroll 滚动容器](/components/scroll/)
