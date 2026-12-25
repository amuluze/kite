# 优先级 2：生命周期一致性、Tester 诊断、性能基线与 `kite icon` 工具

> 状态: done（2026-12-25 完成实现、原生生命周期一致性、Tester 诊断、kite icon、性能实测基线与文档门禁，经用户授权 PR #16 squash 合并至 `main`（提交 `0a89e13`），远端 CI 双绿；已归档至 `.plans/archive/`）
> task-id: priority-2-conformance-diag-icon
> 分支: `feat/priority-2-conformance-diag-icon`（本地分支，提交/推送/合并须用户明确授权）
> 基线: `main` `b2650d0`（PR #15 已合并，工作树开始时干净）
> 来源: 初始深度审计优先级 2（conformance 生命周期契约 + MyGo Tester 诊断 + 性能基线台账与数据驱动优化 + `kite icon` 构建期 SVG 编译工具）。

## 目标与范围

1. **生命周期一致性（conformance）与原生唤醒/绘制契约**（Slice A：`internal/macos/`）：
   - 借用 Viva conformance 场景语义（`viva/docs/conformance.md`），把可自动化契约固化为**在 CI 自动执行的真实主线程隐藏窗口测试**（沿用 `TestMain` + `KITE_MAIN_THREAD_UNIT_CHECK=<selector>` 子进程模式，selector 注册 `"lifecycle-conformance"`，主进程 Phase A 已加 switch case）。
   - 用真实 `macos.Window` + `ui.Engine`（`OnPaint` → `eng.Scene` + `PaintScene`、`OnWake` → `eng.DrainPosted`、`eng.SetInvalidator(w.Invalidate)`）验证：
     - 窗口能绘制、从另一个 goroutine 关闭、重复 Close 幂等无害；
     - **空闲窗口零工作**：稳定后安静窗口内 `OnPaint`/`drawRect` 次数为 0、`OnWake` 次数为 0、`Engine` `Scene()` 不重建（`layoutGen`/`paintDirty` 不变）、空闲 CPU 占用接近 0（用 `getrusage` 粗测并在记录中写明容差）；
     - **跨线程 `Invalidate` 洪泛合帧**：从后台 goroutine 发数百次 `w.Invalidate()`，主 runloop 泵送约 0.5s 后 `OnWake`/实际绘制次数远小于调用次数（如各 ≤ 20，不得钉死单次绝对帧率），最后一次状态已绘制；`Engine.Post` 窗口私有唤醒在原生层同样合并；
     - **隐藏窗口收到唤醒（执行投递任务更新状态）但不绘制，恢复显示后补帧**：`Hide()`（`orderOut`）后投递状态更新并泵 runloop，`OnWake`/投递任务执行而 `drawRect`/`OnPaint` 为 0；`Show()`（`orderFront`）并泵 runloop 后绘制最新状态。**遮挡（occlusion）不等于隐藏**：可见但被别的窗口遮住的窗口不进入跳过绘制分支。
   - 原生实现修复点（Slice A 独占 `internal/macos/`）：跨线程 `Window.Invalidate` 用原子 pending 标志合并 `performSelectorOnMainThread:kiteInvalidate:`（同一时刻最多 1 个排队 selector；`kiteInvalidate:` 复位标志后执行 `OnWake`）；`kiteInvalidate:` 对 `!isVisible` 或 `isMiniaturized` 窗口跳过 `setNeedsDisplay:` 并记录待补绘制标志，`Window.Show()`（`orderFront`）或恢复可见时若该标志置位则补 `setNeedsDisplay:`。保留 `ui.Engine.Post` 每次 Post 调 `q.wake` 的既有单测契约（`ui/context_v04_test.go` 锁 `wake1==50` 不改）。
