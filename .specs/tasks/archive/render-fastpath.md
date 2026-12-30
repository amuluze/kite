# 渲染快路径与损伤重绘优化 Task Spec

> task-id: render-fastpath
> 状态: done
> 来源: 用户 2026-12-30 指令「根据分析结果制定详细的优化方案，并推进实施」，基于当日对 Viva（cgo Metal 实例管线）与 Wails v3 FluidUI（purego Ebitengine fork + retained damage 重放）的一手源码调研，以及本机 Apple M1 Pro 对 Kite `PaintScene`/`Scene` 的基准与 pprof 实测。

## 现状与根因证据（2026-12-30 实测）

- `ui` 核心 `Scene()` 缓存命中已达 94 ns/op、0 分配；`buildScene` 双缓冲在 2000 节点 paint-only 变化下为 171.7 µs / 1 alloc，本身非主要瓶颈。
- `internal/macos.PaintScene` 2000 节点实测 **4.22 ms/op、696 KB/op、28,517 allocs/op**；`PaintSceneRich` 为 **11.48 ms/op**；`CTLine` 已命中的文本绘制基准仍需 **125 µs / 796 allocs**。
- pprof `alloc_objects` 95.5% 位于 `PaintScene` 闭包：根因是 `purego.RegisterLibFunc` 在 purego v0.11.1 中基于 `reflect.MakeFunc`（`func.go:271`），每个浮点参数装箱进堆并走 `cgocall`。
- `purego.SyscallN` 不支持混合整数+浮点参数（`syscall.go:62` 官方注释及寄存器分配规则），实测纯整数 Save/Restore 对 `SyscallN` 209 ns/2 allocs 优于 `RegisterLibFunc` 438 ns/4 allocs。因此浮点 CG 函数不能用 `SyscallN`，只能靠**减少调用次数与减少每帧原生对象创建**提速。
- 绘制期每帧重复创建释放：`CGPathCreateWithRoundedRect`（圆角填充/描边/阴影/渐变裁剪）、阴影 `CGColorCreate`/`CFRelease`、渐变 `CGGradientCreateWithColors`（且 `EffectiveStops()` 每次分配切片副本）。`OpClip`/`OpPushLayer`/`OpPushTransform` 与 Save/Restore 之外无绘制状态去重。
- 任意绘制变化固定 `setNeedsDisplay:1` 全窗置脏且 `drawRect:` 忽略 `dirty` 参数，全量重放所有图元。

## 范围与验收（本轮实施 P1 + P2 核心，公开 G8 零变更）

1. **纯整数 CG FFI 直连与绘制状态去重（P1）**
   - 根因：整数/指针参数的 CG 函数与浮点 setter 都走 `reflect.MakeFunc`，相邻同状态重复调用。
   - 验收：纯指针参数 CG 函数（`SaveGState`/`RestoreGState`/`FillPath`/`StrokePath`/`Clip`/`AddPath`/`EndTransparencyLayer`/`PathRelease`/`CFRelease`）改走 `purego.SyscallN` 地址直连且像素输出不变；`PaintScene` 内连续相同 fill/stroke/lineWidth/charSpacing/textMode 不重复调用 setter（用可计数注入/钩子断言调用次数减少），Save/Restore 与 transparency layer 后状态栈恢复精确，现有 `*_pixels_test.go` 与 `PaintScene` LIFO 断言全部通过。
2. **原生 `CGColorRef` 与 `CGGradientRef` 有界 LRU 缓存（P1）**
   - 根因：阴影与渐变每帧创建并释放 CF 对象、`EffectiveStops` 切片分配。
   - 验收：新增 `lruCache` 缓存（容量有界、淘汰与 `reset` 通过 `cfRelease` 释放句柄）；渐变缓存 key 直接由原始 `g.Stops` 计算，命中路径不调用 `EffectiveStops()`、零切片分配；像素 golden 与渐变/阴影渲染结果保持一致；写缓存测试断言容量上限、淘汰释放次数与 reset 零泄漏；运行时基准验证渐变绘制分配显著下降。
3. **Retained 后备位图 + 帧差损伤局部重绘（P2 核心）**
   - 根因：微小变更触发整窗全部图元 FFI 重放。AppKit backing 是否保留不透明擦除行为不可靠，因此由 `macos` 自持有持久 `CGBitmapContext`（逻辑尺寸匹配 `scale` 缩放 CTM），只把变化区域画进持久位图再把整张位图快照一次 `CGContextDrawImage` 贴回 `drawRect` 目标 context。
   - 验收：新增内部 `RetainedPainter`（挂在 `internal/macos.Window` 上，`app_darwin.go` `OnPaint` 调用，公开 `app` API 与 G8 不变，`macos.PaintScene` 原公开语义原样保留）。满足以下确定性像素断言：
     - 连续多轮随机修改（文本/颜色/hover/按钮宽/圆角/滑块/Show 增删导致 Op 数变化、Path/渐变/阴影/图片表变化、跨窗口 resize）后，`RetainedPainter` 画到目标位图的像素与全新 `CGBitmapContext` 上完整 `PaintScene` 的像素结果一致（在既有像素测试的抗锯齿容差内，无残影、无半透明叠加变深）；
     - 仅颜色/文本变化且 `Ops` 结构未变时，内部统计计数证明实际绘制的叶子图元数 < 全量图元数的 40%（窗口中部单个控件变化场景）；
     - 未变化重复帧（重曝光）不再调用任何图元级绘制（内部 `stats.replayedOps == 0` 或等价计数断言），仍能正确把持久位图贴到全新目标 context；
     - `Window.forget()` 关闭路径幂等调用 `Close()` 释放后备 `CGContext`，重复 `Close()` 不崩溃，关闭后调用 `Paint` 安全回退全量直绘或忽略不崩溃。
