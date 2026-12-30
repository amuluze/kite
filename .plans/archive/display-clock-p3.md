# P3 显示时钟对齐动画优化 Plan

> 状态: done
> task-id: display-clock-p3
> 日期: 2026-12-30

## 目标与接口契约

用 vsync 对齐的原生 `CVDisplayLink` 取代窗口活跃过渡与平滑滚动各自的 16ms `time.AfterFunc` 自续期 timer：动画活跃时由系统显示时钟驱动一次一帧推进，动画归零或窗口隐藏/最小化/关闭时立即停止显示时钟，保持空闲 0 唤醒。`Tester` 虚拟时钟路径（`e.clock != nil` 走 `queueClockFrame`）完全不变。

纯增量公开 API（仅 `ui`，G8 1766 → 1768，0 删除 0 签名变更）：

```go
func (e *Engine) SetExternalFrameClockHandler(fn func(active bool))
func (e *Engine) TickExternalFrame() (active bool)
```

- `SetExternalFrameClockHandler(fn)`：`fn != nil` 开启外部时钟模式并停止既有过渡/平滑滚动 `AfterFunc` timer；`fn == nil` 关闭外部时钟，若有未完成动画则恢复内部 `AfterFunc` 泵。`e == nil`、`e.closed` 或 `e.clock != nil`（虚拟时钟）时忽略开启（`nil` 清理仍安全幂等）。
- `TickExternalFrame()`：仅在主线程调用；外部时钟启用时推进一次过渡与平滑滚动（复用内部 step 逻辑），按需通知最终状态变化，若仍在运动或有最终脏帧则触发重绘并返回 `true`；若已归零通知 `handler(false)` 后返回 `false`（调用方随之停表）。
- `ui` 私有状态：`externalFrameClock bool`、`frameClockHandler func(bool)`、`frameClockDemand bool`；`frameClockActive()` 用 `countActiveTransitionChannels() > 0 || activeSmoothScrollCount() > 0`；`syncFrameClockDemand()` 仅在翻转时调 handler（变为 active 时同时触发一次重绘起点）。

## 实施顺序（单写入者主 Agent，无并行写冲突）

### 步骤 1：`ui` 外部帧时钟泵集成（RED → GREEN）

- 新建 `ui/frame_clock.go` 与 `ui/frame_clock_test.go`：
  - 测试用真实时钟 `NewEngine`（`e.clock == nil`）并注入私有 `nowFn` 假时间（零 sleep）：触发 `.Transition(100ms, TransitionBackground)` 与 Scroll 容器 `ScrollToSmooth`，断言 handler `true`、timer 字段为 nil、不调用 `TickExternalFrame` 时推进 0（即使假时间推进）、调用后按曲线推进、越过时长后返回 false 且 handler `false`、需求未变期间 handler 调用计数不增长。
  - 测试 disable 恢复 `AfterFunc` 泵、虚拟时钟引擎忽略开启、`Close()` 清理 handler。
- 实现 `ui/frame_clock.go` 并修改：
  - `ui/engine.go` `Engine` struct 增加 3 个私有字段；
  - `ui/transitions.go` `ensureTransitionPump` 在 `e.clock != nil` 分支后加 `if e.externalFrameClock { e.syncFrameClockDemand(); return }`；`tickTransitions` 末尾调 `e.syncFrameClockDemand()`；
  - `ui/scroll_motion.go` `ensureSmoothPump` 加同样外部时钟分支，`stepSmoothScrolls` 末尾加 `e.syncFrameClockDemand()`；
  - `ui/post.go` `Close()` 调 `e.closeExternalFrameClock()`（置 nil handler、清标志、停两个 timer，不回调已关闭引擎上的外部代码）。
- 检查：`CGO_ENABLED=0 go test ./ui -run 'ExternalFrameClock|Transition|Smooth' -count=1`。

### 步骤 2：原生 `CVDisplayLink` 封装与注册表并发安全（RED → GREEN）