2. **Tester 诊断增强（MyGo 语义落地为 report-only、不抛异常、生产零采集）**（主进程 Phase A 完成记录钩子；Slice B 完成公开方法与测试）：
   - `Engine` 在 `NewEngine` 生产路径下 `diag == nil`、`remakeCapture == false`（零分配、热路径仅 1 次分支检查）；`NewTester` 在 `e.Build()` **之前**开启 `diag` 与 `remakeCapture`。
   - 公开于 Slice B `ui/tester_diag.go`（全部 GoDoc 首行 `Experimental:`，不进 G8 基线，`api-freeze.json` 保持 809）：
     - `type Remake struct { Kind string; Initial bool; Nodes int }`
     - `func (t *Tester) Remakes() []Remake`（复制返回；记录 `Show`（`renderDynamic`）、`Dynamic`、`DynamicOn`（`dynamicRunner.run`）每次成功分支构建，Kind 分别为 `"Show"`/`"Dynamic"`/`"DynamicOn"`，`Initial` 首次构建为 true，`Nodes` 为新分支顶层节点数；失败 panic 回滚不计入）
     - `func (t *Tester) ViewRuns() int`（根视图函数 `e.view()` 实际执行次数，正常 one-time view 恒为 1）
     - `func (t *Tester) Untracked() []string`（在计算中 `current != nil` 时未通过 `untracked(...)` 包裹而调用 `Signal.Peek`/`Memo.Peek` 的位置说明，返回新切片）
     - `func (t *Tester) OwnedWrites() []string`（在视图/分支构建体 `curBuilder != nil && current == nil`、或 Memo/Effect 计算 `current != nil` 内执行 `Signal.Set` 的调用位置；`derivedWrite` 内部派生桥作用域豁免）
     - `func (t *Tester) StaticEffects() []string`（`NewEffect` 首次执行成功完成且未读取任何响应式依赖 `len(c.seen)==0` 的调用位置；`asyncSuspended` 不算）
     - `func (t *Tester) FindAX(role AXRole, label string) []AXNode`（基于当前 `AccessibilitySnapshot()` 过滤：空 `role` 不限角色，空 `label` 不限 Label，非空精确匹配，保持快照顺序；无匹配返回非 nil 空切片）
     - `func (t *Tester) PressAX(role AXRole, label string) bool`（对首个匹配 AXNode 调 `Engine.AccessibilityNodeAction(target, "press")`，无匹配或执行失败返回 false）
   - 内建派生桥 Effect（`table.go`/`tree.go`/`combobox.go` 中写内部 Signal 的 `NewEffect`）用 `beginDerivedWrite()` / `defer endDerivedWrite()` 标记，使干净的内建组件视图在 `NewTester` 下 `OwnedWrites()`/`Untracked()`/`StaticEffects()` 为 0（Gallery 各页签同样测 0 误报，若发现内建误报须修正内建或补派生标记而非放宽测试）。
3. **性能基线台账与基于数据的优化**（主进程在安静机器实测，严禁在多 agent 编译期间采集最终数值）：
   - 补充分层 benchmark（`ui/bench_perf_p2_test.go`、`internal/macos/bench_p2_perf_test.go`）：既有 Layout/Scene/List/CoreText/PaintScene 之外，补 paint-only 单点变更在 100/500/2000 节点树上的 `Scene()` 重建（`ns/op`、`B/op`、`allocs/op`）以验证“全树 DFS 重建”在典型规模下的真实成本。
   - 实测应用层指标：arm64 与 universal2 示例二进制体积（`kite build` 产物 + `lipo`）、原生主线程冷启动到首次 `OnPaint` 延迟（多次运行给 min/median/max）、空闲窗口 CPU 时间与 `OnPaint`/`OnWake` 计数、现有 `Transition` 16ms `time.AfterFunc` 帧间隔分布（实测 cadence jitter 判断是否值得换 vsync）。
   - 新增指南页 `website/src/content/docs/docs/performance.md`（方法、复现命令、测量条件、带日期历史快照表、CPU 路径边界、哪些指标本次未测/不可验证）并同步 `astro.config.mjs` sidebar 与 `docs.mdx` 卡片；只在数据表明达到明确瓶颈门槛时做低风险评估的局部优化，无数据不做臆测缓存或 `CVDisplayLink` 大改。
