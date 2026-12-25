# Kite P1–P3 版本迭代方案（v0.2.0 → v1.0.0）

> 状态: done（历史路线图归档：P1–P3 对应的 v0.2.0–v1.0.0 各版本及 API 冻结、自动更新、打包公证流水线已于 2026-12-24 全部合并并发布；后续 post-1.0 专项计划见本归档目录的 `post-1-0-production-hardening.md` 与 `priority-*` 文件。）
> 制定日期: 2026-12-23
> 前置基线: `v0.1.0`（P0 内核修复、测试补强、CI 门禁与分支保护完成）
> 范围来源: 用户 2026-12-23 确认的 P1（组合与数据内核、规模扩展）、P2（绘制表达与 macOS 桌面产品化）、P3（分发、公证、更新与 1.0 验收）。

本文是跨版本产品与技术路线图，不是单次 PR 的实施 Plan。每个版本开工前按 `plan` 技能单独产出 `.plans/<version-topic>.md`（必要时配 `.specs/tasks/`），并把稳定不变量回写到 `website/src/content/docs/`、`DESIGN.md` 或 Domain Spec；本文不替代这些任务级产物。

---

## 1. 不可动摇的架构原则

1. **纯 Go 无 cgo**：源码禁止 `import "C"`，运行时、示例、打包产物与更新器在 macOS 均以 `CGO_ENABLED=0` 构建通过；依赖新增需在 PR 说明体积、许可证与维护成本，默认零新增直接依赖（`purego` 为唯一例外基线）。
2. **依赖方向单一**：`ui` 只依赖标准库，不知道 AppKit、Metal、purego 或窗口句柄；平台后端消费 `Scene` 和 `TextMeasurer` 等接口，输入经 `Engine` 方法回流。新增平台/绘制能力优先扩展 `Scene`/接口，不在 `ui` 放 darwin 特判。
3. **MyGo 式 retained 模型、Viva 式链式外观**：视图函数只运行一次；状态变更走细粒度绑定与 owner 生命周期；组件保持 `Children`、链式/Attr 双入口，不引入 Viva 式“每次重绘重跑页面声明函数（靠 Memo/Each 保留重放）”第二套模型。
4. **无反射、无静默配置失败**：公开构造器和顶层 Attr 用泛型约束在编译期约束类型；因 Go 方法不能有自有类型参数而保留 `any` 的链式方法必须在构造时校验并对非法值 fail-fast。禁止 `any` 静默零值回退。
5. **主题唯一来源**：颜色、字号、字重、圆角、间距、控件尺寸 metrics 进入 `ui.Theme`；light/dark 成对；显式固定值覆盖主题 token，窗口 `ThemeMode` 与原生 `NSAppearance` 保持一致。
6. **空闲零帧**：只允许事件、信号绑定或明确的有限时交互动效请求重绘；禁止常驻 ticker 动画或呼吸循环。系统 Reduce Motion 开启时动效降级或关闭。
7. **文档与证据四态**：公开 API/字段/方法签名同步 `api.mdx` 与组件页 `## API`；行为同步指南与跨组件清单；所有验收记录 `通过/失败/未执行/不可验证`，未实机验证的 IME/VoiceOver/Gatekeeper 不得写成通过。
8. **破坏性变更集中在 pre-1.0 minor**：`v0.x.0` 可以收敛公开签名，但必须附 Release Notes 迁移表、更新全部示例和文档代码块（逐步把代码块纳入编译门禁）；进入 `v1.0.0-rc.1` 后只允许缺陷修复、性能改进和纯增量 API。

---

## 2. 版本列车总览

版本顺序按依赖关系而不是日历硬切；任一版本只有满足本版退出门禁才进入下一版本。单人主力推进时以 2–4 周一个小版本作为容量参考上限，容量不足时拆版本而不是砍负例测试。

| 版本 | 路线图来源 | 主题 | 核心交付 | 前置依赖 |
| --- | --- | --- | --- | --- |
| `v0.1.0` | P0 | 内核可信预览 | 计算作用域/`OnCleanup`、透明片段、样式 fail-fast、主题/AX 一致性、bundle 失败测试、CI race/gofmt/交叉编译、bun 锁文件、Apache-2.0、分支保护 | 本次发布 |
| `v0.2.0` | P1-A | 类型化布局与主题 metrics | 响应式尺寸/间距、Min/Max/Percent、Margin、Grow/Shrink/Basis、Flow wrap、Typography/Radius/Spacing/ControlMetrics token | `v0.1.0` |
| `v0.3.0` | P1-B | 自定义组件扩展协议 | 焦点/引用、键盘/指针/悬停处理器、自定义 AX Role、无外观行为 Base 与 `BaseStyle` 覆盖层、首组 Base 组件 | `v0.2.0` |
| `v0.4.0` | P1-C | 细粒度数据与异步边界 | 窗口 `Context` 与隔离投递、`Watch`/`Selector`/`Set`/`DynamicOn`、`Store`+`Reconcile`、`Async`/`Loading`/`Errored` | `v0.2.0`（可与 `v0.3.0` 串行微调） |
| `v0.5.0` | P1-D | 大规模列表、文本与 Tester | 虚拟 `List` 与绘制视口剔除、`TextArea` 软换行和可见行绘制、grapheme 编辑边界、Bidi/RTL 范围裁决、Tester 时钟/修饰键 | `v0.3.0`、`v0.4.0` |
| `v0.6.0` | P2-A | 绘制原语与自定义外观 | 扩展 `Scene`（Image/Path/Gradient/Shadow/Opacity/Transform）与 `Canvas`/`Draw` 入口、缓存与像素回归 | `v0.3.0`、`v0.5.0`（文本 glyph run 接口） |
| `v0.7.0` | P2-B | macOS 桌面能力与受控动效 | 标准菜单模板、sheet/表单弹窗、完整窗口控制/状态持久化、托盘/通知/Dock reopen、触控板手势与失焦取消、限时交互过渡 | `v0.6.0`、`DESIGN.md` 动效条款修订 |
| `v0.8.0` | P3-A | 开发者 ID 分发与发布流水线 | hardened runtime/entitlements/timestamp、Info.plist 扩展、原子替换、公证/staple、DMG、签名隔离 release workflow | `v0.1.0` CI；在 `v0.7.0` 后出正式候选产物 |
| `v1.0.0-rc.1` → `v1.0.0` | P3-B | 自动更新、全证据矩阵与 API 冻结 | 纯 Go Ed25519 appcast 更新、干净机器 Gatekeeper/VoiceOver/IME/Rosetta 证据、文档反向覆盖与示例编译门禁、API 冻结 | `v0.8.0` |

---

## 3. 各版本详细规格

### 3.1 `v0.2.0` — 类型化布局与主题 metrics（P1-A）

**目标与价值**：消除固定像素硬编码和线性 flex 子集限制，让表单、检查器、卡片网格、自适应工具窗口在不嵌套过多 `Scroll` 的情况下自然排布。

**工作包与接口设计（设计闸门）**：

- WP1 尺寸与间距类型：
  - 新增/统一 `Length`（在 `Dim` 上演进或保留 `Dim` 名称并扩展 `Percent`/`MinContent`/`MaxContent`/`Fit`；v0.2 选择保留 `Dim` 以降低迁移噪音，新增 `Percent(p float64) Dim`）。
  - `Padding`/`PaddingXY`/`PaddingLTRB`/`Gap` 顶层 Attr 与链式改为泛型约束或具名方法：链式接收 `float64` 之外需支持 Signal 时提供顶层 Attr `PaddingV[V NumberValue]` 等具名变体，避免为链式方法滥用 `any`。推荐直接让顶层 Attr 支持 `EdgesValue`/`NumberValue`，链式保持 float64 并在文档明确“响应式间距用 `.Style(ui.Padding(...))`”。
  - `Width`/`Height` 已支持响应式后的收尾：`MinWidth`/`MaxWidth`/`MinHeight`/`MaxHeight` 顶层泛型 Attr，全部接入 `styleOwners` 属性所有权表。
