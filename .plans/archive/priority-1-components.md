# Priority 1：最刚需桌面组件第一批（Experimental 试验层）

> 状态: done（2026-12-25 完成实现、文档、原生像素/位图与浏览器验证，经用户授权 PR #15 squash 合并至 `main`（提交 `b2650d0`），远端 CI 双绿；已归档至 `.plans/archive/`）
> task-id: priority-1-components
> 来源: 2026-12-25 深入审计优先级 1 第一梯队（用户指令：先按优先级 1 推进，补最刚需的几个组件）。
> 分支: `feat/priority-1-components`（本地工作，未授权提交/推送/PR）。

## 目标与范围

以 Kite 现有 `*Node` 树、`List` 虚拟化、`OnKey`/`OnPointerDown`/`OnHover`/`Draw`、窗口级非模态 overlay 弹层基础设施实现 7 个刚需组件 + `Title` 语义标题，并接线当前 0 引用的 5 个 `ThemeMetrics` token。所有新增导出符号（类型、函数、`Node` 方法及导出方法）的 GoDoc 首行必须以 `Experimental:` 开头，**不进入 G8 冻结基线（809 保持不变）**，由 `generate-api-reference.mjs` 自动列入 `api.mdx` `## 实验区`。

### 公开 API 契约（签名固定，供并行开发与文档对账）

1. **窗口级非模态 overlay 基础设施（内部 `ui/overlay.go`）**：位于 `e.root` 最后子节点（布局忽略、绘制最后、命中优先、不受 Scroll clip 约束）；非穿透 overlay 面板阻挡底层 hover/click 穿透，支持窗外按下关闭（`onDismiss(overlayDismissOutsidePress)`，点面板内或 anchor 内不关）、Escape 关闭（先非穿透顶层 overlay，其次可见 Tooltip）、窗口失焦关闭、anchor 脱离树或禁用时自动关闭。`Tooltip` 气泡标记 `overlayPassthrough`（命中与指针直接穿透到下层）。
2. **Tooltip**：
   - `func (n *Node) Tooltip(text string) *Node`：悬停停留 500ms 后显示气泡（上方居中优先，上方空间不足放下方并夹取到窗口内；自然宽度超窗口时换行/夹宽）；离开悬停链、按下鼠标、禁用/脱离 anchor、窗口失焦或 Escape 立即隐藏；气泡本身不截获鼠标。
   - `func (n *Node) TooltipDelay(d time.Duration) *Node`：自定义悬停延迟（<0 按 0；默认 500ms）。延迟在未启用虚拟时钟时用真实 timer + `Engine.Post` 回 UI 线程，在 `Tester.SetClock` 后走引擎 manual clock（测试用 `Advance` 精确驱动，无 `time.Sleep`）。气泡字号用 `FontSizeCaption`、垂直 padding `SpaceXS`。
3. **Splitter**：
   - `func Splitter(dir Direction, first, second *Node, ratio *Signal[float64]) *Node`：`dir` 为 `Horizontal`（左右分栏，沿 X）或 `Vertical`（上下分栏，沿 Y），其他值 panic；`ratio` 初始比例（0..1 外按夹取后有效，nil 用内部 0.5）。拖拽分隔条、方向键（±0.02）、Home/End 到最小尺寸边界实时写回 `ratio`；外部 `ratio.Set` 也更新分栏。
   - `func (n *Node) MinPane(minFirst, minSecond float64) *Node`：两栏最小尺寸（默认 48pt，<0 归 0）；窄于最小尺寸总和时按剩余比例分配。分隔条宽 9pt 命中区、1pt 线；仅影响 `Splitter` 节点。分隔条可 Tab 聚焦（`Focusable`），有 hover/focus/drag 反馈与 `AXSplitter` 角色；悬停/拖拽期间原生光标为横向/纵向调整大小形状（新增 `CursorResizeLeftRight`/`CursorResizeUpDown` 并接 `NSCursor`）。
