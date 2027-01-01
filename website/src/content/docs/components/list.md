---
title: "List 虚拟列表"
description: "固定行高的虚拟化键控列表：只挂载可视窗口与 overscan 行，支持单/多选、方向键导航、roving 焦点与选中项无障碍位置。"
---

`List(items, key, row)` 返回一个虚拟化的垂直滚动列表（内部是带列表控制器的 `kindScroll` 容器，因此滚动条、滚轮路由、`ScrollTo`/`ScrollOffset` 与 `OpClip` 裁剪与 `Scroll` 一致）。与全量挂载所有子项的 `Scroll` 或非虚拟化的 `Each` 不同，`List` 只挂载当前视口相交行加上上下两侧 `overscan` 行（默认 3 行）；滚动出窗口的行会连同其行 `owner`、绑定与 `OnCleanup` 一起销毁，重新进入窗口时才重新构建。万行日志或表格只保留几十行节点与无障碍项。

`T` 不要求 `comparable`（列表按 `K comparable` 的 `key` 管理行身份）。行身份与位置解耦：同一 key 的行在窗口重叠期间保留同一个行 `*Node` 与行 owner；`row.Index()` 与 `row.Item()` 各自读取内部信号，重排或同 key 数据变化时更新绑定而不重新运行 `row` 构建函数。v0.5 只支持固定行高（`RowHeight`，默认取主题 `Metrics.RowHeight`），用 O(1) 偏移计算给出精确滚动范围；估算/动态行高不在本版承诺范围内。

变高内容实验性提供 `MeasuredList`（见下节）：它同样按 key 挂载可视窗口 + overscan 行，但每行高度由真实布局测量并记住（按 key 缓存），未测量行用已测量行均值估算，滚动锚点按行 key 与行内进度保持；接口与不变量仍在演进，标为 `Experimental:`，不纳入 G8 稳定冻结承诺。

