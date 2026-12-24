---
title: "Scroll 滚动容器"
description: "垂直与横向滚动容器；裁剪内容到视口，支持轴向路由滚轮、边界冒泡与贴底跟随。"
---

`Scroll()` 返回垂直滚动容器，`HorizontalScroll()` 返回横向滚动容器。子元素分别按自然/固定高度从上到下或按自然/固定宽度从左到右排列并受 `Gap` 影响；主轴上的 `Fill` 尺寸退化为自然尺寸。垂直容器必须通过固定高度或 `.FillHeight()` 获得确定视口高度，横向容器通过固定宽度或 `.FillWidth()` 获得确定视口宽度；否则它会沿内容方向自然展开而没有滚动空间。超出视口的内容会被 `OpClip` / `OpUnclip` 裁剪，命中测试与 Tab 焦点也会跳过被裁剪区域。当某一轴内容溢出时，会在内容区右缘（垂直）或底缘（横向）显示叠加滚动条；它绘制在内容之上、不占布局尺寸，颜色来自当前主题 `Muted` 令牌。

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
type Message struct{ ID int; Text string }

items := []Message{{ID: 1, Text: "你好"}}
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

### 横向卡片条

```go
ui.HorizontalScroll().Key("cards").Width(360).Height(120).Gap(12).Children(func() {
	for i := 0; i < 8; i++ {
		ui.Column().Key(fmt.Sprintf("card-%d", i)).Width(140).Height(96).Children(func() {
			ui.Textf("Card %d", i+1)
		})
	}
})
```

### 程序化与滚轮滚动

垂直偏移通过 `ScrollTo(offset)` 设置并在下次布局时夹取到 `[0, 内容高度 - 视口高度]`，同时关闭贴底；`ScrollToBottom()` 开启贴底并把偏移保持在最大值；`ScrollOffset()` 读取垂直偏移。横向容器通过 `ScrollToX(offset)` 与 `ScrollXOffset()` 设置和读取横向偏移，范围夹取到 `[0, 内容宽度 - 视口宽度]`。

原生 `scrollWheel:` 同时读取 `scrollingDeltaX` 与 `scrollingDeltaY`，归一化后调用 `Engine.HandleScrollDelta(x, y, dx, dy)`；`Engine.HandleScroll(x, y, dy)` 保留为垂直便利方法。引擎按坐标从内向收集指针下未被祖先裁剪的启用滚动容器：垂直增量交给垂直滚动容器，横向增量交给横向滚动容器；目标在该方向已到边界或该轴无溢出时让给外层容器。因此嵌套在横向列表里的纵向列表可以用纵向滚轮滚内层、横向触控板手势滚外层。固定尺寸 `TextArea` 参与纵向与横向滚轮目标链，横向溢出的 `Tabs` 也参与横向滚轮目标链：在 `TextArea` 内先滚其内部视口，到边界后交给外层 Scroll；内层手动滚动只移动视口，不会把滚动位置弹回光标处。

### 叠加滚动条

- 拖动滑块按比例移动对应滚动偏移；滑块长度按视口/内容比例计算，最小 24 pt（不超过轨道长度），拖动期间使用 `Muted` 62% 不透明度的高亮态。
- 在轨道空白处按下会把滑块中心跳到该位置并进入拖动；松开后停止跟随指针。滚动条属于容器装饰，按下和释放不会触发被覆盖内容的 `OnClick`，也不会改变当前键盘焦点。
- 垂直滑块拖到顶部/离开底部会关闭贴底，拖到底部会重新开启贴底跟随。`Scroll` 禁用时滚动条忽略鼠标按下、移动与拖拽；拖动中若控件被禁用或分支被 `Show` 移除，拖拽会立即取消。

## 行为与边界

- 单个滚动容器只沿一个方向滚动（垂直或横向）；需要二维滚动时可嵌套不同方向的滚动容器。横向子项主宽取固定值或自然值，不随 `Fill` 拉满视口。
- 叠加滚动条仅在对应轴有溢出时常显，不做闲置自动隐藏；它覆盖在内容边缘上方，会遮住最右侧 10 pt 或最底部 10 pt 的少量区域。不实现惯性或回弹。**视口绘制剔除（v0.5 起）**：`paintNode` 携带当前裁剪矩形（栈上传值、无逐节点堆分配），`Scroll` 的直接子树只有在自身包围盒与视口裁剪相交时才递归发射绘制指令；`Wrap` 只发射可见垂直行号区间的 `OpText`（选区矩形同样只画可见行，不破坏 `Overlay`/`Stack` 负偏移容器的绘制）。因此普通 `Scroll` 节点仍全部挂载在树中，但 `Scene` 的 `OpText`/`OpRect` 数量与 `Tester.Texts()` 只包含当前视口绘制项（5,000 个子节点的 `Scroll` 每帧也只画几十个文本行）。若连节点树都不想为屏外项挂载，请使用虚拟列表 [List](/components/list/)。
- 行内控件超出视口的部分不会收到指针事件，`Tab` 焦点遍历也不会进入被滚动裁剪的区域。
- 嵌套滚动按主轴与剩余可滚动方向选择内层目标并在边界向同类外层冒泡；一次增量不会把内层未能消费的“剩余部分”在同一事件内继续分给外层，后续滚轮增量会继续向外传递。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Scroll | `func Scroll() *Node` | 创建垂直滚动容器。 |
| HorizontalScroll | `func HorizontalScroll() *Node` | 创建横向滚动容器。 |
| ScrollTo / ScrollToX | `func (n *Node) ScrollTo(offset float64) *Node · ScrollToX(offset float64) *Node` | 设置垂直或横向滚动偏移（`ScrollTo` 作用于垂直 Scroll 与 TextArea；`ScrollToX` 作用于横向 Scroll 与 TextArea）。 |
| ScrollToBottom | `func (n *Node) ScrollToBottom() *Node` | 开启垂直贴底跟随并在布局时滚到末尾。 |
| ScrollOffset / ScrollXOffset | `func (n *Node) ScrollOffset() float64 · ScrollXOffset() float64` | 读取垂直偏移或横向偏移（点）。 |
| HandleScroll / HandleScrollDelta | `func (e *Engine) HandleScroll(x, y, dy float64) · HandleScrollDelta(x, y, dx, dy float64)` | 按坐标路由垂直或二维滚轮增量；正 `dy` 朝垂直内容末尾。 |

## 相关组件

- [Column 列](/components/column/)
- [Each 动态列表](/components/each/)
- [List 虚拟列表](/components/list/)
- [Divider 分隔线](/components/divider/)