- WP2 Flex 核心：
  - `Grow(weight ...float64)`、`Shrink(weight ...float64)`、`Basis(v Dim)`、`NoShrink(on ...bool)`、`Margin`/`MarginXY`/`MarginLTRB`、`AlignSelf`、`JustifyAround`/`JustifyEvenly`。
  - `placeChildren` 改为两阶段线性 flex：先算 fixed+basis 与非弹性尺寸，再按剩余空间正分配 `Grow`、空间不足按 `Shrink*Basis` 负分配，并用 min/max 约束做冻结迭代；`min-width:auto` 对 Button/单行 Text 取内容最小宽、Wrap 取最长单词宽、Scroll 取 0。
  - 新增 `Flow()`（横向换行容器，`Direction` 内部布局模式或独立 `Kind`；优先扩 `styleState.Wrap bool` + `Row()` 语义不隐式换行，`Flow()` 显式开启）。
- WP3 Theme metrics：在 `Theme` 增加 `FontSizeBody/Caption/Title`、`RadiusSmall/Control/Large`、`SpaceXS/SM/MD/LG`、`ControlHeight/RowHeight`、`LineHeight`（或嵌套 `Metrics struct`；选扁平字段或单一 `Metrics` 子 struct 其一，推荐 `Theme.Metrics` 保持颜色表清晰）。默认控件尺寸改从 `n.theme.Metrics` 读取；`SetTheme` 涉及非颜色 token 变化时正确标记 layout dirty（不再一律“主题只改颜色”）。

**非目标**：CSS Grid（留到需求证明后再立专项）、RTL 镜像（`v0.5.0`）、样式 `s.Of` unsafe 解码/样式 interning 表（先用现有 `Attr`，以 benchmark 证明需要后再做）。

**验收与测试**：
- `ui` 单测：Grow 权重 1:2:3、Shrink 在窄容器按比例收缩且不低于 min、Margin 不重叠、Percent 在有界/滚动无界轴解析、Flex 容器显式 `Width` 不被子内容撑爆、min/max 夹取链式覆盖顺序、Padding/Gap 响应式更新只重排必要路径。
- 主题：`SetTheme` 改字号/圆角/Spacing 后控件几何变化且显式 `.FontSize` 覆盖保留；`ThemeDark` 窗口全局 `SetTheme` 仍不串色。
- 证据：`CGO_ENABLED=0 go test ./ui -count=1`、`go test -race ./ui`、`go test -run=^$ -bench=BenchmarkLayout -benchmem ./ui` 记录 1k 节点布局耗时/分配基线；原生 bitmap 测试核对带 Margin/MinMax 的按钮不裁字；`npm`/`bun run doc:check`。

**迁移与回滚**：`.Width(string)` 仅保留 `"fill"`，新增百分比用 `ui.Percent(50)`；链式样式不支持的 `any` 继续 panic。布局两阶段 flex 独立提交，可用回滚该提交恢复旧分配逻辑。

---

### 3.2 `v0.3.0` — 自定义组件扩展协议与无外观 Base（P1-B）

**目标与价值**：应用开发者能写出行为完整、可聚焦、键盘可达、屏幕阅读器可读、可换肤的自定义控件，而不仅是把内置控件拼起来加 `OnClick`。

**接口与结构提案**：

- 节点交互与身份（基于 `Node` 最小演进，不立即重写为索引 arena；arena 优化由独立性能任务评估）：
  - `Focusable(enable ...bool) *Node`、`Focus() *Node`、`Blur() *Node`、`FocusedSig() *Signal[bool]`（只读视图或 `IsFocused() bool` 绑定值；推荐 `FocusedValue() *Memo[bool]` 或 `Focusable().Style(ui.Focused(...))`）。
  - `Ref` 等价于直接保存 `*Node`；提供 `RequestFocus()`（走引擎焦点规则，检查 `effectiveDisabled`/`detached`）。
  - 处理器值类型：`KeyHandler func(KeyEvent) bool`、`PointerHandler func(PointerEvent) bool`、`HoverHandler func(bool)`；`OnKey`、`OnPointerDown`、`OnPointerMove`、`OnPointerUp`、`OnHover`。返回 `true` 表示消费事件；未消费向上冒泡到可处理祖先，最终到焦点/窗口默认逻辑；指针捕获（press 后 move/up 发给捕获节点，移出窗口/失焦/Escape/Disable/Detach 自动释放）。
  - `Node` 的 `onHover` 字段接到公开 `OnHover` 并修正 hover 状态清理。
- 自定义 AX：
  - `Role(role AXRole) *Node`、`AccessibilityValue(v StringValue)`、`AccessibilityHint(...)`；`AXRole` 扩充 `AXSwitch`、`AXGroup`、`AXTab`、`AXCheckBox`、`AXLink` 等。
  - `AccessibilitySnapshot` 优先采用显式 Role；未显式设 Role 但 `OnClick != nil` 或 `Focusable` 的容器默认产出 `AXButton`/`AXGroup`（规则固定：可点击普通容器默认 `AXButton`）并支持 Press 动作与 `setAccessibilityValue` 文本值动作（供文本类自定义控件）。
  - 原生 AX 缓存动作闭包改绑稳定节点身份+代际（v0.1 已消除时序错位，本版把索引绑定彻底替换为 node ref）。
- 行为与外观分层：
  - `Node` 增加 `baseStyle` 与 `appStyle` 顺序（先应用默认/base，再应用用户 `.Style`，不破坏 `styleOwners` 后声明胜出）；导出 `BaseStyle(attrs ...Attr) *Node`。
  - 提供无视觉默认（或最小行为样式）Base：`ButtonBase() *Node`（保留 Children 布局容器自然尺寸，修复 v0.1 `kindButton` 忽略子节点尺寸）、`CheckboxBase(value)`、`SwitchBase(value)`（Role `AXSwitch`）、`SliderBase(value, min, max)`（允许垂直方向 `Vertical()`）、`TextFieldBase(value)`（复用 `Engine` 文本编辑状态机，不复制一份编辑逻辑）。
  - 状态外观：`Hover(attrs ...Attr)`/`Pressed(attrs ...Attr)`/`Focused(attrs ...Attr)` 或 `StyleWhen(cond BoolValue, attrs ...Attr)`。推荐先实现通用 `StyleWhen(cond, attrs...)` + 内建 `Hovered/Pressed/Focused` 条件函数，少造三套 prop 覆盖系统。
  - `Select`/`Tabs` 的 options 支持响应式并统一 `SetOptions`，移除 v0.1 后仍存在的静态 options 限制；复合控件提供 `Parts` 或公开子区域命中信息供自定义样式。

**非目标**：终端/代码编辑器专用 IME TextInputContext、完整表单验证框架（表单校验可后续作为纯 `ui` helper 包）。

**验收与测试**：
- `NewTester`：自定义三态星级评分控件用公开 `Focusable/OnKey/OnPointer/Role/StyleWhen/Children` 写成，验证 Tab 聚焦、方向键调值、点击命中、移出释放、`effectiveDisabled` 阻断、隐藏分支后捕获清空、自定义 Role 与 Value 出现在 AX snapshot 且 Press/Increment/Decrement 动作路由正确。
- `ButtonBase` 自定义子内容测量、BaseStyle 被用户 Style 覆盖、StyleWhen 切换只标 paint 或必要的 layout。
- 原生隐藏窗口测试自定义 AX Press 与 SetValue 桥；原生像素测试自定义背景不被通用 hover 色无条件覆盖（显式 StyleWhen/样式优先于内建 hover）。
- 门禁：Go 全量、race、原生 smoke、`doc:check`；文档新增“自定义组件”指南并登记 sidebar/卡片。

