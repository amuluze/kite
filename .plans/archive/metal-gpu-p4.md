# P4 纯 purego Metal 渲染后端 Plan

> 状态: done
> task-id: metal-gpu-p4
> 日期: 2026-12-30

## 目标与接口契约

新增与 CoreGraphics 并存、默认关闭 opt-in 的纯 purego Metal 渲染器 `internal/macos.MetalRenderer` 作为 `ui.Scene` 第二消费者：MSL 源码运行时一次编译，实例数组写入 `MTLResourceStorageModeShared` 3 槽环形 `MTLBuffer`（Go `unsafe.Slice` 直写 0 图元 FFI），CoreText 白字光栅化缓存为 R8 掩码纹理换色零重光栅化（emoji 存 BGRA），SDF 圆角/描边/线/阴影 shader，1D LUT 渐变、图像、路径光栅化纹理 LRU，硬件 scissor + 组透明度离屏 FBO 池合成，`Trim()` 释放池；任何不支持/异常帧自动回退 CG。公开只加 `(*app.Window).SetMetalRenderer(enabled bool) bool`（G8 1768 → 1769，恰 +1）。

内部接口（均在 `package macos`）：

```go
func newMetalRenderer() (*MetalRenderer, error) // 需先 load()；不要求 App 窗口存在
func (r *MetalRenderer) renderOffscreen(viewW, viewH, scale float64, scene ui.Scene, dstBGRA []byte) (MetalFrameStats, error)
func (r *MetalRenderer) renderToTexture(viewW, viewH, scale float64, targetTex uintptr, scene ui.Scene, wait bool) (MetalFrameStats, error)
func (r *MetalRenderer) trim() int  // 释放离屏 FBO 池全部纹理并返回释放数
func (r *MetalRenderer) close()     // 幂等释放管线、3 槽缓冲、缓存纹理、FBO 池与 commandBuffer 引用
func (r *MetalRenderer) cacheMetrics() (rasterizations, maskTex, colorTex int) // 测试与诊断可观测
```

## 实施顺序（单写入者主 Agent）

### 步骤 1：Metal 基础设施与 SDF 几何核心（RED → GREEN）

- 新建 `internal/macos/metal_shader.go`：内嵌 MSL 源码与共享 `gpuInstance` 布局（28 个 float32 = 112B，全标量 float 字段避免 Go `[4]float32` 与 MSL `float4` 对齐差）：局部矩形 `x,y,w,h`、局部→像素仿射 `a,b,c,d,tx,ty`、UV `u0,v0,u1,v1`、直乘色 `r,g,b,alpha`、参数 `p0..p3`（mode 专用）、`mode` 等。
  - 顶点函数按 `[[vertex_id]]` 取 6 顶点 quad 局部偏移（无需 index buffer，只有 1 个实例 `MTLBuffer`），仿射映射到目标像素再转 NDC（(0,0) = 左上，无 Y 翻转）。
  - Fragment 管线 3 个：`fs_solid`（mode 0 圆角填充/中心描边，mode 1 圆头线胶囊，`fwidth` AA）、`fs_shadow`（mode 5 解析 SDF 阴影）、`fs_tex`（单纹理槽服务 mode 2 R8 掩码、mode 3 BGRA、mode 4 LUT、mode 6 合成）。管线混合 `One / OneMinusSourceAlpha`（预乘 over）。
- 新建 `internal/macos/metal.go`：
  - 懒加载 Metal.framework 与 `MTLCreateSystemDefaultDevice`（`sync.Once`）。
  - 一次性预绑定结构体方法（`MTLRegion`/`MTLScissorRect`/`MTLClearColor`/`setBytes` 系列）。
  - 纯整数 ObjC 选择子统一走既有 `send`（底层 `SyscallN`）。
  - 构建 3 个 pipeline state（编译失败带 `NSError localizedDescription` 返回 error 以便回退）。
  - 3 槽 `MTLBuffer`（`newBufferWithLength:options:` options=0 `MTLStorageModeShared`）与 `slotCmd[3]`（retain 新 commit 的 commandBuffer、release 旧引用；复用前 `status` < 4 才 `waitUntilCompleted`）；`contents()` 返回指针用 `unsafe.Slice((*gpuInstance)(ptr), maxInst)` 直写。
  - 批次结构 `{pipe, texture, samplerNearest, scissor, clipUniform, startInstance, count, fragParams}`：同一 pass 内相邻同状态实例合并成一个 `drawPrimitives:vertexStart:vertexCount:instanceCount:`（`3, 0, 6, N`）。
  - `renderOffscreen` / `renderToTexture`：创建共享存储 `BGRA8Unorm` 目标（或直接用入参 `targetTex`），主 pass 清 `(0,0,0,0)`，编码所有批次后 `commit`；`wait=true` 时 `waitUntilCompleted` 后 `getBytes` 拷入 `dstBGRA`。
