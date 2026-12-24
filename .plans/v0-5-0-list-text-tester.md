# v0.5.0 大规模列表、文本边界与 Tester 工程化（P1-D）实施 Plan

> 状态: done（WP1–WP4 本地实现、测试、性能基准、破坏性变异与全量无 cgo/doc 门禁全部收口；提交、PR、合并、tag 与 Release 未获本轮授权，显式保持 `未执行`）
> task-id: v0-5-0-list-text-tester
> 最后更新: 2026-12-24
> 来源: 用户 2026-12-24 要求「按路线图开始实现 v0.5.0」；规格为 `.plans/roadmap-v0-2-v1.md` §3.4 与 §4 跨版本门禁。无独立 Task/Domain Spec，稳定契约回写组件页、`programming-model.md`、`api.mdx` 与 `docs/input.md`。

## 范围与硬约束

- 基线：`main` `490c83f`（`v0.4.0` 已发布），本机 macOS arm64（Apple M1 Pro），Go `CGO_ENABLED=0`、零 `import "C"`、零新增外部依赖。`BenchmarkLayout` 基线 5 次中位 **87,721 ns/op**，0 B/op、0 allocs/op。
- 子代理复核记录（`不可验证`）：本版于 2026-12-24 实测委派只读 `reviewer` 子代理 `V05PlanReviewer` 复核 Plan，启动 1.0s 即被模型服务以 429 `Token Plan 用量上限` 拒绝（`request_id: 077be31e2445e817e11d105cef9c77a1`，与 v0.4.0 同一外部配额限制），未取得子代理审查报告；按技能与 `TEST.md` 四态如实记 `不可验证`，改由主 Agent 按同一清单自审 + 6 路破坏性变异 + 原生 CI 实证补足。
- WP1–WP4 全覆盖，明确两个范围裁决（不悄悄缩窄）：
  1. **List 行高**：按 §3.4「固定行高先交付稳定正确版本，不拿未测估算冒充稳定」本版只交付固定 `RowHeight`（O(1) 偏移与精确滚动条 `scrollMax`）；估算/动态行高前缀索引列为非目标写入文档与 Release Notes 素材，不导出未完工估算 API（§4.3 熔断）。
  2. **BiDi/RTL**：LTR 主向 + CoreText 单行内嵌 RTL 由 `CTLine` 显示；完整 UAX #9 双向光标映射标为**未支持**，输出支持矩阵到 `docs/input.md`，不半做混排光标。
- `Kind`/`OpKind` 枚举只追加不重排；List 复用 `kindScroll`（`n.kind == kindScroll`，滚动条/滚轮/裁剪/横向偏移既有逻辑直接生效），列表私有状态挂在 `n.inter.list` 旁表（§4.4 旁表规则，普通 Node 不加字段膨胀）。
- 文本内部 caret/选区统一保持 **rune index**（且恒落在 grapheme cluster 边界）；IME `TextRange`/`CharacterIndexForPoint`/`FocusedIMERanges` 保持 **UTF-16 code unit index**（只在 `composition.go`/`ime_index.go` 边界转换），grapheme index 为**簇序号**（0 起）；GoDoc 与 `api.mdx` 明确三者单位（§4.4）。

## 调用方用法与导出签名（先定契约）

```go
// List：items 与 Each 相同支持切片、func() []T、*Signal[[]T]、*Memo[[]T]（ListValue[T] 放宽到 T any）
rows := ui.List(items, func(it Item) int { return it.ID }, func(r ui.ListRow[Item]) {
	ui.Column().Fill().Pad(8).Children(func() {
		ui.Text(func() string { return fmt.Sprint(r.Index(), ": ", r.Item().Title) })
	})
}).RowHeight(36).Overscan(3).Selection(selIdx).Height(400)
// 滚动与选择：n.EnsureVisible(i)、n.ScrollToIndex(i)、n.MultiSelect(true)、n.SelectedIndices() []int

// 文本：TextArea 默认软换行，.NoWrap() 切回不折行，.WrapLines(true/false) 显式控制
ta := ui.TextArea(sig).Width(360).Height(200).NoWrap()

// 时钟与 Tester
tt.SetClock(time.Unix(1000, 0))
tt.Advance(699 * time.Millisecond)
tt.HoldModifiers(ui.ModShift); tt.ClickWithMods(x, y, 0); tt.ReleaseModifiers()
tt.AssertTexts(...) // 精确比较 Texts() 切片
tt.WaitFor(cond, time.Millisecond) // Pump + Advance 确定性推进虚拟时间，不 sleep
```