**风险**：指针事件冒泡/捕获改动面大，保留现有按钮/滑块/滚动条为内部消费者先迁移再对外放开；焦点链顺序必须先用 `ui` 表驱动测试锁定。

---

### 3.3 `v0.4.0` — 细粒度数据模型、窗口上下文与异步边界（P1-C）

**目标与价值**：从标量表单升级到列表选择、树展开、服务器数据加载、局部失败恢复与流式数据更新的真实桌面应用模型，且不增加跨窗口串扰。

**工作包与接口**：

- WP1 窗口作用域上下文 `Context`：
  - `CurrentContext() *Context`（在视图/Effect/事件回调执行期间有效，携带 `engine`、owner 与窗口信息），`Context.Post(fn func())` 只投递到所属 Engine/主窗口队列并唤醒对应窗口；`Context.Cleanup(fn)` 等价当前 owner 的 `OnCleanup`。
  - 保留全局 `ui.Post` 兼容但标记为进程级兼容 API；逐步让 `Engine.Post` 使用 per-engine pending 计数或私有队列，消除一个窗口 `DrainPosted` 执行另一个窗口任务、一次 Post 唤醒全部窗口的问题。AppKit 唤醒仍指向对应 native Window；`Close` 后该 Engine 队列丢弃且 `Post` 返回 false。
  - 全局 `curBuilder/currentOwner` 收敛为 `contextState` 显式 save/restore（继续限定 UI 单线程，文档与 panic 信息明确跨 goroutine 构造视图非法）。
- WP2 细粒度派生：
  - `Watch[T](read func() T, apply func(v, prev T)) *Effect`（仅相等性满足条件才调 apply，首次可配置是否触发；给 `WatchOn(init bool, ...)` 显式布尔参数避免可变参数歧义）。
  - `Selector[K comparable](source func() K)` / `NewSelector`：`Is(k K) bool` 只为从非匹配变匹配（或反向）的读者发变更。
  - `Set[K comparable]`：`NewSet`/`Has/PeekHas/Add/Delete/Toggle/Replace/Clear/Keys/Len`。
  - `Dynamic(fn func())`、`DynamicOn[K comparable](key func() K, fn func(K))`、`DynamicOnFunc[K any]`：复用 v0.1 透明动态 group + 独立 owner；构建 panic 保留旧分支（v0.1 已有 rollback 基础）。
- WP3 `Store` 与列表 reconcile：
  - `Store[T any]` 零值可用语义（写保护仅允许 owned write 或首版统一 `Update` 契约）：`NewStore`、`Get/Peek/Set/Update(func(*T))`、`Field[E](func(*T) *E)` 或 selector 回调 `Select[V](fn func(*T) V)`。为纯 Go 安全，公开签名采用 `Field(path func(T) E)` 只读路径选择器 + 内部 diff 已访问路径，避免返回内部字段裸指针被绕过追踪（若采用指针 path 需配合 readonly 标记，推荐纯函数 selector）。
  - 字段级缓存用 `map[uint64]any` 或泛型子 Store 包装，使用 `Equal` 接口与自定义 `SelectFunc`；不引入 `reflect.DeepEqual` 热路径（`For` 非比较 T 支持除外，单列 helper `ListValueFunc`）。`Reconcile[T,K]` 纯数据对齐函数便于不可变 slice 原地键控复用。
- WP4 异步与边界：
  - `Async[T]` / `NewAsync[K comparable, T any](source func() K, fetch func(context.Context, K) (T, error))`：source 在 UI 线程 tracked 读取，key 变化或 owner 销毁时 `context.Cancel`；结果经 `Engine.Post`/`Context.Post` 回 UI 线程，带 generation 序号，过期结果被丢弃；`Get/Peek/Err/IsPending/Refresh`。
  - 状态传播用显式 panic sentinel + computation `recover` 捕获内部 `pending/error` 状态（不得吞用户普通 panic；普通 panic 走 `Errored` error boundary 或继续上抛，二者语义在测试中分清）。Memo 传播 pending/error 而不把零值写给绑定；Effect/Bind/Show 条件在 pending 时 hold 上次已提交结果。
  - `Loading(fallback func(), body func())`（首次加载显示 fallback，stale-while-revalidate 保留旧内容）和 `Errored(fallback func(err error, reset func()), body func())`（包裹 Dynamic/Show/Async 边界，Reset 清错误并重试 owner）。

**非目标**：多线程直接 `Signal.Set`（保持 Signal 非并发安全红线，跨 goroutine 必须 Post/Async）、数据持久化/ORM、通用缓存同步库。

**验收与测试**：
- race：`-race ./ui` 跑 100 个 goroutine 并发 `Context.Post`、key 快速变化取消旧 fetch、迟到结果丢弃、组件卸载取消 in-flight 且 Close 后不执行投递。
- 边界：Async 首载→Loading→成功；revalidate 保留旧值+IsPending；fetch error→Errored→Reset 重试成功；Memo 链式传播 pending 不把 `T{}` 误写给 `Text`；用户普通 panic 不被误判为 loading 状态；Effect 重跑与 Show 分支销毁后订阅计数归零。
- Store：修改未读取字段不唤醒 Text 绑定；`Set` 只唤醒 `Has(k)` 结果变化的读者；移动 selection 时恰好 2 个 Selector 读者重跑。
- 原生/多窗口：两个 Engine（根包两个隐藏原生窗口测试）各 `Context.Post` 100 次，断言只在对应窗口执行、只唤醒对应 native view，一个窗口 Close 不影响另一个。
- 文档：重写/扩展 `programming-model.md` 的异步与作用域章节，新增 API 对账。

**风险**：Async/Error 的异常传播容易把业务 panic 当 loading 状态——只 recover 私有 sentinel type 与显式 `PanicError` 包装，所有内部状态带单测。回滚以独立包文件（`async.go`/`store.go`/`selector.go`）提交，Context.Post 改造单独可 revert。

---

### 3.4 `v0.5.0` — 大规模列表、文本边界与 Tester 工程化（P1-D）

**目标与价值**：支撑万行日志/表格、长 Markdown/备注编辑与跨机器可重复的交互测试，消除“能显示一千行但滚动全画”的瓶颈。

**工作包**：

- WP1 绘制视口剔除（先做，低风险高收益）：
  - `paintNode` 对 `kindScroll` 子节点（以及普通非零面积子树，若确认不影响 overlay/stack 负偏移绘制）只在子树包围盒与当前 clip 相交时递归；维护遍历期间 clip 矩形避免每节点分配（栈上值传参）。
  - `TextArea`/`Wrap` 只生成可视垂直区间内行号的 `OpText`（考虑 `lineH` 和 `MaxLines`），选区矩形同样按可见行裁剪。
- WP2 虚拟化 `List`：
  - `List[T any, K comparable](items ListValue[T], key func(T) K, row func(ListRow[T])) *Node`：`ListRow` 提供响应式 `Index() int`（内部 Signal 随位置更新，避免重排重建行）、`Item() T`/`ItemSignal` 策略。为保留行内输入状态，item 更新语义二选一明确：**v0.5 规定行按 key 保留节点，传入 `*Signal[T]` 形式的行 item（`row func(ListRow[T])`，`row.Item()` 在绑定中返回当前 T）**，比 v0.1 `Each` 的“item 变整行重建”更适合长列表；`Each` 保持现语义兼容，文档互相链接说明取舍。
  - `T` 不再强制 comparable（列表按 K key 管理，相等判断交外层信号或可选 `ListEqualFunc`）。
  - 行高策略：首版支持固定行高 `RowHeight(float64)` 保证 O(1) 定位与滚动条精确，再加可选估算行高+实测高度前缀索引处理动态高度（固定行高先交付稳定正确版本，动态高度同版或紧随补丁，不拿未测估算冒充稳定）。`overscan` 默认 2–4 行可配置；滚动出窗口的行销毁节点与 row owner（或池化纯静态行，首版销毁 owner 保证清理确定），`Index` 变化只更新索引信号不重建行。
  - 支持单选/多选模型、上下/Home/End 键盘移动、`EnsureVisible`/`ScrollToIndex`、选中项 AX `Selected` 状态与集合位置（posinset/setsize）；不接鼠标拖动排序（非目标，后续专项）。