4. **`kite icon` 构建期 SVG → 纯 Go `Path` 编译工具**（Slice C 独占 `internal/iconc/`、`cmd/kite/`）：
   - 纯标准库实现 SVG 子集编译：`<path d>` 完整路径语法（`M/m L/l H/h V/v C/c S/s Q/q T/t A/a Z/z`、隐式重复命令、科学计数法、arc 紧凑 flag 位）在编译期转绝对坐标、S/T 平滑控制点反射、椭圆弧拆 ≤90° 段三次贝塞尔逼近（目标径向误差 <0.05 单位）；`<rect>`（含 rx/ry 圆角）/`<circle>`/`<ellipse>`/`<line>`/`<polyline>`/`<polygon>`；嵌套 `<g>` 与元素 `transform`（`matrix`/`translate`/`scale`/`rotate`/`skewX`/`skewY`）仿射变换。
   - 明确非目标报错而非静默画错：`fill="none"` 纯描边路径（需 stroke-to-path，超出首版范围，报错提示）与非有限数/畸形语法；`viewBox` 缩放映射可用简单 `<svg viewBox>` 坐标保持说明（输出单位即 SVG 坐标，`ui.Icon(path, size)` 控制显示尺寸）。
   - 生成代码 `go/format` 格式化、确定性（相同输入逐字节相同）、带 `// Code generated by kite icon; DO NOT EDIT.` 头，仅 import `ui`；导出 `func <Name>() ui.Path`（每个 SVG 一个函数，名字由文件名派生 PascalCase 加 `-prefix` 默认 `Icon`，单输入可用 `-name` 覆盖）。
   - CLI：`kite icon [flags]`：`-o <file.go>`（必填）、`-pkg <name>`（默认 `icons`）、`-dir <svg目录>`（与位置参数 `.svg` 合并，按路径排序去重）、`-prefix <前缀>`（默认 `Icon`）、`-name <符号名>`（仅单输入合法）、`-check`（只校验现有 `-o` 是否与重新生成内容完全一致，不一致非零退出且不改写文件）。集成进 `run()` 分发与 `usageText`，`__flags-json` 行为保持兼容；`-h` 返回 0，参数/解析错误退出码区分（2 参数用法错、1 编译/IO/check 不匹配错，与 `runBuild` 约定一致）。
   - 更新 `website/src/content/docs/components/icon.md` 增加 `kite icon` 用法与参数表（不命名为 G3 固定校验的三个小节名 `kite build 参数`/`kite dmg 参数`/`kite notarize 参数`）；主进程收口时同步 `AGENTS.md`/`README.md`/`packaging.md` 中 `kite` CLI 子命令说明。

## 非目标

- 不把新 Tester 方法或 `cmd/kite` 子命令外的新 `ui` 符号加入 G8 冻结基线（`api-freeze.json` 不变）；不改公开根包 `kite` API。
- 不改 `Engine.Post` 每 Post 触发 `q.wake` 的既有语义（保留 `context_v04_test.go` 原断言）。
- 不做跨平台 Linux/Windows 原生窗口 conformance（平台仅 macOS；文档站门禁跑 Ubuntu 只跑 Go 纯逻辑测试与交叉编译）；不在本批做 GPU/Metal、脏矩形局部 `drawRect`、SVG stroke-to-path 描边轮廓化。

## 吞吐检查点

