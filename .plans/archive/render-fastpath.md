# 渲染快路径与损伤重绘优化 Plan

> 状态: done
> task-id: render-fastpath
> 日期: 2026-12-30

## 目标与边界

在不改变公开 `Scene`/`Op`/`OpKind` 布局、`PaintScene` 签名与 G8（1766）的前提下，把高频全窗图元重放拆成「减少每图元 FFI 次数与原生对象创建（P1）」与「持久后备位图 + 帧差损伤只重画局部图元（P2）」两层，并把 P3（vsync 显示时钟）与 P4（纯 purego Metal 消费者）的详细后续方案写入 `performance.md`。

基线实测（2026-12-30，Apple M1 Pro，Go 1.25.x，`CGO_ENABLED=0`）：
- `PaintSceneTreeScale` 2000 节点：4.22 ms/op、696 KB、28,517 allocs；`PaintSceneRich`：11.48 ms/op、23,327 allocs。
- `CoreTextPaintCached`：125 µs/op、796 allocs；`Scene` 干净缓存命中 94 ns/op、0 alloc；2000 节点 paint-only 重建 Scene 171.7 µs。
- FFI 微基准：`RegisterLibFunc` Save/Restore 对 438 ns / 4 allocs vs 整数 `SyscallN` 对 209 ns / 2 allocs。purego 浮点函数受寄存器 ABI 限制不能走 `SyscallN`。

## 设计契约与调用方

- 调用方唯一改动点：`app/app_darwin.go` `OnPaint` 由 `macos.PaintScene(ctx, width, height, scene)` 改为 `native.PaintScene(ctx, width, height, scale, scene)`（`native` 为 `*internal/macos.Window`，方法为内部包导出，不进 G8）；`native == nil` 时回退 `macos.PaintScene`。
- `internal/macos.PaintScene(ctx, viewW, viewH, scene)` 签名与全量语义不变，继续服务 PNG 导出、像素 golden 与外部直接调用。
- `Window` 新增私有字段 `painter *RetainedPainter`，在 `(*Window).PaintScene` 懒创建并在 `(*Window).forget()` 调用 `Close()` 释放后备上下文。
- `paintState` 绘制状态缓存：`fill`/`stroke`/`lineWidth`/`lineCap`/`lineJoin`/`charSpacing`/`textMode` 与 `saved []paintState` 栈；`save`/`restore` 与 CG `SaveGState`/`RestoreGState` 严格配对，transparency layer pop 后失效或按栈恢复，保证去重值与真实 CG GState 完全一致。

## 实施顺序（单写入者主 Agent 推进，无并行写冲突）

### 步骤 1：P1-A 原生颜色/渐变 LRU 缓存（RED → GREEN）

- 新建 `paint_cache.go`：`paintColorLRU`（`ui.Color` → `CGColorRef`，容量 256）与 `paintGradientLRU`（`{hash,count}` 由原始 `g.Stops` FNV-1a 计算，容量 256），淘汰/reset 经 `cfRelease`；命中不调 `EffectiveStops()`。`drawShadowOp` 与 `drawLinearGradientOp` 改用缓存借用句柄。
- 测试 `TestPaintResourceCachesReuseAndBound`：命中返回同一 handle、超容量不越界、不同 stops 得不同 handle、`reset` 释放配平。检查：`go test ./internal/macos -run TestPaintResourceCaches -count=1`。

### 步骤 2：P1-B 纯整数 CG 函数 `SyscallN` 直连与状态去重（RED → GREEN）

- 在 `objc.go` 记录纯指针/整数符号地址并把 `cgSaveGState`/`RestoreGState`/`StrokePath`/`FillPath`/`Clip`/`AddPath`/`EndTransparencyLayer`/`PathRelease`/`cfRelease` 改为 Go 函数包装 `purego.SyscallN`（同签名、调用点零改动；浮点/struct 参数保持 typed `RegisterLibFunc`）。
- `paint.go` 引入 `paintState`（含 `stack []paintStateValues` 复用栈、`fillCalls`/`strokeCalls`/`widthCalls` 计数）及 `setFill`/`setStroke`/`setLineWidth`/`setCharSpacing`/`setTextMode`/`setLineCap`/`setLineJoin` 去重方法；`drawPathOp`/`drawShadowOp`/`drawLinearGradientOp` 增加 `ps *paintState` 参数并统一走 `ps.save`/`ps.restore` 与去重 setter。
- 测试 `TestPaintStateDedupesAndRestores` 验证重复 setter 只发 1 次且 Save/Restore 后恢复原值；再跑全部 `internal/macos` 像素 golden 验证一致与 LIFO。检查：`go test ./internal/macos -count=1`。