[页面 API 源码（ui/list.go）](https://github.com/amuluze/kite/blob/main/ui/list.go) · [绘制剔除（ui/paint.go）](https://github.com/amuluze/kite/blob/main/ui/paint.go)

## 示例

### 固定行高日志列表与选中定位

下面示例用 `ui.ListValueFunc` 包装切片信号源，配合 `RowHeight` 与 `Selection` 实现万行日志浏览和按钮定位：

```go
type LogItem struct {
	ID    int
	Title string
}

raw := make([]LogItem, 20000)
for i := range raw {
	raw[i] = LogItem{ID: i, Title: fmt.Sprintf("log line %d", i)}
}

lines := ui.ListValueFunc(raw)
sel := ui.NewSignal(-1) // -1 表示未选中

var listNode *ui.Node
ui.Column().Fill().Gap(8).Pad(12).Children(func() {
	ui.Row().Gap(8).Children(func() {
		ui.Button("跳到第 10000 行").OnClick(func() {
			sel.Set(10000)
			listNode.EnsureVisible(10000)
		})
		ui.Button("滚到第 0 行").OnClick(func() {
			listNode.ScrollToIndex(0)
		})
	})
	listNode = ui.List(lines, func(it LogItem) int { return it.ID }, func(row ui.ListRow[LogItem]) {
		ui.Text(func() string { return fmt.Sprintf("#%d %s", row.Index(), row.Item().Title) })
	}).RowHeight(28).Overscan(3).Selection(sel).Width(360).Height(400).Key("logs")
})
```

## 行身份、窗口规模与 List / Each / Scroll 取舍

| 对比项 | `List`（虚拟列表） | `Each`（键控动态行） | `Scroll`（普通滚动容器） |
| --- | --- | --- | --- |
| 节点挂载数 | 只挂载视口相交行 + `2*overscan` 窗口行（不超过总条数） | 全部行都挂载 | 全部子节点都挂载（但绘制按视口剔除） |
| 适用规模 | 数千到数万行日志、消息与表格行 | 几十到几百行的动态表单/列表 | 少量静态滚动内容 |
| 同 key 的 item 值变化 | 行 owner 与 `row` 构建不重跑；`row.Item()` / `row.ItemSignal()` 信号更新驱动绑定 | 重建该行的节点与 owner | 由行内绑定自行决定 |
| key 重排（同一批 key 换顺序） | 行按 key 保留节点与 owner，`row.Index()` 信号更新 | 按 key 移动节点，item 值相等时保留行 | 手动调整子项顺序 |
| 行离开可视窗口 | 超出 overscan 后销毁节点与行 owner（`OnCleanup` 执行） | 只有从 `items` 移除 key 才销毁 | 一直保留在树中 |
| `T` comparable 要求 | 不要求（按 `K` 管理） | 要求 `T comparable` | 由手动构建方式决定 |

- 传给 `List` 的 `items` 切片按**只读视图**使用且每次通知不做全量拷贝；推荐用 `ui.ListValueFunc` 或 `*ui.Signal[[]T]` 以不可变方式写入新切片。若原地修改了某个元素后用 `Signal.Notify()` 通知，行 `itemSig` 也会刷新到窗口内各行。
- 窗口边界：`contentH = len(items) * rowH`，`scrollMax = max(0, contentH - 视口高)`（与滚动条共用同一 `scrollY`/`scrollMax`）。窗口起点 `start = max(0, floor(scrollY/rowH) - overscan)`，终点 `end = min(len(items), ceil((scrollY+视口高)/rowH) + overscan)`，挂载行数恒为 `end - start`。
- 建议在构建 `row` 时用 `ui.Text(func() string { ... row.Item() ... })` 等响应式闭包读取 `row.Item()` 与 `row.Index()`，而不是在构建体顶层直接拼成静态字符串，这样行在重排或位置平移时能原地更新文字。`ListRow.ItemSignal()` 返回该行的 `*Signal[T]`（值变化由安全 `==` 去重，非 comparable 类型每次源刷新触发），不要跨行长期保存并在行销毁后继续使用（行 owner 销毁后旧信号不再由 List 驱动）。

## 实测行高虚拟列表 MeasuredList（Experimental）

`MeasuredList(items, key, row)` 与 `List` 共享 `ListRow[T]`、`ListValue[T]`、`Overscan` 与 `ScrollTo`/`ScrollToBottom`/`ScrollOffset` 语义，但行高不是固定值：每个挂载行按视口宽度测量自然高度，使用 `RowGap` 设置行间距；行高按 key 记住，未测量行用 `EstimateRowHeight` 指定值或已测量行均值估算。因此它适合消息流、Markdown 段落、工具卡等高度差异大的内容，长列表也只测量视口附近的行。

- **窗口与估算**：只挂载相交行加 `Overscan` 行；总内容高度 = 已测量行高 + 未测量行估算 + 行间距。跳转或滚动到未测量区域时，可见行先按估算定位再测量回填；锚点行（视口顶部行的 key 与行内偏移）保持不变，内容上方高度变化或行插入/删除时不会跳动；宽度或字体度量变化会清空行高缓存并按锚点行比例保持阅读位置。
- **跟随与提交**：`ScrollToBottom()` 或滚轮回到底部会重新启用粘底跟随，新内容或流式文本增高时视口自动跟进；用户向上滚动关闭跟随，此后列表尾部新增内容不移动当前视口。
- **行内容更新**：`row.Item()` / `row.ItemSignal()` 与 `List` 相同：同 key 更新走信号绑定，不重新运行 `row` 构建函数；若行的静态结构依赖 item 值变化，应把版本折入 key，或把内容改为响应式绑定（例如流式 Markdown 的响应式文本源）。
- **链式方法**：`EstimateRowHeight(h)` 设置未测量行的初始估计（非正值忽略）；`RowGap(g)` 设置行间距（负值夹 0）；`Overscan(n)` 同样生效（默认 3）。非 `MeasuredList` 节点忽略这些方法。

## 交互、键盘与焦点（roving focus）

| 操作 / 按键 | 行为 |
| --- | --- |
| 点击行内普通区域 / 文本 | 选中该行（多选模式下按修饰键决定替换、范围或切换），并把键盘焦点放在 **List 容器本身**（不是单个行节点），List 容器绘制焦点环、选中行绘制 `Accent` 20% 浅底。 |
| 点击行内独立交互控件（如行内 `Button`、`TextInput`） | 优先交给该子控件正常点击与聚焦；当该子控件所在行随后滚出 overscan 被销毁时，焦点迁移到 List 容器（`Focus` 引用不被悬挂在已摘除节点上），滚动回窗口时选中项与 List 焦点保持可继续键盘操作。 |
| `Up` / `Down` | 移动活动选中索引 ±1（首尾夹取不循环；当前无选中 `-1` 时按下都落到第 0 行），写入绑定的 `Selection` 信号并自动 `EnsureVisible` 把该行滚入视口。 |
| `Home` / `End` | 跳到第 0 行 / 最后一行并自动滚入视口。 |
| `PageUp` / `PageDown` | 按视口可容纳行数减 1（`max(1, int(contentRect.H/rowH)-1)`）向上/向下翻页移动选中/光标索引，首尾夹取不越界，并自动 `EnsureVisible` 露出目标行；翻页导致滚动位置变化时也会点亮叠加滚动条。 |
| 多选模式下 `Shift` + `Up`/`Down`/`PageUp`/`PageDown` | 从 Shift 范围锚点 `anchor` 到新光标位置扩选连续区间，光标索引更新。 |
| 开启 `.Typeahead(true)` 后的字符输入 | 默认关闭；开启后在列表聚焦时输入不含 `Cmd`/`Ctrl`/`Alt` 的可打印字符，按行匹配文本（`CopyText` 覆盖优先，否则组件默认标签）做 700ms 大小写不敏感前缀跳转，连续同一字符循环匹配项，无匹配不改变选中。命中行以单选方式更新光标与选中（多选下也收成单选）并 `EnsureVisible`；方向/翻页等命名键与焦点切换清空前缀缓冲，`Cmd/Ctrl+C` 复制不受影响。 |
| 多选模式下 `Cmd/Ctrl+A` | 选中当前全部行（保留原 Shift 锚点），并触发选择变更回调；单选模式下忽略。 |
| 焦点在 List 上时 `Cmd/Ctrl+C` | 把选中行按当前视觉顺序以 `\n` 连接写入剪贴板：字符串 `List` 默认直接用字符串元素，非字符串 `List` 需先用 `.CopyText(func(T) string)` 指定行文本。行内 `TextInput`/`TextArea` 或已有文本选区的可拖选 `Text` 优先处理自己的复制。详见[输入指南](/docs/input/#数据容器选区复制与全选)。 |
| `Tab` / `Shift+Tab` | List 作为一个整体参与焦点链（只一个焦点停靠点，不逐行 Tab）；离开或进入 List 容器。`Escape` 失焦。 |
| 滚轮 / 触控板 / 滚动条 | 与 `Scroll` 一致：调整 `scrollY` 并触发窗口槽位同步；边界向同类外层滚动容器冒泡；叠加滚动条精确反映 `len(items) * rowH` 的总内容高度。 |

选择模型细则：
- `.Selection(sig)`（`*Signal[int]`）在单选模式下就是选中行索引（`-1` 表示无选中），外部 `sig.Set(i)` 会同步更新选中集与高亮；传 `nil` 恢复内部信号。多选模式下 `Selection` 信号承载**键盘活动光标索引**，完整选中集合由 `.SelectedIndices()`（升序、去掉越界项的新切片）读取；多选时外部 `sig.Set` 只移动活动光标而不清空多选集合。
- `.MultiSelect(true)` 开启多选（`.MultiSelect(false)` 关闭并把多选收敛到当前活动索引）：普通点击只选当前行并更新 `anchor`；`Shift+Click` 选中从 `anchor` 到点击行的闭区间（保留原 `anchor`）；`Cmd+Click` / `Ctrl+Click` 切换点击行是否选中且不移动 `anchor`。多选初始为空列表点击、`rowH <= 0` 传参（忽略，保留原行高）、`Overscan` 负数（夹为 0）都有确定行为。
- `EnsureVisible(index)` 只在行不可见时做最小偏移调整（行顶在上边界外则向上滚到行顶，行底在下边界外则向下滚到刚好露出），已可见时 `scrollY` 完全不变；`ScrollToIndex(index)` 则把第 `index` 行滚到视口顶部（夹取到 `[0, scrollMax]`）并关闭贴底。两者都不修改选中信号。

## 无障碍（Accessibility）

- List 容器在 `AccessibilitySnapshot()` 中输出 `AXRoleList`（`"AXList"`，可用显式 `.Role(...)` 覆盖容器角色），已挂载且未被外层裁剪的行输出 `AXRoleRow`（`"AXRow"`）。在原生 AppKit 桥中，`AXRow` 嵌套在所属 `AXList` 元素的 `accessibilityChildren` 下且 `accessibilityParent` 指向该列表容器（`KiteView.accessibilityChildren` 只含顶层 `AXList` 等根节点）。
- 行快照项带 `Selected`（当前是否选中，原生映射到 `KiteAXElement` 的 `AXSelected` / `isAccessibilitySelected`）、`PosInSet`（**1 起**的逻辑位置，即 `行索引 + 1`）与 `SetSize`（逻辑总条数 `len(items)`，与当前挂载了多少行无关；屏幕阅读器能感知“第 3 项，共 20000 项”）。原生桥在 AppKit 支持 `setAccessibilityIndex:` 时同时写入 **0 起**的 `accessibilityIndex`（即 `PosInSet - 1`）。
- 行快照的 `Target()` 支持 `AccessibilityNodeAction(target, "press")`（原生 `accessibilityPerformPress`）：按下即选中该行动态聚焦 List 容器，并在信号更新后刷新原生无障碍缓存。
- 与 `AccessibilitySnapshot` 的既有约定一致，视口裁剪外的 overscan 行不会进入无障碍快照列表；无障碍项数量同样只与视口规模相关，不会为 20,000 条未挂载数据创建 20,000 个原生 AX 对象。

## 绘制与裁剪

- `List` 行节点直接按固定 `rowH` 矩形放置，不对 20,000 个条目做自然尺寸测量；`List` 外层仍绘制 `OpClip` 并调用 `Scroll` 叠加滚动条，行内超出内容区的部分同时受 `OpClip` 和绘制视口剔除约束。
- `List` 绘制在子行之前用当前主题 `Accent.WithAlpha(0.2)` 绘制可见选中行背景（不改写用户行节点的 `Background` 样式所有权），聚焦时画 1 pt `Focus` 焦点框。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| List | `func List[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(ListRow[T])) *Node` | 创建虚拟化垂直列表：`items` 接受 `[]T`、`func() []T`、`*Signal[[]T]`、`*Memo[[]T]`（`T` 不要求 comparable），`key` 与 `row` 不可为 nil（nil panic）；内部是带列表状态的 `kindScroll` 容器。 |
| ListRow.Index | `func (r ListRow[T]) Index() int` | 返回当前行在 `items` 中的 0 起索引（内部 `indexSig` 读取：在绑定中调用则响应重排更新而不重建行）。 |
| ListRow.Item | `func (r ListRow[T]) Item() T` | 返回当前行对应的最新 item（内部 `itemSig` 读取：在绑定中调用则随 item 更新而不重建行）。 |
| ListRow.ItemSignal | `func (r ListRow[T]) ItemSignal() *Signal[T]` | 返回当前行的 item 信号指针，供自定义绑定或手动 `Notify` 使用；行 owner 销毁后不再由 List 更新。 |
| RowHeight | `func (n *Node) RowHeight(h float64) *Node` | 设置 List 固定行高（pt），默认取主题 `Metrics.RowHeight`；`h <= 0` 或非 List 节点忽略。 |
| MeasuredList | `func MeasuredList[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(ListRow[T])) *Node` | Experimental: 实测行高虚拟化列表，同 key 行保留节点并按行内容测量高度；仅挂载视口相交行与 overscan 行，未测量行按 `EstimateRowHeight` 或已测量均值估算，支持 `ScrollToBottom` 粘底跟随与宽度变化锚点保持。 |
| EstimateRowHeight | `func (n *Node) EstimateRowHeight(h float64) *Node` | Experimental: 设置 MeasuredList 未测量行的估算高度（`h <= 0` 或非 MeasuredList 忽略）；未设置时使用已测量行均值（无测量时取主题 `Metrics.RowHeight`）。 |
| RowGap | `func (n *Node) RowGap(gap float64) *Node` | Experimental: 设置 MeasuredList 行间距（负值夹 0）；其他节点忽略。 |
| Overscan | `func (n *Node) Overscan(count int) *Node` | 设置上下额外预挂载行数（默认 3，负数夹到 0；List 与 MeasuredList 生效）。 |
| Selection | `func (n *Node) Selection(sig *Signal[int]) *Node` | 绑定 List 选中索引（单选为选中项索引，`-1` 为无选中；多选下为活动光标索引）；`nil` 恢复内部信号。 |
| MultiSelect | `func (n *Node) MultiSelect(on ...bool) *Node` | 开启或关闭多选（无参默认 true；仅 List 生效）。 |
| CopyText | `func (n *Node) CopyText(fn any) *Node` | 设置行复制文本格式（传 `func(T) string`；`nil` 恢复默认——字符串 List 用元素本身，非字符串 List 默认不提供行复制）。已随 `v1.5.0` 纳入 G8 稳定基线（G8 1766，`v1.4.0` tag 尚无该方法）。 |
| SelectedIndices | `func (n *Node) SelectedIndices() []int` | 返回当前选中项索引的升序拷贝（不含越界索引；单选下长度为 0 或 1）。 |
| EnsureVisible | `func (n *Node) EnsureVisible(index int) *Node` | 最小滚动使第 `index` 行进入视口（已可见则不改变偏移），不改选中；仅 List 生效。 |
| ScrollToIndex | `func (n *Node) ScrollToIndex(index int) *Node` | 滚动使第 `index` 行位于视口顶部（夹取到滚动范围，关闭贴底），不改选中；仅 List 生效。 |

## 相关组件

- [Each 动态列表](/components/each/)
- [Scroll 滚动容器](/components/scroll/)
- [Show 条件渲染](/components/show/)
- [编程模型：List 与 Each 取舍](/docs/programming-model/)