- RED 测试 `internal/macos/metal_test.go`：
  - `TestMetalInstanceLayoutSize`：`unsafe.Sizeof(gpuInstance{}) == 112`。
  - `TestMetalInitAndSolidShapesPixels`：渲染圆角填充/描边/半透明叠加与旋转矩形，与 CG 参考比较像素容差。
  - 先跑出 RED，实现后 GREEN。

### 步骤 2：文字/图像/渐变/阴影/裁剪/变换/路径纹理与 FBO 组透明度（TDD）

- `metal_text.go`：key 含 text/size/weight/mono/`LetterSpacing`/scaleQ；miss 时在 CGBitmap（`cgScaleCTM`）画白不透明 `CTLine`（`lineForMode`），经 `CGBitmapContextCreateImage`+`CGDataProviderCopyData` 读顶行优先像素求墨盒与 `R==G==B==A` 掩码判据 → 上传 R8 或 BGRA 纹理入 `lruCache(512)`（淘汰 `release`）；实例按墨盒相对基线物理偏移定位。
- `OpPath`：key=(`Hash()`、style 位值、scaleQ、bounds)，按 `p.Bounds()` 加描边余量光栅化复用 `drawPathOp` 进纹理 LRU，UV quad 映射。
- `OpImage`：`PremultipliedRGBA` 转 BGRA 上传纹理 LRU(64) 按 `*ui.Image` 缓存；UV quad 画在 `DrawRect(op.Rect, Fit)` 并以 `op.Radius` 裁圆角。
- `OpLinearGradient`：`EffectiveStops` 烘 256×1 预乘 BGRA LUT LRU；`OpClip` 用 `setScissorRect` 交集栈（遇旋转/斜切 clip 整帧回退 CG 保像素等价）；`OpPushLayer`/`PopLayer` 用嵌套 `renderGroup` 展平成 pass 段，子组渲染进池化离屏 `MTLTexture`（透明清屏，池上限 16）再以 `alpha=Value` 合成回父目标，`Trim()` 释放全池。编码时目标变化先 `endEncoding` 再开新 encoder。
- 测试 RED→GREEN：8 色换色光栅化只 +1 与文字墨量/重心对齐 CG、emoji BGRA、scale/变换/裁剪、Image Fit 圆角、渐变、组内重叠不双重混色与 `Trim` 后可复用、阴影外圈非零、非法 LIFO/越界 Ref 返回 error 且后续帧正常。

### 步骤 3：原生 `CAMetalLayer` 呈现与 `app` opt-in（TDD）

- `metal_window.go`：注册 `KiteMetalView`（`hitTest:` 返回 0 透传输入），`Window` 加 `metalRenderer`/`metalView`/`metalLayer`/`metalEnabled` 字段；`SetMetalRendererEnabled` 懒建 `MetalRenderer`/`CAMetalLayer`/子视图并幂等，`forget()` 先释放。
- `app_darwin.go` `OnPaint` 生成 `scene` 后先调 `native.TryPaintSceneMetal(w, h, scale, scene)`：检查窗口可见且未最小化、更新 `drawableSize`、取非空 `nextDrawable` 异步渲染（`wait=false` + `presentDrawable:` + `commit`），成功显示 `metalView` 并返回 true；任何不支持或失败隐藏 `metalView` 返回 false 继续原 CG 绘制。
- 新增 `app/metal_darwin.go`（`SetMetalRenderer` 调 `w.native.SetMetalRendererEnabled`）与 `app/metal_other.go`（桩返回 false），附规范 GoDoc。
- 测试：主线程子进程窗口开 Metal → 过渡/文字/圆角 `TryPaintSceneMetal` 成功且提交增长 → 非法 scene 返回 false 回退 → 关窗无注册表/渲染器残留；`app` 主线程 `SetMetalRenderer(true)` true 与关闭安全；产物 `otool -L` 与 `go version -m` 确认无 cgo 依赖。