- WP3 文本基础升级：
  - `TextArea` 软换行 `WrapLines(enable ...bool)`（默认开启或保持旧行为？为对齐 macOS NSTextView 默认，v0.5 minor 切换为默认软换行，`.NoWrap()` 切回显式不折行；Release Notes 迁移说明），行布局缓存记录逻辑行→视觉行区间，文本/宽度变化增量失效受影响段落。
  - 引入纯 Go grapheme 边界表（基于 Unicode UAX #29 生成精简表或复用标准库/最小内部生成数据，零外部依赖）：光标移动、Backspace/Delete、双击词选区的最小单位改为 grapheme cluster，内部 caret 索引统一一种坐标（Go rune index 或 byte index），UTF-16 只在 IME 边界转换并做 property test 互逆性验证（`utf16(runeIndex)` 往返覆盖 BMP/astral/组合序列）。优先用 property/fuzz 测试验证索引往返不越界。
  - BiDi/RTL 范围裁决：本版先明确支持 LTR + 内嵌单向 RTL 单词的显示由 CTLine 处理，但多方向混排光标映射若无完整 UAX #9 实现则**文档标为未支持**；若要承诺阿拉伯语输入，单独立项引入 UAX #9 + glyph position 级 caret 映射，不在本版顺带半做。输出明确的支持矩阵到 `docs/input.md`。
- WP4 Tester 扩展：
  - `Tester.SetClock(t time.Time)` / `Tester.Advance(d time.Duration)`：Engine 注入 `nowFn` 与 timer/frame 回调队列（caret blink、Select typeahead 700ms、长按重复键、后续过渡）由时钟推进显式触发；Tester 不启动真实墙钟定时器。
  - `Tester.ClickWithMods(x, y float64, mods Modifiers)`、`HoldModifiers/ReleaseModifiers`、修饰键 down/up 事件、`Tester.AssertTexts`/`WaitFor(cond func() bool, step)`（基于 Pump + Advance 的确定性等待，不 sleep）。
  - 外部测试包 `package ui_test` 验证公开 API 足够写出 typeahead 时间窗测试，不再依赖包内私有 `nowFn`。

**非目标**：虚拟 Table/Tree 全功能、代码编辑器语法高亮（留给生态包）、IME 全平台统一服务。

**验收与测试**：
- 规模不变量：20,000 项固定高 List 挂载后节点行数 `<= visibleCount + 2*overscan`；滚动到中部只新增进入窗口的行、离开行 owner 已 dispose（用计数器断言）；单项选中切换只更新受影响行。
- 绘制剔除：构造 5,000 子节点 Scroll，断言 Scene 中 `OpText`/`OpRect` 数量只与可视窗口相关；滚动后内容文本与 `scrollMax` 正确；嵌套横纵 Scroll 裁剪不串。
- 文本：软换行后点击/方向键/Cmd+End/滚动 reveal 与绘制 baseline 坐标一致；emoji ZWJ、旗帜、组合音标、surrogate pair 的 Backspace/IME 提交/property 往返；wrapText 与绘制缓存一致。
- Tester：Advance(699ms) 不触发 typeahead reset、Advance(1ms) 后触发；`Advance` 不依赖 `time.Sleep`（测试总运行 <100ms）。
- benchmark：固定参考机记录 20k 列表首屏构建、滚动 1 万行、单行文本变更的布局/scene 耗时与 alloc/op；设 CI 只跑正确性断言，不在共享 runner 设脆弱时间阈值，性能回归用基准报告对比。

**风险**：行虚拟化与 `Show` 行内状态/焦点交互复杂，必须覆盖“聚焦行滚出 overscan 后焦点如何迁移/清空”的明确规则（规则：失焦只清视觉 focus 指针但保留 window focus 在 List 容器上，回滚回时按 selectedIndex 恢复 roving focus）。

---

### 3.5 `v0.6.0` — 绘制原语、图像与自定义外观（P2-A）

**目标与价值**：突破圆角矩形+单行文本的显示列表，能画图标、进度环、图表自定义层、卡片阴影与透明叠层，同时保持 CoreGraphics CPU 路径可靠和空闲零帧。

**工作包**：

- WP1 `Scene` 表达扩展（全部保持平台无关 struct 值）：
  - `OpPath`：不直接把 CoreGraphics `CGPath` 指针放 `ui.Scene`（破坏平台无关和跨帧缓冲复用）；定义纯 Go `Path` 值类型（`MoveTo/LineTo/QuadTo/CubicTo/Close` + `Arc`/`Circle` 辅助），`Op` 持路径索引指向 `Scene.Paths []Path`（双缓冲一起保留），填充规则 NonZero/EvenOdd、Stroke 宽度/线帽/连接/虚线。
  - `OpImage`：`Image` 句柄包装解码后的 RGBA/NRGBA 字节与尺寸（平台无关像素缓冲，`LoadImage(io.Reader)` 用标准库 image/png/jpeg/gif 解码），后端用 `CGDataProvider`/`CGImage` 缓存纹理/位图，支持 Fit（Contain/Cover/Stretch/Original）与圆角 clip；过滤/拉伸平滑参数。
  - `OpShadow`（或绘制样式字段）：outer shadow blur/color/offset；内阴影列为非目标或按明确 op 实现。
  - `OpLinearGradient`：两色或多色 stops + 起止点；`Opacity(v float64)`：以 `OpPushLayer(alpha)`/`OpPopLayer`（CoreGraphics `CGContextSetAlpha` + 分组绘制 `CGContextBeginTransparencyLayer`）作用于一棵子树；`Transform`：2D 仿射矩阵（`OpPushTransform`/`OpPopTransform`）——必须先确认命中测试与文本输入坐标也应用逆变换，否则只开放绘制变换不做交互变换会造成“点不准”，本版二选一：**若不能在 v0.6 同步逆变换命中测试与 caret rect 转换，则不交付 Transform op，留到命中/AX 同步版本**。本方案要求 Transform 与逆矩阵 hitTest 同步交付并配旋转/缩放命中测试；做不到则缩小本版范围只发图片/路径/阴影/渐变。
  - `OpText` 升级方向：支持 attributed runs 或 `OpText` 颜色与 CTLine 缓存解耦（CTLine 不含颜色属性，绘制时 `CGContextSetFillColor`，颜色不再进缓存 key），并开放 `LineHeight`/字间距属性到排版接口。
- WP2 自定义绘制入口：
  - `Node.Draw(fn func(*Canvas, Rect))` / `DrawOver`（v0.3 自定义组件可组合）：`Canvas` 写一组平台无关命令到该节点子树末尾的 `Scene` 缓冲，禁止用户函数直接拿 CGContext 或调用 `ui.Signal.Set`（绘制期读 Signal 用 Peek 或用外层 Effect 触发 `Repaint()`）。
  - `Canvas` 绘制命令在每次 paint 时重放、尺寸/约束变化才重算几何（可用 `Measure` 回调把纯几何路径缓存）；提供内置 `Icon` 构造器消费内嵌 SVG path 子集或预生成 `Path`（推荐图标包预编译为纯 Go `Path`，不引运行时 XML 解析依赖到核心；核心只支持标准库 image 解码）。
  - 后端 CoreGraphics 绘制：Path→CGPath（bezier/quad/add ellipse）与 dash、Image→CGImage 缓存（上限 + LRU/清理策略，避免图片缓存无限增长）、Shadow、Gradient、TransparencyLayer、CTM transform 与逆矩阵坐标映射；`PaintScene` 对所有 Op 栈严格平衡（末尾断言 save/restore 深度为初始深度）。
  - GPU/Metal 仍不做；CoreGraphics 在系统合成器下满足 CPU/系统路径目标，benchmark 记录 1k path/100 图片帧耗时与内存。