4. **稳定性门禁与公开 API 不变**
   - 验收：`CGO_ENABLED=0 go build/vet/test ./...` 全绿；`-race ./ui/... ./update ./apps/repolens/internal/appui` 及 `./app` 通过；`gofmt` 干净；`npm run doc:check` 退出码 0 且 G8 与导出仍为 1766（0 变更）。

## 非目标（本轮不做，原因与后续落点）

- **P4 Metal GPU 后端**：不本轮写入代码。需独立原型验证 SDF 实例批次与 CoreText 纹理缓存像素容差；作为完整后续路线写入 `website/src/content/docs/docs/performance.md` 渲染优化路线章节，注明设计要点与验收门槛。
- **P3 `CVDisplayLink` 显示时钟**：不本轮接线生产事件循环（涉及非主线程回调→主线程队列生命周期专项验收），在 `performance.md` 路线章节列为独立后续批次并写明线程契约。
- **把浮点 CG 函数改 `SyscallN`**：purego 官方明确混合整数+浮点参数寄存器错位，属于 ABI 错误，明确排除。
- **手写裸汇编绕过 `runtime.cgocall`**：破坏 Go GC 安全点与信号抢占，违反运行时安全，明确排除。
- **更改 `Scene`/`Op`/`OpKind` 布局或公开 `PaintScene` 签名**：受 1.0 G8 与 2-buffer 生命周期冻结约束，明确不改。
- **阴影 CPU 模糊预光栅化位图缓存**：阴影构图透明叠加与扩边留白视觉风险较高，先靠 `CGColorRef` 缓存与损伤跳过降低频率，位图缓存留待有独立视觉对照测试的后续批次。

## Domain Spec 同步说明

- 不涉及 `.specs/domain/component-extension.md` 的组件扩展/可选包分层不变量变更（无新公开包、无公开导出签名变化）。
- 性能与渲染架构的稳定设计落点：完成后回写 `website/src/content/docs/docs/performance.md`（实测前后数据 + P3/P4 详细后续设计），`website/README.md` 写带日期验证记录；任务 Plan/Task Spec 不作为长期约束唯一副本。

## 验证

- 单测/像素：`internal/macos` 新增缓存计数与 LIFO 状态测试、`RetainedPainter` 与全量重绘像素等价测试、关闭/resize/重复曝光测试；运行既有 `widget_pixels_test.go`、`scene_primitives_test.go`、`custom_style_pixels_test.go`、`export_png` 等原生像素套件。
- 静态/全量：仓库根 `CGO_ENABLED=0 go build ./... && go vet ./... && go test ./... -count=1`、交叉构建与 `go vet ./app`（linux/windows）、`-race` 检查。
- 基准：同机 `-benchmem` 对比本轮 P1 前后 `PaintSceneTreeScale`、`PaintSceneRich`、`CoreTextPaintCached` 及新增损伤场景基准。
- 文档：`cd website && npm run doc:check`。

## 完成记录（2026-12-30）

- 全部 4 项范围内验收均已完成并实测通过：`CGO_ENABLED=0 go build/vet/test ./... -count=1` 全包 `ok`；CI 口径 `-race ./ui/... ./update ./apps/repolens/internal/appui` 与 `./app`（另加 `internal/macos`）`-race` 通过；darwin/arm64、linux/amd64、windows/amd64 交叉 build 与 linux/windows `go vet ./app` 通过；`gofmt` 干净。
- 实测收益：2000 节点全量 `PaintScene` 4.226ms → 2.98ms（−29.4%），allocs 28,517 → 16,522（−42.1%）；`CoreTextPaintCached` allocs 796 → 315（−60.4%）；362 Ops 场景单字段变化 Retained 局部重绘 0.666ms vs 全量直绘 2.45ms（−72.8%，约 3.6×）。新增多 scale/透明度/变换/60 步随机像素 0 差异等价测试、破坏性变异拦截验证与主线程真实 `NSWindow` 局部重绘冒烟测试，均通过。公开 G8 仍为 1766。
- 完整 P1/P2 实测表与 P3（显示时钟）、P4（纯 purego Metal）详细后续路线已回写到 `website/src/content/docs/docs/performance.md`，非目标按 Task Spec 约定未实施且状态如实标注。
- 提交状态：按仓库约定（用户未明确要求提交）本轮代码与文档改动保留在工作区，未自动 commit/push。任务完成后 Task Spec 与 Plan 移入各自 `archive/`。