- `ListRow[T]` 为含未导出字段的值结构（`indexSig *Signal[int]`、`itemSig *Signal[T]`），方法均用值接收器：`Index() int`、`Item() T`（分别在绑定内响应式读 `indexSig`/`itemSig`）与 `ItemSignal() *Signal[T]`。
- `ListValue[T]` 约束从 `T comparable` 放宽为 `T any`（仅约束 `[]T | func() []T | *Signal[[]T] | *Memo[[]T]` 类型集，不要求 `T` comparable）；`Each[T comparable, ...]` 自身约束不变。`List` 签名为 `func List[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(ListRow[T])) *Node`（Go 不允许联合约束直接做参数类型，与 `Each` 一致；`api.mdx` 写 `go doc` 原样签名）。
- 新导出非泛型签名清单：
  - `Node`：`RowHeight(h float64) *Node`（List 专用，默认取 `Theme.Metrics.RowHeight`）、`Overscan(count int) *Node`（默认 3，负数夹到 0）、`Selection(selected *Signal[int]) *Node`（单选活动索引绑定，`-1` 无选中，nil 用内部信号）、`MultiSelect(on ...bool) *Node`、`SelectedIndices() []int`（升序拷贝）、`EnsureVisible(index int) *Node`、`ScrollToIndex(index int) *Node`、`WrapLines(enable ...bool) *Node`、`NoWrap() *Node`（后两者仅 `kindTextArea`）。
  - AX：`AXRoleList AXRole = "AXList"`、`AXRoleRow AXRole = "AXRow"`；`AXNode` 追加导出字段 `Selected bool`、`PosInSet int`（ARIA 1 起序数）、`SetSize int`（总行数；0 表示未提供）——只追加字段，bridge 同步 `AXSelected`、`AXIndex`（0 起）及 `isAccessibilitySelected`/`accessibilityIndex` 原生可读断言。
  - 文本坐标纯函数：`UTF16IndexFromRuneIndex(text string, runeIndex int) int`、`RuneIndexFromUTF16Index(text string, utf16Index int) int`（落在代理对内部时向下夹到该 rune 起点）、`GraphemeCount(text string) int`、`GraphemeIndexAtRuneIndex(text string, runeIndex int) int`（返回包含该 rune 位置的簇序号，越界夹紧）、`RuneIndexAtGraphemeIndex(text string, graphemeIndex int) int`（返回第 `g` 个簇起始 rune index，`g == count` 时返回总 rune 数）。
  - Engine/Tester/原生回调：`(e *Engine) HandleModifiers(mods Modifiers)`（更新持有修饰键并按 Shift/Ctrl/Alt/Cmd 固定顺序对变化位冒泡 `KeyEvent{Key: "Shift"/"Control"/"Alt"/"Command", Mods: 新mods}`，`Mods` 含位表示 down、不含位表示 up）；`Tester`：`SetClock(t time.Time)`、`ClockNow() time.Time`、`Advance(d time.Duration)`、`HoldModifiers(mods Modifiers)`、`ReleaseModifiers(mods ...Modifiers)`（无参清空全部，带参清指定位）、`AssertTexts(want ...string) bool`、`WaitFor(cond func() bool, step time.Duration, timeout ...time.Duration) bool`（默认虚拟预算 5s，`step<=0` 归一 1ms，循环 `Pump`+`Advance`+`runtime.Gosched()`，零 `time.Sleep`）。

## 各工作包设计要点

- **WP1 绘制视口剔除（先行，低风险）**：
  - `paintNode` 保留原签名供兼容调用，内部走 `paintNodeClipped(n, s, clip Rect, hasClip bool)`（栈上值传参，`Rect` 4 个 float64 无堆分配）；`kindScroll` 压入与其 `contentRect()` 相交的当前 clip，循环子节点前先做相交短路。非 overlay 普通子树只在子 `abs` 非零面积且父容器非 `Overlay` 时按子树包围盒短路（`Overlay` 与负偏移直接跳过短路，保证现有 overlay/stack 绘制像素零回归）；与 `n.abs` 相交但含绘制外溢的 `kindTabs`/`kindRichText` 保守不排除。
  - `Wrap`：根据有效绘制 clip（外层 clip 与 `cr` 交集）直接以 O(1) 整数上下界只遍历可见行区间 `iStart..iEnd`，baseline `cr.Y + i*lineH + m.Ascent` 不变；`paintStaticSelection` 对超可视范围的 `info.top` 同样跳过（保持选区矩形一致）。
  - `TextArea`：`paintTextArea` 按 `n.scrollY` 与外 clip 计算可见行号范围（整数上下界），只为可见行发射 `OpText` 与选区 `OpRect`；光标行仍在可见区内照常画线。TextArea `OpClip` 保留在外层保证 CoreGraphics 行为兼容。