- WP3 图标与组件增强（只做能复用新原语的最小集）：Icon 组件（接 `Path` 或 `Image`）、Image 组件（网络 URL 加载不在核心，由应用 `Async` 下载字节后 `NewImage`）；Button/Checkbox/Switch/Slider 的 hover/focus 外观可用 `StyleWhen`/`Look` 式组合表达（与 v0.3 机制统一，不造第二套）。

**非目标**：Metal/GPU 管线、3D shader、SVG 全规范运行时解析器、视频解码。

**验收与测试**：
- 平台无关：所有新 Scene op 的栈平衡、Transform 可逆性（奇异矩阵拒绝/退化）、透明度 clamp `[0,1]`、图片解码错误返回 error 不 panic 主线程、图片缓存上限与释放测试。
- 原生像素测试（CoreGraphics bitmap）：渐变两端颜色、阴影 alpha 扩散与零裁剪、圆角图片 clip 四角像素、非矩形/旋转 Path 的 `contains` 命中与绘制像素一致、透明子树混合结果、颜色不进 CTLine 缓存 key 后变色正确且命中同一缓存项。
- 命中与 AX：缩放 0.5×/2× 或平移容器内按钮点击正确坐标才触发；焦点框与 caret rect 走同一矩阵（若 Transform 随本版发布）。
- 性能：`BenchmarkPaintSceneRich` 稳态复用 Path/Op 缓冲、无每帧 CGImage 重建（用计数/分配测试）；`doc:check` 全绿。

**风险**：绘制变换牵动命中/滚动/IME 候选窗/AX 屏幕坐标四链路，任何一条未同步都会造成可用性 bug——所以 Transform 验收同时覆盖四者，否则按上述规则降级本版交付内容。图片解码放后台由应用负责，核心解码 API 标注调用线程并建议 `Async`。

---

### 3.6 `v0.7.0` — macOS 桌面能力与受控交互动效（P2-B）

**目标与价值**：从“自绘内容窗口”补齐 macOS 应用壳层体验（菜单、sheet、窗口管理、托盘/通知、触控板手势），并以符合设计意图的有限过渡提升状态可感知性。

**工作包**：

- WP1 原生菜单与窗口壳层：
  - 默认主菜单模板：`NewApp` 安装标准 macOS 菜单结构（App：About、Services 子菜单占位或省略、Hide/Hide Others/Show All、Quit；Edit：Undo/Redo/Cut/Copy/Paste/Select All 走 `ui.MenuAction` 与 AppKit 原生 selector 路由；Window：Minimize、Zoom、Close、Bring All to Front），`Config.DefaultMenu` 或 `App.SetDefaultMenu(enabled)` 控制。删除 `KiteView.keyDown` 硬编码 Cmd+Q，改由标准 Quit `terminate:`/菜单项触发，统一 `OnShouldClose`/Quit 策略可配置（`Config.TerminateAfterLastWindowClosed bool` 三态或显式默认 true 保持兼容，再配 `Config.OnLastWindowClosed`）。
  - 菜单项可响应式/命令式更新：`App.UpdateMenu` 或 `MenuHandle.SetChecked/SetDisabled/SetTitle` 不必重建整棵菜单；同时继续支持原生快捷键验证与标准 responder actions。
  - `Window.AlertSheet(opts) (<-chan int 或回调)`：modal sheet 附加到父窗口，不阻塞外层 Go 回调栈（事件驱动回调 API，避免嵌套 Go runloop 重入）。保留 `Alert` 同步 `runModal` 兼容。文件打开/保存增加 sheet 变体。支持自定义内容表单弹窗（模态子窗口/`NSPanel` 跑一个 `ui.Engine` 子树，共享 Theme 与关闭钩子，支持 Escape 取消/Enter 默认按钮）。
- WP2 窗口生命周期与状态：
  - `SetPosition/Position`、`SetSize` 别名统一、`Center`、`Minimize`、`Zoom`、`IsFullscreen/SetFullscreen`、`SetAlwaysOnTop`、`SetOpacity`（窗口级）、`Show/Hide/Focus`；`Config` 增加初始位置/居中开关、`DisableAutomaticWindowTabbing` 已有、`Floating` 等。
  - 可选窗口 frame 持久化 `SaveWindowFrame()`/`RestoreWindowFrame()`（纯标准库 JSON 存到调用方指定路径，处理屏幕断开/缩放后 frame 不在任何 `NSScreen.visibleFrame` 内的回退居中与尺寸夹取），框架不私写用户配置目录。
  - `applicationShouldTerminateAfterLastWindowClosed` 可配；Dock 点击 reopen（`applicationShouldHandleReopen:hasVisibleWindows:`）回调 `Config.OnReopen` 或自动重开主窗口（显式配置）；应用失活/窗口 resign key 时调用 `Engine.CancelActiveGestures()` 清理 pressed/drag/hover 捕获。
- WP3 桌面集成：
  - 系统托盘/菜单栏图标：`StatusItem`（`NSStatusItem` 文本或模板图片 + 点击切换 `NSPopover`/菜单，Popover 内可跑 `ui.Engine` 或先原生 NSMenu）；通知：`NotificationCenter`（`UNUserNotificationCenter` 需要 bundle/签名环境与授权，未打包二进制优雅返回 error；提供 `Notify(opts)` 与权限请求状态查询）；全局快捷键放后续专项（涉及 Carbon EventHotKey purego 桥，列 v0.7 非目标避免摊大）。
  - 触控板：`magnifyWithEvent:`（捏合缩放到 Canvas/Transform）、`swipeWithEvent:`（可选页面手势回调，默认不劫持滚动）、滚轮惯性阶段 `momentumPhase`（惯性滚动与手指触摸区分，避免惯性末尾覆盖程序化 `ScrollTo`）、`rightMouse` Ctrl+click 触发上下文菜单、`flagsChanged:` 修饰键状态同步。
  - 文件拖出 `OnDragFiles`/`StartFileDrag`（`NSDraggingSession`）与自定义拖动预览（文本/图片）；系统色彩选择面板 `Window.PickColor` 可选桥接（ColorPicker 控件保留内嵌版）。
- WP4 受控动效（必须先改 `DESIGN.md`）：
  - 第一步在 `DESIGN.md` 把“禁止无意义动画”明确细化为：禁止装饰性/无限循环/空闲帧循环，允许状态变化的短时交互过渡并尊重 Reduce Motion。
  - 实现 `Transition`：只驱动数值/颜色样式属性（背景/前景/透明度/边框色；几何尺寸动画只走已有显式数值变更是高风险 layout 抖动，本版仅 paint-only 属性）。有限时长（默认 120–160ms，max 300ms），缓动 easeOutCubic；动画期间只该节点 `paintChanged` + 请求下一帧（`CVDisplayLink` 或 `NSTimer` 在活跃动画集合非空时启动，集合归零立即停止 timer，用测试断言无活跃动画时无 timer）。
  - 反转与合并：动画中途改目标从当前值开始，不排队堆积；`Window` 关闭/`Show` 移除时取消动画；读取 `NSWorkspace.accessibilityDisplayShouldReduceMotion` 后过渡时长置 0。

**非目标**：跨平台托盘抽象、全局热键、通知自定义附件富交互、全属性 spring 物理动画、动画布局（FLIP）大规模重排。

