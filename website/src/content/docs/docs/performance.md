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

`-seed` 默认 `20261228` 可固定交互随机序列用于对照回归；`GOGC=off` 下的存活结果只能作为定位 GC 相关指针损坏的诊断证据，**不能当作修复判据或用户配置建议**。每次重跑请把日期、命令与环境写入验证记录；只有原参数完整跑满且满足判据才可把 `失败` 更新为 `通过`。