4. **RadioGroup**：
   - `func RadioGroup(options any, selected *Signal[string]) *Node`：options 支持 `[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string`（其他类型与 Select 一致 panic）；值即 option 字符串。默认竖排、`SpaceSM` 间距。
   - `func (n *Node) RadioDirection(dir Direction) *Node`：`Vertical` 或 `Horizontal`（其他值忽略），只影响 RadioGroup。
   - 未选中的已选项点击不取消选中；空格选中当前项；`Up/Left` 与 `Down/Right` 在启用项间循环移动焦点并选中；`Home/End` 到首/末启用项。roving tabindex：每组仅一个 radio 在 Tab 链中（优先选中项，否则首个启用项）。圆点外圈/内点/标签绘制复用主题 token，AX 角色 `AXRadioGroup`/`AXRadioButton`。
5. **Combobox**：
   - `func Combobox(options any, selected *Signal[string]) *Node`：返回可直接 `.Width`/`.Placeholder`/`.Key`/`.Disabled` 的 `kindTextInput` 单选过滤框；options 支持类型与 RadioGroup 相同。下拉浮层为窗口级 overlay（圆角 `RadiusLarge`、1pt 边框、`th.Surface` 底），内嵌虚拟 `List`。
   - 打开规则：点击右侧箭头区切换开关（箭头区用 `DrawOver` 绘制并预留右侧 padding）；`Down`/`Alt+Down` 关闭时打开；输入文字时打开并更新不区分大小写子串过滤结果。方向键 `Up`/`Down` 移动高亮（列表高亮通过 `Selection` 驱动，焦点留在输入框内，`EnsureVisible` 跟随滚动）。
   - 提交：按 `Enter` 提交当前高亮项；若无可选高亮但输入精确匹配（不区分大小写取首个）某选项则提交该项。点击下拉行立即提交并关闭、焦点留在输入框。提交写 `selected` 并把输入框文本同步为选项标签。未提交关闭（Escape、窗外按下、失焦）放弃过滤输入、恢复显示当前 `selected` 值（若 selected 不在 options 中则保留 `selected` 字符串原样；与 Select 不同的是不自动把首项写进信号）。外部 `selected` 变化在下拉关闭时同步输入文本。
6. **Table**：
   - `type TableColumn[T any] struct { Title string; Weight float64; Value func(T) string; Less func(a, b T) bool; Sortable bool }`（`Weight <= 0` 按 1；列宽按权重占内容宽百分比分配，`Weight` 即相对列宽权重；`Value` 提供单元格文本与默认排序键，`nil` 显示空串；`Less` 非空时作为该列升序比较器，否则按 `Value` 字符串字典序；仅 `Sortable` 列可点表头排序）。
   - `func Table[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[K]) *Node`：外层 Column 含固定高度 `ControlHeight` 表头（`FontSizeCaption`、`th.Muted`、底部分隔线、当前排序列 `↑`/`↓` 指示）+ 内嵌虚拟 `List`（`.Fill()`，固定行高默认 `RowHeight`；支持外层 `.RowHeight(h)` 转发）。
   - 表头点击排序列循环：未排序 → 升序 → 降序 → 升序（对已排序列切换升降序，不取消排序）。`func (n *Node) TableSort(column int, descending ...bool) *Node`：编程设置排序（越界忽略并 panic? 约定越界忽略不 panic，仅非 Table 忽略）。
   - 选择以行 key `K` 为准，排序变化后选中项跟随同一 key 并映射到新行号（外部 `selected` 指向的 key 不在当前列表时不选中任何行，不改写信号）；选中行由 List 绘制背景与 AXRow `Selected`/`PosInSet`/`SetSize`。行单元格用 `Percent` 宽 + `.Shrink(0)` + `.MaxLines(1, true)` 省略号，与表头同公式对齐。
7. **Tree**：
   - `func Tree[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[K]) *Node`：拍平当前可见节点（展开状态存内部 `map[K]bool` 并受控于初始值? 初始全部叶子收起、非叶子收起；提供展开全部/全部收起）到虚拟 `List`（`.Fill()`，支持 `.RowHeight(h)` 转发）。
   - `func (n *Node) ExpandAll() *Node` / `func (n *Node) CollapseAll() *Node`（仅作用于 Tree）：展开全部 / 收起全部非叶节点。
   - 行内容：缩进 `depth * 16` pt + 20pt 宽 disclosure 三角形按钮（无子项时显示占位空白保持对齐，点击切换展开且不触发选中；保留/重排 List 选中映射）+ `Text(label(item))`（选中文本对比度可读）。
   - 键盘 `Up/Down/Home/End` 移动行选中（复用 List `handleListKey` 与选中同步），`Left` 折叠当前行（已折叠则选父行），`Right` 展开当前行（已展开则选首个子行）；外部 `selected` 同步高亮行并 `EnsureVisible`（key 不在可见项时不选中，不改写信号）。AX 行通过 List 的 `AXList`/`AXRow` 暴露（树节点额外设置 `AXRoleOutline`? 保持 List 的 AXList/AXRow 并在文档说明）。
