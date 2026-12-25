> 状态: done
> task-id: kite-core-followups
> 来源: 用户 2026-12-22 对现状分析建议 1–4 的修复优化请求（当前无独立 Task Spec / Domain Spec）。

# Kite 核心问题修复与优化 Plan

## 范围与边界

- 修复主按钮焦点环、TextArea 预编辑失焦/空提交布局失效、Hex 校验、构建上下文与 Memo 异常状态。
- 归一化 macOS 滚轮增量并完成一次实机冒烟；拆分 `layoutDirty` / `paintDirty`，让纯绘制样式不再触发整棵树布局。
- 非目标：脏子树级布局、原生事件自动化 UI 测试、组件/无障碍扩展、滚动条与鼠标定位光标。上述维持现有文档边界。
- 无 Task Spec 可回写；稳定行为结论只回写 `DESIGN.md`、README 与 `website` 文档。

## 现状依据

- 主按钮背景为 `Accent`，焦点环当前使用 `Focus`，两者 token 同值（`ui/theme.go`）。
- TextArea 失焦与 `CommitText("")` 直接清 `marked`，未置 `layoutDirty`（`ui/engine.go`、`ui/composition.go`）。
- macOS `scrollWheel:` 直接转发 `scrollingDeltaY`，未区分 `hasPreciseScrollingDeltas`（`internal/macos/view.go`）。
- `styleChanged` 全部触发布局，且 `Scene` 每次全量重建（`ui/engine.go`、`ui/paint.go`、`ui/style.go`）。
- `Hex` 使用 `%02x` 宽度扫描、构建上下文未用 `defer`、Memo 重算异常后可能保留旧 `valid`（`ui/color.go`、`ui/element.go`、`ui/each.go`、`ui/reactive.go`）。

## 调用方式与边界

```go
// ui/style.go：保持现有调用方不变，按影响面选择失效入口。
func (n *Node) styleChanged() // 布局与绘制都变（尺寸/间距/字号/文本/结构）
func (n *Node) paintChanged() // 仅绘制变（颜色/圆角/边框绘制/对齐/禁用）

// ui/engine.go：Scene 无变化时直接返回缓存场景；有布局或绘制变更才重建。
func (e *Engine) markLayoutDirty() // layoutDirty=true, paintDirty=true, invalidate
func (e *Engine) invalidateNow()   // paintDirty=true, 调用窗口 Invalidate

// internal/macos/view.go：滚动值统一转为 ui 约定（正值=内容向 later 滚动）
func normalizeScrollDelta(dy float64, precise bool) float64
```

- 纯绘制属性：`Background`、`Foreground`、`BorderColor`、`BorderWidth`、`Radius`、`TextAlignment`、`Border`、`Disabled`。
- 布局属性：`Width`、`Height`、`Fill*`、`Padding*`、`Gap`、`Align`、`Justify`、`FontSize`、`FontWeightOf`、`Bold`；文本内容、结构重建、滚动、Resize、测量器替换仍触发布局。
- TextArea 预编辑清理集中到一个 `clearMarked` 辅助：清除 `marked` 时，若为 `kindTextArea` 且有旧标记则置 `layoutDirty`；`setFocused` 失焦与 `CommitText("")` 都调用它。
- 主按钮焦点环沿用内缩 2pt 环，但颜色改为 `OnAccent`；普通按钮保持 `Focus`。每步保持现有 `Style` 覆盖顺序与 Tester 行为。

## 验收与证据映射

