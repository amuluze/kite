# AX 代码底座专项：元素身份稳定、实时值、变更通知、焦点双向桥接与 HitTest

> 状态: done
> task-id: ax-accessibility-bridge-foundation
> 基线: `main` `6ec6a72f77b8b8532d7c5afcf9b4de5759d72f9e`（G8 冻结基线 **916**，不打新 tag、不发布 v1.5.0）

## 问题根因与目标（代码证据）

1. **元素实例身份不稳定 + 旧引用读旧值**：`view.go` `kiteInvalidate:`/`drawRect:` 与 `app.go` `Window.Invalidate` 每次把 `st.axCacheValid = false`；`viewAXChildren` 每次 `cleanupViewAX` 释放旧数组和全部 `KiteAXElement` 再 alloc 新实例。旧 `el` 的 `accessibilityValue` 读 `axActions.value` 静态快照（只在原生外部 `setAccessibilityValue:` 时更新），应用内信号变化后旧引用读到过期值/过期 label，VoiceOver 焦点环也会因实例身份变化丢失。
2. **零 `NSAccessibilityPostNotification`**：`internal/macos` 全桥接从不投递 `ValueChanged` / `TitleChanged` / `FocusedUIElementChanged` / `LayoutChanged` 通知。
3. **焦点与指针命中未桥接**：`KiteAXElement` 无 `accessibilityFocused`/`setAccessibilityFocused:`，`KiteView` 无 `accessibilityHitTest:`。

目标：在不改变公开 `ui` 导出符号签名（G8 保持 **916**）、保持 `axCacheValid`/`axArr`/`axElems`/`cleanupViewAX` 既有字段契约（兼容现有 `custom_ax_smoke_test.go` 与 `main_thread_smoke_test.go` 断言）的前提下补齐上述四项，并保证**未被任何 AX 客户端查询过的窗口零额外开销**（`axPool` 为空时不计算快照）。

## 设计契约

### 1. 元素池与实时同步（`internal/macos/ax.go`、`viewState`）
- `viewState` 新增 `axPool map[axElemKey]id`（池对池中每个 `KiteAXElement` 持 1 次 retain）与 `axLastFocused *ui.Node`、`axSyncing bool`。`axElemKey` 为可比 struct：节点快照有 `Target()` 时用 `{node: target, pos: -1}`；手工嵌入快照 `Target() == nil` 时退化为 `{node: nil, pos: index}`。
- 引用计数对称约定（`cleanupViewAX` 最终清理、`releaseViewAXArray` 数组重建前局部释放）：
  - 池持有每个池中元素 **1** 次 retain（键在快照中消失时释放并移出 `axPool`，`dealloc` 释放 `axActions.value` 与 store 项）。
  - 每次 `viewAXChildren` 重建 `st.axArr`（NSMutableArray alloc +1）与 `st.axElems`：对池中取出的每个元素额外 `retain` 1 次供 `st.axElems` 持有（`cleanupViewAX`/`releaseViewAXArray` 按原有循环各 release 1 次）。这样 `cleanupViewAX` 先按原逻辑释放 `axArr` + `axElems`，再释放池中剩余 retain 并清空 `axPool`，总数严格配平、无泄漏无二次释放。
- `viewAXChildren` 不再 `cleanupViewAX` 全清，改为 `releaseViewAXArray` 释放旧数组并从 `axPool` 按 key 复用 `KiteAXElement`（不在池则新建入池），原地同步属性并更新 `axActions` 闭包（保留最新 `nodeRef`/`idx`/callbacks，保证缓存旧引用 action 仍打中正确节点）。返回数组 `st.axArr` 顺序与快照一致。
- **活跃态实时原地刷新**：`refreshViewAXInvalidated(st, view)` 替代三处裸 `st.axCacheValid = false`（`view.go` `kiteInvalidate:`（放在 `OnWake()` 之后）、`drawRect:`、`app.go` `Window.Invalidate` 主线程分支）。行为：
  - 总是置 `st.axCacheValid = false`（保留现有 smoke 测试对 `setAccessibilityValue:` 后 `axCacheValid == false` 的断言）；
  - 若 `len(st.axPool) == 0`（尚无 AX 元素被建立）直接返回——普通非 AX 使用零快照计算成本；
  - 否则调 `OnAXSnapshot()` 取最新快照，用与 `viewAXChildren` 共用的 `syncAXPoolEntries` **原地更新存活池元素的 Role/Label/Frame/Enabled/Selected/Index/Help/Identifier、`axActions.value` 与闭包**，并 diff 出值/标签/成员变化；同步过程加 `st.axSyncing` 防重入。
  - `axActions.value` 替换规则：仅当内容或 numeric 类型变化时以新 `+1` 对象替换并 release 旧对象（`makeAXValueObj` 对 `NumericValue` 产 `NSNumber` 一次 `+1`、字符串产 `nsString` 一次 `+1`，修掉原 NSNumber 分支多余 `retain` 造成的 +2 泄漏）；内容不变时保留原对象与既有 `+1` 所有权（保证 `custom_ax_smoke_test.go` 的 `CFRetainCount == 1` 断言通过）。比较字符串用 `goString(send(val, "description"))`（NSString/NSNumber 通用）。