8. **FormField** 与 **Title**：
   - `func FormField(label string, control *Node) *Node`：Column 容器（`Gap` 使用 `SpaceXS`，默认 `MarginBottom` 用 `SpaceLG`；label 为 `FontSizeCaption` + `Muted` token，control 在下方）。
   - `func (n *Node) FieldHelp(help any) *Node`：`string`/`func() string`/`*Signal[string]`/`*Memo[string]`（用 `bindAny[string]`），空串隐藏帮助文本；显示在 control 下方，`FontSizeCaption` + `Muted`。
   - `func (n *Node) FieldError(err any) *Node`：同 `FieldHelp` 输入类型；非空时在下方显示错误色 `"!"` 标记 + 错误原文 `Text`（均 `FontSizeCaption`，原文颜色用 `th.Error` 并在 SetTheme 时跟随更新），并把错误摘要写入 control 的 AX hint（恢复时还原原 hint），不覆盖控件自身背景/边框色。仅影响 FormField 节点。
   - `func Title[V StringValue](v V) *Node`：页面标题文本（`FontSizeTitle` 默认 26，`WeightBold`），字号随 `SetTheme` Metrics 更新，显式 `.FontSize` 覆盖优先。
   - 5 个原先 0 引用 token 全部真实接线：`FontSizeCaption`（Tooltip、FormField、Table 表头）、`FontSizeTitle`（Title，替换 counter/gallery 硬编码大标题）、`RadiusLarge`（Combobox 下拉浮层圆角）、`SpaceXS`（Tooltip 垂直 padding、FormField 内部 Gap）、`SpaceLG`（FormField 默认下外边距）。

## 非目标

- 不纳入 G8 冻结基线（`api-freeze.json` 保持 809）；不加 `Table` 多列复杂分组/行内任意组件单元格、列拖拽调宽（后续稳定后再扩）、`Tree` 多选/拖拽移动、Combobox 多选/自由自定义值提交、模态 Popover/Dialog 焦点陷阱（留后续弹层批次）。
- 不引入新直接依赖、不引入 `import "C"`、不加 `Kind` 以外的公开枚举膨胀（公开只新增必要的 AXRole/CursorKind 常量，常量不进 apidump/G8）。
- 未获授权不 `git commit`、不 `git push`、不开 PR、不打 tag。

## 吞吐检查点（并行隔离）

- 阶段 A（串行，主 Agent 独占共享文件）：`element.go`（`kindRadio` 追加末尾）、`engine.go`（overlayLayer 挂载于 `ensureBuilt` 成功后、`layout`/hit/key/mouse/leave 钩子、`setHovered` 钩子）、`layout.go`（`layoutChildren` 排除 overlayLayerRoot、`placeTree` `placeFn` 钩子、`measure` `measureFn` 钩子、layout 前后 overlay 钩子）、`paint.go`（`kindRadio` 绘制与 cull 排除）、`pointer_selection.go`、`accessibility.go`、`cursor.go`、`theme.go`、`interaction.go`（`nodeInteraction` 新增字段）、`list.go`（`RowHeight` 向 `inter.innerList` 转发）、`internal/macos/cursor.go`、`ui/overlay.go`、Radio 内部绘制。阶段 A 测试全绿后才派生子任务。
- 阶段 B（4 个并行 ovnfs 子工作树，各自只新增分配给自己的 `.go` 与 `_test.go`，严禁改共享文件或彼此目录）：
  - A1 `tooltip-radio`：`ui/tooltip.go` + `ui/tooltip_test.go`、`ui/radio.go` + `ui/radio_test.go`。
  - A2 `splitter-form`：`ui/splitter.go` + `ui/splitter_test.go`、`ui/formfield.go` + `ui/formfield_test.go`（含 `Title` 与测试）。
  - A3 `table-tree`：`ui/table.go` + `ui/table_test.go`、`ui/tree.go` + `ui/tree_test.go`。
  - A4 `combobox`：`ui/combobox.go` + `ui/combobox_test.go`。