- 阶段 A（主进程串行）：`ui/diag.go` 诊断状态与记录助手、`engine.go`/`tester.go`/`reactive.go`/`element.go`/`dynamic.go` 钩子，并给 `internal/macos/main_thread_smoke_test.go` 预加 `case "lifecycle-conformance": return checkLifecycleConformance(a)`（Slice A 提供同名函数 `func checkLifecycleConformance(a *App) error`——注意 Phase A 主工作树在 Slice A 交付前此 switch case 引用未定义函数会阻碍主进程编译，因此**不**在主工作树预加该 case，而是指定 Slice A 自己改 `main_thread_smoke_test.go` 添加 case（其它切片都不碰 `internal/macos`））。阶段 A 跑通 `ui` 全量与 `-race` 后建 3 个 ovnfs 工作树。
- 阶段 B（3 个并行 ovnfs 工作树）：
  - A `P2NativeConformance`：独占 `internal/macos/`（可改 `main_thread_smoke_test.go` 加 case、改 `app.go`/`view.go`/`window_shell.go` 等原生文件、新建 `lifecycle_conformance_test.go`）。不可碰 `ui/` 生产代码与 `cmd/`。
  - B `P2TesterDiag`：只新建 `ui/tester_diag.go` 与 `ui/tester_diag_test.go`（读 Phase A 已就位的字段/helper，不改任何已有文件）。不可碰 `internal/`、`cmd/`。
  - C `P2KiteIcon`：独占 `internal/iconc/`（新建）、`cmd/kite/`（改 `main.go`/`main_test.go` 或新 `icon.go`/`icon_test.go`）、`website/src/content/docs/components/icon.md`。不可碰 `ui/`、`internal/macos/`、`astro.config.mjs`。
- 阶段 C（主进程）：先在本地写 benchmark 文件与原生启动/空闲 CPU/transition cadence 测量脚本（不在子任务运行期间测最终性能）；等 A/B/C 交付后回收文件、跑汇合测试与 **安静机器性能实测** → 写 `docs/performance.md` 与所有跨页索引/CLI 文档同步 → 全量验证。

## 证据映射

| 验收 | 证据与命令（工作目录） | 判据 |
| --- | --- | --- |
| 原生生命周期一致性在 CI 自动跑且真实运行 | `CGO_ENABLED=0 go test ./internal/macos -run TestLifecycleConformance -count=1 -v`（仓库根） | 退出 0；子进程输出 OK 标记；洪泛合帧/隐藏不绘制补帧断言非摆设（去掉 pending 合并时 RED） |
| `ui` 层空闲零 Scene 重建与投递排空 | `ui` 测试（`layoutGen`/Scene 指针或 rebuild 计数、`Post` 顺序与去重） | 断言通过 |
| Tester 诊断 8 个方法准确、0 内建误报 | `CGO_ENABLED=0 go test ./ui -run 'TestTesterDiag|TestGalleryDiagClean'`（含 `examples/gallery` 包测） | 正常组件 0 误报；人为注入各类误用均捕获并带位置字符串；`ViewRuns==1`；`api-freeze.json` diff 为空 |
| `kite icon` 真实 CLI 与生成物可编译可绘制 | `go test ./internal/iconc ./cmd/kite` 与手动 `go run ./cmd/kite icon -dir ... -o ...` + 编译生成代码渲染 `ui.Icon` Scene | 路径语法/arc/变换正确，stroke-only 拒绝，`-check` 过/不过分支明确，重复生成字节一致 |
| 性能基线数值有真实环境/命令/统计 | 在汇合且无并行编译负载时跑 `-bench ... -benchmem -count=5`、二进制 `ls`/`lipo`、原生启动/idle CPU/cadence 实测 | 数值写入 `docs/performance.md`（标历史快照与测量条件），命令可复现；未测项标四态 |
| 全量 CI 等价与 `doc:check` | 根目录 `gofmt`、`CGO_ENABLED=0 go build/vet/test ./...`、`go test -race ./ui`、四平台交叉构建；`website/` `npm run doc:check` | 全部退出码 0；G8 基线 809 不变；G3 `packaging.md` 参数对账不回归 |

## 风险与回滚

- **主线程原生测试不稳定（时序敏感）**：一致性断言避免硬编码绝对帧数，用泵 runloop 后计数关系（洪泛后 wake/draw 数远小于输入次数且最终状态已绘制）；子进程带 25–35s 超时且非交互隐藏窗口（不抢用户桌面焦点）。
- **Tester 诊断误报内建代码**：所有内部派生 Signal 写入用 `beginDerivedWrite` 包起来；加入 `examples/gallery` 全页签 `NewTester` 零误报回归测试锁住。
- **`kite icon` 浮点或 arc 精度问题**：arc 拆段后限定坐标舍入到 4 位小数且用单测对比解析结果与数值积分参考点的距离；只格式化生成文件不引入运行时解析。
- 未获授权前不 commit/push；需要回滚时工作树仅含本批改动（基线干净）。

