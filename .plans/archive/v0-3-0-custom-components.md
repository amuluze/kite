# v0.3.0 自定义组件协议与无外观 Base（P1-B）实施 Plan

> 状态: done
> task-id: v0-3-0-custom-components
> 最后更新: 2026-12-24
> 来源: 用户 2026-12-24 要求「按路线图开始实现 v0.3.0」；规格为 `.plans/archive/roadmap-v0-2-v1.md` §3.2 与 §4（无独立 Task/Domain Spec）。

## 范围与硬约束

- 基线：`main` `acafd7a3cd`（tag `v0.2.0` 合并代码 `3e3afc1`），工作树干净，本机 arm64 参考机，`CGO_ENABLED=0`。
- 交付 §3.2：Focusable/Focus/RequestFocus/Blur/FocusedSig/IsFocused；OnKey/OnPointerDown/Move/Up/OnHover（冒泡、指针捕获与释放）；Role/AccessibilityValue/AccessibilityHint 与原生 node-ref AX 动作及 SetValue 桥；BaseStyle 后接 `.Style` 覆盖、Base 五件套、StyleWhen 与 Hovered/Pressed/Focused；Select/Tabs 响应式 options 与统一 SetOptions；子区域命中几何；自定义组件指南与 API 文档。
- 非目标：终端/代码编辑器专用 TextInputContext、表单验证框架、Node arena 重写。
- 硬约束：视图只运行一次；`ui` 只用标准库且平台无关；无 cgo、无 `import "C"`；枚举只追加不重排；处理器放按需分配的 `inter *nodeInteraction` side struct（`Node` 仅加 1 个指针字段），普通 Text 零额外分配；样式所有权沿用 `styleOwners` 后声明胜出。
- 提交与发布路径（用户 2026-12-24 明确选择方案 3「提交推送开 PR，CI 通过后合并并发布 v0.3.0」，已授权 commit/push/PR/squash 合并/tag/Release）：分支 `feat/v0.3.0-custom-components` → PR（必需 `go`/`docs` 通过）→ squash 合并到 `main` → 确认合并提交 `main` CI `success` → 打 annotated tag `v0.3.0` 并发布公开源码 GitHub Release。版本声明（README `当前版本` 与 `go get`、AGENTS、`getting-started.md`）已在 PR 内同步为 `v0.3.0`。发布全链路已于 2026-12-24 全部完成并回读核验，Plan 收口为 `done`。

## 调用方用法与取舍

```go
ratingNode = ui.Column().Key("stars").Focusable().
    OnKey(func(ev ui.KeyEvent) bool {
        switch ev.Key {
        case "Right", "Up": stars.Update(func(v int) int { return min(5, v+1) }); return true
        case "Left", "Down": stars.Update(func(v int) int { return max(0, v-1) }); return true
        }
        return false
    }).
    OnPointerDown(func(ev ui.PointerEvent) bool { setByLocalX(ev.LocalX); return true }).
    OnHover(func(in bool) { hoveredState.Set(in) }).
    Role(ui.AXRoleSlider).AccessibilityValue(starLabelSig).AccessibilityHint("Arrow keys adjust rating").
    Style(ui.StyleWhen(ui.Hovered(), ui.Background(hoverBG)), ui.StyleWhen(ui.Focused(), ui.BorderWidth(2))).
    Children(func() { /* custom children */ })
```