| 验收 | 证据类型 | 命令 / 环境与通过判据 | 记录方式 |
|---|---|---|---|
| A1 主按钮焦点环可见：普通按钮环为 `Focus`，Primary 环为 `OnAccent` | unit + manual visual | 根目录 `CGO_ENABLED=0 go test ./ui -run 'TestButtonKeyboardActivationAndFocusRing\|TestPrimaryButtonFocusRing'`；断言对应 `OpStrokeRect` 颜色；实机运行示例聚焦 Increment/Reset 目视确认焦点环并用截图记录（执行人：本机维护者；macOS 27.2 arm64） | TEST §8.1 表 + 截图 |
| A2 TextArea 预编辑失焦与 `CommitText("")` 后重新布局并校正滚动 | unit | `CGO_ENABLED=0 go test ./ui -run 'TestTextAreaComposition\|TestTextAreaFocusLossRelayout'`；断言 `layoutGen` 增长、合成文本清除、滚动夹紧 | TEST §8.1 表 |
| A3 滚轮增量归一化：精确设备按点、非精确设备按行换算 | unit + manual | `CGO_ENABLED=0 go test ./internal/macos -run TestNormalizeScrollDelta`；原生 Scroll 临时窗口注入 CGEvent line/pixel 滚轮事件，截图确认行换算与精确点增量方向/幅度（执行人：本机维护者；macOS 27.2 arm64） | TEST §8.1 表 + manual 记录环境和现象 |
| A4 原生实机冒烟：滚轮、IME 候选窗、剪贴板、Retina 绘制 | manual | 执行人：本机维护者；环境：macOS 27.2 arm64 启动示例，逐项检查候选窗定位、Cmd+A/C/X/V、清晰度与滚动；结果记 `通过`/`失败`/`未执行`（含原因） | TEST §8.1 表 + 截图/日志 |
| A5 `layoutDirty`/`paintDirty` 拆分：颜色/禁用不增 `layoutGen`，布局属性增；清洁 Scene 复用缓存 | unit | `CGO_ENABLED=0 go test ./ui -run 'TestPaintOnlyStyleSkipsLayout\|TestLayoutStyleRelayouts\|TestCleanSceneReusesLastScene\|TestSceneReusesTwoBuffers'`；断言布局代数与新色值/场景缓存 | TEST §8.1 表 |
| A6 Hex 严格校验：仅 `#RRGGBB`/`#RRGGBBAA`，非法返回透明 | unit | `CGO_ENABLED=0 go test ./ui -run TestHexRejectsMalformed`；含 `#12345g`、长度/前缀/非十六进制边界 | TEST §8.1 表 |
| A7 `Children`/`Show`/`Each` 上下文 panic 恢复与 Memo 重算 panic 后重试 | unit | `CGO_ENABLED=0 go test ./ui -run 'TestBuilderContextPanicRestore\|TestDynamicPanicRollback\|TestMemoPanicRetries'`；恢复后全局上下文一致、无残留节点、Memo 重算次数增加且不返回旧缓存 | TEST §8.1 表 |
| A8 文档与全量门禁一致 | static + gate | 根目录 `CGO_ENABLED=0 go test ./... && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go build ./...`；`cd website && npm run doc:check`；全部退出 0，无“未变化不重新布局”错误表述 | TEST §8.1 表 + 命令退出码 |

## 验证台账约定

- 每条证据按 `TEST.md` §8.1 记录：命令、工作目录、执行日期/环境、结果。
- 结果四态为通过/失败/未执行/不可验证；未执行或不可验证必须写明原因与处置。
- 另记原因或摘要、证据位置（日志/截图/退出码）；Plan 阶段不执行这些命令。
- 实施后记录：Go 全量测试/vet/build 与 `doc:check` 通过；实机截图验证 `OnAccent` 焦点环、Retina、剪贴板、输入、IME（Sogou 候选窗/中文提交）及 Scroll 的 line/pixel 滚轮方向与幅度。实机 IME 发现 `NSAttributedString` 崩溃，已修复并新增 `TestTextStringAcceptsAttributedString`。

## 实施顺序

1. **滚轮基线与归一化（A3/A4，最高未知风险）**
   - 改动：实机启动示例记录当前滚轮方向/幅度、IME/剪贴板/Retina 现状；抽出 `normalizeScrollDelta`，初始规则为精确设备 `dy = -scrollingDeltaY`、非精确设备 `dy = -scrollingDeltaY * 32`；`scrollWheel:` 传入 `hasPreciseScrollingDeltas` 结果。
   - 检查：新增表格单测通过；实机重测方向/幅度，若不一致只修正 helper 常量/符号并同步单测与 manual 记录。范围外发现登记边界，不扩展本轮。
