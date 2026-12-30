---
title: 性能基线与生命周期指标
description: Kite CPU 绘制路径的测量方法、可复现命令、带日期的基线数据与数据驱动优化结论。
---

Kite 只有一条 CoreGraphics + CoreText 的 CPU 绘制路径（无 Metal/GPU 主路径，最终合成由 WindowServer 完成）。讨论性能时需要区分三段成本：

1. **引擎构建显示列表**：`Engine.Scene` 在脏状态下遍历树生成 `ui.Op` 列表（纯 Go）；
2. **后端重放**：`macos.PaintScene` 把 `Scene` 的矩形/路径/文字/图像等 Op 通过 CoreGraphics/CoreText 画进 CGContext；
3. **系统合成与上屏**：AppKit `drawRect:` 与 WindowServer 合成（不在进程内 benchmark 里）。

本页给出可复现命令与一次带日期的实测快照。**基准数字不是通用 SLA**；下面的应用/窗口实测只在指定机器、主题与 `CGO_ENABLED=0` 条件下成立。相关源码：[引擎与列表基准（ui/bench_test.go）](https://github.com/amuluze/kite/blob/main/ui/bench_test.go)、[分层 Scene 基准（ui/scene_tree_bench_test.go）](https://github.com/amuluze/kite/blob/main/ui/scene_tree_bench_test.go)、[原生绘制基准（internal/macos/paint_tree_bench_test.go）](https://github.com/amuluze/kite/blob/main/internal/macos/paint_tree_bench_test.go)、[窗口生命周期指标工具（internal/tools/perfprobe/main_darwin.go）](https://github.com/amuluze/kite/blob/main/internal/tools/perfprobe/main_darwin.go)。

## 复现测量命令

所有 Go benchmark 必须在**没有其他编译/测试并发运行**的机器上执行；正式对比时关闭占用 CPU 的后台任务。`-benchtime` 与 `-count` 可按需调整（基线快照用的是 `-benchtime=300ms -count=5` 与 `-benchtime=400ms -count=5`）：

```bash
# 工作目录：仓库根目录
CGO_ENABLED=0 go test ./ui -run '^$' \
  -bench 'Benchmark(SceneCleanTreeScale|ScenePaintOnlyTreeScale|SceneClean$|ScenePaintOnlyChange|SceneLayoutChange|Layout$|List20kFirstScreen|List20kSingleRowTextChange)' \
  -benchmem -benchtime=300ms -count=5

CGO_ENABLED=0 go test ./internal/macos -run '^$' \
  -bench 'Benchmark(PaintSceneTreeScale|SceneAndPaintTreeScale|CoreTextLayoutAndPaint|PaintSceneRich)' \
  -benchmem -benchtime=400ms -count=5

# CTLine 行缓存工作集测试（200/500/1200 个全唯一文本串，检验容量与淘汰策略）
CGO_ENABLED=0 go test ./internal/macos -run '^$' \
  -bench 'BenchmarkLineCacheDistinctWorkingSet' -benchmem -benchtime=300ms -count=5
```

启动到首帧、空闲 CPU/绘制/唤醒与过渡帧间隔由独立的 `perfprobe` 工具测量（位于 `internal/tools/perfprobe`，先编译一次再运行，避免子进程重复编译）：

```bash
# 工作目录：仓库根目录（macOS）
# 会连续启动 8 个子进程做隔离冷启动测量；过渡阶段每个子进程短暂显示一个 360x240 小窗口约 0.5 秒
CGO_ENABLED=0 go build -o /tmp/kite-perfprobe ./internal/tools/perfprobe
/tmp/kite-perfprobe -runs 8
```

二进制体积基准（输出原始 `go build` 与 `kite build -universal` 打包后两种尺寸）：

```bash
# 工作目录：仓库根目录；临时目录用完后删除
d=$(mktemp -d)
CGO_ENABLED=0 go build -o "$d/counter-arm64" ./examples/counter
CGO_ENABLED=0 GOARCH=amd64 go build -o "$d/counter-amd64" ./examples/counter
lipo -create "$d/counter-arm64" "$d/counter-amd64" -output "$d/counter-universal"
stat -f '%N %z' "$d/counter-arm64" "$d/counter-amd64" "$d/counter-universal"
rm -rf "$d"
```

生命周期一致性（空闲零绘制零唤醒、洪泛合帧、隐藏不绘制恢复后补帧）由 CI 测试自动断言，命令见 [无窗口测试指南](/docs/testing/) 中的生命周期一致性说明。

## 2026-12-25 基线快照（历史数据）

> **历史快照，非当前固定承诺**：环境为 Apple M1 Pro（arm64）、macOS 27.2.1、Go 1.25.12、`CGO_ENABLED=0`；中位数取各次 `-count=5` 的 median（窗口生命周期指标取 8 个独立子进程的中位数）。所有微基准在同一安静顺序下串行执行（未并行跑编译任务）。分层树测试节点由多层 `Column`/`Row` 组合而成，规模标称值为约数。

### 引擎 Scene 与虚拟列表（微基准，不含 CoreGraphics 绘制）

| Benchmark | 中位数 ns/op | min–max ns/op | B/op（中位） | allocs/op |
| --- | --- | --- | --- | --- |
| `BenchmarkSceneClean`（基线小视图无变更调用 `Scene`） | 93.7 | 92.5–95.1 | 0 | 0 |
| `SceneCleanTreeScale` nodes=100 | 94.5 | 92.5–95.5 | 0 | 0 |
| `SceneCleanTreeScale` nodes=500 | 94.4 | 94.0–103.4 | 0 | 0 |
| `SceneCleanTreeScale` nodes=2000 | 94.8 | 92.4–95.9 | 0 | 0 |
| `BenchmarkScenePaintOnlyChange`（基线小视图改前景色） | 2,983 | 2,947–3,011 | 192 | 1 |
| `BenchmarkSceneLayoutChange`（基线小视图改文本） | 4,700 | 4,661–4,702 | 225 | 3 |
| `ScenePaintOnlyTreeScale` nodes=100 | 8,645 | 8,535–9,809 | 193 | 1 |
| `ScenePaintOnlyTreeScale` nodes=500 | 42,148 | 41,886–43,870 | 214 | 1 |
| `ScenePaintOnlyTreeScale` nodes=2000 | 171,206 | 168,092–172,647 | 640 | 1 |
| `BenchmarkLayout`（既有全量布局基准） | 84,638 | 83,897–85,083 | 0 | 0 |
| `List20k` 首屏挂载（`List20kFirstScreen`） | 601,997 | 589,132–613,210 | 244,429 | 1,475 |
| `List20k` 单行文本变更（`List20kSingleRowTextChange`） | 9,893 | 9,746–10,009 | 384 | 2 |

干净状态调用 `Scene()` 在 100 到 2000 节点下都是约 94 ns、0 分配（命中缓存，O(1)）。脏状态下的 paint-only `Scene` 重建随可见节点数线性增长，约每千节点 80–85 µs，且只产生 1 次堆分配（约 200–640 B）。

### CoreGraphics/CoreText 重放与端到端帧构建（离屏 640×480 CGBitmapContext）

| 规模 | 仅 `PaintScene` 重放 median | `Scene` 变更重建 + `PaintScene` 组合 median | 组合 B/op / allocs/op | `Scene` 重建本身约占组合比例 |
| --- | --- | --- | --- | --- |
| 100 节点级树 | 256,410 ns（~0.26 ms） | 268,602 ns（~0.27 ms） | 35,431 B / 1,443 | ~3.2%（8.6 µs / 268.6 µs） |
| 500 节点级树 | 1,190,406 ns（~1.19 ms） | 1,248,639 ns（~1.25 ms） | 175,168 B / 7,143 | ~3.4%（42.1 µs / 1,248.6 µs） |
| 2000 节点级树 | 10,521,513 ns（~10.52 ms） | 10,850,023 ns（~10.85 ms） | 1,379,970 B / 46,162 | ~1.6%（171 µs / 10,850 µs） |

其它既有原生基准：`BenchmarkCoreTextLayoutAndPaint` median 133,866 ns（~134 µs，19,628 B、797 allocs/op）；`BenchmarkPaintSceneRich` median 11,452,743 ns（~11.45 ms，534,448 B、23,327 allocs/op，含大量阴影/渐变/富图元图元重放）。

注：这里的 `PaintScene` 画进的是离屏 CGBitmapContext（位图缓冲回写成本计入），与画进 `NSView` `drawRect:` 的真实窗口 backing store 不完全相同，因此只用于同口径对比，不直接等同于可见窗口帧耗时。

### 二进制体积（`examples/counter`）

| 产物 | 字节数 | 约合 MiB |
| --- | --- | --- |
| `CGO_ENABLED=0 go build` arm64 单架构可执行文件（默认 ldflags） | 5,330,322 | 5.08 MiB |
| `CGO_ENABLED=0 go build -ldflags='-s -w'` arm64 单架构 | 3,663,538 | 3.49 MiB |
| `GOARCH=amd64` x86_64 单架构（默认 ldflags） | 5,568,960 | 5.31 MiB |
| `lipo` 合并 universal2（默认 ldflags） | 10,917,266 | 10.41 MiB |
| `kite build -universal -sign -` 产出的 `.app` 内可执行文件（ad-hoc 签名） | 10,935,568 | 10.43 MiB（x86_64 + arm64） |

### 启动、空闲与过渡帧间隔（8 个独立子进程实测）

| 指标 | 中位数 | min–max | 测量口径说明 |
| --- | --- | --- | --- |
| 子进程总 wall time（含所有人为泵送等待） | 2,104 ms | 2,052–2,180 ms | 含约 1.58s 固定 runloop 等待窗口，**不是启动时间** |
| `main` 入口到首次 `OnPaint` | 201.9 ms | 184.0–242.4 ms | 含 purego/AppKit 初始化、建窗、布局、首次 CoreText/Scene 构建与 `drawRect`；窗口首帧先在屏幕外坐标（-2600, 120）绘制 |
| 调用 `NewWindow` 前到首次 `OnPaint` | 70.5 ms | 59.7–95.1 ms | 纯建窗到首帧上屏阶段（不含 `NewApp` 与符号加载预热） |
| 空闲窗口 1s 内进程 CPU 时间增量 | 1.49 ms/s | 0.94–2.99 ms | `getrusage(RUSAGE_SELF)` user+sys 差值；8 次测量合计 **0 次 `OnPaint`、0 次 `OnWake`** |
| 过渡动画相邻绘制间隔 p50（每轮中位数的中位） | 17.05 ms | 16.81–17.43 ms | 280 ms `TransitionBackground` 过渡期间统计 |
| 过渡动画相邻绘制间隔 p95 | 18.74 ms | 17.11–20.49 ms | 同上 |
| 过渡动画最大相邻间隔（各轮最大值的典型值） | 20.36 ms | 17.49–22.23 ms | 同上 |

注：首帧先在屏幕外坐标绘制可用 `isVisible` 窗口完成首次 backing store 绘制；WindowServer 对持续位于所有屏幕外的窗口会抑制后续显示驱动绘制，所以过渡帧率测量阶段工具会短暂把测试窗口放到屏幕内 `(20,20)` 测 0.5s 后隐藏。过渡节奏在本机 120Hz ProMotion 屏幕上实测中位间隔约 17 ms，即约 60 Hz 节奏（由 16 ms `time.AfterFunc` 定时器加窗口合帧驱动），而不是 120 Hz vsync 锁相。

## 2026-12-25 CTLine 行缓存 LRU 修复实测（历史快照）

同一天后续 profiling 发现：CoreText 行缓存原先上限只有 **256** 条，且容量满时直接 `clear(lineCache)` **整表清空**（见旧 `internal/macos/text.go`）。500 行 Diff、密集表格或 2000 节点分层测试（其中 `nodes=2000` 恰好含 500 个不同的 `item-<r>` 字符串）一旦单屏不同字符串超过 256 条，每帧都会把马上还要用的行反复全部释放并重建 `NSString`/`NSMutableDictionary`/`NSAttributedString`/`CTLine`，缓存有效命中率趋近于 0。

行为回归证据：`TestLineFor500DistinctStringsStaysWarm` 在旧实现上两轮查询 500 个不同文本串，`500/500` 的 CTLine 指针在第二轮全部重建（`0%` 有效命中）；改为基于 `container/list` 的有界 LRU（`internal/macos/lru.go`，命中移到 MRU、满时仅淘汰最久未用单项并在锁外 `cfRelease`，容量上调到 `2048`）后全部指针保持不变（0 重建），相关并发测试在 `-race` 下通过。源码见 [lru.go](https://github.com/amuluze/kite/blob/main/internal/macos/lru.go) 与 [line_cache_bench_test.go](https://github.com/amuluze/kite/blob/main/internal/macos/line_cache_bench_test.go)。

测量条件与上方快照一致：2026-12-25 · Apple M1 Pro（arm64）· macOS 27.2.1 · Go 1.25.12 · `CGO_ENABLED=0`，同机安静环境下修复前后严格串行 `-count=5` 取中位数：

| Benchmark（子项） | 修复前 median（min–max） | 修复后 median（min–max） | 加速/变化 | B/op（前 → 后） | allocs/op（前 → 后） |
| --- | --- | --- | --- | --- | --- |
| `LineCacheDistinctWorkingSet` distinct=200 | 5,761 ns（5,554–6,243） | 7,448 ns（6,830–7,462） | 两边均 100% 命中 0 分配；每次 LRU 链表移动约 +8.4 ns/串的常数代价（200 串合计 +1.69 µs） | 0 → 0 | 0 → 0 |
| `LineCacheDistinctWorkingSet` distinct=500 | 9,081,627 ns（9,039,525–9,201,507） | 19,846 ns（19,282–19,990） | **约 458× 提速**（9.08 ms → 19.8 µs） | 656,240 → 0 | 17,497 → **0** |
| `LineCacheDistinctWorkingSet` distinct=1200 | 21,950,906 ns（21,815,381–22,042,581） | 47,032 ns（45,603–49,433） | **约 467× 提速**（21.95 ms → 47.0 µs） | 1,575,016 → 0 | 41,991 → **0** |
| `PaintSceneTreeScale` nodes=100 | 247,665 ns（246,008–252,737） | 249,625 ns（247,682–253,322） | 小工作集无实质回退（差 <1%） | 35,213 → 35,212 | 1,442 → 1,442 |
| `PaintSceneTreeScale` nodes=500 | 1,151,719 ns（1,141,279–1,156,899） | 1,177,151 ns（1,161,915–1,191,914） | 基本不变（差 ~2%） | 174,466 → 174,464 | 7,142 → 7,142 |
| `PaintSceneTreeScale` nodes=2000（含 500 个唯一文本） | 10,306,588 ns（10,093,200–10,392,592） | 4,151,330 ns（4,080,289–4,167,729） | **提速约 2.48×（耗时降 59.7%）**，500→2000 恢复近线性增长（4× 节点对应约 3.5× 耗时，不再是 9× 跳变） | 1,357,981 → 696,558 | 46,161 → 28,517 |

边界与后续热点：
- 纯文本行缓存工作集 `distinct=200` 本身的查找开销因维护 `list.List` MRU 顺序从 5.76 µs 微升到 7.45 µs（每串多约 8 ns 指针移动，仍 **0 B/0 allocs**），换来 500–1200 串工作集从每帧上万次重建降到 **0 allocs** 的确定性收益。
- 修复后 `PaintSceneTreeScale` nodes=2000 剩余的 **28,517 allocs / 0.70 MB** 不再来自文本行重建，而来自非文本图元（圆角矩形、阴影、路径等 CoreGraphics/purego 调用）的重放分配；后续若要进一步压低 CPU 重放成本，应先对这部分非文本绘制做采样/pprof，而不是再调文本行缓存。

## 数据驱动的优化决策

本批按上面实测证据选择改动，**不为看起来高级而做无收益的复杂优化**：

- **做了（直接减少无用功）**：
  - 原生跨线程 `Window.Invalidate` 合并（CAS pending 标志，同一时刻最多 1 个排队的 `kiteInvalidate:`，洪泛 400 次实测合并为约 1 次唤醒、2 次绘制）与隐藏/最小化窗口只唤醒不请求绘制、`Show` 补帧；
  - `Textf` 在所有参数都不实现 `fmt.Formatter` 时直接格式化写文本，不再为常量标签分配永不重跑的 Effect；
  - `Tester` 诊断把纯计算写信号、未订阅 Peek 与零依赖静态 Effect 变成可测试的回归防线。
- **明确不做（数据证明收益太小或风险大于收益）**：
  - **不做子树级 Scene 缓存/Op 拼接**：paint-only 全树 `Scene` 重建在 2000 节点下仅 ~171 µs，只占端到端 Scene+Paint 的 **~1.6–3.4%**（干净帧更是 ~95 ns 直接返回）。做跨帧子树 Op 拼接要维护变换/裁剪/图层栈偏移，复杂度远高于能省下的几个百分点。
  - **暂不把 `Transition` 的 16 ms `time.AfterFunc` 换成 `CVDisplayLink`/`CADisplayLink`**：当前过渡 p50 ≈17.05 ms、p95 ≈18.74 ms，对设置面板类短时颜色/透明度反馈已稳定且空闲即停。若未来要做高刷动画/自绘画布，再单独设计 vsync 回调的主线程跳转与空闲零唤醒契约。
- **已验证并落地的文本缓存优化（见上方 LRU 节）**：此前 2000 节点重放约 10.5 ms、46,161 次分配中的文本抖动部分，根因已查明为旧 256 条整表清空缓存（并非所有文本属性缓存都缺失——CTLine 与字体早已有缓存，问题在于上限与整表淘汰策略）。改用 2048 容量 O(1) LRU 后该档降到 ~4.15 ms、28,517 次分配、0 次文本重建分配；剩下的非文本 CoreGraphics 重放分配与全量重绘才是下一个值得用采样 profiler 定位的方向，而不是优化只占 2% 的显示列表遍历。

## 本批未覆盖或不可验证的指标

| 指标 | 四态 | 原因 |
| --- | --- | --- |
| arm64 本机安静条件下启动/空闲/微基准 | `通过` | 本次已按上表实测 |
| CI Intel macOS runner 的同口径基线数值 | `未执行` | CI 负责正确性门禁；托管 runner 负载不稳定，不把 CI 单次耗时写成基线台账 |
| 120 Hz vsync 锁相过渡帧率（`CVDisplayLink` 等） | `未执行` | 本批未引入 vsync 泵，实测记录的是现有 16ms timer 路径 |
| 真实打包 `.app` 双击 Gatekeeper 冷启动到首屏 | `未执行` | 未做带启动计时的用户双击实测；上表为进程内直接调用建窗测量 |
| 2 小时纯空闲 soak 的累计 CPU 与内存曲线（`soakprobe -mode idle`） | `通过`（2026-12-26） | 实跑 `7200.008s`、240 个 30s 窗口，footprint 首尾中位增长 `+0.094 MB`、CPU 中位 `25.9 ms/30s`、空闲绘制与活动过渡全程 `0`（该结果晚于本页早期短时基线批次，完整证据见 [稳定性承诺与迁移](/docs/stability/)） |
| 2 小时程序化高频交互 soak（`soakprobe -mode interactive`） | `通过`（2026-12-29 根因修复后原参数 2h 复跑；2026-12-28 首跑曾 `失败`） | 2026-12-28 首跑在第 `1919.6s` 因 `soakprobe` 采样缓冲区（`proc_pid_rusage` `RUSAGE_INFO_V4` 写入 296 字节到 80 字节 Go 堆对象）越界覆盖相邻堆对象触发 `SIGSEGV`；已补全结构体并加回归测试 `TestSampleProcDoesNotOverflowStruct`。2026-12-29 按原参数复跑 2h `通过`：`SOAK_VERDICT ok=true wall=7299.5s idle_elapsed=7200.0s samples_idle=240 fp_growth_median=2.39MB cpu_median=9003.2ms/w step_p95_max=19.13ms reasons=[]`（退出码 0）。探针运行仍不在 `go test`/CI 路径内（纪律见 `TEST.md` §5.5） |

## 长时 soak 与压测复跑（`soakprobe`）

`internal/tools/soakprobe` 是独立的手工压力测量工具（darwin 原生窗口 + 父进程看门狗，其它平台为桩），**探针运行不由 `go test ./...` 或 CI 执行**（`go test` 仅运行其 `proc_pid_rusage` 采样缓冲区尺寸回归测试 `TestSampleProcDoesNotOverflowStruct`）。运行命令与参数细节见 `TEST.md` §5.5，常用两条：

- 纯空闲：仓库根目录执行 `caffeinate -dimsu go run ./internal/tools/soakprobe -mode idle -duration 2h -warmup 30s -settle 5s -sample 30s -out /tmp/kite-soak-idle`
- 程序化高频交互：仓库根目录执行 `caffeinate -dimsu go run ./internal/tools/soakprobe -mode interactive -duration 2h -warmup 60s -settle 15s -cooldown 20s -sample 30s -rate 25 -seed 20261228 -out /tmp/kite-soak-interactive`
- 含 Metal 与显示时钟/Retained 综合路径的高频交互（仅 `-mode interactive` 支持 `-metal`）：在上一命令加 `-metal`（接入 `EnableDisplayClock` 与 `TryPaintSceneMetal`/`win.PaintScene` Retained 路径并按周期开关 Metal，额外校验 Retained/Metal/vsync 帧计数与空闲窗口显示时钟 0 回调）

`-seed` 默认 `20261228` 可固定交互随机序列用于对照回归；`GOGC=off` 下的存活结果只能作为定位 GC 相关指针损坏的诊断证据，**不能当作修复判据或用户配置建议**。每次重跑请把日期、命令与环境写入验证记录；只有原参数完整跑满且满足判据才可把 `失败` 更新为 `通过`。

## 渲染管线优化：当前已落地（P1/P2/P3 默认生效；P4 Metal 为当前 main opt-in）

### 瓶颈定位依据（2026-12-30 pprof 实测）

改造前全量 `PaintScene`（2000 节点）实测 **4.23 ms/op、696.8 KB/op、28,517 allocs/op**（`CTLine` 已命中的 `CoreTextPaintCached` 仍 125 µs / 796 allocs）。`pprof` `alloc_objects` 95.5% 来自 `PaintScene` 绘制闭包：根因不是 CoreGraphics 几何绘制慢，而是 Kite 的 CoreGraphics 绑定经 `purego.RegisterLibFunc` 走 `reflect.MakeFunc`，每次调用把 `float64` 参数装箱到堆并触发 `runtime.cgocall` 切栈。同时每个圆角矩形/描边每帧 `CGPathCreateWithRoundedRect`+释放、每个阴影每帧 `CGColorCreate`+释放并在 CPU 上重算模糊、每个渐变每帧分配 `EffectiveStops()` 副本并创建/释放 `CGGradient`，且任何单点变化都整窗重放全部 Op。

purego v0.11.1 的整数 `SyscallN` 不支持「整数+浮点混合参数」（参数会被同时写进通用与浮点寄存器导致错位），因此**浮点 CG 函数不能改 `SyscallN`**；优化只能在合法 ABI 前提下减少纯整数 FFI 开销、减少每帧 setter/原生对象调用次数与缩小局部重绘范围。

### 本轮已落地改动（纯 Go、`CGO_ENABLED=0`、公开 G8 零变更）

1. **纯整数 CG FFI 直连（`internal/macos/objc.go`）**：`SaveGState`/`RestoreGState`/`StrokePath`/`FillPath`/`Clip`/`AddPath`/`EndTransparencyLayer`/`PathRelease`/`CFRelease` 改为 `purego.SyscallN` 地址直连。FFI 微基准中 Save/Restore 对由 `RegisterLibFunc` 的 438 ns / 4 allocs 降到 `SyscallN` 的 209 ns / 2 allocs。
2. **绘制状态去重（`internal/macos/paint_state.go`）**：`paintState` 镜像 fill/stroke/lineWidth/charSpacing/textMode/lineCap/lineJoin，值不变时跳过对应 native setter；其内部栈与 CG `SaveGState`/`RestoreGState` 及 transparency layer 的 push/pop 严格同步恢复，保证去重状态与真实 GState 一致。Path/Shadow/Gradient 绘制统一走该入口。
3. **原生句柄有界 LRU（`internal/macos/paint_cache.go`）**：复用 `lruCache`，新增 `CGColorRef`（容量 256）与 `CGGradientRef`（容量 256）缓存，淘汰与 `reset` 通过 `cfRelease` 释放；渐变 key 直接对原始 `Stops` 算 FNV-1a，缓存命中时不调用 `EffectiveStops()`、不分配分量切片。
4. **自适应 Retained 局部损伤重绘（`paint_retain.go`、`scene_span.go`、`paint.go`）**：
   - 公开 `macos.PaintScene` 与 `ui.Scene`/`Op`/`OpKind` 完全不变（P1/P2 阶段 G8 保持 1766；后续 P3 为 `ui.Engine` 纯增量新增 2 个外部帧时钟方法、P4 再增 1 个 opt-in 方法后，`v1.5.1` tag 与 `main` G8 均为 **1769**，`v1.5.0` tag 为 1766）。窗口原生绘制在 `internal/macos.Window.PaintScene` 内接线（`app` 的 `OnPaint` 调用），窗口关闭 `forget()` 幂等释放后备 `CGContext`。
   - 当场景 Op 数达到阈值（**80**，依据实测收益拐点）时启用每窗自持的持久 `CGBitmapContext` 后备位图：逐帧与上一帧 `Ops`（`==` 结构比较）及非 Op 表快照比较求差；仅在叶级 Op 变化且差集损伤面积 ≤ 窗口 55% 时，计算平衡跨度表跳过与损伤不相交的完整块/叶子（pop 永不单独跳过，`PushTransform` 内局部坐标保守不全跳），损伤范围**按物理像素向外取整对齐**后在后备位图上局部 `ClearRect`+重绘，最后以一次 `CGBitmapContextCreateImage` + `CGContextDrawImage` 贴到窗口 context。
   - Op 数 `<80` 的小场景、首帧/resize/scale 变化、`OpPush*`/`OpUnclip` 等非叶子 Op 变化、非 Op 表内容变化或大面积损伤时，自动走全量后备重绘或直接全量 `PaintScene` 直绘（小场景直绘省去整窗 blit 开销），**保证像素与全量重绘严格一致**。

### 优化前后实测（同机 Apple M1 Pro，Go 1.25.12，`CGO_ENABLED=0`，`-benchtime=0.5s`–`1s`）

| 基准 | 优化前（2026-12-30 上午基线） | 优化后（2026-12-30 同机实测） | 变化 |
| --- | --- | --- | --- |
| `PaintSceneTreeScale` nodes=100 | 257.5 µs / 35,218 B / 1,442 allocs | **192.4 µs / 21.6 KB / 847 allocs** | 耗时 −25.3%，allocs −41.3% |
| `PaintSceneTreeScale` nodes=500 | 1.167 ms / 174.5 KB / 7,142 allocs | **0.883 ms / 105.6 KB / 4,147 allocs** | 耗时 −24.4%，allocs −41.9% |
| `PaintSceneTreeScale` nodes=2000 | 4.226 ms / 696.8 KB / 28,517 allocs | **2.98 ms / 420.7 KB / 16,522 allocs** | **耗时 −29.4%，allocs −42.1%** |
| `PaintSceneRich` | 11.48 ms / 534.5 KB / 23,327 allocs | **10.23 ms / 424.3 KB / 18,727 allocs** | 耗时 −10.8%，allocs −19.7%（其中 CPU 阴影模糊仍占大头，由 P4 SDF 阴影根治） |
| `CoreTextPaintCached` | 125.2 µs / 19.4 KB / 796 allocs | **87.3 µs / 7.6 KB / 315 allocs** | **耗时 −30.3%，allocs −60.4%** |
| 单字段文本变化：60 行表单（362 Ops）全量直绘 vs Retained 局部重绘 | 全量 `PaintScene`：2.45 ms / 101.6 KB / 4,106 allocs | `RetainedPainter` 局部重绘：**0.666 ms / 27.0 KB / 488 allocs** | **耗时 −72.8%（约 3.6× 提速），allocs −88.1%** |
| 单字段文本变化：6 行小表单（38 Ops） | 全量直绘 ~0.424 ms | Retained 机制本身 ~0.446 ms（因此生产 `Window` 对 `<80` Ops 自适应选直绘） | 避免小场景因整窗 blit 倒贴开销 |

像素与行为证据：`TestRetainedPainterMatchesFullRedrawAndSkips`（Retina 2x 下 60 步随机文本/CJK/emoji/颜色/`Show` 增删/背景变更，断言与全量重绘**0 像素差异**，并断言单控件变化重放 < 总 Op 一半、重复帧重放 0 Ops）、`TestRetainedPainterScalesAlphaAndTransform`（1.0/1.25/2.0 三种 scale 及透明组/变换等价）、`TestRetainedPainterGroupOpacityDiff`、`TestRetainedPainterOnNativeWindow`（主线程真实 `NSWindow` 验证局部重绘生效与 `Close` 幂等释放），以及既有全部原生像素 golden 和全量 `go test`、`-race` 通过。另做过破坏性变异验证（反转损伤相交条件），测试如期报错。

### P3 已落地：显示时钟对齐动画（`CVDisplayLink`，随 `v1.5.1` 正式版发布）

2026-12-30 已实施。生产 `app` 窗口的 `Transition` 与 `ScrollToSmooth`/`ScrollToXSmooth` 不再各自创建约 16ms 的 `time.AfterFunc` 自续期 timer，改由窗口屏幕 vsync 对齐的原生 `CVDisplayLink`（兼容最低部署目标 macOS 12，无需 macOS 14 才有的 view display link）按系统显示时钟推进，动画归零立即停止，保持空闲 0 唤醒。`v1.5.0` tag 及非 darwin `app` 桩不包含该接线；`NewTester`/`Engine` 虚拟时钟路径完全不变。

**公开纯增量接口（`ui` G8 1766 → 1768，0 删除、0 既有签名变更）**：`ui.Engine` 新增两个方法——`SetExternalFrameClockHandler`（参数为 `func(active bool)` 形式的需求回调，传 `nil` 禁用外部时钟并恢复内部 timer 泵）与 `TickExternalFrame`（在主线程推进一次过渡与平滑滚动并返回是否仍有活跃动画 `active bool`）。`ui` 在虚拟时钟（`e.clock != nil`）下忽略外部时钟模式；需求布尔状态在 `ui` 侧去重，只有活跃/归零翻转时回调一次 handler（并触发重绘）。完整签名与参数约束见 [API 参考](/api/)。

**原生实现与线程契约（`internal/macos/display_link.go`）**：

- **单一进程级 C 回调与整数 token 注册表**：整个进程只在 `sync.Once` 里调用一次 `purego.NewCallback` 创建共享 `CVDisplayLink` 输出回调（规避 `NewCallback` 跳板永不释放、进程上限约 2000 个的泄漏与耗尽风险）；传给 C 的 `context` 是单调递增的非零整数 token，绝不把 Go 指针交给 C 长期持有。回调通过无锁读路径的 `sync.Map` 按 token 查表，查表不持锁执行后续逻辑。
- **非主线程零 `ui` 调用、原子合并投递**：CoreVideo 实时回调线程只做 `rawTicks` 原子计数、原子 `pending` CAS 去重，然后调用预先构建的无额外分配闭包执行 `Engine.Post`（`Post` 只加锁入队并异步唤醒主线程，绝不内联执行或等待主线程）。主线程唤醒后先清 `pending` 再执行 `TickExternalFrame`，动画帧推进、过渡曲线求值与 `Signal` 写入全部只发生在主线程。
- **严格按需启停与屏幕跟随**：handler 收到活跃需求且窗口 `isVisible && !isMiniaturized && !closed` 时幂等 `CVDisplayLinkStart`，需求归零立即 `CVDisplayLinkStop`（未启动时不创建 C `CVDisplayLinkRef`，首次启动才创建）。link 用窗口当前 `NSScreenNumber` 对应 `CGDirectDisplayID` 调 `CVDisplayLinkCreateWithCGDisplay` 创建（无屏信息时回退 `CreateWithActiveCGDisplays`），`windowDidChangeScreen:` 通知触发幂等 `rebindDisplay` 释放旧 handle 并按新屏 `CGDirectDisplayID` 重建。`Hide()`/`Show()`、最小化/反最小化通知同步暂停/恢复显示时钟。`Reduce Motion` 开启时过渡直接跳终值，不产生持续显示时钟旋转。`Window.forget()` 最先执行 `closeDisplayClock`（先置原子 `closed`、移出注册表、再 `CVDisplayLinkStop` 与 `CVDisplayLinkRelease` 并释放回调闭包引用），与 `Engine.Close()` 的 handler 清理双保险，杜绝关闭后晚到回调 use-after-free。

**同机 120Hz ProMotion 实测（Apple M1 Pro，内置屏实测刷新周期 8.3333 ms = 120.00 Hz，macOS 27.2，Go 1.25.12，`CGO_ENABLED=0`）**：

| 指标（同一 220 ms `ScrollToSmooth` 曲线，主线程按 `scrollY` 实际变化采样步进） | 原 16 ms `AfterFunc` timer 模式 | P3 显示时钟模式 |
| --- | --- | --- |
| 引擎插值步间隔 p50 | 17.070 ms | **8.432 ms**（贴合 8.333 ms 显示周期） |
| 引擎插值步间隔 p95 | 19.051 ms | **9.140 ms** |
| 引擎插值步间隔 p99 | 20.064 ms | **9.167 ms** |
| p99 − p50 抖动幅度 | 2.994 ms | **0.735 ms** |
| 0.4 s 窗口内引擎步进次数（实际滚动动画段 220 ms） | 14 次步进（约 63 Hz） | **26 次步进（约 118 Hz，约 1.9× 平滑度）** |
| `CVDisplayLink` 自身输出回调间隔中位数（350 ms 独立测量） | —（timer 不经 display link） | **8.315–8.336 ms**（350 ms 内 42–43 次回调） |

注：AppKit 最终 `drawRect` 合成绘制间隔受系统合并影响（本机实测 timer 窗绘制中位 11.044 ms、显示时钟窗 5.163 ms），上表以**引擎插值推进步间隔**作为显示时钟平滑度的直接指标。

**验收证据与四态边界**：

- `通过`（纯 Go 与 `-race`）：`TestExternalFrameClock*`（假时间下 timer 字段为 nil、handler 需求去重、过渡/平滑滚动推进与终值、禁用外部时钟恢复内部 timer 泵、虚拟时钟忽略、Close 幂等清理）；`TestCVDisplayLinkBoxCoalescingAndClose`（32 goroutine 并发突发仅投递 1 次，drain 后可再次投递，close 后并发 800 次回调 0 投递且注册表无残留，`-race` 通过）。
- `通过`（主线程真实 `NSWindow` 与 CoreVideo 实跑，子进程执行）：`TestCVDisplayLinkNativeCadence`（原生 link 启停、停止后 200 ms 原生回调计数 0 增长、重启恢复、close 后注册表计数回到基线）、`TestCVDisplayLinkWindowLifecycle`（窗口 `displayID=1` 绑定、平滑滚动与过渡到精确目标值并自动停表、`Hide` 暂停/`Show` 恢复、200 ms 空闲 0 显示时钟回调、Reduce Motion 不旋转时钟、动画进行中 `Close()` 释放 link 且注册表无泄漏）、`TestDisplayClockCadenceComparison`（上表对比数据）、`app` 包 `TestRootMainThreadSmoke` 内新增 `APP_DISPLAY_CLOCK_OK` 断言（真实 `app.NewWindow` 自动接线显示时钟）。破坏性变异 3 处（去掉过渡外部时钟分支、去掉需求去重、去掉原生 `pending` CAS）均被对应测试如期抓出失败后恢复。
- `通过`（全量门禁）：`CGO_ENABLED=0` 全量 `go build`/`go vet`/`go test`、CI 范围加 `./app` 与 `./internal/macos` 的 `-race`、darwin/arm64 与 linux/windows 交叉构建及交叉 `go vet ./app`、`npm run doc:check` 全部通过，G8 反向覆盖与冻结基线均为 1768。
- `未执行`：外接 **60Hz 显示器**上的动画间隔实测（本机仅内置 120Hz ProMotion 屏接入）；**两台异刷新率物理显示器之间实际拖动窗口**的多屏切换实测（跨屏代码路径 `rebindDisplay` 已实现，本机仅单屏环境未接入第二台物理屏验证）。

### P4 已落地：纯 purego Metal GPU 渲染后端（opt-in，随 `v1.5.1` 正式版提供）

2026-12-30 已实施。`MetalRenderer`（`internal/macos/metal*.go`）作为 `ui.Scene` 的第二消费者与 CoreGraphics 并存：**默认不启用**，通过纯增量公开方法开启：

- `(*app.Window).SetMetalRenderer(enabled bool) bool`（darwin 调原生窗口 `SetMetalRendererEnabled`，非 darwin 返回 `false`；在窗口主线程调用）。传 `true` 成功返回 `true` 并开启；再次传 `true` 幂等；传 `false` 释放 Metal 资源并回到 CoreGraphics。
- 开启失败（无 Metal device、MSL 编译失败、资源分配失败）返回 `false` 且不改变原 CG 绘制。开启后**单帧回退**：只要某帧场景需要 CG（见下表回退条件），`TryPaintSceneMetal` 返回 `false` 且不提交不 present，窗口隐藏 Metal 子层并立即由原 `drawRect` CoreGraphics 路径绘制该帧，无半帧残留。
- 公开 `Scene`/`Op`/`OpKind` 布局、`macos.PaintScene` 签名完全未动；G8 纯增量 **1768 → 1769**（快照比对新增恰 1 项 `app.Window.SetMetalRenderer`、删除 0、既有签名变更 0，`api.mdx` 已重生成）。

**纯 purego ABI 与内存/FFI 架构**：

- 通过 `purego.Dlopen` 加载 `Metal.framework` 与 `QuartzCore.framework`，`MTLCreateSystemDefaultDevice` 取设备；MSL 源码内嵌 Go 字符串，运行时用 `MTLDevice newLibraryWithSource:options:error:` 编译一次，设备、库、3 条渲染管线（SDF 实色/线、解析 SDF 阴影、纹理通用）与线性/最近邻采样器**全进程单套缓存**（与既有 `CTLine` 缓存同策略，不在关窗时销毁全局库）。纯整数/指针 ObjC 选择子走既有 `send`（`SyscallN`），带结构体参数的方法（`replaceRegion`、blit 拷贝、`setScissorRect`、`setClearColor`、`setVertexBytes`、`setDrawableSize`）一次性 `purego.RegisterFunc` 预绑定，图元级循环内 **0 次反射 FFI**。Metal 库为运行时加载，`otool -L` 链接依赖未增加，二进制仍为 `CGO_ENABLED=0`。
- **共享内存实例直写与 3 槽在飞保护**：28 个 `float32` 标量组成的 `gpuInstance`（112 字节，避免 Go 数组与 MSL `float4` 对齐差异，有 `unsafe.Sizeof == 112` 断言）。预分配 3 个 `MTLResourceStorageModeShared` 实例 `MTLBuffer`（初始容量 8192 实例，超出时先等齐在飞命令再倍增重建 3 槽）。每帧 CPU 组装实例切片后经 `MTLBuffer.contents()` 一次 `copy` 写入当前槽；槽位复用前检查该槽上一帧 `MTLCommandBuffer` 的 `status`（已完成 `4` 则零阻塞，未完成才对该最旧命令 `waitUntilCompleted`），引用在槽间 retain/release 配平，确保 GPU 在读槽不被覆写。
- **真正实例化合批**：无顶点/索引缓冲，用 `vertex_id % 6` 生成 quad 四角、按 `instance_id` 加每批 `instBase` 读取实例（标准 `drawPrimitives:vertexStart:0 vertexCount:6 instanceCount:N`）；同管线、同纹理、同裁剪相邻实例合并为一次 draw（实测 5 个矩形/描边/线实例合并为 **1 次 draw call**）。目标纹理坐标与 UI 同为左上原点，无 Y 翻转。

**图元支持矩阵与回退条件**：

| 场景 Op | GPU 路径 | 与 CG 对齐/边界说明 |
| --- | --- | --- |
| `OpRect` / `OpStrokeRect` / `OpLine` | SDF 圆角填充与中心描边（`fwidth` AA 支持旋转缩放）、屏幕空间圆头胶囊线 SDF | scale 1/2 像素容差（±6）匹配 98.1%/98.5%，均值通道差约 1.0；旋转矩形匹配 98.9%、均值差 0.164 |
| `OpText` / `OpTextMono` | 保留 CoreText `CTLine` 塑形；miss 时画黑字白底提取暗到亮精确覆盖率生成 **`R8Unorm` 掩码**按实例色着色；彩色字形（emoji）存 **`BGRA8Unorm` 原色纹理** | 像素行锁定基线 + 墨盒裁切，尺度 1/2 文字像素匹配 **99.05%/99.42%**（平均通道差 **0.063/0.066**）；连续换 8 色重光栅化次数为 **0**；emoji 实测走 BGRA 并输出原生彩色像素 |
| `OpLinearGradient` | `EffectiveStops` 预乘色烘 256×1 LUT 纹理 LRU，沿 `Start→End` 轴向参数采样（`clamp` 边缘延伸） | 圆角裁切在 shader 内完成，scale 1/2 组合测试匹配约 98% |
| `OpImage` | `PremultipliedRGBA` 上传 BGRA 纹理 LRU，按 `Fit` 目标框绘制 + 硬件 scissor 裁 `Op.Rect` + 圆角 SDF 裁切 | 支持 `FitContain/Cover/...` 与 `SmoothLinear/Nearest` |
| `OpPath` | 按路线首批方案：`Path.Bounds()` 外扩描边余量后用既有 `drawPathOp` 光栅化进纹理 LRU，UV quad 映射 | 与 CG `drawPathOp` 像素完全一致（测试圆图标匹配 **1.0000**，均值差 0.002）；earcut 三角化留作后续优化 |
| `OpClip` / `OpUnclip` | 硬件 `setScissorRect` 交集栈（物理像素非负边界） | **当前变换含旋转/斜切时遇到 `OpClip` 整帧回退 CG**，避免 AABB 外扩误露内容 |
| `OpPushTransform` / `OpPopTransform` | CPU 仿射栈左乘组合，实例传局部坐标与仿射系数，shader 保持局部坐标做 SDF | 支持平移/缩放/旋转/斜切组合 |
| `OpPushLayer` / `OpPopLayer` | 池化离屏 `MTLTexture` 渲染目标（最多池化 32 张）先在透明清屏目标绘制子组，再以 `Value` alpha 预乘合成回父目标 | 蓝底上组内两个重叠不透明红块在 `0.5` 组透明度下重叠处实测 BGR=`(128,0,128)` 单次混色，无双重混色；`Trim()` 释放池内全部纹理后仍可正常渲染 |
| `OpShadow` | 解析 SDF 圆角阴影 fragment shader 代替 CPU 高斯模糊，内圈黑色剪影与 CG `drawShadowOp` 对齐 | 外圈模糊衰减为 SDF 近似曲线，**与 CG 高斯核外圈分布并非逐像素等价**（性能换近似，像素门禁对阴影区域单独验证存在性与性能） |

其他回退条件：LIFO 不配对（`Clip/Transform/Layer` 交叉或多余 pop、未闭合 push）、`Ref` 越界、非有限（NaN/Inf）仿射、未来新增未识别 `OpKind`、Metal 资源不可用。所有 LIFO/`Ref`/未闭合栈检查均在触碰 GPU 前完成（拒绝时不产生任何 GPU commit）。所有纹理 CPU 上传统一按 256 字节行跨度对齐填充，杜绝非对齐行读取错位。

**窗口呈现与生命周期**：开启后在 `KiteView` 上挂载承载 `CAMetalLayer` 的 `KiteMetalLayerView` 子视图（`hitTest:` 恒返回 `nil`、`acceptsFirstResponder` 返回 `false`，鼠标、滚动与键盘焦点/无障碍树完全留在原 `KiteView`）。每帧同步 `drawableSize` 为当前物理像素尺寸后取 `nextDrawable` 异步渲染并 `presentDrawable:` + `commit`（窗口路径不 `waitUntilCompleted`、不回读位图）；仅当窗口可见且未最小化时提交，窗口隐藏/最小化时不提交 Metal 帧。`Window.forget()` 最先关闭显示时钟与 Metal（释放环形缓冲、管线引用、纹理缓存、FBO 池并移除释放子视图与 layer），与 P3 显示时钟共存（显示时钟驱动过渡/平滑滚动，Metal 负责这些帧的绘制）。

**同机实测（Apple M1 Pro，Go 1.25.12，`CGO_ENABLED=0`，2026-12-30）**：

| 基准 / 场景 | Metal 实测 | CoreGraphics 参考 | 说明 |
| --- | --- | --- | --- |
| 4401 Ops 大场景（scale=2，1520×1320 物理像素）**纯 CPU 实例命令构建**（`BenchmarkMetalLargeSceneCPUSubmit`） | **0.462 ms/op（462 µs）** | — | **满足 P4 `<1 ms` CPU 提交目标**（缓存命中、实例直写组装） |
| 同一 4401 Ops 场景**整帧 GPU 完成 + 8MB 位图 blit 回读**（`BenchmarkMetalLargeSceneCompare/MetalGPUEndToEnd`） | **25.98 ms/op** | `CGPaintScene`（仅 CPU 绘制，无回读）**32.30 ms/op** | Metal 此基准额外含全屏回读与逐帧 `waitUntilCompleted` 串行等待；窗口 `presentDrawable` 路径不含这两项 |
| 200 个 `OpShadow` 阴影场景（800×600，scale 1，`BenchmarkMetalShadowRichScene`） | **1.05 ms/op** | **14.08 ms/op** | **约 13.4× 提速（耗时 −92.5%）**，SDF 阴影 shader 消除 CPU 模糊瓶颈 |

**验收证据（四态）**：

- `通过`：全部新增 `TestMetal*`（几何像素容差、文字清晰度/重心/墨量、8 色换色 0 重光栅化、emoji BGRA 彩色像素、图像/渐变/裁剪/变换、组透明度单次混色与 `Trim` 复用、路径 1.0000 匹配、非法场景零提交回退）与 `TestMetalWindowLifecycleNative`（真实主线程 `NSWindow` + `CAMetalLayer`：`drawRect` 实际经 Metal present 出帧、隐藏窗口 0 Metal 提交、非法场景回退、禁用/重启、**空闲 200 ms 0 次新增 commit**、关窗资源与窗口注册表无残留）通过；`app` 包 `TestRootMainThreadSmoke` 新增 `APP_METAL_SMOKE_OK`（真实 `app.Window.SetMetalRenderer` 开关与关闭）与跨平台 `TestSetMetalRendererNilWindowSafe` 通过。3 处破坏性变异（强制组透明度 alpha=1、绕过文字缓存命中、去掉未闭合栈拒绝）均被对应测试抓出并恢复。Metal 导出复杂场景 PNG 已直接目视检查（渐变卡片、CJK/英文文字锐利完整、描边图标、组透明与旋转矩形布局正确；检查中亦解码 PNG 原始像素核验了颜色通道）。
- `通过`（无 cgo 核验）：`CGO_ENABLED=0` 全量 `go build`/`go vet`/`go test`、18 包 `-race`（含全部 Metal 原生测试与窗口测试）、darwin/arm64 与 linux/windows 交叉构建与交叉 `go vet ./app` 通过；示例二进制 `go version -m` 显示 `CGO_ENABLED=0`，`otool -L` 仅有 `/usr/lib/libSystem.B.dylib` 与 `/usr/lib/libresolv.9.dylib`（Metal/QuartzCore 为运行时 `Dlopen`，无新增链接依赖）。
- `通过`（开启 Metal 的 2 小时交互 soak，2026-12-30 补跑）：`soakprobe -mode interactive -metal`（为探针接入生产 `EnableDisplayClock` 显示时钟与 `TryPaintSceneMetal`/`win.PaintScene` 路径，并按周期切换 Metal 开关与 CG RetainedPainter）在接入 P1–P4 的代码上实跑 **`wall=7301.1s idle_elapsed=7200.0s samples_idle=240`**，`ok=true`（`fail_reasons` 空）；Metal 原生呈现帧 **258,949**、CG Retained 原生帧 **127,361**、Retained 局部重绘 **42,707** 帧，显示时钟 vsync 回调 **241,698** 次；footprint 首尾 10 分钟中位增长 **`+7.06 MB`**（限 ≤64MB），步骤 p95 最大窗口 **18.04 ms**（首窗 15.81 → 末窗 13.82 ms），动作吞吐 **179,942** 次（24.99/s），冷却后有源过渡 0、3s 空闲原生绘制 0 次、CVDisplayLink 回调增量 **0** 且已停表（完整数据见 [稳定性承诺与迁移](/docs/stability/)「接入 P1–P4 并开启 Metal 的 2h 交互 soak」）。该结果晚于 `v1.5.1` tag 发布，tag 当时 Release Notes 写的是 `未执行`。
- `未执行`：P1–P4 后的纯 `-mode idle` 2 小时空闲 soak（2026-12-26 的纯空闲 `通过` 早于 P1–P4）；窗口边缘拖拽实时缩放的**人工手感与无拉伸目视计时**（代码每帧同步 `drawableSize` 异步 present，未做人工拖拽秒表验收）；非 Apple Silicon（如 Intel 独显物理机）人工观感对比（CI `macos-15-intel` 会自动运行 Metal 测试门禁）。