- **WP2 虚拟化 `List`（`kindScroll` + `listState`）**：
  - `listState`（存 `inter.list`）：`rowH float64`（默认主题 `Metrics.RowHeight`）、`overscan int`（默认 3）、`itemsFn func() []T`（封装 `V`）、`keyOf func(T) K`、`buildRow func(ListRow[T])`、`itemSource` 响应式订阅 `NewEffect`（在 List 所在 owner 下）读取当前 `items []T`；`mounted []*listSlot[T]`（严格按窗口顺序对应绝对索引 `winStart..winEnd`）+ `byKey map[K]*listSlot[T]`；选择状态 `selSig *Signal[int]`、`selectedSet map[int]struct{}`（多选选中索引集合，单选时只含选中项）+ `anchor int`（Shift 范围锚点）、`selExternal` 绑定同步标志；`pendingEnsure int`（布局前 `cr.H==0` 时延迟 Ensure 请求）。
  - `listSlot[T]`：`key K`、`idx int`、`node *Node`（行根，`owner = ro` 子作用域 `ro *owner`）、`indexSig *Signal[int]`、`itemSig *Signal[T]`。`row` 构建在 `ro` + `currentOwner = ro` + `curBuilder.parent = 临时收集 holder` 下运行一次（`contextState` 保存恢复）：只产 1 个节点时直接作为行根，0 个或多个时包一层 `kindBox`；行根强制 `.Height(rowH)`（固定高）并直接加入 List 的 `n.children`，绝不走 `Each`。
  - 窗口同步（在 `placeListChildren` 和 items 变化 effect 中执行，复杂度 O(窗口行数) 而非 O(totalCount)）：
    - `contentH = float64(len(items))*rowH`，`n.scrollMax = max(0, contentH-cr.H)`，夹取/跟随后 `scrollY`；`firstVis = floor(scrollY/rowH)`、`lastVis = ceil((scrollY+cr.H)/rowH)`，`start = max(0, firstVis-overscan)`、`end = min(len(items), lastVis+overscan)`（空列表或 `cr.H<=0` 时按需处理，`cr.H<=0` 挂 0 行）。
    - 位置复用：对 `i ∈ [start, end)` 按 `k = keyOf(items[i])` 先查 `byKey` 且本轮未占用 → 复用旧 `slot`（`itemSig.Set` 仅当 `!safeEqual` 或键对应值变化时写信号、`indexSig.Set(i)` 仅当索引变才写——用单独 `oldIndex` 判断避免触发相等/多余重跑；非 comparable `T` 总是调用 `itemSig.Set` 由用户 `Item()` 绑定自行取值，或直接比较 `itemSig.Peek()` 不可比时跳过比较直接 Set：采用直接 `itemSig.Set` 配合 `Signal.Set` 默认相等比较对 comparable T 自动去重）；未命中的新 key 创建新 `slot` 并执行一次 `buildRow`。所有未被复用的旧 `slot` 从 `n.children` 移除、`markDetached`、`ro.dispose()`（同步解链父 owner）并释放 `byKey`。
    - 单次 `placeListChildren` 结束后 `n.children` 重排为当前窗口顺序、`e.dropDetached()`、`layoutNodeChanged`；每行用 `e.placeTree(rowNode, Rect{X: cr.X, Y: cr.Y + float64(i)*rowH - n.scrollY, W: cr.W, H: rowH})` 精确放置（固定高，无 `measure` 20,000 项开销）。`RowHeight` 改动更新所有现存行根高度。
  - 销毁行焦点规则：移除行子树前先检查 `e.focused` 是否为该行根或其后代，若是则 `e.setFocused(listNode)`（List 容器保留窗口焦点与 roving 焦点环，重绘按 `selectedIndex` 高亮选中行；滚回时 `EnsureVisible`/选中态一致）。
  - 点击与键盘：在 `HandleMouseDownWithMods` 的 `bubblePointerDown` 未消费之后，沿 `hit.parent` 链找 `kindScroll` 且带 `listState` 的祖先 List 并定位其直接子行根 → 计算行索引，单选置唯一选中或按 `MultiSelect` + `Shift`/`Cmd`/`Ctrl` 扩展/切换选中，写入 `selSig`（触发 `Selection` 外部信号同步）并 `e.setFocused(listNode)`。`focusable()` 对带 `listState` 的 `kindScroll` 返回 true；`HandleKey` 非文本分支对 List 处理 `Up/Down/Home/End`（`selectedIndex == -1` 时 Up/Down 均落 0，Shift 在多选时从 `anchor` 扩选）并自动 `EnsureVisible`。
  - AX：List 容器发 `AXRoleList`（显式 `Role` 可覆盖），可视裁剪内挂载行发 `AXRoleRow`（Label 取行内文本拼接、`Selected`、`PosInSet = absIdx+1`、`SetSize = len(items)`），行内子控件继续按现有 walk 发射（只遍历已挂载行，不访问未挂载 20,000 项）。原生 `internal/macos/ax.go` 对 `a.Role == AXRoleRow` 调 `setAccessibilitySelected:`，`PosInSet > 0` 时若 `respondsToSelector:` 支持则调 `setAccessibilityIndex:`（传 `PosInSet-1` 的 0 起索引）。