- 汇合后共享可变状态（`examples/gallery`、`internal/macos` 像素测试、website 文档、README/AGENTS）由主 Agent 单点修改，再统一跑全量验证。

## 证据映射（Task 验收 → 证据）

| 验收 | 证据类型与命令（工作目录） | 通过判据 |
| --- | --- | --- |
| 阶段 A overlay/钩子无回归 | unit + race：`CGO_ENABLED=0 go test ./ui -run TestOverlay` 与 `CGO_ENABLED=0 go test ./ui`（仓库根） | 退出 0；overlay 顺序/外点/Escape/失焦/owner 释放测试通过 |
| 7+1 组件交互/键盘/禁用/负例 | `NewTester`：`CGO_ENABLED=0 go test ./ui -count=1` 与 `CGO_ENABLED=0 go test -race ./ui` | 正常 + 边界/禁用/Show 移除清理/外部信号同步用例全部通过；无泄漏与 race |
| ThemeMetrics 5 token 接线与 SetTheme 更新 | `ui` 测试（断言 SetTheme 改 Metrics 后 caption/title/gap/radius/margin 更新，显式覆盖不被改写） | 断言通过；`rg` 确认 5 个 token 在实现中有真实引用 |
| 原生光标映射与绘制像素 | `CGO_ENABLED=0 go test ./internal/macos`（含 cursor 与新增 widget pixel 测试） | 退出 0；真 CoreGraphics 像素断言 Radio 内点/选中色、Splitter 线、Table 选中与表头、Combobox 浮层等 |
| 原生视觉检查（非单纯 build） | 用 `macos` bitmap 渲染工具导出 gallery 新组件页/组件拼盘 PNG 到 `/tmp` 并用 `read` 看图检查（另跑 `examples/gallery` 原生 smoke） | PNG 实际查看无明显错位/重叠/溢出/不可读；原生 smoke 退出 0 |
| G5/G8/代码块/站点链接 | `cd website && node scripts/generate-api-reference.mjs && npm run doc:check` | 退出 0；G8 基线仍 809，`## 实验区` 覆盖全部新 Experimental 符号，新增组件页 sidebar/卡片双向覆盖 |
| Go CI 等价与交叉编译 | 根目录 `gofmt`、`CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui`、darwin/amd64、darwin/arm64、linux/amd64、windows/amd64 构建 | 全部退出 0，无 `import "C"` |

## 风险与回滚 / 幂等

- **overlay 生命周期重入**：`dismissOverlay` 幂等（`entry.closed` 先置位再执行回调/dispose），owner 清理函数再触发 close 也不会二次执行 `onDismiss` 或二次 dispose；关闭前释放指向弹层内部的 pointer capture 与焦点。
- **延迟 Tooltip 竞态**：真实 timer 回调通过 `Engine.Post` 回 UI 线程且携带取消标记/generation 校验，关闭窗口或悬停离开后定时器到达只空跑；测试走 manual clock 确定性路径。
- **Radio/Combobox 外部信号与内部回写环路**：同步用 `untracked` 读外部信号 + `syncing` 守卫标志，避免 Effect 写外部信号互相触发死循环。
- **回滚**：本批所有组件代码均为新增文件 + 少量受控核心钩子，新组件未标 `Experimental:` 的稳定符号为 0；回滚只需移除新增文件与少量钩子（或在分支上 `git checkout -- .` 前保存用户无关改动——本工作树开始时干净）。

## 实施摘要（2026-12-25）