### 步骤 4：基准、视觉 PNG、G8/文档与全量门禁归档

- `metal_bench_test.go`：2000+ 实例场景纯 CPU 编码提交耗时与含 GPU 完成耗时、带阴影场景 Metal vs CG `PaintScene` 对比（目标 `<1ms` 按实测写，不凑数）。
- 导出 Metal 复杂场景 PNG 用 `read` 目视检查无翻转错位、文字锐利。
- G8：备份基线后 `--update-api-freeze` 与 `generate-api-reference.mjs`，脚本证明恰 +1（`app.Window.SetMetalRenderer`）0 删改；按需补窗口指南 `## API`；`performance.md` P4 改已落地 opt-in（记录实测与 `未执行` 边界）；`AGENTS.md`/`stability.md` 当前 `main` G8 改 **1769**（`v1.5.0` tag 仍 1766）；`website/README.md` 写验证记录。
- 全量 gofmt、`CGO_ENABLED=0` build/vet/test、`-race`、交叉 build/vet 通过后，Task Spec 与 Plan 改 `done` 归档并完整跑 `npm run doc:check` 退出码 0。

## 证据映射

| 验收 | 证据 | 通过判据 |
| --- | --- | --- |
| 1 纯 purego Metal 初始化/MSL 编译/几何 SDF/像素等价 | `CGO_ENABLED=0 go test ./internal/macos -run 'Metal' -count=1` + 真实 MTL 离屏回读像素比较 | 设备/管线创建成功；矩形/描边/变换/裁剪像素容差内；零 cgo 与零 `.metallib` |
| 1b 文字换色零重光栅化与清晰度 | 文字换色 8 色缓存计数断言 + CG 参考墨量/重心/重叠比比较 | 光栅化仅 +1；重心偏差 ≤1px、墨量差 <3%；emoji 走彩色纹理 |
| 1c FBO 组透明度与 Trim | 重叠子图形 `PushLayer(0.5)` 像素断言 + `Trim` 前后池计数 | 重叠处不双重混色；`Trim` 后池 0 且可继续渲染 |
| 2 窗口集成/opt-in/回退/关闭安全 | 主线程子进程真实 NSWindow 测试 + `-race` | 开启 true、有效 scene 提交并呈现、非法 scene 返回 false 走 CG、关闭无残留 |
| 3 G8 纯增量与全量门禁 | `api-freeze.json` 快照比对脚本、全量 Go/race/交叉测试、`npm run doc:check` | G8 恰 +1 为 1769；所有命令退出码 0 |

## 风险与回滚

1. **MSL 结构与 Go 结构体对齐不一致**：统一只用 `float32` 标量字段（禁止 `float4` 对齐字段），加编译期 `unsafe.Sizeof(gpuInstance{})` 与 MSL `sizeof` 断言测试相等（112 字节）。若 `sizeof` 断言不等测试立即失败。
2. **GPU 异步读取共享 `MTLBuffer` 被 CPU 覆写**：严格 3 槽环形缓冲，槽位复用前查该槽上一个 commandBuffer 的 `status`，未完成则 `waitUntilCompleted`，并 retain 该 commandBuffer 直到下次复用槽位释放；绝不跨槽覆写。
3. **文字位图行方向或墨盒偏移错误导致文字倒置/错位**：经 `CGBitmapContextCreateImage` + `CGDataProviderCopyData` 读取 CGImage 标准顶行优先字节，并以「墨盒左上角相对绘制基线物理像素偏移」计算 UV 与屏幕 quad 位置；文字重心对齐测试（≤1px）兜底抓倒置/镜像错误。
4. **不支持或异常场景污染画面**：在进入 Metal 编码前先扫描校验整个 `scene.Ops`（LIFO、`Ref` 范围、旋转裁剪等），不支持场景在触碰 GPU 前返回 false 完整走 CG，无半帧残留。
5. **回滚**：`SetMetalRenderer` 为 opt-in，默认 false。
   删除调用入口即恢复纯 CG 路径，原 `PaintScene` 代码不动。