- **类型与指针**：`KeyHandler func(KeyEvent) bool`、`PointerHandler func(PointerEvent) bool`、`HoverHandler = func(bool)` 别名；`PointerEvent` 含 `X,Y`（视图坐标）与 `LocalX,LocalY`（相对接收节点 `abs` 左上）、`Button`、`ClickCount`、`Mods`。`Ref` 即直接保存 `*Node`。`RequestFocus()`/`Focus()` 检查引擎未关闭、节点未 detached 且仍挂在 `root` 下、`focusable()`（含 `!effectiveDisabled`）后走 `setFocused`；`Blur()` 清本节点焦点；`FocusedSig()` 惰性返回与 `setFocused` 同步的 `*Signal[bool]`。
- **键盘**：`focused`（或 AX 指定目标）向上的祖先链先冒泡 `OnKey`，任一返回 true 立即消费（不执行默认控件动作、Tab 或 Escape）；未消费才进入既有内置控件/文本编辑与 Tab 移焦/Escape 逻辑。Escape 在冒泡前始终释放指针捕获（即使被 OnKey 消费）。
- **指针**：`OnPointerDown` 在现有 scrollbar 与 disabled 吞掉检查后、默认控件分支前，从 `pointerTarget` 命中节点冒泡；返回 true 的节点记为 `pointerCapture`（同时清 `e.pressed`、设本节点 `pressed`）并消费 press。捕获期间 `PointerMove`/`PointerUp` 发给捕获节点祖先链（坐标仍为实际光标坐标，不再触发默认 click 合成），未消费 move/up 不转给光标下其它节点。`pointerCapture==nil` 时移动在更新 hover 后冒泡 `OnPointerMove`；默认 `e.pressed` 释放前也冒泡 `OnPointerUp`，消费则抑制内置 click/toggle。捕获释放发生在：离开窗口（`HandleMouseLeave`）、窗口失焦（`Engine.HandleFocusLoss` + 原生 `resignFirstResponder`/`windowDidResignKey:`）、Escape（即使被 OnKey 消费）、祖先/自身 Disable、Detach；移出捕获节点但未离开窗口继续捕获。`Engine.PointerCapture() *Node` 公开当前捕获节点供后端/测试断言。
- **Hover 链**：`setHovered(n)` 计算 `n` 到根节点链做差分：`hoverInChain`/`hoverSig` 表达祖先链悬停状态（供 `StyleWhen(Hovered())`），`n.hovered` 只标记直接命中的最内层节点用于内置 Hover 绘制（避免悬停在内层按钮时把外层可点击卡片染成 Hover）；进入回调按父→子、离开回调按子→父调用；离开窗口、Disable/Detach 子树清理链上状态，`Close` 静默清零。
- **AX**：追加 `AXRoleSwitch`(`"AXSwitch"`)、`AXRoleGroup`(`"AXGroup"`)、`AXRoleTab`(`"AXTab"`)、`AXRoleLink`(`"AXLink"`)；内置 Switch 默认角色保留 `AXRoleCheckBox`，`SwitchBase` 显式 `AXRoleSwitch`。`AXNode` 加导出 `Hint string` 与非导出 `target`（公开 `Target() *Node`）。显式 `Role` 优先，叶角色不展开装饰子 StaticText，`AXRoleGroup`/`AXRoleTabGroup` 仍展开子项；无 Role 时普通容器 `OnClick` 默认 `AXButton`、`Focusable` 默认 `AXGroup`。`Engine.AccessibilityNodeAction(node, action, value...)` 校验节点属于本引擎且挂载、非 disabled/detached：内置 kind 保持原动作；自定义 `press` 优先 `onClick` 否则发 `Enter` 给 `OnKey` 链，`increment`/`decrement` 分别发 `Right`/`Left` 给 `OnKey` 链；`"setValue"` 依次尝试 `OnAXSetValue`、内置文本 `setTextValue`、`AccessibilityValue(*Signal[string])` 自动回写。`AccessibilityAction(index,...)` 保留签名并委托给 node-ref 版。原生 `KiteAXElement` 覆盖 `setAccessibilityValue:`（调 `setValue` 回调，成功后 retain 新值到 `axActions.value`，在元素 `dealloc` 时 `LoadAndDelete` 并 `release` 后 `SendSuper`，使闭包生命周期跟随元素本身而非数组缓存）与 `accessibilityValue`（返回该值，初始构建不触发回写），Hint 接 `setAccessibilityHelp:`（已探测支持；`accessibilityDescription` 不存在）。`Callbacks` 加 `OnAXNodeAction func(*ui.Node, string, string) bool`，原生闭包捕获 `nodeRef` 优先走它（生产全接它），未设时才回退旧 `OnAXAction(index,...)`；AX 变更通过 `paintChanged`/`invalidateNow` 触发 `w.Invalidate` 失效原生 AX 缓存。
- **StyleWhen 与 BaseStyle**：`BoolValue` 加入命名函数类型 `Condition func(*Node) bool`；`Hovered()`/`Pressed()`/`Focused()` 返回读取节点对应惰性 Signal 的 `Condition`；`StyleWhen[V BoolValue]` 对 `Condition` 用 `c(n)` 包成 `func() bool` 交给 `Bind`。层内 attrs 在独立 shadow `styleState` 上只建一次内部绑定（shadow 变更钩子转发给层），不随开关反复创建/销毁 effect；每个 prop 的层 token 在声明期分配一次并保持固定。解析改为纯函数式声明顺序优先（`resolveStyleProp`：对单个 prop 在外层 plain owner token（记录于 `baseOwners`、值存 `baseSt`）与所有当前开启层的固定 token 中取最大 token——token 均按链上声明顺序从 `styleSeq` 分配，数值最大即声明最靠后，故优先级与信号开关先后无关，与 `Style(a, b)` 一致）。外层响应式写入经 `writeStyledProp` 先写 `baseSt`/`baseOwners` 再跑解析器，内层 shadow 信号变化也重跑同一解析器，因此悬停中改基色、多层任意顺序开关、打开/关闭后重新打开都精确回落到当前最高声明优先层。实现中由 `custom_edge_test.go` 发现并淘汰了早期 `belowOwners` 快照链方案（其对“先开高层、后开低层”顺序敏感）。`BaseStyle(attrs...)` 在调用点 `applyAttrs`（文档规定先 BaseStyle 后 `.Style`），后接 `.Style` 按后声明覆盖。给 `BorderWidth`/`FontWeight`/`TextAlign`/`Align`/`Justify` 追加内部 `styleProp` 并接入 `claimStyleProp`/`bindStyleProp` 守卫。
- **外观与 Base**：`paintNode` 通用 hover/pressed 背景覆盖仅在无显式 `stylePropBackground` 且非 `bare` 时生效（内置普通 Button 视觉不变；显式 Background/StyleWhen 优先），`paintSelect` hover 叠色同样跳过显式 Background；`bare` 非显式 Focus 跳过内置 Button 焦点环。`kindButton` 有 children 时按 `measureContainer` 自然测量与 `placeChildren`（标准 Button 保留 ControlHeight 下限，ButtonBase 不加）。Base 构造器复用内置 kind 状态机与交互代码，不复制编辑/开关逻辑：`ButtonBase()`（kindButton、水平容器默认、Background 透明、BorderWidth/Radius/Padding 0，子 Text 拼默认 AX label）、`CheckboxBase(sig)`（kindCheckbox、bare，无 children 画最小 18 方框，有 children 只画子节点）、`SwitchBase(sig)`（kindSwitch、显式 AXRoleSwitch、bare，有 children 只画子节点）、`SliderBase(v,min,max)`（kindSlider、bare，支持 `.Vertical()`/`.Horizontal()` 切 `n.dir`，垂直上 max 下 min、绘制/点击拖拽/自然尺寸共用几何，有 children 只画子节点）、`TextFieldBase(sig)`（kindTextInput、bare，透明底、BorderWidth 0，复用 `paintTextInput` 文本/光标/选区与编辑状态机）。`applyTheme` 对这些构造默认用 styleProp/colorSetting 所有权保护，不被 `SetTheme` 冲掉。
- **options 与 Parts**：`Tabs`/`Select` 构造 `options` 参数改 `any`（`[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string`、nil；其他 panic），响应式源经 `Bind` 调统一 `n.SetOptions`；放开 Select 的 `SetOptions`（与 Tabs 共用标签匹配恢复选中、无绑定 clamp、空列表 -1、Tabs 重置 tabCloseDownIdx 与 reveal、布局 remeasure）。`Part`（string）常量 `PartTrack/PartThumb/PartFill/PartBox/PartLabel/PartArrow` + `PartRect(p Part) (Rect, bool)`（Checkbox/Switch/Slider/Progress/Select）与 `ItemRect(i int) (Rect, bool)`（Tabs 用 `tabItemRects`），滑块绘制拆出共享几何函数给 `PartRect`/`paintSlider`/`setSliderFromPoint` 共用。

