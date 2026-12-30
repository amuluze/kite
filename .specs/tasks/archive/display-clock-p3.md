# P3 显示时钟对齐动画优化 Task Spec

> task-id: display-clock-p3
> 状态: done
> 来源: 用户 2026-12-30 指令「继续按方案推进 P3 显示时钟优化」，依据 `website/src/content/docs/docs/performance.md`「后续路线 P3」既定方案与契约推进实施。

## 现状与根因

- `Transition`（`ui/transitions.go` `ensureTransitionPump`）与 `ScrollToSmooth`/`ScrollToXSmooth`（`ui/scroll_motion.go` `ensureSmoothPump`）在真实时钟（`e.clock == nil`）下均用 `time.AfterFunc` 约 16ms 单次 timer 自续期驱动 `e.Post` tick。
- 约 16ms timer 不对齐 vsync：在 120Hz ProMotion 屏上动画只能跑约 60fps 且有调度抖动；多个并行动画各自持有独立 `time.Timer`；窗口隐藏/最小化时仍可能续期触发唤醒（只跳过 paint）。
- `e.clock != nil`（`Tester` 虚拟时钟）走 `queueClockFrame`，必须保持完全不变。

## 范围与验收

1. **`ui` 外部帧时钟接口与泵逻辑（纯增量公开 API，2 个方法）**
   - 新增 `(*Engine).SetExternalFrameClockHandler(fn func(active bool))` 与 `(*Engine).TickExternalFrame() bool`；新增私有字段与统一需求同步函数。
   - 验收：
     - 注册非 nil handler 后（真实时钟引擎），过渡与平滑滚动启动时 handler 收到 `active=true`（需求未变化时不重复回调），`transCtl.timer == nil` 且 `scrollMotion.timer == nil`（不再创建 16ms `AfterFunc` timer）；只有调用 `TickExternalFrame()` 才推进插值（可注入 `nowFn` 假时间精确断言中途值与终值）。
     - 动画自然完成时 `TickExternalFrame()` 返回 `false` 且 handler 收到一次 `active=false`，过渡最终值等于目标值、平滑滚动停在目标偏移。
     - `SetExternalFrameClockHandler(nil)` 在动画进行中禁用外部时钟后，恢复内部 `AfterFunc` 泵（timer 非 nil）且动画最终完成；`Engine.Close()` 幂等清理外部时钟 handler 与状态。
     - 虚拟时钟引擎（`NewTester` / `e.clock != nil`）忽略外部帧时钟设置或保持 `queueClockFrame` 行为不变；既有全部 `transitions_test.go`、`scroll_motion_test.go` 测试零修改通过。
     - G8 变更必须为**恰新增这 2 个方法**（`api-freeze.json` 由 1766 → 1768，既有 1766 项 0 删除、0 签名变更，写快照比对脚本断言）。
2. **macOS `CVDisplayLink` 原生实现与线程安全（`internal/macos`）**
   - 新增 `CVDisplayLink` 封装：进程级单个 `purego.NewCallback` 输出回调（禁止每窗口/每次启动新建回调），整数 token 注册表（不跨 C 边界传递 Go 指针，callback 查表后立即释放锁再工作），原子 `pending` CAS 合并同帧多次回调，投递经 `eng.Post`（内部再次防重并检查 closed）。
   - 窗口挂载（`internal/macos.Window.EnableDisplayClock` 在 `app_darwin.go` `NewWindow` 调用）：
     - handler 收到 `active=true` 且窗口 `isVisible && !isMiniaturized && !closed` 时幂等 `CVDisplayLinkStart`，收到 `false` 立即 `CVDisplayLinkStop`；
     - 窗口最小化/恢复（`windowDidMiniaturize:`/`windowDidDeminiaturize:`）及 `show()` 同步暂停/恢复显示时钟；
     - `CVDisplayLinkStart`/`Stop`/`SetCallback`/`Release` 与创建必须在正确生命周期调用，`windowWillClose` → `forget()` 先标记 closed 再 `CVDisplayLinkStop`+`Release` 并移出注册表，回调线程看到 closed 或注册表 miss 立即返回。
   - 验收：
     - 纯并发回调逻辑测试：100 次突发回调在未 drain 前只投递 1 次（合并断言），drain 后再回调可再次投递；关闭后调用回调函数返回 0 且投递计数不再增长（`-race` 通过）。
     - 原生真实 `CVDisplayLink` 冒烟（主线程泵 `NSRunLoop`）：start 后实际收到 ≥ 3 次系统时钟回调（测量并记录本机实测回调间隔中位数/推算刷新率 Hz），`stop` 后 pump 期间回调计数不再增长；真实窗口开启显示时钟 + 触发过渡/平滑滚动 → 不依赖任何 `AfterFunc`（timer 字段为 nil）动画推进并到终值 → 显示时钟自动停止（`isDisplayClockRunning() == false`）→ 空闲窗口泵期间无新增时钟帧 tick；关闭窗口后注册表中该窗口条目移除。