**验收与测试**：
- `ui`：手势取消（模拟按下拖出后触发 blur/cancel，pressed/drag 全清且不触发 OnClick）；过渡引擎用 Tester 虚拟时钟 `Advance` 精确断言中间值、结束值、反向重定向、Reduce Motion 下立即跳终值、终态后 Engine 不再标记 paintDirty/不再请求下一帧。
- 原生隐藏窗口/子进程 smoke：默认主菜单结构/快捷键/Action 验证、`SetMenu` 替换后旧 tag 失效、sheet 参数配置（不入屏不阻塞）、窗口 fullscreen/position/alwaysOnTop、frame 恢复到无效显示器回退、失活取消拖拽、StatusItem 创建释放（无真实通知弹窗，只验证错误与授权分支）。
- 实机（本机开发环境记录四态+截图）：触控板 pinch/惯性滚动、Ctrl+click 菜单、中文输入法在 sheet/子窗口中的候选窗位置、减少动态效果开关行为。
- CI/文档：`import "C"` 零出现、`CGO_ENABLED=0` 全门禁、`doc:check`、DESIGN/README/输入指南同步。

**风险**：UNUserNotificationCenter 在非 `.app` 直接 `go run` 下可能抛系统异常——所有通知入口先检查 `NSBundle.mainBundle.bundleIdentifier`/签名环境并返回结构化 error，加负例测试；sheet 自定义子 Engine 的窗口关闭清理要复用 v0.1 owner 树，不能复制生命周期。

---

### 3.7 `v0.8.0` — Developer ID 签名、公证、DMG 与原子发布流水线（P3-A）

**目标与价值**：开发者有 Apple Developer ID 证书后，一条命令/一条 CI workflow 产出 Gatekeeper 信任、跨 arm64+x86_64 的签名公证安装包，且任何中途失败都不破坏已有 bundle 或泄露密钥。

**工作包**：

- WP1 `internal/bundle` 签名与 Info.plist 硬化：
  - 扩展 `Options` 与 CLI flags：`-entitlements <plist>`、`-hardened-runtime`（`-sign` 非空 Developer ID 时默认 true 或显式开关）、`-timestamp`（Developer ID 默认 true）、`-runtime` 兼容别名不造多个；`codesign` 参数顺序固定为 `codesign --force --options runtime --timestamp --entitlements ... --sign ID bundle`，随后 `codesign --verify --strict --deep`（嵌套代码不强制 deep 过度承诺，标准 `--strict` + `codesign --verify --deep --strict` 在产物测试核对）。
  - Info.plist 支持 `-info-plist <file>` 合并用户自定义键（受保护核心键 `CFBundleExecutable/Identifier/PackageType/Version` 不允许用户覆盖冲突，或明确显式参数优先并文档写清；推荐显式 CLI 参数覆盖自定义 plist，其他键保留用户值）与常见便捷项 `-lsui-element`、`CFBundleDocumentTypes`（JSON/文件传入）配置；`.icns` 用 `iconutil`/`sips` 校验 magic/type，不只是扩展名。
  - 默认 `LSMinimumSystemVersion` 写 `12.0`（与 Go 1.25 一致，若 `-min-macos` 更低则报错拒绝低于 Go 工具链下限）。
  - 严格原子替换：同文件系统 staging 完成后，若目标存在先 `Rename(old, backup)` → `Rename(stage, target)`，第二步失败立即 `Rename(backup, old)` 回滚，成功后异步/同步清理 backup；整个替换过程保持 preflight marker 复核，测试 kill/注入 Rename 失败验证旧包不丢（rename 注入通过可注入 `rename func(string,string) error` 包级变量仅限 `_test` 测试覆写或内部 helper 参数化，不导出测试专用 API）。
  - 版本 stamping：支持 `-ldflags` 透传用户 flags，并在文档约定 Kite 应用可通过 `-X main.version=...` 或 `kite.Version`（根包导出 `const Version = "0.8.0"` 不行，tag 常变易漂移；导出可覆盖变量 `var Version = "dev"` 由 `-X github.com/amuluze/kite.Version=...` 注入，默认回退 `debug.ReadBuildInfo` module version）。推荐根包 `var Version = ""` 读取 BuildInfo 优先，-X 覆盖优先于 BuildInfo，写单测覆盖三种来源。
- WP2 公证与 staple：
  - `kite build` 增加可选子流程（也可拆 `kite notarize` 子命令保持单一职责；推荐 `kite build` 仅 build/sign，`kite notarize <app|dmg>` 独立子命令，便于 CI 对 DMG 公证 staple）：
    - 公证必须针对 **DMG**（对 `.app` zip 也可 submit，staple 要求 bundle/DMG；流程：签名 `.app` → 生成签名 DMG → `xcrun notarytool submit <dmg> --keychain-profile ... 或 --apple-id/--team-id/--password 环境引用 --wait` → `xcrun stapler staple <dmg或app>` → `xcrun stapler validate` → `spctl -a -t exec -vv <app>`）。
    - 凭据方式支持 `--keychain-profile`（CI 预先用 `notarytool store-credentials` 创建临时 profile）与 App Store Connect API key（`--key/--key-id/--issuer`），禁止命令行明文密码写入进程列表；所有敏感 flag 文档标不安全和 mask CI 日志。
- WP3 DMG 生成：
  - 纯 Go 无法直接生成压缩 HFS+/APFS DMG（hdiutil 是系统工具）：在 macOS 用 `/usr/bin/hdiutil create -volname ... -srcfolder <staging-dir> -format UDZO -fs APFS`（或 HFS+ 兼容性 `-fs HFS+`，macOS 12+ 可选 HFS+ 兼容第三方挂载；默认 HFS+ 跨 Mac 稳定），含 `/Applications` 符号链接（指向 `/Applications`，安全边界拒绝覆盖任意链接目标）和可选背景/窗口位置 `DS_Store`（不引 Python/osascript 依赖则 v0.8 不保证像素级自定义 DMG 背景布局，保持干净标准窗口）。生成后 codesign DMG，再公证/staple。
- WP4 GitHub Release 流水线（`.github/workflows/release.yml`）：
  - 触发：`push` tag `v*` 且要求 tag commit 在 `main` 上、CI 已通过（`workflow_run` 或 `gh workflow run` 校验 check conclusion，拒绝手推任意分支 tag 直接发包）；另有 `workflow_dispatch` dry-run（只构建 ad-hoc 或 unsigned 验证产物，不导入正式证书、不创建公开 Release）。
  - 环境隔离：使用 GitHub Environment `release`（可要求维护者手动 approval），secrets 只在 `build-signed` job 注入；PR/fork 永不触发 release job；workflow `permissions: contents: write` 仅 release job，其他 job read。
  - 步骤：校验 tag semver 与 `README`/版本信息 → 临时 keychain 导入 Developer ID 证书 p12（密码与证书来自 secrets，cleanup trap 始终删除临时 keychain）→ 安装 provisioning/notary 凭据 profile（keychain 同样临时）→ `kite build -universal -sign ...` → 构建 DMG/zip → `codesign`/`lipo -verify_arch`/`spctl`/`stapler validate` 自检 → `gh release create` 上传 `Kite-<version>-universal2.dmg`、`.zip`（给非 DMG 用户）、`SHA256SUMS`、SBOM（`go version -m` 依赖清单生成 `sbom.txt`）→ 最后销毁临时 keychain。
  - 凭证不可用时的本机 dry-run：仓库 CI 在没有 Apple 证书 secrets 的 PR 上跑“伪 Developer ID 参数/伪 hdiutil/notarytool/stapler 脚本”契约测试，验证调用顺序、flags、环境清理、失败时不 publish 半成品。

**非目标**：Windows MSIX/签名、Mac App Store 沙盒上传（Mac App Store 需额外 sandbox entitlements/provisioning，后续专项）、DMG 花哨背景皮肤。