- **WP3 文本基础升级**：
  - 软换行缓存 `taLineCache`（存 `inter.taLines`）：逻辑段落按 `\n` 切分并记录起始 rune 偏移；按段落缓存 `map[string][]runeSpan`（段落串为 key，值是该段视觉行的 rune 区间列表）+ `wrapWidth`（内容区宽 `cr.W`）、`fontSize/fontWeight` 变化时整体清空；文本变化时同宽下未变段落字符串直接命中缓存（只重排改动段落，记录 `rebuiltParagraphs` 计数供测试断言），纯空白换行产生空视觉行保持行数一致。
  - 统一视觉行映射：`visualLine{start, end int}`（`start/end` 为组合文本 `display` 的 rune 区间；段间换行符归属到该行 `end+1` 关系由 helper 统一定义）。提供唯一入口 `e.textAreaVisualLines(n, display)` 与 `visualLineForCaret(lines, runeCaret)`、`pointInVisualLine` 映射，让 `paintTextArea`（行文本、选区、光标）、`textIndexAtPoint`、`CharacterIndexForPoint`、`Up/Down`（沿视觉行上下移动保持行内相对列）、`lineBounds` Home/End（保持逻辑段落行界）与 `syncTextAreaScroll`（`scrollMax = max(0, len(visLines)*lineH - cr.H)`、按视觉行 reveal `top..top+lineH`）共用同一映射与 `lineH`/`baseline` 公式（caret `top = cr.Y + float64(visIdx)*lineH - n.scrollY`、文本 baseline `top + m.Ascent`）。`NoWrap` 时视觉行直接等于逻辑行（走同一 helper，零分叉两套坐标）。测量 `kindTextArea` 自然高时若开软换行用内容宽计算视觉行数高度。
  - 纯 Go UAX #29 grapheme 表：从官方 Unicode UCD 固定版本（优先 `16.0.0`，含 `GraphemeBreakProperty.txt`、`emoji-data.txt` 的 `Extended_Pictographic` 与 `DerivedCoreProperties.txt` 的 `InCB`；下载在实现期一次性进行并校验 Unicode 版本声明）生成精简 `[][2]rune` 区间表到 `ui/grapheme_table.go`（提交生成脚本 `internal/tools/gen_grapheme/` 仅标准库，可复现；运行期零外部依赖零网络）。实现 GB3–GB13（含 GB9c InCB、GB11 emoji ZWJ、GB12/13 区域指示符奇偶对）单遍 `graphemeBreaks(runes []rune, start, end int)` 状态机。
  - 光标/编辑接入：`HandleKey` 的 Backspace/Delete 默认目标（无 Alt/Cmd 且选区为空）改为前一/后一 grapheme 边界（局部从最近 `\n` 控制符起扫，避免长文 O(N) 每次退格）；Left/Right（含 Shift）每次跳 1 个 grapheme；`moveCaretVertical`（`NoWrap` 逻辑行内列按 rune 保留时也对齐到最近 grapheme 边界）、点击 `textIndexAtX`（按 cluster 字符串测量宽度并返回簇边界索引）、`textIndexAtPoint`/`CharacterIndexForPoint`/`moveCaretToPoint`/`beginTextMouseSelection`/`wordSpanAtRunes` 与 `textUnitBounds` 结果均吸附到 grapheme 边界（双击非词单位选中整个簇，词选区扩到完整簇）；输入法 `CommitText`/`CommitTextRange`/`SetMarkedTextRange` 提交后的 caret 落在 grapheme 边界，UTF-16 互逆用 4 个公开纯函数走查并在 GoDoc 写明坐标单位。`wrapText` 折行最小单位同步改为 grapheme cluster（避免 emoji/组合符中间断行），`Wrap` 绘制与测量共用现有 `wrapLines` 缓存路径。
- **WP4 Tester 与时钟**：
  - Engine 加 `clock *manualClock` 与 `heldMods Modifiers` 字段；`manualClock` 保存 `now time.Time`、单调递增 ID 与定时任务切片（`at`、`interval`、`fn`、`cancelled`）及帧回调切片。`Tester.SetClock(t)` 初始化 `clock`（若已存在保留当前任务但重置 `now = t`）并把 `e.nowFn` 设为读 `clock.now`（切换前已有 `nowFn` 不再调用）；`Tester.ClockNow()` 未启用虚拟时钟时返回 `e.now()`。`Tester.Advance(d)`（`d < 0` 视为 0）把 `now` 前移，按 `(at, id)` 顺序同步执行所有到期任务（周期任务重排下一次触发点，执行中取消的任务跳过）和帧回调，最后调用 `t.Pump()`；全程不创建 `time.Timer`/不启动墙钟 goroutine。Select typeahead 超时条件改为 `now.Sub(e.typeaheadAt) >= selectTypeaheadTimeout`（窗口 `[0,700ms)`，使 `Advance(699ms)` 保留、`Advance(1ms)` 到 700ms 即 reset；既有测试只用 `2*timeout` 与 `50ms` 偏移均不受影响，文档同步「不足 700ms」）。
  - `HandleModifiers(mods)` 更新 `e.heldMods`，对固定顺序 4 个修饰键位中发生变化的位从 `e.focused`（nil 则 `e.root`）沿 `bubbleKey` 冒泡 `KeyEvent{Key: 名, Mods: mods}`（down 时 `Mods` 含该位，up 时不含）并 `invalidateNow()`；`HandleKey` 与 `HandleMouseDownWithMods` 入口把 `ev.Mods`/`mods` 与 `e.heldMods` 按位或合并。原生 `Callbacks` 增加可选字段 `OnModifiers func(mods ui.Modifiers)`（若 `api.mdx` 内联写了 `Callbacks` struct 则同步 struct 签名），`internal/macos/view.go` 注册 `flagsChanged:` 把 `modifiersFromFlags` 回调出去，`app_darwin.go` 接到 `eng.HandleModifiers`；窗口失焦 `HandleFocusLoss` 同时释放 `heldMods`（与原生 keyUp 丢失对齐）。原生主线程 smoke 加 `flagsChanged`/`HandleModifiers` 选中态断言。

