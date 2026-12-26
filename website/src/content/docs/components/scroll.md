---
title: "Scroll 滚动容器"
description: "垂直与横向滚动容器；裁剪内容到视口，支持轴向路由滚轮、边界冒泡与贴底跟随。"
---

`Scroll()` 返回垂直滚动容器，`HorizontalScroll()` 返回横向滚动容器。子元素分别按自然/固定高度从上到下或按自然/固定宽度从左到右排列并受 `Gap` 影响；主轴上的 `Fill` 尺寸退化为自然尺寸。垂直容器必须通过固定高度或 `.FillHeight()` 获得确定视口高度，横向容器通过固定宽度或 `.FillWidth()` 获得确定视口宽度；否则它会沿内容方向自然展开而没有滚动空间。超出视口的内容会被 `OpClip` / `OpUnclip` 裁剪，命中测试与 Tab 焦点也会跳过被裁剪区域。当某一轴内容溢出时，会在内容区右缘（垂直）或底缘（横向）提供叠加滚动条；它绘制在内容之上、不占布局尺寸，颜色来自当前主题 `Muted` 令牌，默认在滚动活动后闲置自动隐藏（可用 `.ScrollbarAutoHide(false)` 关闭）。需要平滑程序化滚动时使用 `.ScrollToSmooth` / `.ScrollToXSmooth`（G8 稳定方法，尊重系统 Reduce Motion 设置）。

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
- **闲置自动隐藏（默认开启，`ScrollbarAutoHide` 已纳入 G8 稳定基线）**：初始挂载时叠加滚动条处于可见状态且**不创建任何定时器**；首次发生滚动活动（滚轮滚动、滑块/轨道拖拽、`List`/`Table`/`Tree` 键盘选中 reveal 改变滚动位置、`ScrollTo`/`ScrollToX`/`ScrollToIndex`/`ScrollToBottom`、平滑滚动或轨道悬停）后，约 **800ms** 没有新活动即隐藏滚动条。连续输入会重置计时；正在拖动滑块或指针停在轨道区域内时即使计时到点也会顺延保持可见，指针移出轨道或移出窗口（`HandleMouseLeave`）后恢复按闲置计时隐藏。隐藏期间滚动条不再发射绘制指令，且未先悬停点亮而直接对隐藏轨道按下鼠标不会拦截点击（鼠标点击直接穿透给下层内容）。再次滚动或指针移入轨道立即重新显示（悬停只显示不改偏移）；传 `.ScrollbarAutoHide(false)` 关闭自动隐藏并保持常显（也会立即取消挂起的隐藏定时器）。关闭拖拽中的分支或 `Engine.Close()` 会清理挂起状态。

### 平滑程序化滚动

既有 `ScrollTo` / `ScrollToX` 保持**立即设置偏移**语义不变（适合精确复位、同步对齐或测试断言）。平滑跳转使用 `ScrollToSmooth`（垂直 `Scroll`）与 `ScrollToXSmooth`（横向 `Scroll` 或横向 `Tabs`；`TextArea` 与非横向 `Scroll` 忽略），二者在 `v1.4.0` 之后的 `main` 经 `gallery` 示例消费验证后已纳入 G8 稳定基线（`main` G8 921，未打新 tag；`v1.4.0` tag 不含这两个方法）：

```go
list := ui.Scroll().FillHeight()
// 平滑滚到垂直偏移 240（约 220ms easeOutCubic）：
list.ScrollToSmooth(240)
// 中途改目标从当前屏幕偏移平滑续接（不排队、不跳变）：
list.ScrollToSmooth(480)
```

- **计时与曲线**：默认时长 220ms，缓动 `easeOutCubic`，目标值在启动前按当前布局 `scrollMax`/`scrollXMax` 夹取到 `[0, max]`；垂直 `ScrollToSmooth` 同时关闭贴底跟随，并像 `ScrollTo` 一样抑制触控板惯性尾（`momentumPhase`）覆盖目标位置。同一节点同一时刻只平滑一个方向（启动新方向会取消另一方向的在飞动画）。
- **Reduce Motion 一致**：当 `Engine.SetReduceMotion(true)`（macOS 原生窗口会自动同步系统辅助功能「减少动态效果」开关）开启时，`ScrollToSmooth`/`ScrollToXSmooth` 立即设到目标值且**不启动任何定时器或帧回调**；动画进行中开启 Reduce Motion 会立即把在飞平滑滚动对齐到各自目标并停掉帧泵（与 [样式与主题 · Reduce Motion](/docs/styling/) 中 `Transition` 的规则一致）。
- **输入优先与空闲零定时器**：平滑动画进行中，用户滚轮滚动、拖动滚动条、调用立即生效的 `ScrollTo`/`ScrollToX`/`ScrollToBottom`/`ScrollToIndex` 都会立即取消在飞平滑动画、由最新输入接管。动画收敛或取消后，帧定时器/帧队列立即清空（回到空闲 0 定时器状态）；节点 `detached` 或 `Engine.Close()` 也会清理泵资源。无窗口测试可在 `Tester.SetClock` 后用 `Tester.Advance(d)` 精确驱动到指定帧进度。