## 证据映射

| 验收项 | 证据命令（目录） | 通过判据 | 结果记录 |
| --- | --- | --- | --- |
| RED 可区分对错 | 实现前运行 `CGO_ENABLED=0 go test ./ui -count=1`（根目录，仅新测试） | 新 API 不存在时退出非零 | `失败`（预期 RED，2026-12-24 退出码 1：`Focusable`、`PointerEvent`、`RequestFocus`、`StyleWhen`、`Hint`、`Target` 等 undefined，日志 `/tmp/v03-red.log`）；实现后同范围与全量 `ui` 全绿。 |
| Focus、冒泡/捕获/释放、禁用/摘除 | `CGO_ENABLED=0 go test ./ui -count=1 -run 'Custom|Focus|Pointer|Base|StyleWhen|Options|Part'`（根目录） | 表驱动断言焦点、Bounds、信号值、捕获节点、回调计数符合规格 | `通过`（`ui/custom_event_test.go` 覆盖 Tab/Shift+Tab 跳过 Focusable(false) 与 disabled、RequestFocus 拒绝非聚焦/禁用、FocusedSig 同步、OnKey 消费阻断与未消费冒泡/Tab 透传、子节点 down 冒泡到外层捕获、移出节点外仍捕获、MouseLeave/HandleFocusLoss/Escape/自身与父级 Disable/Show Detach 五条释放路径、OnPointerUp 否决 click、祖先 hover 链不抖动与禁用/摘除清理）。 |
| 星级自定义控件端到端 | `ui` `custom_components_test.go` | Tab 聚焦、方向键调值、点击命中、移出捕获节点外继续捕获、移出窗口/失焦/Escape/禁用/隐藏释放捕获、Role/Value/Hint 与 Press/Increment/Decrement 路由正确 | `通过`（`TestCustomStarRatingRoadmapAcceptance` 全部用公开 `Column()`、`Focusable`、StyleWhen、Role/Value/Hint 构建并通过断言；另含 `AXRole` 新常量、容器默认 AXButton/AXGroup、叶角色子文本收敛、`OnAXSetValue` 优先与信号自动回写、`AXNodeRefIdentityReorderPress` 下标重排后旧 nodeRef 仍命中原节点。另将指南 `StarRating` 代码块抽取到临时 module 实跑 `go build` 与 `Tester` 行为测试通过并已删除临时目录）。 |
| Base 测量、BaseStyle、StyleWhen dirty 粒度 | `ui` 单测 + `internal/macos` bitmap 测试 | 子内容自然尺寸非零；BaseStyle 被覆盖；纯视觉条件只 paint dirty，尺寸条件重排；显式背景不被 hover 覆盖 | `通过`（`ui/style_base_options_test.go` 验证 BaseStyle 被后 `.Style` 覆盖、纯视觉 StyleWhen `layoutGen` 不变而 Width 重排、悬停中改基色离开恢复最新色、后声明用户 Style 不被抢占、多层嵌套回落、摘除后内部绑定零读取泄漏；Base 五件套尺寸与交互、bare 焦点环与自定义 Focused 边框、垂直 Slider 几何与按键、`PartRect`/`ItemRect`、响应式 options 与统一 `SetOptions` 全部断言通过。原生 `TestBitmapCustomButtonStyleWinsOverGenericHover` 像素确认显式/条件背景不被 `Theme.Hover` 覆盖）。 |
| 原生 AX Press/SetValue/node-ref 缓存与失焦 | `CGO_ENABLED=0 go test ./internal/macos -count=1`（根目录） | 原生 Role/Help/Value 匹配；SetValue 写信号且即时回读新值、初始不回写；缓存不重建但快照下标重排后旧 element 仍按 nodeRef 触发原节点；窗口失焦释放捕获 | `通过`（`internal/macos/custom_ax_smoke_test.go` 挂入主线程子进程 smoke 4g 段输出 `KITE_WINDOW_SMOKE_OK`：原生 `AXSwitch`/`AXTextField` 角色、Hint 写入 `accessibilityHelp`、原生 `accessibilityPerformPress` 切换开关、`setAccessibilityValue:` 写信号并即时回读新值且失效 `axCacheValid`、初始 0 次 SetValue 回写、`OnAXSetValue` 分支、保留旧 native element 而内部 `axTargets` 重排后按缓存 element Press 仍命中原节点（always=1 early=0）、`resignFirstResponder` 与 `windowDidResignKey:` 均释放自定义捕获；`go test -race` 同 smoke 也通过）。 |
| 全量、race、交叉构建与文档 | `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`；`go test -race ./ui`；darwin/arm64、linux/windows 交叉 build；`cd website && bun run doc:check` | 全部退出码 0；既有测试除明确新契约外零放宽 | `通过`（2026-12-24 干净工作树复跑：gofmt 无输出、零 `import "C"`，build/vet/`go test ./...` 7 包全过，`go test -race ./ui` 通过，三平台交叉 build 通过；`doc:check` 通过：自测 9 pass/0 fail，37 内容页、36 sidebar 项、23 组件页、9 篇指南覆盖，332 条函数签名与 13 个 struct 字段对账通过，astro check 0 errors，38 页 2946 个链接/锚点 0 缺失，日志 `/tmp/v03-doc-check-final.log`。既有测试零修改零放宽；顺带修复 `claimStyleProp` 在 nil map 时静默丢静态所有权的存量缺陷）。 |
| 布局性能与变异 | `CGO_ENABLED=0 go test -run=^$ -bench=BenchmarkLayout -benchmem -count=5 ./ui`；ovnfs 隔离检出破坏性变异后销毁 | 基线中位 91359 ns/op（`0 allocs/op`），回退 ≤20%；变异使目标测试非零失败 | `通过`（最终安静复测 5 次 `90030/91823/92010/92162/92182 ns/op`，中位 **92010 ns/op**，相对基线 91359 **+0.71%** ≤20%，每次 **0 B/op、0 allocs/op**，日志 `/tmp/v03-bench-final2.txt`。共做 4 次 ovnfs 隔离破坏性变异并全部杀死：① 禁用 `HandleKey` 的 `bubbleKey` → 星级/键盘冒泡测试退出码 1；② 原生 AX 闭包退回 `actFnLocal(idx)` 索引 → 原生 smoke 退出码 1；③ `StyleWhen` 关闭不恢复 → 三个 StyleWhen 测试退出码 1；④ 初始 AX 字符串值多加一次 `retain` → `CFRetainCount = 2, want 1` smoke 退出码 1。检出均已 `ovnfs rm` 销毁，日志 `/tmp/v03-mut-key.log`、`/tmp/v03-mut-ax.log`、`/tmp/v03-mut-style.log`、`/tmp/v03-mut-retain.log`）。 |
| 独立代码复核与回归 | 只读 `reviewer` 子代理全量审查 + `ui/review_regression_test.go` | 无未处理 P0/P1；reviewer 指出的问题均有复现断言并修复通过 | `通过`（`V03Reviewer` 独立审查报告：P0 0 项；P1 4 项、P2 4 项。处理：P1-1 多层关闭丢低层值已由新声明顺序解析器覆盖并有 `TestReviewFocusThenHoverBlurRestoresHover`；P1-2 悬停链误染外层可点击祖先底色 → 拆分 `n.hovered` 直接绘制态与 `hoverInChain` 链信号并测试通过；P1-3 `Text.Role` 产生两个 AX 快照项 → 补 `emitted=true` 与 `prevLen` 精确定位并测索引动作不偏移；P1-4 `nsString` 初始值双 retain 泄漏 → 去多余 retain 并在原生 smoke 加 `CFGetRetainCount == 1` 初始与 SetValue 后断言，经变异④验证能抓泄漏；P2-5 `colorSetting` 交接在解析器中所有分支统一拷贝；P2-6 离开回调改为内→外顺序并测 `[p+ c+ c- p-]`；P2-7 Escape 捕获释放移到 `OnKey` 冒泡之前，即使 `OnKey` 消费 Escape 也释放捕获且保留焦点；P2-8 单独 `OnPointerUp` 也纳入 `e.pressed` 释放追踪（含按下后在外部释放）。回归测试修复前 4 项明确 RED 失败，修复后连同新增边界测试与全量 `go test ./...`、vet、race、交叉构建全部通过）。 |
| 提交/PR/合并/tag/Release | 远端 `gh api` / `gh release view` / `gh run list` 回读 | PR 必需 `go`/`docs` 通过；合并 commit 在 `main` 且 main CI `success`；annotated tag 指向合并 commit；Release 公开 non-draft/non-prerelease；分支保护保持 | `通过`（2026-12-24：分支提交 `663757eb78cf283ef6ca915c54c855b16138ee72`；PR #3 https://github.com/amuluze/kite/pull/3 run `51498425612` 中 `go` job `159150857716` 120s `success`、`docs` job `159150857122` 35s `success`；squash 合并为 `main` 提交 `a2b7f952275740f46c9b9158980ab4dc1008d40b`（mergedAt `2026-12-24T03:16:14Z`），远端特性分支已删除；合并提交 `main` CI run `51498856470` `success`（`go` job `159152254432` 108s、`docs` job `159152254858` 25s）；main CI 绿后创建 annotated tag `v0.3.0`（tag 对象 `37183e36e7a3aab773b66ea1234fa847ac380646`，`type=tag`）指向 `a2b7f952`，本地与远端 tag 对象及 peeled commit 一致；GitHub Release https://github.com/amuluze/kite/releases/tag/v0.3.0 `isDraft=false`、`isPrerelease=false`、`publishedAt=2026-12-24T03:18:38Z`、`targetCommitish=main`、仅源码归档；README/AGENTS/getting-started 版本声明在 tag 指向的合并提交内已更新为 `v0.3.0`；分支保护回读 `strict=true`、必需检查 `go`/`docs`、禁强推/禁删保持原配置。注：本轮 git HTTPS push 传输在本机网络下间歇超时，分支与 tag 通过 GitHub Git Data API 以与本地完全相同的 tree/commit/tag 字节（SHA 逐字节一致）推送并 API 校验。） |