**验收与测试**：
- 本机可测（无真实 Developer ID 证书时标四态）：plist 合并优先级、非法 entitlements 拒绝、最低版本夹取、原子替换注入 rename 失败回滚、伪 `hdiutil`/`notarytool`/`stapler` 顺序与失败短路测试、临时 keychain 清理逻辑脚本测试、CLI 帮助与 `packaging.md` 逐参数对账（门禁自动比对 flag 名与默认值，不只靠人工）。
- 真实外部验证（需要 Apple 证书/CI secrets，未具备时如实记 `不可验证` 并阻塞“可下载正式 DMG”声明，**不阻塞源码 tag**，但 `v0.8.0` 的发布产物声明必须是 `不可验证` 不能假称成功）：在 release Environment 手动触发 dry-run→正式测试 tag `v0.8.0-alpha.1`（或预发布 tag）产出 Developer ID 签名公证 DMG，在干净 macOS 用户/虚拟机或另一台 Mac 下载，确认 Gatekeeper 直接放行、`spctl` 通过、stapler validate 通过、universal2 在 arm64 与 Intel/Rosetta 运行。

**风险与回滚**：Apple 公证服务网络超时用 `notarytool wait` 有界超时并记录 submission id，重跑只重试查询/下载，不重复上传冲突版本；临时 keychain 必须用 `trap` 兜底清理；workflow 不自动重签/覆盖已公开同名 Release 资产（同名 release 存在则 fail，防止静默替换已发布二进制）。

---

### 3.8 `v1.0.0-rc.1` → `v1.0.0` — 纯 Go 自动更新、全证据矩阵与 API 冻结（P3-B）

**目标与价值**：在不捆绑 Sparkle.framework、不引入 cgo 的前提下提供可审计、失败可回滚的签名更新；用完整实机证据和 API 稳定性门禁支撑 1.0 承诺。

**为什么不用 Sparkle.framework**：Sparkle 需要把动态框架放进 `.app` 并做 nested codesign/XPC 配置，背离 Kite“单 Go 二进制/最少随附组件”的初衷；Viva/MyGo 选择自带更新协议也是为可控性。Kite 采用**显式 opt-in 独立包 `update`（不进核心 `ui` 依赖闭包）**。

**自动更新设计**：

- Appcast 与签名：
  - 更新源是静态 HTTPS URL 的 JSON manifest（不解析 XML RSS，减少面）：`{version, min_os, notes_url, mandatory, published_at, artifacts: [{os:"darwin", arch:"universal2"|"arm64"|"amd64", url, size, sha256}], key_id, signature}`。
  - 签名算法 Ed25519（标准库 `crypto/ed25519`），签名消息为 RFC 明确的 canonical JSON 子集或确定性编码行（`kite-update-v1\nversion\narch\nsize\nsha256\nurl\n` 逐 artifact 签名 manifest envelope，写清字节序和换行并给跨语言测试向量）。客户端内置公钥（构造 `update.New(Config{PublicKey ed25519.PublicKey, AppcastURL, ...})`），私钥只存 release CI secrets/签名环境。
  - 防降级：语义版本解析严格，拒绝低于当前版本（`CFBundleShortVersionString` 或 `Version` BuildInfo）的 manifest；`mandatory` 只改变 UI 提示策略，不绕过签名/取消权；网络 HTTPS 强制（测试可注入 `http.RoundTripper` 或 `file://` 仅测试构建内部 helper，公开 Config 拒绝非 https 除非显式 `InsecureLocalhostForTesting` 不导出——用内部 roundtripper 注入）。
- 下载、校验与替换：
  - 后台 goroutine 下载到 `os.UserCacheDir()/kite-updates/<bundleid>/staging-*`（限最大字节数 `size`、超时、context 可取消），边下边 SHA-256 并核对 size 和 manifest hash；下载 ZIP/DMG 后检查 `codesign -v --strict`、Team ID 与当前进程**完全一致**、`spctl` 或 `stapler validate`（离线 stapled 票据）通过。
  - 更新 UI 由应用控制：`Check(ctx) (Release, error)`、`Download(ctx, release, progress func(float64)) error`、`InstallAndRelaunch()` 分离，框架不偷偷重启用户未保存的应用。可与 `v0.3` 组件/状态集成提供可选 `UpdaterModel`（状态枚举 Idle/Checking/Available/Downloading/Verifying/Ready/Error 与 `Signal` 字段，但框架不强加弹窗皮肤）。
  - 安装替换：当前进程退出前不做覆盖；生成/执行一个纯 Go 小型 re-exec helper（同可执行文件以隐藏子命令 `__kite_updater_helper` 启动新进程，传源 bundle 路径、目标路径、PID、版本号），主进程正常 `NSApplication terminate` → helper 等待原 PID 退出（有超时）→ 再次校验备份与目标同卷 `Rename` 原子切换（旧 bundle 移到同目录 `.old-<nonce>` 备份）→ 启动新版本并确认启动存活标记 → 成功后清理旧备份；若新版本在启动确认超时/非零退出，helper 回滚旧 bundle 备份并重启旧版。所有路径解析用 `filepath.EvalSymlinks` 防符号链接越界，拒绝更新非 `.app` 包内可执行文件（`go run` 开发模式下 `InstallAndRelaunch` 返回明确 unsupported error）。
- Release CI 签名集成：`release.yml` 用独立 Ed25519 私钥对 canonical manifest 签名（可用一次性 Go 签名工具 `internal/updatetool` 调标准库，不在 CI 用明文 echo 私钥；secrets 以文件描述符/临时权限 0600 文件传入并立即删除），生成 `appcast.json` 上传到固定 GitHub Release tag（如 `updates-latest` 或官网固定 URL）及每个版本 Release。私钥公钥配对有 CI 自测步骤。

**1.0 API 与工程冻结门禁**：