### 2. 变更通知（`axPostNotification` 钩子）
- 包级变量 `var axPostNotification = defaultAXPostNotification`（签名 `func(element id, notification string)`）：默认实现惰性经 `purego.Dlsym(libAppKit, "NSAccessibilityPostNotification")`（回退 `purego.RTLD_DEFAULT`）解析并 `purego.RegisterFunc` 调用 `void(id, NSString*)`，`nsString` +1 用后立即 `release`；解析失败或 `element == 0` 安全空转不 panic。测试可在主线程临时替换该变量捕获投递记录（`defer` 恢复）。
- 仅在 AX 已被激活（`len(st.axPool) > 0`）时产生 diff 通知，且首次建池**不**轰炸初始通知：
  - 某池元素 `Value`（或 Selected）变化：`NSAccessibilityValueChangedNotification` 投递到该 `el`；
  - `Label` 变化：`NSAccessibilityTitleChangedNotification` 投递到该 `el`；
  - 池成员 key 集合增/减：`NSAccessibilityLayoutChangedNotification` 投递到 `view`；
  - 当前焦点节点（`st.callbacks.OnAXFocusedNode`）与 `st.axLastFocused` 不同：更新记录并对新焦点对应池元素（若无则对 `view`）投递 `NSAccessibilityFocusedUIElementChangedNotification`。
  - 无变化的重复 `Invalidate`/`drawRect:` 投递 **0** 条通知（测试断言）。

### 3. 焦点双向桥接（`ui` + `macos` + 根包 glue）
- `ui/accessibility.go` `AccessibilityNodeAction` 增加字符串 action `"focus"`（方法签名不变、不进新 G8 项；GoDoc 补说明）：
  - 前置校验复用既有「非 disabled/detached/外 engine/已挂载」守卫；
  - `target.focusable()` 时 `e.setFocused(target)`、`e.invalidateNow()` 返回 `true`；
  - 若目标是虚拟列表行（`target.parent.kind == kindScroll && target.parent.listData() != nil`），聚焦其父内层 List 容器并返回 `true`（与鼠标点击行聚焦 List 一致）；
  - 其余不可聚焦普通容器返回 `false`。
- `macos.Callbacks`（`internal` 包，不占 G8）新增 `OnAXFocusedNode func() *ui.Node`；在 `app_darwin.go` 接线 `OnAXFocusedNode: func() *ui.Node { return eng.Focused() }`（`OnAXNodeAction` 现有转发逻辑对非 `"setValue"` 动作原样传 `eng.AccessibilityNodeAction(node, action)`，因此 `"focus"` 自动接通；`custom_ax_smoke_test.go` 自建 closure 同样走 `AccessibilityNodeAction` 自动支持 `"focus"`）。
- `KiteAXElement` 类方法新增：
  - `accessibilityFocused` → `axElementFocused(self)`：`axActions.isFocused != nil && axActions.isFocused()`（闭包读 `st.callbacks.OnAXFocusedNode()` 与元素当前绑定 `nodeRef` 比较，保证池复用时最新 `nodeRef` 生效）；
  - `setAccessibilityFocused:`（`bool` 参数）→ 为 `true` 时调用 `axActions.setFocused()`（即 `callAction("focus", "")`）；`false` 安全忽略。

### 4. `accessibilityHitTest:`（`view.go` + `ax.go`）
- `KiteView` 注册 `method("accessibilityHitTest:", func(self id, _ objc.SEL, p NSPoint) id { return axHitTestElement(self, p) })`。
- `p` 为屏幕坐标（与 `accessibilityFrame` 同一坐标空间）：确保 `viewAXChildren` 同步池就绪后按快照逆序（DFS 前序的逆序使子节点先于祖先命中）用 `axScreenRect(view, a.Bounds)` 找第一个包含 `p` 的可见节点矩形（跳过 `Enabled == false`? 不禁用跳过——禁用控件对辅助技术仍可见可读，保持可命中），命中则 `return send(retain(el), "autorelease")`；未命中返回 `0`（nil）。