## 验收证据映射（四态：`通过`/`失败`/`未执行`/`不可验证`）

| 验收项 | 证据类型与命令（根目录，除注明外） | 通过判据 | 结果 |
| --- | --- | --- | --- |
| WP1 规模绘制剔除 | RED 先行：`/tmp/v05-red-wp1.log`（未实现前 Scroll 画满 5,000 个 `OpText`、TextArea 画满 10,000 个，测试失败）。GREEN：根目录 `CGO_ENABLED=0 go test -race ./ui -count=1 -run 'PaintCull\|TextAreaVisibleLinesPaintOnlyWindow'`（另加 `TestWrapVisibleLinesPaintOnlyWindow` 在 ui 全包内运行） | 5,000 子节点 Scroll 只画 `<=30` 个 `OpText`；滚动后中部行绘制且 `scrollMax >= 90,000`；嵌套横纵 Scroll 只画各自裁剪内项；`Overlay` 负偏移不回归；10k 行 TextArea 只画 `<=20` 个 `OpText` 且选中 `OpRect <=24`；5,000 子树剔除遍历稳态 `AllocsPerRun <= 8` | `通过`（新测试退出码 0；稳态 `AllocsPerRun` 实测通过阈值断言；ui 全包 `-race` 通过） |
| WP2 List 规模/owner/选择/焦点 | RED 日志 `/tmp/v05-red-wp2.log`。GREEN：根目录 `CGO_ENABLED=0 go test -race ./ui -count=1 -run 'VirtualList'` | 20,000 非 comparable item（含 `[]string` 字段）List 首屏挂载 `13` 行（`<= 10 + 2*3`）；中部稳态小滚 2 行恰好新建 2 行、销毁 2 个旧 owner 并触发 2 次 `OnCleanup`（`cleanups == 2`）、重叠行节点指针零变化、离开行 `detached=true`；`n.owner.children` 与共享信号订阅数不随 30 次跳转泄漏增长，关闭后订阅归零；`Index()`/`Item()` 更新不重建行且纯滚动已挂载重叠行绑定 0 次重跑；单/多选 Shift 范围与 Cmd 切换、Up/Down/Home/End 自动 reveal、EnsureVisible/ScrollToIndex；AX `Selected`/`PosInSet=idx+1`/`SetSize=200` 及 AX `"press"` 选中行；聚焦子控件滚出 overscan 后焦点落在 List 容器 | `通过`（`VirtualList` 6 项测试 `-race` 退出码 0，且纳入 ui 全包 `-race` 通过） |
| WP3 软换行与 grapheme/UTF-16 | RED 日志 `/tmp/v05-red-wp3a.log`、`/tmp/v05-red-wp3b.log`。GREEN：`CGO_ENABLED=0 go test -race ./ui -run 'TestGrapheme\|TestUTF16\|SoftWrap\|GraphemeEditing'`，另跑 `CGO_ENABLED=0 go test ./ui -run=^$ -fuzz=FuzzGraphemeUTF16 -fuzztime=5s` | 软换行默认开启且 `.NoWrap()`/`WrapLines` 可切回；分数度量 `fractionalLineMeasurer` 下点击/Up/Down/Cmd+End 光标与绘制 caret `OpLine`、文本 baseline 精确一致且与 `CharacterIndexForPoint` rune 索引相等、reveal 在视口内；编辑 40 段中的 1 段 `rebuiltParagraphs` 增量恰为 1、宽度变化全量失效；emoji ZWJ/旗帜/组合音标 Backspace/Delete/Left/Right/双击与 IME `CommitTextRange` 代理对边界安全；rune↔UTF-16 与 rune↔grapheme 边界互逆；BiDi 支持矩阵写入 `docs/input.md` | `通过`（单测全过；5s fuzz 执行 `95,651` 次、`new interesting: 110`，0 失败，未在仓库生成额外 corpus 文件；官方 Unicode 16.0.0 UCD 生成表含 sha256 溯源头，生成器 `internal/tools/gen_grapheme` 可复现） |
| WP4 虚拟时钟与修饰键/外部包 | RED 日志 `/tmp/v05-red-wp4.log`。GREEN：`CGO_ENABLED=0 go test -race ./ui -count=1 -run 'ManualClock\|HandleModifiers\|HoldShiftClick\|ExternalTypeahead'` 及 ui 全包 `-race -count=3` | `Advance(699ms)` 后 `b` 拼成 `"ab"` 不 reset，`699ms + 1ms`（累计 700ms，`>=` 边界）后 `b` 重置前缀；定时任务按 `(at, id)` 顺序、取消幂等与周期推进准确，帧回调每次 Advance 只跑一次，`Close` 清空队列；外部 `package ui_test`（`clock_external_v05_test.go`）只用公开 API 完成 typeahead 窗口测试，无 `time.Sleep`，测试内断言墙钟 `<100ms`（实测运行 `0.00s`）；修饰键 down/up 冒泡、按住合并进普通 Click/Key、部分释放与失焦清空全部通过 | `通过`（退出码 0，含 `-race` 重复 3 次全绿） |
| 原生桥与像素/AX smoke | 根目录 `CGO_ENABLED=0 go test ./internal/macos -count=1` 与 `CGO_ENABLED=0 go test -race ./internal/macos -count=1 -run TestNativeMainThreadWindowLifecycleSmoke` | smoke 输出 `KITE_WINDOW_SMOKE_OK`；原生 `KiteAXElement` List 角色 `AXList`/`AXRow`、`isAccessibilitySelected`、`accessibilityIndex`（0 起）与 `accessibilityPerformPress` 写回 `Selected` 后重读一致；`flagsChanged:` 选择子已注册并回调 `OnModifiers`；原有像素测试全过 | `通过`（两次均 `PASS` 输出 `KITE_WINDOW_SMOKE_OK`，含 `-race` 下原生 smoke 全绿；`internal/macos` 全包测试退出码 0；未改 `internal/macos` 生产 AX 之外绘制代码） |
| 性能基准与预算 | 参考机 Apple M1 Pro（`darwin/arm64`）、Go 1.25.12、`CGO_ENABLED=0`、基线 commit `490c83f`，执行 `CGO_ENABLED=0 go test -run=^$ -bench='BenchmarkList20k\|BenchmarkLayout' -benchmem -count=7 ./ui`（日志 `/tmp/v05-bench-clean.txt`） | 记录基准循环明确语义下的 ns/op、B/op、allocs/op；`BenchmarkLayout` 中位相对基线 87,721 ns/op 回退 ≤20%（且 0 alloc 不变） | `通过`：`BenchmarkLayout` 7 次中位 **89,912 ns/op**（基线 87,721，变化 **+2.50% ≤ 20%**，**0 B/op、0 allocs/op**）。`List20kFirstScreen`（每次含新建 Engine/构建视图/首帧 Scene/Close）中位 **571,030 ns/op**、**238,261 B/op**、**1,472 allocs/op**（20k 数据只构建窗口行）；`List20kScroll10k`（每次循环含 `9990→10000` 与返回 `9990` 两次 10 行小步窗口平移）中位 **418,413 ns/op**、**116,824 B/op**、**744 allocs/op**；`List20kScrollJump10k`（每次循环含 `ScrollToIndex(10000)` 与回 `0` 两次整窗替换）中位 **97,439 ns/op**、**217,497 B/op**、**1,489 allocs/op**；`List20kSingleRowTextChange`（单元素原地改标题 + `Notify` 往返两次更新+Scene）中位 **8,961 ns/op**、**96 B/op**、**2 allocs/op**——首轮基准暴露 items effect 每次通知 `append` 全量拷贝 20k 切片导致 1.6MB/op 后，已去掉 List 内部切片拷贝（只读引用 + `itemsGen` 仅源变化才 Set `itemSig`）并复测确认从 ~370µs/1.6MB 降到 ~9µs/96B。CI 不在共享 runner 设墙钟阈值。 |
| 静态/交叉/race/doc 门禁 | CI 等价（根目录，代码最后一次修改后执行）：`gofmt -l ui internal cmd examples *.go` 无输出、`! grep -rn --include='*.go' 'import "C"' .`、`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test ./... -count=1`、`CGO_ENABLED=0 go test -race ./ui -count=1`、`GOOS=darwin GOARCH=arm64` / `GOOS=linux GOARCH=amd64` / `GOOS=windows GOARCH=amd64` 的 `CGO_ENABLED=0 go build ./...`；`cd website && bun run doc:check` | 全部退出码 0；签名与字段对账一致、链接与锚点 0 缺失；示例代码实跑通过 | `通过`：所有 Go 门禁退出码 0（既有测试仅两处按新默认软换行显式标 `.NoWrap()` 保持原测试语义、无删断言，另一处嵌套测试修正夹具使被测节点确在视口外）；`doc:check` 退出码 0：自测 9/9、`check-docs.mjs` 核对 **393** 条函数签名与 **13** 个结构体字段、`astro check` 0 errors、构建 **39** 页、**3111** 个链接/锚点 **0 缺失**（日志 `/tmp/v05-doc-check.log`）；`api.mdx` 反向脚本核对 33 个新符号标记 100% 覆盖；`list.md` 与 `textarea.md` 示例在临时 module 编译并实跑通过（点击跳 10000 行与回 0 均按预期绘制对应文本，日志 `/tmp/v05-doc-code-verify.log`，临时目录已删除）；版本声明 `README.md`/`AGENTS.md`/`getting-started.md` 均为 `v0.5.0` |
| 破坏性变异 | 6 个 `ovnfs` 隔离检出各注入单一语义变异后运行对应目标测试，结束全部 `ovnfs rm` 清理 | 每个语义变异都必须使目标测试以断言失败非零退出（0 存活） | `通过`：**6/6 语义变异全部被测试断言杀死**（退出码均非 0）：①去掉 Scroll 子树 clip 相交判断 → `TestPaintCullScrollSubtreeOpsAndOffsets` 失败（画满 5,000 `OpText`）；②List 离窗行不调 `ro.dispose()` → `TestVirtualList20kScaleWindowAndOwnerLifecycle` 失败（`disposed 0 owners, want 2`）；③Backspace 退回 `n.caret - 1` → `TestGraphemeEditingNavigationDeleteAndDoubleClick` 失败（家庭 ZWJ 残留 `"👨\u200d👩\u200d👧\u200d"`）；④typeahead `>=` 退回 `>` → 外部包 `TestExternalTypeaheadWindowWithVirtualClock` 失败（700ms 仍得 `"Able"` 而非 `"Bravo"`）；⑤`textAreaVisualLinesWidth` 强制 `noWrap := true` → `TestTextAreaDefaultSoftWrapAndExplicitNoWrap` 失败；⑥`listRowMeta` 返回 `Selected=false, SetSize=0`（`v05mut6b`）→ `TestVirtualListSelectionKeyboardAndAX` 失败（`row AX SetSize = 0, want total 200`）。日志 `/tmp/v05-mut1.log`..`v05-mut5.log`、`/tmp/v05-mut6b.log`，所有自建 `ovnfs` 检出已 `ovnfs rm` 清理。独立 `reviewer` 子代理审查（Plan 与代码）如实标 **`不可验证`**（Plan 阶段实测 `V05PlanReviewer` 因 429 Token Plan 配额 1s 拒绝，`request_id 077be31e2445e817e11d105cef9c77a1`，未再消耗额度重试，改由主 Agent 自审 + 基准实证修复 + 6 路变异补足）。 |
| 远端 PR/CI/tag/Release | 本轮指令为「按路线图开始实现 v0.5.0」，未包含 commit/push/PR/merge/tag/Release 授权 | 不执行 git commit/push/PR/tag/Release，全部改动保留在本地工作树，远端 tag 未创建 | `未执行`（按协作规范显式未授权；待用户明确选择后再执行） |