## 行为与边界

- 单个滚动容器只沿一个方向滚动（垂直或横向）；需要二维滚动时可嵌套不同方向的滚动容器。横向子项主宽取固定值或自然值，不随 `Fill` 拉满视口。
- 叠加滚动条仅在对应轴有溢出时出现，默认在滚动活动后闲置约 800ms 自动隐藏（`.ScrollbarAutoHide(false)` 可改为常显）；它覆盖在内容边缘上方，可见时会遮住最右侧 10 pt 或最底部 10 pt 的少量区域。触控板原生惯性相位（`momentumPhase`）尾抑制已支持，不实现自绘惯性或橡皮筋回弹。**视口绘制剔除（v0.5 起）**：`paintNode` 携带当前裁剪矩形（栈上传值、无逐节点堆分配），`Scroll` 的直接子树只有在自身包围盒与视口裁剪相交时才递归发射绘制指令；`Wrap` 只发射可见垂直行号区间的 `OpText`（选区矩形同样只画可见行，不破坏 `Overlay`/`Stack` 负偏移容器的绘制）。因此普通 `Scroll` 节点仍全部挂载在树中，但 `Scene` 的 `OpText`/`OpRect` 数量与 `Tester.Texts()` 只包含当前视口绘制项（5,000 个子节点的 `Scroll` 每帧也只画几十个文本行）。若连节点树都不想为屏外项挂载，请使用虚拟列表 [List](/components/list/)。
- 行内控件超出视口的部分不会收到指针事件，`Tab` 焦点遍历也不会进入被滚动裁剪的区域。
- 嵌套滚动按主轴与剩余可滚动方向选择内层目标并在边界向同类外层冒泡；一次增量不会把内层未能消费的“剩余部分”在同一事件内继续分给外层，后续滚轮增量会继续向外传递。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Scroll | `func Scroll() *Node` | 创建垂直滚动容器。 |
| HorizontalScroll | `func HorizontalScroll() *Node` | 创建横向滚动容器。 |
| ScrollTo / ScrollToX | `func (n *Node) ScrollTo(offset float64) *Node · ScrollToX(offset float64) *Node` | 设置垂直或横向滚动偏移（`ScrollTo` 作用于垂直 Scroll 与 TextArea；`ScrollToX` 作用于横向 Scroll 与 TextArea）。 |
| ScrollToBottom | `func (n *Node) ScrollToBottom() *Node` | 开启垂直贴底跟随并在布局时滚到末尾（取消在飞平滑滚动）。 |
| ScrollToSmooth | `func (n *Node) ScrollToSmooth(offset float64) *Node` | 平滑动画设置垂直 Scroll 偏移（220ms easeOutCubic、Reduce Motion 立即到位、滚轮/拖拽中断；已纳入 G8 稳定基线）。 |
| ScrollToXSmooth | `func (n *Node) ScrollToXSmooth(offset float64) *Node` | 平滑动画设置横向 Scroll 或横向 Tabs 偏移（语义同 `ScrollToSmooth`；已纳入 G8 稳定基线）。 |
| ScrollbarAutoHide | `func (n *Node) ScrollbarAutoHide(on ...bool) *Node` | 配置 Scroll 叠加滚动条闲置自动隐藏（默认开启，约 800ms 闲置隐藏，滚轮/键盘选中 reveal/轨道悬停点亮；传 false 常显）。在 `v1.4.0` 之后的 `main` 已纳入 G8 稳定基线（`v1.4.0` tag 尚无该方法与自动隐藏行为）。 |
| ScrollOffset / ScrollXOffset | `func (n *Node) ScrollOffset() float64 · ScrollXOffset() float64` | 读取垂直偏移或横向偏移（点）。 |
| HandleScroll / HandleScrollDelta | `func (e *Engine) HandleScroll(x, y, dy float64) · HandleScrollDelta(x, y, dx, dy float64)` | 按坐标路由垂直或二维滚轮增量；正 `dy` 朝垂直内容末尾。 |

## 相关组件

- [Column 列](/components/column/)
- [Each 动态列表](/components/each/)
- [List 虚拟列表](/components/list/)
- [Divider 分隔线](/components/divider/)