## 非目标

- 不改 `AXNode` struct 字段、不改 `AXRole` 常量、不改 `TextMeasurer`/布局、不做 `NSAccessibilityPostNotificationWithUserInfo` 富字典参数、不做多窗口跨窗口 AX 合并（各 `KiteView` 独立桥接）；不执行真人 VoiceOver 听读（该人工项仍如实记 `未执行`，但修掉其代码底座阻塞）。

## 实施步骤（TDD）

1. 先写 `ui/accessibility_focus_test.go`（`"focus"` 动作成功/边界）和 `internal/macos/ax_foundation_smoke_test.go`（池身份持久、旧引用实时值、零空闲通知与定向 diff 通知、双向焦点、`accessibilityHitTest:` 命中/未命中），接入 `main_thread_smoke_test.go` 第 4g 步之后。
2. 运行确认 RED：`ui` 因 `"focus"` 未实现断言失败；`macos` 先确认编译 RED（`axPostNotification` 未定义），补最小 `axPostNotification` 默认实现后运行原生 smoke 确认运行时 RED（旧实例地址改变/无焦点方法）。
3. 实现 `ui` `"focus"` action；实现 `ax.go` 池化、`syncAXPoolEntries`、diff 通知、`axPostNotification` 默认投递、焦点方法与 `axHitTestElement`；改 `viewState` 字段、`view.go` 三处失效钩子与 `accessibilityHitTest:`、`app.go` `Invalidate` 钩子与 `Callbacks.OnAXFocusedNode`、`app_darwin.go` 接线。
4. 定向跑原生 smoke 与 `internal/macos` 全包测试、`ui` 全包测试转 GREEN；做引用计数/泄漏与无 AX 开销路径核对，做至少一次破坏性变异自检（例如让 `viewAXChildren` 不查池直接 alloc 新元素应使身份稳定性断言失败）。
5. 同步 `DOCUMENT.md` 映射要求的文档：`website/src/content/docs/docs/` 下无障碍/稳定性/`README.md`/`AGENTS.md` 相关说明（只改真实涉及段落，保持 G8 916、无新增导出符号、不改变公开 `AXNode` 字段），完整跑全量 Go 门禁与 `npm run doc:check`，归档 Plan，开 PR 走必需 CI 合入 `main`（用户已授权走完整流程合入 `main`）。

## 证据映射

| 验收 | 证据类型 | 命令 | 通过判据 |
| --- | --- | --- | --- |
| `ui` `"focus"` action 聚焦与边界拒绝 | unit | `CGO_ENABLED=0 go test ./ui -run 'Accessibility' -count=1` | 全部通过 |
| 原生 AX 池身份稳定、旧引用实时值/label、零空闲通知与定向通知、双向焦点、HitTest、既有 `CFRetainCount` 与 stale-array 断言 | live（本机隐藏 NSWindow 原生 selector 级） | `CGO_ENABLED=0 go test ./internal/macos -run TestNativeMainThreadWindowLifecycleSmoke -count=1 -v` | 退出 0 且无错误 |
| 无新增 G8 导出变更、无 AX 标签/焦点文档失真 | static | `CGO_ENABLED=0 go build/vet/test ./... -count=1` 与 `cd website && npm run doc:check` | 退出码均 0，G8 916 不变 |
| PR 与合并后 main 必需 CI | live（CI） | GitHub Actions `go`（macos-15-intel 原生跑同一 smoke）与 `docs` | `completed/success` |

## 风险与回滚

- **引用计数配平**：池 retain 与 `axElems` retain 两份所有权必须在 `cleanupViewAX`/`releaseViewAXArray` 分账释放；通过既有 `CFRetainCount == 1` 断言及原生 smoke 开关池多次无崩溃验证。
- **重入**：`refreshViewAXInvalidated` 内调 `OnAXSnapshot` 不应再触发同步（`st.axSyncing` 守卫）；`OnAXNodeAction` 触发 `Invalidate` 时保持 `axCacheValid = false`。
- **跨平台交叉编译**：`ax.go`/`view.go` 改动均有 `darwin && !ios` build tag，`GOOS=linux/windows` 交叉构建不受影响；`ui` 改动纯平台无关。
- **回滚**：revert PR 即可恢复，无持久状态或公开签名变更。
