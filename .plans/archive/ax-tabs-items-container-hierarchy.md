# 优先级 2：Tabs 的 AXTab 子项与原生集合容器层级嵌套（AXList/AXTabGroup）

> 状态: done
> task-id: ax-tabs-items-container-hierarchy
> 基线: `main` `98955dffaf0e724ba925542e54d5502c8249c7b6`（G8 冻结基线 **921** == 公开导出总数 **921**，当前 `main` 为 **0** 个 `Experimental:`；本批必须保持 G8 921、总导出 921 不变，不打新 tag）

## 背景与目标（代码证据）

1. **`Tabs` 在无障碍树中没有可单独选中的 `AXTab` 子项**：`ui/tabs.go` `Tabs` 是单个 `kindTabs` 节点（标签内部绘制，无子节点），`ui/accessibility.go` `case kindTabs:` 只发一个 `AXRoleTabGroup`（Value 为当前选中标签名）；常量 `AXRoleTab`（`accessibility.go:28`）从未被快照使用，VoiceOver 无法遍历或点击具体标签。
2. **`AXList` 与 `AXRow` 扁平平铺**：`internal/macos/ax.go` `syncAXPoolEntries` 对所有元素统一 `setAccessibilityParent(view)`，`KiteView.accessibilityChildren` 返回全部快照条目，`AXList` 自己无 `accessibilityChildren`。结果列表行不是列表的子节点。

目标：补齐 `AXTabGroup`→`AXTab` 与 `AXList`→`AXRow` 的原生父子层级（含元素池身份稳定、双向 `accessibilityParent`、容器 `accessibilityChildren`、`AXTab` 原生选中态与点击切换），不新增公开导出符号、不修改任何 G8 导出签名。

## 设计契约（无公开 API 签名变化）

### 1. `ui` 快照与动作（`ui/accessibility.go`、`ui/engine.go`、`ui/post.go`）
- `Engine` 在 `axTargets []*Node` 旁新增非导出平行切片 `axSubIndex []int`（普通条目 `-1`，`AXRoleTab` 条目存标签下标 `ti`；`Close` 在 `post.go` 清 `axTargets` 处一并置 `nil`）。`AXNode` 导出字段与内部 `target` 均不改，`AXTab` 条目的 `Target()` 返回所属 `Tabs` 节点指针。
- `case kindTabs:` 保留原 `AXRoleTabGroup` 发射（Role/Label/Value/Enabled/Bounds 不变）；随后为每个在可视区可见（与 `n.contentRect()` 有正宽交集）的标签追加 `AXTab` 条目：
  - `Label` 为标签字符串；`Value` 置空避免与组值重复播报；`Enabled` 取组 `!effectiveDisabled()`；`Selected` 为 `ti == n.selectedIndex`；`PosInSet = ti+1`、`SetSize = len(n.options)`。
  - `Bounds`：取 `e.tabItemRects(n)[ti]`（与绘制/命中同源，含横向 `scrollX` 偏移）经 `mapRectToView` 转换并横向裁剪到 `n.contentRect()`，无正宽交集的完全屏外标签跳过（不发射）。
  - 用 `add(..., n)` 追加后在末尾把 `subIdx` 对应项写为 `ti`。
- `AccessibilityAction(index int, action string) bool`（签名不变，GoDoc 补充分项规则）：
  - 越界（含 `index < 0` 或 `index >= len(e.axTargets)`）照旧返回 `false`。
  - 若 `index < len(e.axSubIndex)` 且 `ti := e.axSubIndex[index]; ti >= 0`：先校验所属组节点非空、已挂载（`nodeAttached(e.root, group)`）、非 `detached`；随后按动作分发——`"press"` 调用 `e.selectTab(group, ti)`（内部已校验 `kindTabs`/禁用/下标范围并写 `selected` 信号与 `selectedIndex`），成功后 `e.setFocused(group)`、`e.invalidateNow()` 返回 `true`（失败返回 `false`）；`"focus"` 在 `group.focusable()` 时聚焦组并返回 `true`，否则 `false`；其它动作返回 `false`。
  - 非分项条目照旧委托 `e.AccessibilityNodeAction(e.axTargets[index], action)`。
- GoDoc 说明：`Tabs` 在快照中组节点后紧跟可见 `AXRoleTab` 子项，`Target()` 仍指向组节点，逐项动作请用 `AccessibilityAction(index, action)`（或原生 `AXTab` 元素触发）。