未覆盖验收数：0（本地功能验收、性能预算、破坏性变异与 CI 等价门禁均 `通过`；外部 reviewer 子代理复核一项因模型配额 429 记 `不可验证` 并已说明；git 提交/远端 CI/发布属未授权动作显式 `未执行`）。

## 实施顺序（7 步，含 throughput checkpoint）

- **Throughput checkpoint**：阻塞链路为 WP1（`paintNode` clip 参数与 `TextArea` 行区间映射接口）→ WP3（`textAreaVisualLines` 统一映射决定 `paintTextArea`/caret/坐标/`syncTextAreaScroll` 共同签名）。可独立并行准备：WP2 的 `List` 旁表与窗口槽位算法（只依赖 `placeTree` 与 `kindScroll`）、WP4 的 `manualClock` 与 `HandleModifiers`（独立字段与方法）。共享可变状态仅 `ui/element.go`/`nodeInteraction`（`ui/interaction.go` 或 `accessibility.go` 内定义）与 `HandleKey`/`HandleMouseDownWithMods` 分支——由主 Agent 单线程按序合入避免冲突，不 fan-out 写源码。

1. WP1 先写视口剔除与 TextArea/Wrap 可见行 `OpText`/`OpRect` 计数 RED 测试（含嵌套 Scroll 与 Overlay 不受影响断言）。检查：新测试 RED（或行为断言失败）后实现 `paintNodeClipped`、Wrap/TextArea 可见区间发射与 `paintStaticSelection` 越界跳过，跑相关测试与 `internal/macos` 像素测试通过。
2. WP3 纯 grapheme 先行：下载固定 UCD 版本原始表、写标准库生成器生成 `ui/grapheme_table.go`；先写 grapheme/UTF-16 互逆 property 与 `Fuzz` 种子测试 RED，再实现 UAX #29 状态机与 5 个公开转换函数。检查：property + fuzz 种子全过。
3. WP3 `TextArea` 软换行与统一视觉行映射：先写软换行点击/方向键/Home/End/Cmd+End/reveal/baseline 一致性与增量段落缓存计数测试 RED，再实现 `taLineCache`、`WrapLines`/`NoWrap`、统一映射接入 paint/point/scroll/key/IME。检查：既有 `TextArea` 测试按新默认软换行更新预期（不放宽断言）并全绿，`NoWrap` 锁定旧行为。同步 grapheme 到 Backspace/Delete/方向键/双击与 `wrapText` 簇边界。检查：文本全套测试 `-race` 过。
4. WP2 虚拟 `List`：放宽 `ListValue` 约束，先写 20k 规模不变量、owner 销毁计数、Index/Item 不重建、单/多选与键盘、EnsureVisible/ScrollToIndex、AX PosInSet/SetSize/Selected 与滚出 overscan 焦点保留测试 RED。再实现 `listState`/槽位同步/`placeListChildren`/点击键盘路由与 AX 字段，接入原生 `setAccessibilitySelected:`/`setAccessibilityIndex:` 与原生 smoke 扩展。检查：`ui` List 测试 `-race` 与 `internal/macos` 测试全绿。
5. WP4 时钟与 Tester：先写 typeahead 699ms/700ms、定时任务顺序/取消、`HoldModifiers`/`ReleaseModifiers`/`HandleModifiers`、外部 `package ui_test` typeahead 窗口测试（检查测试源码无 `time.Sleep`、运行 `<100ms`）RED。实现 `manualClock`、`SetClock`/`ClockNow`/`Advance`、`AssertTexts`/`WaitFor`、修饰键合并与 `flagsChanged:` 原生桥。检查：WP4 测试与既有 `select_typeahead_test.go` 全绿。
6. 独立复核与自审、6 路 `ovnfs` 破坏性变异、20k List 三基准 + `BenchmarkLayout` 基线对比、全量 race/交叉构建/原生 smoke/像素测试；修复全部失败项。检查：所有验收行有真实证据。
7. 文档收口：`components/list.md`（含 `## API` 与源码链接）、sidebar、`components.mdx`、`api.mdx`（含组件入口、ListRow 方法、新 Node 方法、转换函数、AXNode 新字段 struct 签名同步、Tester 新方法、Engine `HandleModifiers`）、`programming-model.md`（List vs Each 互链）、`components/scroll.md` 与 `components/textarea.md` 同步默认软换行与裁剪、`docs/input.md`（BiDi 矩阵、List 焦点链、grapheme 光标单位与 IME UTF-16 边界）、`README.md`/`AGENTS.md`/`getting-started.md` 版本 `v0.5.0`，以及 `DESIGN.md` 仅在设计意图需补充时改动（预期无需改动）。跑 `bun run doc:check` 与 5 段左右文档示例实编译运行。检查：所有适用门禁 `通过`、无授权项保持 `未执行`。

