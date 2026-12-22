---
title: "Scroll 滚动容器"
description: "垂直滚动容器；按内容自然高度布局，裁剪到视口，支持滚动到底部与跟随内容增长。"
---

`Scroll()` 返回垂直滚动容器。子元素按自然高度从上到下排列并受 `Gap` 影响；容器自身必须通过固定高度或 `.FillHeight()` 获得确定视口高度，否则它会按内容自然高度展开（此时没有滚动空间）。超出视口的内容会被 `OpClip` / `OpUnclip` 裁剪，命中测试与 Tab 焦点也会跳过被裁剪区域。

[页面 API 源码（ui/widgets.go）](https://github.com/amuluze/kite/blob/main/ui/widgets.go) · [布局实现（ui/layout.go）](https://github.com/amuluze/kite/blob/main/ui/layout.go)

## 示例

### 固定高度的滚动列表

```go
ui.Scroll().Key("list").Fill().Align(ui.AlignStretch).Gap(8).Children(func() {
	ui.Column().Height(40).OnClick(func() {
		// 可点击行
	})
	ui.Column().Height(40)
})
```

### 贴底跟随流式内容

```go
list := ui.Scroll().Key("list").FillHeight().Align(ui.AlignStretch)

ui.Column().Fill().Children(func() {
	list.Children(func() {
		ui.Each(items, func(m Message) int { return m.ID }, func(m Message) {
			ui.Column().Key(fmt.Sprintf("msg-%d", m.ID)).Children(func() {
				ui.Text(m.Text)
			})
		})
	})
})

// 初次进入或发送新消息时开启贴底；之后内容增长会自动滚到末尾。
list.ScrollToBottom()
// 读取当前滚动偏移（点）：
offset := list.ScrollOffset()
```

### 程序化与滚轮滚动

`ScrollTo(offset)` 设置偏移并在下次布局时夹取到 `[0, 内容高度 - 视口高度]`；它会关闭贴底。`ScrollToBottom()` 开启贴底并把偏移保持在最大值。鼠标滚轮事件经 `Engine.HandleScroll(x, y, dy)` 滚动指针下的最内层滚动容器：向上滚动会关闭贴底，滚动回底部会重新开启贴底。

## 行为与边界

- 仅支持垂直滚动；内容宽度取视口宽度，横向溢出同样被裁剪但没有横向滚动。
- 不绘制滚动条，不实现惯性/回弹；滚动内容仍然存在于节点树中，`Tester.Texts()` 会包含所有绘制文本（包括被裁剪到视口外的行）。
- 行内控件超出视口的部分不会收到指针事件，`Tab` 焦点遍历也不会进入被滚动裁剪的区域。
- 嵌套 `Scroll` 时，滚轮作用于指针下最内层滚动容器；祖先视口裁剪仍然生效。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Scroll | `func Scroll() *Node` | 创建垂直滚动容器。 |
| ScrollTo | `func (n *Node) ScrollTo(offset float64) *Node` | 设置滚动偏移，关闭贴底。 |
| ScrollToBottom | `func (n *Node) ScrollToBottom() *Node` | 开启贴底跟随并在布局时滚到末尾。 |
| ScrollOffset | `func (n *Node) ScrollOffset() float64` | 当前垂直滚动偏移（点）。 |
| HandleScroll | `func (e *Engine) HandleScroll(x, y, dy float64)` | 按坐标滚动最内层滚动容器；正 `dy` 朝内容末尾。 |

## 相关组件

- [Column 列](/components/column/)
- [Each 动态列表](/components/each/)
- [Divider 分隔线](/components/divider/)