### 2. 原生桥元素池键、Tab 选中/动作与层级构建（`internal/macos/ax.go`、`app_darwin.go`）
- **`OnAXAction` 接线**：`app_darwin.go` callbacks 增加 `OnAXAction: eng.AccessibilityAction`（`macos.Callbacks` 已有该字段但生产此前未接），供 `AXTab` 原生动作经快照索引精确路由到具体 tab。`OnAXNodeAction` 保持不变。
- **池键区分同一 `Tabs` 下的多个 `AXTab`**：`axElemKey` 增加字段含义说明——普通节点 `{node: t, pos: -1}`；`AXRoleTab` 用 `{node: t, pos: a.PosInSet}`（`PosInSet = ti+1` 唯一，槽位对象跨重排稳定复用）；无 `Target()` 手工快照回退 `{node: nil, pos: idx}`（手工快照同类去重仍回退到无冲突键，避免与 `{node: t, pos: ...}` 冲突——无节点回退保留 `{node: nil, pos: idx}`，如与同组 `pos: -1` 正常项不冲突因为 `node == nil`）。
- **`AXTab` 原生选中与动作**：
  - `setAccessibilitySelected:` 条件扩为 `a.Role == ui.AXRoleRow || a.Role == ui.AXRoleTab`。
  - `syncAXPoolEntries` 的 `callAction`：`a.Role == ui.AXRoleTab` 且 `actFnLocal != nil` 时优先 `actFnLocal(idx, action)`（走 `AccessibilityAction` 的 `axSubIndex` 分项分发）；否则回退原有 `nodeActFnLocal` / `actFnLocal`。
- **父子层级构建（仅 `AXList`→`AXRow` 与 `AXTabGroup`→`AXTab`；普通 `AXGroup` 等仍平铺为根）**：
  - `axActions` 新增持有 `+1` 所有权的 `children id`（`NSMutableArray`/`NSArray`），`dealloc` 中连同 `value` 一并 `release`；`KiteAXElement` 注册 `accessibilityChildren` 方法返回 `send(retain(a.children), "autorelease")`（无子项返回 `0`）。
  - 抽公共 `func (st *viewState) buildAXHierarchy(view id, nodes []ui.AXNode, ids []id) (roots []id)`（在 `withPool` 内调用）：
    - 计算每项父下标 `parentIdx[i] = -1`：`AXRoleTab` 找同 `Target()`（非 nil 且相等）的 `AXRoleTabGroup` 下标；`AXRoleRow` 找包含其 `Bounds` 的最小面积 `AXRoleList` 下标（判断包含用 2pt 容差处理边框/浮点）。找不到归 `-1`（挂 `KiteView` 下）。
    - 为每个容器（在 `ids` 中有对应元素）构建子元素 `NSArray`：有子项则替换 `axActions.children`（新 `alloc/init` NSMutableArray `addObject:` 各子元素指针，赋给 `a.children` 后 `release(oldChildren)`；无子项容器用空数组或 `0`——统一容器节点（Role 为 `AXList`/`AXTabGroup`）赋空/非空数组，叶子项 `a.children` 置 `0` 并 release 旧值）。
    - 设置 `accessibilityParent`：有父项指向父容器 `ids[parentIdx[i]]`，否则指向 `view`（AppKit parent 弱引用，无循环持有）。子 `NSArray` 对子元素持有引用 + 池对池内元素持有引用，根 `st.axArr` 只持根元素；全树向下强、向上弱，无循环 retain。
  - `viewAXChildren` 调 `ids := syncAXPoolEntries(...)` 后取 `roots := st.buildAXHierarchy(...)` 构建 `st.axArr`/`st.axElems`（只含顶层根，既有 `axCacheValid`/`releaseViewAXArray`/`cleanupViewAX` 语义不变）。
  - `refreshViewAXInvalidated` 同步池后也在 `withPool` 内调用 `buildAXHierarchy`（忽略返回的 `roots`，不重建 `st.axArr`），使被持有容器元素的 `accessibilityChildren` 与 `accessibilityParent` 也立即原地更新。
- **修正 `axHitTestElement` 索引对齐**：`viewAXChildren` 改为只返回顶层根后，不能再以 `objectAtIndex: i` 对应扁平 `nodes[i]`。改为遍历扁平 `nodes` 找命中矩形后直接用 `st.axPool[axKeyForNode(nodes[i], i)]` 取池元素返回（或直接用 `ids` 映射——用 `st.axPool[axKeyForNode(...)]` 直接对齐池键；命中元素为具体 `AXTab`/`AXRow` 时 AppKit 可沿其 `accessibilityParent` 上溯）。无命中返回 `0`。

