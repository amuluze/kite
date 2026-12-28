# 程序化高频交互负载 2 小时实机 soak

> 状态: done
> task-id: interactive-soak-2h
> 基线: `main` `493d067eb5f7f4f2c503ff1e422dd84a1a60913d`（G8 = 922 == 公开导出 922、0 Experimental；本批不碰公开 API、不改 G8、不打 tag）

## 目标与最终结论

交付 `soakprobe -mode interactive`（生产 `NSApp.run` 循环驱动的高频混合交互负载 soak）并跑 2 小时实机验证。

最终四态结论：

- **工具实现与冒烟测试：`通过`**（子进程 8 秒交互冒烟正常输出 `SOAK_REPORT_JSON` 并以退出码 0 结束，无残留进程；本地 Go 全套门禁与 `npm run doc:check` 通过）。`idle` 默认模式原有判据保持不变。
- **程序化高频交互 2h 实跑：`失败`**（2026-12-28 14:23 CST 起跑，在第 `1919.6s`（约 32 分钟）子进程 `SIGSEGV` 退出码 2，未跑满 2h，父进程判 `soak failed`，未产出 `ok=true`）。
- **根因：未定位、未修复**（保留为已知未解决内存损坏缺陷，按决定不再在本任务继续追根因；清理全部临时二分参数 `-skip`/`-only`/`-offscreen` 与诊断代码后提交干净工具）。
- **真人在键盘前的人机高频交互 2h 矩阵：`未执行`**；**真人 VoiceOver 听读：`未执行`**；**Apple 正式公证/正式签名更新：`不可验证`/`未执行`**（与凭据/人工条件绑定，绝不拿程序化结果冒充）。

## 最终交付的交互负载与判据（代码内保留）

- 单一 `NSWindow`（960×680）+ 单个 one-time `ui.Engine`，四页 Tabs 混合 18 类动作（Table/Tree 键盘导航与 Typeahead、TextInput/TextArea/IME 预编辑与上屏、Combobox/Select/Slider/Checkbox、Show/Each 增减、Scroll 平滑滚动打断与滚轮、Dialog 开关/Escape/外部点击、Cmd+A/Cmd+C 等）；每拍动作后执行 `eng.Scene` + `macos.PaintScene` 到复用 `CGBitmapContext`（`data=NULL` 由 CoreGraphics 自管像素缓冲），并泵送窗口原生 `OnPaint`/`Invalidate`。
- 驱动：生产 `app.Run()`（`NSApp run`），动作、采样与 `Diagnostics` 读取全部通过 `Engine.Post` 投递到主线程执行；ticker goroutine 只投递并带 `pendingTicks < 4` 背压；timeline goroutine 只在 `time.Sleep` 与 `runOnMain` channel 等待，不跨线程访问 `ui` 状态。
- 卫生保护：`refs` 在切 Tab/恢复基线前清空，避免测试工具持有已分离分支的 `*Node`；`lockMainThread` 确保初始主线程；`runLoopSlice` 的 purego 函数表 `sync.Once` 缓存；子进程每 5s 检查 `os.Getppid() == 1` 则 `os.Exit(2)`（孤儿自退出看门狗）；父进程 `caffeinate -dimsu` 与总预算超时回收。
- 判据（预先声明）：时长与样本数容差 `2*sample`；首末各 10%（至少各 1 个）测量样本 footprint 中位增长 ≤ 64 MB；工作 CPU 中位 ≤ 10500 ms（按采样窗线性缩放）；达成动作率 ≥ 0.85×目标；窗口 `StepP95Ms` 最大 ≤ 50 ms 且末 10% 中位 ≤ `max(15 ms, 1.5×首 10% 中位)`；冷却后 `ActiveTransitions == 0`、随后 3s 原生 `OnPaint` ≤ 2（pilot 校准允许单次 AppKit 合并补绘，阈值篡改自检已确认能判失败退出非零）、`Diagnostics` 四项与基线完全相等、最终 ping 绘制成功。`idle` 判据（footprint ≤32MB、CPU ≤150ms/30s、paints 中位 0、过渡 0 等）完全未变。

## 实跑与排查证据摘要

1. **正式 2h 尝试（`2026-12-28 14:23` 起跑，生产 `app.Run()` 驱动）**：前 6 个 5 分钟心跳最新样本 `t=210/510/810/1110/1410/1710s`：footprint `139.0 / 96.7 / 117.6 / 102.2 / 101.3 / 102.6 MB`、CPU `5976.6–6457.2 ms/30s`、步延迟 p95 `15.05–16.89 ms`；在 `wall=1919.6s` 子进程退出码 2 失败，栈顶 `lruCache.getOrAdd`（`lru.go:79` `delete` 哈希 `lineKey`）`aeshashbody` 读到被改写的字符串指针（`addr=0x154888fd`），无最终报告。
2. **纠正阶段判断**：早期自定义切片泵反复崩后，生产 `app.Run()` 曾 6 实例×15 分钟全存活（每实例约 22,495 次动作与离屏绘制），一度推断问题限于切片泵；后续正式 2h 与多组短窗复现证明生产 `NSApp.run` 也会崩，只是平均触发时间更长。
3. **排查中排除与定位的相关性事实**（详见 `website/src/content/docs/docs/stability.md`「程序化高频交互 soak 实测记录」）：
   - `GOGC=off`（关 GC）：12 并发实例 4 分钟全部存活 0 崩溃（RSS/footprint 正常增长到约 1.65GB/实例后超时回收）。开启 GC（含 `gcstoptheworld=1`）都会崩。
   - 与 Go 具体补丁版无关：Go `1.25.12`、`1.25.14`、`1.27.5` 均可复现（1.27 报 `reportZombies` `found pointer to free object`，`elemsize=80`）；`purego` 升级到 `v0.11.3` 仍可复现。
   - 不依赖原生窗口/C 回调：纯 Go `ui` + CoreText + `PaintScene` 离屏循环（无窗口、`NSApp.run`、`C→Go` 回调）5 分钟 6 实例中 1 实例在 276s 同样 `SIGSEGV` 于 GC `getGCMask`/`typePointersOfUnchecked`。
   - `asyncpreemptoff=1` / `gcshrinkstackoff=1` 仅部分降低频率；`.ui` 包无 `unsafe` 代码。根因未锁定到可提交修复的单点指令，如实留作已知未解决缺陷。

## 收口记录

- 文档同步：`stability.md` 矩阵行与专项小节、`README.md` 当前边界段与目录树、`AGENTS.md` `internal/tools/` 说明已同步真实结论。
- 本 Plan 改 `done` 后移入 `.plans/archive/`。`G8` 保持 `922`，`api-freeze.json` 未修改，公开导出 `922`，`0 Experimental`。不打 tag、不发 Release。