1. **文档与 API 完整性**：
   - `check-docs.mjs` 增加**反向覆盖**：解析 `go doc` 导出的函数/方法/类型/struct 字段集合，要求每个公开导出符号至少在 `api.mdx` 或指定组件页签名表出现（显式 allowlist 仅限 `internal`/刻意未公开的导出，不允许暗箱漏项）；`go doc` 清单驱动而非正则猜。
   - 文档代码块编译门禁：新增脚本提取所有 ` ```go ` 代码块，自动包装 package/import（或使用可导入片段 fixture）在临时 module 中 `go test`/`go vet` 编译（标注 `no-compile` 的伪代码片段仅限明确片段说明并计入清单）；`examples/` 继续 `go build ./...` 与 Tester 测试覆盖。
   - 链接与站点：配置正式 `site`（部署域名确定后）与 `base`，开启 sitemap，消除 `npm/bun install` 差异，部署预览后用浏览器做桌面/移动、亮/暗、Pagefind 搜索冒烟。
   - `go vet`、gofmt、静态检查（保持标准工具链，不强绑 golangci-lint 重依赖）、`-race ./ui`、非 macOS 桩交叉 build、`import "C"` 扫描（CI 显式 grep/Go AST 检查，替代仅靠 `CGO_ENABLED=0`）。
2. **API 冻结审计**：列出 v1.0 承诺稳定面：`kite` 根 Config/App/Window/Menu/Dialog/ThemeMode，`ui` Signal/Memo/Effect/Bind/Watch/Context/OnCleanup、布局与 Style/Theme/Metrics、稳定组件构造器及核心方法、`Tester`、Scene 与 TextMeasurer；未稳定的实验能力在 GoDoc 首行标 `Experimental:` 并在 `api.mdx` 单列实验区。`v1.0.0-rc.1` 后非安全/数据损坏缺陷不改导出签名。
3. **全量实机证据矩阵（`TEST.md §8.1` 四态，全部有环境/日期/证据路径）**：
   - 干净 macOS 12 与最新 macOS（Intel 真机或 Rosetta 2 + Apple Silicon）：GitHub Release DMG 下载带 quarantine 属性后 Gatekeeper 双击通过、公证 staple 离线验证通过、universal2 两切片真实运行。
   - 输入法：至少 2 种输入法（macOS 自带拼音/简体拼音 + 一种第三方如搜狗/鼠须管，含 Emoji 面板与日文/韩文输入法至少一种）覆盖中英文切换、候选窗跟随光标滚动/多行/缩放、`replacementRange` 重写、取消上屏、密码框不走 IME、Focus 切换不留 marked text。无法自动化的截图+日志人工步骤写入发布 checklist 并由发布人执行记录。
   - VoiceOver（辅助功能权限环境）：逐控件朗读标签/值/选中/禁用/开关角色、自定义控件 Press/SetValue/Increment/Decrement、虚拟列表 `posinset/setsize`、动态 Show/更新通知、密码框不朗读明文；不可自动化部分如实标人工证据。
   - 文件对话框、Alert sheet/模态、原生菜单快捷键与动态启用、拖入/拖出文件、系统剪贴板跨应用粘贴、睡眠唤醒后 Retina 跨屏移动与外观切换、多显示器外接屏拔插 frame 恢复。
   - 性能与泄漏基线：运行 2 小时反复开关窗口 500 次 + Show/Each 切换 + Async fetch 取消循环后，通过测试钩子断言 owner/computation/菜单 tag/native window registry/图片缓存计数回到基线，Activity Monitor/footprint 无持续线性增长（记录测量方法与数值）。
   - 更新全链路：旧版正式签名包在干净账户内自动更新到 rc 版（验证下载中断续下或取消、坏签名拒绝、篡改 size 拒绝、旧版本降级拒绝、安装中断/新版本启动崩溃自动回滚旧版、更新后 codesign Team ID 不变）。

**退出条件**：
- 所有 P1–P3 验收在上述矩阵有 `通过` 或有用户明确签字豁免的非关键边界声明（豁免项必须写进 README“当前边界”和 1.0 Release Notes，不藏进脚注）；任何必需项为 `失败` 不发布。
- `v1.0.0-rc.1` 发布后至少完成一次真实更新到 `rc.2`（或正式 `v1.0.0`）的端到端演练，并跑满一次“故障包注入→自动回滚”演练。
- 生成 `v1.0.0` 迁移指南（从 v0.1–v0.9 的主要 API 变化一览）、稳定性承诺与 1.0 后 semver 规则（patch 兼容、minor 只增不改、deprecation 至少提前一个 minor 标记并文档给替代路径）。

---

## 4. 跨版本统一门禁、度量与回滚策略

### 4.1 每个版本的固定 Definition of Done

| 层级 | 固定要求 | 命令/证据落点 |
| --- | --- | --- |
| 静态与构建 | 改动文件 gofmt 无输出；无 `import "C"`；`CGO_ENABLED=0` build/vet/test 全过；linux/windows 桩交叉 build 过 | `.github/workflows/ci.yml` `go` job 与本地同命令 |
| 并发 | 涉及 goroutine/队列/Async/缓存改动的版本跑 `./ui` 全包 race；涉及 native 回调跨线程时给对应包加专项 race 测试 | `CGO_ENABLED=0 go test -race ./ui`（及目标包） |
| 无窗口行为 | 新功能至少一个成功路径 + 一个失败/禁用/移除/关闭路径；清理与泄漏断言计数归零 | `ui/*_test.go`，`NewTester` 与 Engine 单测 |
| 原生像素/桥 | 新增 Scene op、主题/几何/AX/IME 行为同步在 `internal/macos` 像素或隐藏主线程 smoke 断言 | `internal/macos/*_test.go` |
| 公开文档 | `api.mdx` + 组件页 `## API` + 跨组件指南/README 同步；sidebar/卡片/链接/签名门禁全过 | `cd website && bun run doc:check` |
| 外部实机 | 本版若涉及菜单、IME、拖放、窗口外观、DMG/更新，必须执行对应本机实机项并写日期环境四态；没有环境标 `不可验证` 和阻塞原因 | `.plans/<task>.md` 证据表 + 截图/日志路径 |
| 发布完整性 | tag 只在合并后的 main 且对应远端 CI `success` 时打；annotated tag；Release Notes 含 breaking changes、验证矩阵摘要与已知边界 | `gh release view` 与远端 checks 回读 |

### 4.2 性能预算的设定纪律

- 不在路线图上写拍脑袋的“每次更新 <0.05ms”作为当前承诺。每个版本先在**同一台参考机、固定 Go 版本、`CGO_ENABLED=0`** 跑基线 benchmark 并记录 commit SHA，再把相对回退阈值（例如核心布局/绑定 benchmark 的中位耗时回退 >20% 或稳态 alloc/op 从 0 变非零需 PR 说明）作为评审标准。
- 共享 GitHub 托管 runner 有噪声，CI 只做确定性结构预算（节点挂载数、绘制 Op 数与可视行数关系、订阅计数、`AllocsPerRun` 稳态 0）和微基准烟跑，不把墙钟时间毫秒阈值设为合并阻断。
- **双架构原生 CI 演进**：`v0.1.0` 因 GitHub macOS arm64 hosted 池连续两次 15 分钟容量超时，把必需 `go` job 放在官方 `macos-15-intel`（原生跑 x86_64 测试，交叉编译 darwin/arm64），开发机本机跑 arm64 全量测试。`v0.2.0` 开工时先探测一次 `macos-latest`/`macos-15`（arm64）runner 容量：若恢复，把 `go` job 扩为受控的 `arm64` + `intel` 矩阵（或将 arm64 独立 job 纳入必需检查，注意不要让两个 job 互相挤掉 15 分钟排队窗口）；未恢复前保持 Intel 原生 + arm64 交叉编译，并在 Release Notes 如实写明。

### 4.3 风险登记与熔断规则

1. **范围膨胀熔断**：单版本超过 2 个未经设计验证的子系统（例如“虚拟列表 + Store/Async + 重写文本排版”同版强推）立即按上述版本边界切分，不跨版共享半成品导出 API（未完工功能放内部包或构建开关默认关闭，且不文档承诺）。
2. **API  churn 控制**：一个领域在两个连续版本中连续改同名签名时，第三版前必须写 ADR/设计小结进 `.plans/` 解释为什么，优先用组合而不是再加并行第二套 API。
3. **原生 ABI / purego 风险**：每个新 ObjC struct 参数/返回、block 回调、C 函数指针都加子进程主线程测试并覆盖 arm64；universal2 每次发布确认 x86_64 编译，正式版前必须有 x86_64 实跑证据。
4. **回滚优先级**：Go module 用户按 tag 回退到上一 minor；对已发布的远端 tag 不 `git tag -f` 覆盖、不删除重写 GitHub Release 资产，问题版标 prerelease/撤回说明并发补丁 tag（如 `v0.4.1`）。未发布 PR 分支允许 rebase，但进入 main 后使用 squash/merge commit 不改写公共历史。
5. **自动化与实机权限边界**：VoiceOver、辅助功能权限、Developer ID 私钥、Apple 公证密码、Ed25519 更新私钥都只从本机 keychain profile 或 CI GitHub Environment secrets 注入；Agent/脚本不打印、不复制进仓库，不在 fork PR 暴露。

### 4.4 版本间关键架构演进约束

- `Scene` 扩展保持向后可读：新增 `OpKind` 只能追加枚举值，禁止重排已有 `OpKind` 数值（外部自定义后端可能 switch）；`Op` 大 struct 若字段膨胀影响内存，演进为 `Op` 通用字段 + 类型专用 payload 索引，在 v0.6 一次性定好布局并在 1.0 冻结。
- `Node` 演进：v0.3 自定义处理器先以 handler 表/按需分配的 side struct 挂在 `Node`（避免给每个普通 Text 增加几十字节指针/函数字段），v0.5 虚拟列表再复用行节点壳时确保 `owner` 与 `Node` 解耦；若转向扁平 arena/整数 ID，在 v0.5 之前单独做内存与 GC benchmark，证明优于旁表后再改。
- 文本索引坐标：v0.5 必须在 GoDoc 明确 `CharacterIndex`、IME UTF-16 index、grapheme index 三种坐标的转换边界，公开 API 中所有涉及字符位置的参数统一命名并写单位，严禁同一 `index` 参数在不同方法里分别代表 byte/rune/UTF-16。