- 新建 `internal/macos/display_link.go`（`darwin && !ios`）：
  - 懒加载 `libQuartzCore` 或系统 `CoreVideo.framework` 符号：`CVDisplayLinkCreateWithActiveCGDisplays`（`RegisterLibFunc` typed out ptr）、`CVDisplayLinkSetOutputCallback`/`CVDisplayLinkStart`/`CVDisplayLinkStop`/`CVDisplayLinkRelease`（纯整数指针地址经 `SyscallN` 调用）。
  - 进程级一次 `purego.NewCallback` 创建共享 C 回调（6 个 `uintptr` 参数 + `uintptr` 返回 0），不在窗口/启停路径调用 `NewCallback`。
  - 包级 `sync.Map` 或互斥锁保护 `map[uintptr]*cvDisplayLinkBox`（token 用 `atomic.Uint64` 单调递增非 0 整数，绝不把 Go 指针交给 C 长期持有）。
  - `cvDisplayLinkBox` 含 `token`、`ref`、`closed atomic.Bool`、`pending atomic.Bool`、无锁保护的 main-only `running bool`、`postFn func() bool`；C 回调核心 `runCVDisplayLinkCallback(token)` 先查表释放锁，检查 closed，CAS `pending` 后调 `postFn()`（投递失败立即清 pending）。`start`/`stop` 幂等，`close` 先 `closed.Store(true)`、`stop`、移出注册表，最后 `CVDisplayLinkRelease` 并清零 `ref`。
- 测试 `TestCVDisplayLinkBoxCoalescingAndClose`（直接并发调用 `runCVDisplayLinkCallback`）：50 个 goroutine 并发回调未 drain 前投递次数恰为 1；模拟 drain 后再次回调可投递；`close()` 后并发再调 100 次投递不再增加，`ref == 0` 且注册表 miss；`-race` 通过。
- 原生冒烟 `TestCVDisplayLinkRealTickAndStop`（主线程子进程 `runMainThreadUnitChild` 模式）：创建 box（`postFn` 仅原子计数，不依赖引擎），`start` 后泵 `NSRunLoop` 0.35s，统计 `rawTicks` ≥ 3 并记录相邻 tick 间隔中位数与换算 Hz（同时读取 `CVDisplayLinkGetActualOutputVideoRefreshPeriod` 记录系统报告刷新周期）；`stop` 后 pump 0.2s 断言 `rawTicks` 不再增加；`close` 后注册表长度回到基线。
- 检查：`CGO_ENABLED=0 go test ./internal/macos -run 'CVDisplayLink' -count=1` 与 `-race`。

### 步骤 3：窗口挂载、可见性联动与壳层接线（RED → GREEN）

- 在 `internal/macos.Window` 增加私有字段 `frameClock *cvDisplayLinkBox`、`frameClockWanted bool`、`displayClockEng *ui.Engine`；新增内部导出方法 `EnableDisplayClock(eng *ui.Engine)`、`IsDisplayClockRunning() bool` 与私有 `setFrameClockDemand`/`syncDisplayClockRun`/`closeDisplayClock`。
  - `EnableDisplayClock` 在主线程创建 box（`postFn` 固定闭包：CAS 成功后调用 `eng.Post` 投递主线程任务，任务开头清 `box.pending`、检查 `!box.closed` 后调用 `eng.TickExternalFrame()`，返回 `eng.Post` 是否成功），并调用 `eng.SetExternalFrameClockHandler` 指向 `w.setFrameClockDemand`。
  - `syncDisplayClockRun` 计算 `wanted && isVisible && !isMiniaturized && !closed` 幂等调用 `box.start/stop`。
  - 在 `app.go` `registerNativeClasses` 的 `NSWindowDelegate` 增加 `windowDidMiniaturize:` 与 `windowDidDeminiaturize:` 方法调用 `w.syncDisplayClockRun()`；`Window.show()` 末尾调用 `w.syncDisplayClockRun()`；`Window.forget()` 调 `w.closeDisplayClock()`。