## 实施步骤（6 步）

1. 记录基线基准（91359 ns/op），写 `ui` 与 `internal/macos` RED 测试并确认编译失败/断言失败。检查：RED 日志非零退出。
2. Focus/Ref、side struct、键盘/指针/hover/捕获与失焦桥。检查：焦点与事件相关测试转绿。
3. `styleProp` 扩展、`writeStyledProp` 缓冲、`StyleWhen`/`Condition`/`BaseStyle` 与显式背景优先绘制。检查：StyleWhen/BaseStyle 测试与既有 `ui` 全包通过。
4. 自定义 AX 与原生 node-ref/SetValue/Help 桥并接 `app_darwin.go` 与 smoke。检查：AX 测试与 `internal/macos` 通过。
5. Base 五件套、Button 子布局、垂直 Slider、响应式 options/SetOptions、Parts。检查：新测试与 `ui`、`internal/macos` 全包通过。
6. 新增 `docs/custom-components.md` 并登记 sidebar（指南分组），同步 `api.mdx`、相关组件页/README/DESIGN；跑全量门禁、基准、ovnfs 变异检查并回填证据。检查：`doc:check`、vet/test/race、变异非零。

## 风险与回滚 / 幂等语义

- 指针/hover 改动置于既有分支前置层，无自定义 handler 走原路径，既有点击/选择/滑块/Tabs 测试作回归护栏；`styleProp` 只追加末尾常量。
- StyleWhen 只恢复仍属本层 token 的 props；测试 defer 恢复 `DefaultTheme` 并关闭 Engine，订阅/owner 清理零泄漏（沿用现有订阅计数测试机制）。
- `setAccessibilityValue:` 仅指针参数，规避 SysV 聚合参数拆槽风险；`axActions.value` retain/release 对称，`axActionStore` 与 `el` 释放幂等。
- options 响应式只读 `Peek` 恢复选中索引、不回写 selected 信号，避免绑定回写循环；未匹配沿用回退 0 显示约定。

未覆盖验收数：0（本地实现、测试、独立复核与远端发布验收均已闭环）。