## 风险与回滚 / 幂等语义

- **软换行默认切换导致既有测试/用户布局变化**：内部坐标全部走同一 `textAreaVisualLines` 与 `lineH`；既有测试若硬编码了无折行长行换行数，只对齐到 `.NoWrap()` 明确声明旧意图或更新为新视觉行预期，绝不删断言；GoDoc、`textarea` 组件页与 Release Notes 草稿素材写明「默认开启软换行，`.NoWrap()` 回退」。
- **虚拟行窗口与 `Show`/行内 owner 嵌套**：槽位 `ro` 始终挂在 List `n.owner` 之下、按 `byKey` 与本轮占用表防一 key 双槽复用；异常构建（row builder panic）在 `ro` 上回滚半成品节点并销毁 `ro` 后重抛（沿用 v0.4 干净回滚模式），不留半挂载窗口。
- **grapheme 边界与 IME 范围冲突**：内部 `caret/selAnchor` 恒对齐 grapheme 边界；IME `replacementRange` 仍按 UTF-16 精确解释（保证系统输入法契约），仅将落点 caret 夹到合法 rune 与 grapheme 边界，避免在代理对或组合序列中切出非法光标位置。
- **虚拟列表 AX 与 20,000 项性能**：`AccessibilitySnapshot` 只遍历已挂载窗口行并用外层 clip 过滤 overscan 外行，保证 AX 树规模同样受窗口约束（文档同步说明虚拟 List 只为可视行提供 AX 快照项）。
- **回滚/幂等**：全部新功能由节点类型/`inter` 旁表门控（无 List 状态或非 TextArea 节点行为不变）；`Advance` 对已取消/已执行任务幂等跳过，`Close()` 清理时钟任务；公共历史未提交前无需回滚 tag。