- 在 `app/app_darwin.go` `NewWindow` 创建 `native` 后调用 `native.EnableDisplayClock(eng)`。
- 测试 `TestWindowDisplayClockLifecycle`（主线程子进程）：真实 `NSWindow` + `ui.Engine` 挂 `EnableDisplayClock` 触发 150ms 过渡与 `ScrollToSmooth` → 显示时钟活跃运行、`AfterFunc` timer 为 nil → 0.5s 后动画归零自动停表；隐藏/最小化暂停、关闭 `forget` 释放注册表条目。另加 `app` 测试验证 `NewWindow` 已自动接线 `EnableDisplayClock`。检查：`go test ./internal/macos ./app -count=1` 及 `-race`。

### 步骤 4：G8/文档更新、全量门禁与归档

- 备份 `api-freeze.json` 后运行 `--update-api-freeze` 与 `generate-api-reference.mjs`，脚本比对证明**恰 +2 项**（`Engine.SetExternalFrameClockHandler`、`Engine.TickExternalFrame`）、1766 项 0 删改。区分「当前 `main` G8=1768」与「`v1.5.0` tag G8=1766」于 `AGENTS.md`/`stability.md`/`README.md`；`performance.md` P3 改已落地并如实记录本机实测刷新周期（未达 120Hz 不写 120Hz）；`website/README.md` 写验证记录。跑全量 Go 门禁、交叉与 `npm run doc:check`（退出码 0），Task Spec 与 Plan 标 `done` `mv` 归档并复跑 `check:docs`。

## 证据映射

| 验收（Task Spec 编号） | 证据类型 | 命令/路径 | 通过判据 |
| --- | --- | --- | --- |
| 1 `ui` 外部时钟泵接口与需求去重 | unit（纯 Go 假时钟） | `CGO_ENABLED=0 go test ./ui -count=1` | handler 启停精确一次、timer 不创建、Tick 推进曲线与终值、disable 恢复内部泵、虚拟时钟与 Close 安全 |
| 2 `CVDisplayLink` 线程契约/合并/启停与窗口生命周期 | unit + native main-thread live + race | `CGO_ENABLED=0 go test -race ./internal/macos -run 'CVDisplayLink\|DisplayClock' -count=1` | 突发回调合并为 1 投递；并发关闭后 0 投递；真实 C link 启停 tick 停止、本机报告刷新周期与实测间隔记录；窗口动画归零自动停表 |
| 3 全量门禁与 G8 纯增量 | static + full test + perf | 根 `CGO_ENABLED=0` build/vet/test、三平台交叉、`go vet ./app`（linux/windows）；`website/` 快照比对 + `npm run doc:check` | 全部退出码 0；G8 1768 = 导出 1768（恰 +2，0 删改）；文档链接/锚点 0 缺失 |

## 风险与回滚 / 幂等语义

1. **C 回调线程与主线程死锁/数据竞争**：回调持锁只查/删 map 项，释放锁后才检查原子量并调非阻塞 `eng.Post`（`Post` 只加锁入队并异步唤醒主线程，绝不同步等待主线程）；`CVDisplayLinkStop` 在锁外调用。全部并发测试在 `-race` 下执行。
2. **use-after-free / C 悬挂 context**：传给 C 的 context 仅为单调整数 token（非 Go 指针）；`close` 先置 `closed` 原子标志并移出注册表再 `Stop`/`Release`；已取到 `box` 指针的在飞回调靠 Go GC 保活 `box` 但看到 `closed` 立即返回，`eng.Post` 在引擎关闭后返回 false 兜底。
3. **handler 重入或重复回调导致重复 Start/Stop**：`ui` 侧 `frameClockDemand` 只在布尔值翻转时回调；原生 `box.start/stop` 以 `running` 布尔幂等，不重复调系统 API。
4. **禁用或关闭后动画卡死**：`SetExternalFrameClockHandler(nil)` 若 `frameClockActive()` 为真立即恢复 `ensureTransitionPump`/`ensureSmoothPump` 内部 timer；`Close()` 先清 handler 再停 timer 清空动画状态。
5. **回滚**：公开 API 为纯增量，删除 `app_darwin.go` 中 `EnableDisplayClock` 单行调用即回退原生窗口到原 16ms timer 行为，`ui` 新方法无副作用。