### 步骤 3：P2 `RetainedPainter` 帧差与损伤范围计算（纯 Go 逻辑先测）

- 新建 `internal/macos/paint_retain.go`：
  - `opBoundsForScene(op, scene)`：纯 Go 包围盒（`OpRect`/`Stroke`/`Clip`/`Image`/`Gradient` 用 `op.Rect`；`OpShadow` 按 blur*2+offset+spread+pad 外扩；`OpText` 按 `X` 与 `2.2*runeCount*size+|ls|*runes+16` 宽、`[Y-1.6*size-4, Y+0.8*size+4]` 高保守外扩；`OpLine` 按两端点线宽包围；`OpPath` 用 `scene.Paths[ref].Bounds()` 外扩描边宽）。
  - 平衡块索引：单次扫描建立 `spanEnd []int`（push 对应匹配 pop 下标，叶子等于自身）和每个块/叶子的保守并集包围盒；`PushTransform` 块保守标为全视口不跳过（避免矩阵外积误差）。
  - 差分范围：比较新旧 `Ops`（`ui.Op` 可比较，`==` 逐元素比较）与 Scene 非 Op 表（长度与元素比较，非 Op 表有差异或 Op 数变化且范围超阈值则整窗全量重画后备位图）；求变化区间 `[lo, hi]` 内新旧包围盒并集，外扩 12pt 后夹取到 `[0,viewW]×[0,viewH]`。全等时 damage 为空（不重画后备位图）。
- 先写纯 Go 测试 `TestDamageBoundsAndSpanBalance`：构造含 `Clip`/`PushLayer`/`PushTransform` 平衡的 Op 序列，断言每个被跳过的块满足 `[i, spanEnd[i]]` 整体跳过且覆盖区间内无任何 push/pop 残留；damage 外并集包围盒完整覆盖所有被跳叶子的包围盒。
- 检查命令：`CGO_ENABLED=0 go test ./internal/macos -run 'TestDamage' -count=1`。

### 步骤 4：P2 `RetainedPainter` 后备位图渲染、blit 与 Window 接线（RED 像素等价 → GREEN）

- 在 `paint_retain.go` 实现：自持后备 `CGBitmapContext`（`pixels []byte` 强引用，物理像素 `ceil(w*scale)×ceil(h*scale)`，创建后设 `scale` CTM 使绘制坐标为逻辑点；注册 `CGBitmapContextCreate`/`Release`/`CreateImage` 与 `cgScaleCTM`/`cgTranslateCTM`/`cgClearRect`）。`Paint` 首帧或尺寸/scale 变化时全量画后备并保存 `prevOps`；后续 damage 非空时在后备 `Save`→`Clip(damageCG)`→`ClearRect`→平衡块跳过重放 intersect 图元→`Restore`→更新 `prevOps`；随后用 `CGBitmapContextCreateImage` + `Save`→Y 翻转 CTM→`DrawImage` 全幅→`Restore`→释放临时 `CGImage` 贴到目标 `ctx`。`ctx` 即后备自身或已 `Close` 时回退全量 `PaintScene`。`Close()` 幂等释放后备 `CGContext`；`Window` 懒持有 `painter`，`forget()` 调 `Close()`。
- 先写像素等价测试 `TestRetainedPainterMatchesFullRedraw`：用真实 `CGBitmapContext` 目标位图（在创建时就清零）与参考 `CGBitmapContext`（每轮清零后全量 `PaintScene`），固定 seed 连续 60 步修改文本/颜色/位置/`Show` 分支/圆角/阴影/渐变/跨 1x 与 2x 尺寸，断言每轮 `RetainedPainter` 目标输出与全量参考像素差满足既有像素测试同容差（实测应 0 差异或仅边界极少量容差）；断言中部单按钮颜色变化时 `lastDrawnOps` 明显少于全量、重复帧 `lastDrawnOps == 0`；`Close()` 幂等测试。
- 接线 `app/app_darwin.go` `OnPaint`。
- 检查命令：`CGO_ENABLED=0 go test ./internal/macos ./app -count=1`。