### 3. 既有原生 smoke 兼容更新（升级断言而非削弱）
- `custom_ax_smoke_test.go` 的 `findElemByLabel` 改为递归深度搜索 `accessibilityChildren`（先查当前层，再逐元素取 `accessibilityChildren` 递归），使其它控件标签查找在嵌套层级下依旧工作。
- `custom_ax_smoke_test.go` List 行段落（当前在 `view.accessibilityChildren` 顶层循环找 `AXRoleRow` 并断言 `nL` 在 3..30）改为：先在顶层找到 `AXRoleList` 元素并断言其自身在顶层可见；取其 `accessibilityChildren` 作为行数组断言数量窗口（>0 且 <100）以及每行 `accessibilityParent == listEl`；后续 `row4New`/`row2New` 用递归 `findElemByLabel` 查找。
- `main_thread_smoke_test.go` 既有顶层按钮/密码框查找不涉 `AXRow`/`AXTab`，预期原样通过（合并后 CI 实测确认）。

## 测试计划（TDD）

1. 先写 `ui/accessibility_tabs_test.go`（`Tabs` 组 + 3 个 `AXTab`、Selected/PosInSet/SetSize/Bounds、`AccessibilityAction` 按下/聚焦/禁用/越界）与 `internal/macos/ax_hierarchy_smoke_test.go`（`runAXHierarchyBridgeSmoke`：顶层无 `AXTab`/`AXRow`；`AXList.accessibilityChildren` 含行且 `parent` 回指正确；`AXTabGroup` 含 3 个不同池指针的 `AXTab`、跨重建指针稳定；原生 `accessibilityPerformPress` 切 `selected` 信号且选中态更新；`accessibilityHitTest:` 点中具体 `AXTab`），接入 `main_thread_smoke_test.go`。
2. 先跑确认 RED（`ui` 无 `AXRoleTab` 条目失败；原生 smoke 运行时因无 `AXTab` 子项失败——在 `main_thread_smoke_test` 调用顺序放在既有 `custom_ax_smoke_test` 之后以保证改旧测试前红绿对照清晰）。
3. 按契约实现 `ui` 与 `macos` 改动并同步 `custom_ax_smoke_test.go` 的递归查找与 List 层级断言 → 跑 `TestNativeMainThreadWindowLifecycleSmoke` 全绿；做破坏性变异（例如让 `AXTab` 走 group `nodeRef` 按压而不是索引分项、或不把 row 挂进 `AXList`）确认测试变红后恢复。
4. 文档同步：`custom-components.md`（AX 小节补 `Tabs` 的 `AXTab` 子项、`AXList`/`AXTabGroup` 原生嵌套规则与 `AccessibilityAction` 分项说明）、`tabs.md`（无障碍说明）、`list.md`/`tree.md`（原生 `AXRow` 挂于 `AXList` 下）、`accessibility` 相关 README/AGENTS 增量句、`stability.md`（`main` 内部桥增量小节与矩阵行，明确 G8 **921** 不变、导出仍 **921**、0 Experimental）；重生成 `api.mdx`（GoDoc 变更需同步）；跑全量 Go 门禁与 `npm run doc:check`，归档 Plan，开 PR 走必需 CI 合入 `main`。

## 风险与回滚

- **池键冲突**：`AXTab` 用 `{node: tabsNode, pos: PosInSet}` 与普通 `{node, -1}` 分离，`PosInSet >= 1`，不冲突；同一组内下标重复 `PosInSet` 时保留现有 `nextKeys` 去重回退。
- **parent/children 一致性与引用环**：容器 `children` 数组强持子元素、子元素 `parent` 为 AppKit 弱引用，`axActions.children` 在更新与 `dealloc` 时成对 release，避免内存环和二次释放。
- **越界与闭包顺序**：`callAction` 对 `AXTab` 捕获最新同步的下标 `idx`（每次同步更新闭包，重排/增删标签后按下仍作用于当前该位置的 tab）。
- **G8 保护**：仅改非导出字段、既有函数内部逻辑与内部桥；`api-freeze.json` 不动，跑 `check:docs` G8 921 核验。回滚 revert PR 即可。