3. **门禁与文档同步**
   - 验收：`CGO_ENABLED=0` build/vet/全量 `go test ./...`、`-race`（含 `ui`/`internal/macos`/`app`）、交叉编译（darwin/arm64、linux、windows）与交叉 `go vet ./app` 全过；`npm run doc:check` 退出码 0，G8=1768、反向覆盖 1768、`api.mdx` 与 `AGENTS.md`/`README.md`/`stability.md` 中把「当前 main G8」与 `v1.5.0` tag G8 明确区分，`performance.md` P3 小节更新为已落地（含实测屏幕刷新率与节奏数据，未实测 ProMotion 120Hz 则如实注明）。

## 非目标

- 不改 P4 Metal 渲染器（本轮不做）。
- 不改虚拟时钟 `Tester.Advance`/`queueClockFrame` 机制（测试确定性要求）。
- 不接管非动画场景（如滚动条闲置隐藏 `overlay.go` 的定时器不属于逐帧动画，不改为显示时钟）。
- 不把非 darwin 平台切到外部时钟（`app` 非 darwin 仍为桩；`ui` 接口本身跨平台可用）。
- 不做 Metal 渲染层支持；CVDisplayLink 输出仅驱动 UI 逻辑与 AppKit 重绘。

## Domain Spec 同步说明

- 不涉及组件扩展分层不变量；公开 `ui` 新增 2 个纯增量方法属 minor 允许范围，更新 G8 基线、`api.mdx` 生成区与相关指南，`performance.md` 作为性能架构长期落点。

## 验证

- `ui` 纯 Go 假时间测试（无 sleep 依赖）；`internal/macos` 回调合并并发测试 + 主线程子进程真实 CVDisplayLink 与窗口动画闭环测试；`app` 原生窗口挂载接线测试。
- 仓库根 `CGO_ENABLED=0` build/vet/test 全量、`-race`、跨平台交叉编译；`cd website && npm run doc:check`。

## 完成记录（2026-12-30）

- 范围 1–3 全部落地：`ui/frame_clock.go`（`SetExternalFrameClockHandler`/`TickExternalFrame`）接入 `ensureTransitionPump`/`ensureSmoothPump` 与 `Engine.Close`；`internal/macos/display_link.go` 实现 CVDisplayLink 与窗口 `EnableDisplayClock`、屏幕绑定与跨屏重建、显隐/最小化/关闭联动，`app_darwin.go` `NewWindow` 自动接线。
- G8 快照比对实测：**1766 → 1768**，新增恰 `github.com/amuluze/kite/ui|method|*Engine.SetExternalFrameClockHandler` 与 `*Engine.TickExternalFrame`，removed=0、changed=0；`api.mdx` 已重生成；`AGENTS.md`/`stability.md` 已区分 `v1.5.0` tag G8 1766 与当前 `main` G8 1768。
- 全量验证（最后一次代码编辑后）：gofmt 无输出；`CGO_ENABLED=0` build/vet/全量 `go test ./... -count=1`、18 个包 `-race`（`ui/...` 13 包 + `update` + `appui` + `app` + `internal/macos`）、darwin/arm64 与 linux/windows 交叉 `build` 及交叉 `go vet ./app` 全部退出码 0；本机内置屏实测 120.00Hz（8.3333ms），timer vs 显示时钟引擎步进 p50 为 17.070ms → 8.432ms；3 处变异全部被测试抓出并恢复源码。四态中 `未执行` 项（外接 60Hz 屏实测、双异刷新率物理屏拖动）已在 `performance.md` 如实标注。