- **共享窗口级浮层（`ui/overlay.go`）**：独立的 `overlayLayer`（只保留指向 `e.root` 的 parent 反向指针供 `nodeAttached`/变换命中使用，不进 `root.children` 与 `root.owner.children`），因此无浮层打开时页面 Flex 布局、`layoutVisits`、owner 计数与原有 Show 测试完全零开销零干扰。支持绘制最上层、命中优先、非穿透面板点击不穿透且背景点击不清除页面焦点、窗外非 anchor 按下关闭（点击仍传递给外部控件）、Escape 分层关闭（非穿透优先于 Tooltip）、窗口失焦全关、anchor 禁用/摘除自动关闭、`OnCleanup`/owner dispose 幂等回收与 `Engine.Close` 清理。
- **扩展钩子而非 Kind/Node 膨胀**：`nodeInteraction` 增加 `placeFn`/`measureFn`/`widgetState`/`innerList`/cursor override/`roles` 主题角色槽与独立 `inter.tooltip` 槽（避免 Tooltip 叠加在其它组件根上时覆盖业务 controller）；`Kind` 仅追加 `kindRadio` 一个内部值；`.RowHeight` 对设置了 `innerList` 的外层节点转发并返回外层节点本身。新增 `CursorResizeLeftRight`/`CursorResizeUpDown` 映射到 `NSCursor` 的 `resizeLeftRightCursor`/`resizeUpDownCursor`，新增 `AXRoleRadioButton`/`AXRoleRadioGroup`/`AXRoleSplitter` 常量（原生 AX 直接透传字符串角色）。
- **7 个组件 + `Title`**：`Tooltip`、`RadioGroup`、`Combobox`、`Splitter`、`Table`、`Tree`、`FormField`、`Title` 全部按契约实现，全部 22 个新增导出符号（函数/类型/`Node` 方法）GoDoc 首行 `Experimental:`，进 `api.mdx` `## 实验区`；G8 冻结基线保持 809 不变。
- **5 个原先 0 引用 `ThemeMetrics` token 全部接线并随 SetTheme 更新**：`FontSizeCaption`（Tooltip 文本、FormField 标签/帮助/错误、Table 表头）、`FontSizeTitle`（`Title`，已替换 `examples/counter` 与 `examples/gallery` 大标题）、`RadiusLarge`（Combobox 浮层圆角）、`SpaceXS`（Tooltip 垂直内边距与 FormField Gap）、`SpaceLG`（FormField 默认下外边距）；`RowHeight`/`ControlHeight` 也在 Table/Combobox 中直接消费。显式样式覆盖优先级保留。
- **示例与文档**：`examples/gallery` 新增 `tools` 页签（Splitter 左右嵌 Table 与 Tree、RadioGroup、带校验错误的 FormField+Combobox、带 Tooltip 按钮），原生 CoreText 冒烟测试覆盖新页签，并新增 `TestGalleryToolsTabComponentsAndOneTimeView` 断言交互中视图函数只构建 1 次。新增 7 篇组件页并在 `text.md` 加 `Title` 小节，同步 sidebar（新增「数据」分组）、`components.mdx`、`api.mdx` 组件入口与实验区、`input.md`/`layout.md`/`styling.md`/`architecture.md`/`README.md`/`DESIGN.md`/`website/README.md` 验证记录。
- **并行开发与质量防线记录**：4 个子任务在独立 ovnfs checkout 中开发后汇入并销毁。汇合复核修掉了三类真实问题：① 子任务把测试辅助函数 `Box()` 当成生产 API 使用导致 `go build ./...` 失败（改为 `newElement(kindBox)`）；② `RowHeight` 转发返回内层 List 破坏外层链式；③ Tooltip 复用 `widgetState` 会与组件 controller 冲突（改独立 `inter.tooltip`）及 `overlayPressHook` 闭包链累积（改为按 hoverChain 取消 pending timer）。另用 CoreGraphics 位图渲染明/暗两态 PNG 人工目视检查，发现并修复了 `Tree` 的 `Spacer` 默认 grow=1 把缩进撑开导致标签漂移的问题（修复后 sibling 标签 X 完全一致、缩进差精确 16pt，并用变异测试验证了回归测试能捕获移除 `.Grow(0)`）。

## 验证证据与四态（2026-12-25，macOS 27.2.1 arm64 / Go 1.25.12 / Node 22.22.2）