### 步骤 5：基准对比、全量门禁、P3/P4 路线回写文档与归档

- 同机跑 P1 前后基准（步骤 2 完成后可先跑一次中间基准记录 P1 效果，全部完成后跑最终基准，包含新增 `BenchmarkRetainedPainterSingleLabelChange` 对比全量 `PaintScene`）。
- 全量验证：`gofmt`、`CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui/... ./update ./apps/repolens/internal/appui ./app`、darwin/arm64 与 linux/windows 交叉 build、`website/npm run doc:check`。
- 在 `website/src/content/docs/docs/performance.md` 补「渲染管线优化路线与实测」小节：记录本轮 P1/P2 实测前后数据，并完整写入 P3（显示时钟主线程投递与空闲 0 唤醒契约）和 P4（纯 purego Metal 设计、实例缓冲在飞保护、SDF 图元批、CoreText 纹理缓存、与 CG 像素容差验收及无 cgo 约束）后续方案。`website/README.md` 追加 2026-12-30 验证记录。
- 将 Task Spec 与 Plan 状态改为 `done`，普通 `mv` 分别移入 `.specs/tasks/archive/` 与 `.plans/archive/`，运行 `npm run check:docs` 核对 `checkRepoLayout` 通过。

## 证据映射

| 验收（对应 Task Spec 编号） | 证据类型 | 命令/路径 | 通过判据 |
| --- | --- | --- | --- |
| 1 整数 FFI 与状态去重 | unit + pixel golden | `CGO_ENABLED=0 go test ./internal/macos -run 'PaintState|Paint|Pixel' -count=1` | 去重计数断言通过；全部原生像素 golden 通过；LIFO 断言无异常 |
| 2 颜色/渐变 LRU 与释放 | unit + perf | `CGO_ENABLED=0 go test ./internal/macos -run 'Cache|Gradient|Shadow' -count=1` 与 `-bench 'PaintSceneTreeScale|PaintSceneRich' -benchmem` | 容量不超上限；build 与 release 配平；缓存命中不重创建；基准分配与耗时较基线显著下降 |
| 3 `RetainedPainter` 像素等价、局部跳过、关闭释放 | unit + pixel + native window smoke | `CGO_ENABLED=0 go test ./internal/macos ./app -count=1` | 60 步随机变更像素与全量参考一致；单控件变化绘制图元 <40%；重复帧 0 图元重放；`forget` 释放后无崩溃 |
| 4 G8 与全量 CI 门禁 | static + full test + doc gate | 根 `CGO_ENABLED=0 go build/vet/test ./...`、交叉 build/vet、`go test -race ./ui/... ./update ./apps/repolens/internal/appui ./app`；`cd website && npm run doc:check` | 全部退出码 0；G8 与导出仍为 1766（公开 API 0 变更）；文档构建与链接 0 缺失 |

## 风险与回滚 / 幂等语义

1. **包围盒低估漏画残影**：`opBounds` 全部保守外扩，`damage` 再扩 12pt；非 Op 表或结构异常回退全量重画后备位图；`RetainedPainter` 自持有后备位图不依赖 AppKit backing 保留。回滚仅需把 `OnPaint` 改回 `macos.PaintScene` 一行。
2. **状态去重跨 Save/Restore 错位**：`paintState` 栈与 CG GState 同步 push/pop；所有内部 setter 经统一 `ps` 入口，不留旁路。
3. **缓存 CF 句柄泄漏/双释放**：统一用既有 `lruCache`（锁外 `onEvict`、重复 key 收敛），单测断言容量与释放配平。
4. **关闭后访问后备位图**：`Close()` 幂等并置 `closed`，之后 `Paint` 回退直接全量 `PaintScene`。全程只改进程内存态与 `app_darwin.go` 单行接线。