## 实施摘要（2026-12-25）

- **生命周期一致性与原生修复（`internal/macos`）**：新增 `lifecycle_conformance_test.go`（`TestLifecycleConformance` 经既有 `KITE_MAIN_THREAD_UNIT_CHECK=lifecycle-conformance` 主 OS 线程子进程随 CI `go test` 自动运行）与 selector 注册。测试驱动修复了**真实的跨线程唤醒洪泛缺陷**：`Window` 增加 `invalidatePending atomic.Bool`（CAS 合并跨线程 `Window.Invalidate` 的 `performSelectorOnMainThread`），`viewState` 增加 `needsPaintOnShow`；`kiteInvalidate:` 先复位 pending 再执行 `OnWake`，随后统一走 `requestViewRedraw`（`!isVisible` 或 `isMiniaturized` 时不 `setNeedsDisplay:` 而置补帧标志；不因遮挡 occlusion 跳过），`Window.Show()` 消费补帧标志。RED 证据：修复前 400 次跨线程 `Invalidate` 产生 400 次 `OnWake`（`want 1..20`）；修复后实测 `floodWakes=1`、`floodPaints=2`。保留 `Engine.Post` 单测既有 per-Post `q.wake` 语义（`context_v04_test.go` 未改）。
- **Tester 诊断（全部 Experimental，G8 仍 809）**：`ui/diag.go` 内部采集器仅在 `NewTester` 上于 `Build` 前挂载（`NewEngine` 生产 `diag=nil`、`remakeCapture=false` 零分配）；`viewRuns` 计数、Show/Dynamic/DynamicOn 成功 remake 记录（panic 回滚不记录）、`Untracked`（计算内裸 `Peek`）、`OwnedWrites`（视图体/Memo/Effect 内 `Signal.Set`）、`StaticEffects`（首跑 0 订阅且不 asyncSuspend 的 `NewEffect`）。Slice B 提供 `Remake` + `Remakes/ViewRuns/Untracked/OwnedWrites/StaticEffects/FindAX/PressAX` 公开方法（返回切片副本、nil 安全、`FindAX` 无匹配返回非 nil 空切片）。零误报校准抓到并修掉两处真实浪费：FormField 内部 help/error 信号同步加入 `derivedWriteScope` 豁免；**`Textf` 纯非 `fmt.Formatter` 参数不再分配永不重跑的静态 Effect**（直接格式化一次），gallery 四个页签零误报测试通过。`docs/testing.md` 与 `api.mdx` 已同步。
- **`kite icon` 构建期 SVG 编译**：`internal/iconc/`（完整 `d` 语法、`Z` 回原点、`S/T` 反射、紧凑 arc flag 与 ≤90° 三次贝塞尔拆段（实测最大采样偏差 0.0005–0.0126 用户单位，阈值 0.05）、`rect`（圆角 clamp）/`circle`/`ellipse`/`polyline`/`polygon`、嵌套 `g` 与元素仿射 `transform` 栈、`fill` 继承与纯描边/`line`/负半径等明确报错，确定性 `go/format` 源码）；`cmd/kite/icon.go` 支持 `-o/-pkg/-prefix/-dir/-name/-check` 与 0/1/2 退出码语义；`icon.md` 与 `AGENTS.md`/`README.md`/`packaging.md` CLI 索引已同步。`icon.md` 片段与生成代码外部模块实编译绘制 `ui.Icon` 测试均通过。
- **性能基线与数据驱动决策**：新增 `ui/bench_perf_p2_test.go` 与 `internal/macos/bench_p2_perf_test.go` 分层扩展 benchmark、独立可复现工具 `internal/tools/p2perf`（支持 `-child` 自启子进程冷启动测量、getrusage 空闲 CPU、NSRunLoop 单段阻塞泵送、过渡绘制间隔统计；非 darwin 桩保证交叉构建）。在子任务全部结束后的安静机器上**严格串行**实测并写入新指南页 `website/src/content/docs/docs/performance.md`（已登记 sidebar 与 `docs.mdx` 卡片），含方法、命令、历史快照表、CPU 路径边界与四态未覆盖项。关键数据结论：干净 `Scene` 约 94 ns、0 分配；paint-only 全树 `Scene` 重建只占端到端 Scene+Paint 的 **~1.6–3.4%**，真正大头是 `PaintScene` CPU 重放与分配（500 节点 1.19 ms、7142 allocs/op；2000 节点 10.52 ms、46k allocs/op）——因此**不做子树 Scene 拼接缓存，也暂不换 vsync 大改**，把优化方向明确指向未来 profiling `PaintScene` 的 CTLine/属性字典分配。测量过程中还发现并如实记录了“持续屏幕外位置窗口会被 WindowServer 抑制后续显示驱动绘制”（过渡阶段短暂置于屏幕内测量，首帧屏幕外绘制仍正常）。