| 验收项 | 四态 | 实际命令与结果摘要 |
| --- | --- | --- |
| 格式、无 cgo、构建与 vet | `通过` | 根目录 `gofmt` 全仓检查无未格式化文件、源码无 `import "C"`；`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...` 退出 0 |
| 全量 Go 测试（含原生隐藏窗口 smoke 与像素测试） | `通过` | `CGO_ENABLED=0 go test ./... -count=1` 退出 0（14 个有测试的包全部 ok，含 `internal/macos` 8.099s、根包桌面 smoke、`ui` 全量组件与跨组件回归测试） |
| 竞态检测 | `通过` | `CGO_ENABLED=0 go test -race ./ui -count=1` 退出 0（约 1.78s，无 race 报告） |
| 跨平台交叉编译 | `通过` | `darwin/arm64`、`darwin/amd64`、`linux/amd64`、`windows/amd64` 四组 `CGO_ENABLED=0 go build ./...` 全部退出 0 |
| 原生光标与 CoreGraphics 像素 | `通过` | `CGO_ENABLED=0 go test ./internal/macos -count=1` 通过：`TestCursorObjectsResolveForAllKinds` 验证 5 种系统 NSCursor 非空且互不相同；`internal/macos/p1_widgets_pixels_test.go` 验证 Radio 选中环/内点像素、Splitter 分隔线覆盖像素、Combobox 浮层覆盖底层红色块像素以及 Tooltip 气泡浮于内容上方像素 |
| 原生位图视觉检查 | `通过` | 临时导出测试（用后已删除脚本）以 CoreGraphics + `TextMeasurer` 生成 `/tmp/kite-p1-light.png` 与 `/tmp/kite-p1-dark.png`（保留在 /tmp 供查看），用 `read` 实际查看两张图：初版发现 Tree 标签偏移，修复后重渲染确认左右分栏、Tree 缩进与对齐、Radio 圆点、FormField 标签/帮助/错误、Combobox 下拉浮层与 Tooltip 气泡在明暗两态下均无错位/裁切/重叠不可读 |
| `ThemeMetrics` 5 个空转 token 接线 | `通过` | `FormField`/`Tooltip`/`Table`/`Combobox`/`Title` 测试覆盖 SetTheme 改 Metrics 后默认跟随与显式覆盖保留；源码与 `styling.md`/`DESIGN.md` 同步 |
| 文档完整门禁 | `通过` | `cd website && npm run doc:check` 在最终树上退出 0：门禁自测全过；`check-docs` 50 内容页/49 sidebar/34 组件页/11 指南、1038 签名与 79 struct、834 导出符号反向覆盖 0 缺失 0 豁免、G8 冻结基线 **809 不变**（`api-freeze.json` 零改动）；代码块 110 段中 109 实编译通过（1 既有 `no-compile` 带原因）；`astro check` 0 errors；构建 51 页；链接扫描 4764 个 0 缺失；sitemap/robots 通过。日期与结果已记入 `website/README.md` 验证记录 |
| 文档站真实浏览器检查 | `通过` | 本地 `astro preview`（127.0.0.1:4322，服务已停止）+ 无头 Chromium：7 个新组件页 × {1280×860, 390×844} × {dark, light} 共 28 组全部断言通过（H1、API 小节、侧边栏链接、Expressive Code 存在、scrollWidth 不超过 innerWidth、data-theme 切换），「数据」侧边栏分组存在，0 页面 JS 错误；查看桌面与移动截图正常 |
| 可见窗口人工桌面冒烟 / VoiceOver 实机操作 | `未执行` | 避免打扰当前桌面会话且 CI 无辅助功能权限；已由隐藏窗口 smoke、原生像素位图与 AX 快照/动作测试覆盖可自动化部分，完整 VoiceOver 交互仍按仓库既有矩阵记录为未执行 |

## 遗留项与后续建议（下一批）

1. **弹层模型与 Modal/Popover 焦点圈定**：本批只沉淀了内部窗口级非模态 overlay 层；后续若做公开 `Popover` / 自绘 `Modal Dialog`，需定义 focus trap、Tab 循环边界与层叠 Escape 栈并同样先走 `Experimental:`。
2. **Table / Tree 深度**：列拖拽调宽、固定列、自定义 cell builder（Go 方法无泛型，需考虑 `TableConfig` 泛型结构体）、Table/Tree 横向超宽滚动、Tree 多选与 `AXOutline` 原生层级映射（`AXIndex`/`AXDisclosing` 属性）。
3. **FormField 与 `Store.Field`/`Errored` 的更深层联动**与错误焦点跳转（提交时把焦点定位到第一个错误控件）可在真实应用使用中迭代。
4. 本批改动按仓库约束**留在本地工作树未提交**，分支为本地 `feat/priority-1-components`。