2. **交互缺陷（A1/A2）**
   - 改动：`ui/paint.go` 按 `primary` 选取 `OnAccent` 焦点环；`ui/engine.go`/`ui/composition.go` 引入 `clearMarked` 并用于 `setFocused` 与空提交；扩展 `ui/ui_test.go` 的键盘焦点测试并新增 TextArea 预编辑失焦/空提交测试。
   - 检查：A1/A2 targeted tests 通过。
3. **脏状态拆分（A5）**
   - 改动：`Engine` 增加 `paintDirty`，`NewEngine` 两者为 true；`layout()` 清 `layoutDirty` 并置 `paintDirty`，`buildScene()` 清 `paintDirty`；`Scene` 仅在 `layoutDirty || paintDirty` 时调用 `buildScene`，其余复用 `e.scene`；更新 `ui/engine.go` 注释；`style.go` 按上节分类改调 `paintChanged()`（新增 `Node.paintChanged` 调 `engine.invalidateNow`），`setDisabled` 保持仅重绘，`styleChanged` 保留给布局类。
   - 检查：更新 `TestSceneReusesTwoBuffers` 在两次 Scene 间触发绘制变更，新增缓存复用与 `layoutGen` 分类测试；A5 targeted tests 通过。
4. **健壮性修复（A6/A7）**
   - 改动：`ui/color.go` 用长度/前缀校验与逐字节十六进制解析替换 `Sscanf`；`Children`、`renderDynamic`、`Each.buildRow` 用 `defer` 恢复 `curBuilder`/`currentOwner`；`Show` 渲染 panic 时 detach 部分新节点、dispose 新 childOwner 并重置 `d.sets/active/dispose` 使下次渲染可重试；`Each` 同步 panic 时截断本轮新增 `n.children`、detach/dispose 新行并保留旧 rows；`Memo.recompute` 用完成标志在 defer 中将 `c.dirty` 置 true，确保异常后下次读取/调度重试。
   - 检查：分别新增 A6/A7 测试；targeted tests 通过。
5. **文档同步与总门禁（A8）**
   - 改动：更新 `website/src/content/docs/docs/programming-model.md` 的真实失效粒度与清洁 Scene 复用说明、`docs/architecture.md` 边界（若有变化）、`ui` 注释及 `DESIGN.md` 焦点环规范；确认 README 无相反描述。
   - 检查：`cd website && npm run doc:check`、`go test ./...`、`go vet ./...`、`go build ./...` 全部通过；补齐 A3/A4 manual 记录。

## 风险与回滚 / 幂等语义

- **Scene 缓存契约变化**：清洁调用返回同一场景缓冲区会改变测试的隐式缓冲轮换预期；保留“状态变化后仍双缓冲”保证，同步引擎注释与文档；若出现调用方依赖每次复制或轮换，可回滚 Scene 跳过重建逻辑而保留脏标记分类。
- **滚轮换算依赖硬件**：符号/步长集中在一个纯 helper，实机结果不符只改 helper 与单测，不改 `HandleScroll` 契约；无实机环境时 A3/A4 标 `未执行` 并记录阻塞，不能标通过。
- **样式分类遗漏**：误把布局属性归为纯绘制会造成尺寸/换行陈旧；以属性清单和 `layoutGen` 测试双向覆盖，单属性回退只需改回 `styleChanged()`。
- **动态清理过度释放**：`Show`/`Each` panic 清理必须只处理本轮新建的 owner/节点，不能 dispose 旧分支或旧 rows；测试覆盖旧内容保留与后续正常更新；若清理路径复杂可先保证上下文恢复并缩小范围（不得留半成品）。
- **文档与实现漂移**：每轮行为变更同步文档，`doc:check` 作为合并前门禁；本轮不引入持久化状态或迁移，回滚即还原对应提交，无幂等数据副作用。