## 验证证据与四态（2026-12-25，macOS 27.2.1 arm64 / Go 1.25.12 / Node 22.22.2）

| 检查项 | 四态 | 证据 |
| --- | --- | --- |
| `gofmt` 与零 cgo 源码 | `通过` | 全仓 `.go` `gofmt -l` 无输出；`ui`/`internal`/`cmd`/`update`/`examples`/根包源码无 `import "C"` |
| 构建与静态检查 | `通过` | `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...` 退出 0 |
| 全量 Go 测试（含 CI 原生生命周期一致性与生成图标外部编译绘制） | `通过` | `CGO_ENABLED=0 go test ./... -count=1` 退出 0（`cmd/kite` 0.720s、`internal/iconc` 0.050s、`internal/macos` 9.480s、`ui` 0.409s、`examples/gallery` 0.081s 等全 ok；含 `TestLifecycleConformance`） |
| 竞态检测 | `通过` | `CGO_ENABLED=0 go test -race ./ui -count=1` 退出 0（1.789s） |
| 四平台交叉构建 | `通过` | darwin/amd64、darwin/arm64、linux/amd64、windows/amd64 `CGO_ENABLED=0 go build ./...` 全部退出 0 |
| `kite icon` 编译二进制真实 CLI 烟测 | `通过` | 临时目录编译出的 `kite` 二进制：生成 + `-check` 均退出 0 且输出 `icon: up to date: ...`；纯描边 SVG 报错退出码 1（不画错成实心）；无输入用法错误退出码 2；临时目录已清理 |
| 性能基线实测 | `通过` | 所有子任务结束后安静机器严格串行跑 `-count=5` 微基准（`ui` 21.789s、`internal/macos` 20.176s）与 `p2perf` 8 独立子进程测量（约 20s）、二进制尺寸统计；数值写入 `docs/performance.md` 历史快照节；临时测量二进制与产物目录已删除 |
| 完整文档门禁 | `通过` | `cd website && npm run doc:check` 退出码 0（`DOC_CHECK_EXIT=0`）：门禁自测全过；`check-docs` 51 内容页/50 sidebar/34 组件页/12 指南、1045 签名、80 结构体、30 CLI 参数、845 导出反向覆盖 0 缺失 0 豁免、G8 冻结基线 **809 不变**（`api-freeze.json` 零改动）；代码块 113 段中 112 实编译通过 + 1 既有带原因 `no-compile`；`astro check` 0 errors；构建 52 页（新增 `/docs/performance/`）；站内链接 4934 个 0 缺失；`sitemap.xml` 51 URL 与 `robots.txt` 通过。 |
| 提交 / 推送 / PR | `未执行`（未授权） | 本轮用户只要求按优先级 2 推进，未要求提交/推送；改动留在本地分支 `feat/priority-2-conformance-diag-icon` 工作树。 |
