# P4 纯 purego Metal 渲染后端 Task Spec

> task-id: metal-gpu-p4
> 状态: done
> 来源: 用户 2026-12-30 指令「继续按方案推进 P4 纯 purego Metal 渲染优化」，依据 `website/src/content/docs/docs/performance.md`「后续路线 P4」契约推进。

## 现状与已验证前提

- 当前 `ui.Scene` 仅由 CoreGraphics 消费（`PaintScene` + `RetainedPainter` 局部重绘）；窗口默认 16ms 已被 P3 的 `CVDisplayLink` 取代。
- 已用一次性 purego 探针实机验证：`MTLCreateSystemDefaultDevice`（Apple M1 Pro）、MSL 源码 `newLibraryWithSource:options:error:` 运行时编译、`MTLRenderPipelineState` 创建、`MTLTexture` `replaceRegion`/`getBytes`（带 `MTLRegion` 结构体参数经 `purego.RegisterFunc` 预绑定）及离屏三角形渲染回读全部正确（BGRA 字节精确匹配）。

## 范围与验收

1. **纯 purego Metal 渲染器 `internal/macos/MetalRenderer`（不改 `Scene`/`Op` 布局与 `PaintScene` 签名）**
   - 全部经 `Metal.framework`/`QuartzCore.framework` + ObjC runtime（`send` 整数 `SyscallN` 与一次性预绑定 `RegisterFunc` 结构体调用），禁止 `import "C"`、`.m`、`.metallib` 或依赖 `xcrun metal`。MSL 源码内嵌 Go 字符串，启动一次 `newLibraryWithSource` 编译并按 device 缓存管线。
   - 统一共享缓冲 `MTLResourceStorageModeShared`：预分配 3 槽 `MTLBuffer` 实例环形缓冲，`MTLBuffer.contents()` 指针在 Go 侧用 `unsafe.Slice` 直写实例数组（图元零 FFI）；每槽绑定最近提交的 `MTLCommandBuffer`（retain/release 配平），槽位复用前非阻塞查 `status`，未完成时 `waitUntilCompleted` 等 3 帧前的最旧缓冲。返回 `close()` 幂等释放全部缓冲、管线、纹理与池。
   - 图元与状态支持（SDF/实例化/纹理批）：
     - `OpRect`/`OpStrokeRect`（SDF 圆角填充与中心描边、AA 用 `fwidth`）、`OpLine`（屏幕空间圆头胶囊 SDF，与 CG 默认 round cap 一致）。
     - `OpText`/`OpTextMono`：保留 CoreText `lineForMode` 塑形，cache miss 时以 CoreText 画白不透明前景到物理像素 CGBitmap，按 alpha 墨盒裁切——若像素满足 `R==G==B==A`（预乘白掩码）存 **`R8Unorm` 单色掩码纹理**并由实例色着色（**换色零重光栅化**），否则（彩色 emoji）存 **`BGRA8Unorm` 原色纹理**。位置按墨盒相对基线物理像素精确对齐，纹理缓存放 `lruCache` 淘汰即 `release`。测试验收：同一文字连续换 8 种颜色渲染，光栅化计数只 +1，8 次输出颜色各不相同的清晰文字；文字墨量/重心与 CG 参考匹配（重心偏差 ≤1px、墨量差 <3%）；emoji 若系统具备彩色字体则走 BGRA 路径。
     - `OpLinearGradient`（`EffectiveStops` 预乘色烘成 256×1 `BGRA8Unorm` 1D LUT 纹理缓存 + 圆角裁切 shader，沿 `Start/End` 归一化轴向插值，clamp 边缘延伸）、`OpShadow`（解析 SDF 圆角阴影 fragment shader 代替 CPU 高斯模糊，内圈黑色不透明剪影与 CG `drawShadowOp` 对齐，允许阴影外圈与 CG 模糊分布存在差异并单独记录）。
     - `OpImage`（`PremultipliedRGBA` 上传 `BGRA8Unorm` 或 `RGBA8Unorm` 纹理 LRU，`Fit` 目标框 `DrawRect` + `Radius` 圆角裁切 + 线性/最近邻采样）。
     - `OpClip`/`OpUnclip`（硬件 `setScissorRect` 交集裁剪栈，限物理像素非负边界；含非轴对齐旋转裁剪框的场景走整体 CG 回退以保证像素等价）、`OpPushTransform`/`OpPopTransform`（CPU 仿射栈左乘组合，实例四角由 shader 按仿射映射并保留局部坐标做 SDF，支持平移/缩放/旋转/斜切）。
     - `OpPushLayer`/`OpPopLayer` 组透明度：真实离屏 `MTLTexture` 渲染目标池 + 子组先在离屏目标渲染（透明清屏）再作为纹理以组 `alpha` 合成 quad 绘回父目标，层内重叠图形不会相互穿透重复混色；`Trim()` 释放池内全部离屏目标纹理并可在后续帧继续正常渲染。
     - LIFO 栈严格校验（Clip/Layer/Transform 匹配，拒绝越界 `Ref` 与 NaN/Inf 变换），异常或未来未知 `OpKind` 一律返回不支持 → **回退既有 CG `PaintScene`/`RetainedPainter`**。
2. **窗口集成与公开 opt-in API（`app` 纯增量 +1 方法，G8 1768 → 1769）**
   - `internal/macos.Window.SetMetalRendererEnabled(bool) bool`：创建 `CAMetalLayer` 承载的独立子视图（覆写 `hitTest:` 返回 nil 不拦截输入，鼠标/AX 仍走原 `KiteView`）， Metal 帧成功时显示该层并异步 `presentDrawable`+`commit`（不 `waitUntilCompleted`），失败时隐藏 Metal 视图并走原 `drawRect` CG 绘制。`Window.forget()` 先释放 Metal 渲染器与子视图/layer。
   - `(*app.Window).SetMetalRenderer(enabled bool) bool`（darwin 实现调用 native，非 darwin 桩返回 false）：公开方法（纯增量 G8 **1768 → 1769**，快照比对证明恰 +1 项 0 删改）；默认仍为 CG。若窗口处于隐藏/最小化则不提交 Metal 帧。
3. **基准、像素、原生实机与静态门禁验收**
   - 像素测试（`CGO_ENABLED=0 go test`）：纯色/圆角/描边/半透明/缩放（1x、1.25x、2x）对比 CG 参考（边缘 AA 容差内 ≥98.5% 像素通道差 ≤6，内部非 AA 区均值差 <2）；变换与嵌套裁剪；图像 Fit 与圆角；渐变容差；组透明度验证层内重叠不重复混色且 `Trim()` 释放池纹理后可复用；不支持/非法 LIFO 场景 `Render` 返回 false 且窗口自动回退 CG 正常绘制。
   - 性能与节奏（Apple M1 Pro 实机测量）：2000 节点级场景整窗 Metal **CPU 提交耗时**实测（不含 GPU 等待；目标 `<1ms`，如实报告实测均值/p95），与 CG `PaintScene` 对比；带 `OpShadow` 场景对比 CG 阴影耗时；报告实测数字，不达标则如实写实际值不篡改判据。
   - 生命周期与资源：原生主线程窗口开启 Metal 连续高频更新 60 帧 + 回退帧 + 关闭，`-race` 通过；关闭后 `Window`/`View` 注册表与 Metal 缓冲/池无残留；`otool -L` 检查编译产物无额外 cgo 依赖（二进制本身 `CGO_ENABLED=0`）。
   - 视觉与实机呈现：生成 Metal 渲染的丰富场景 PNG（卡片/渐变/阴影/图标 path/文字/圆角按钮）并用图像读取目视检查无翻转、无错位、文字锐利；原生 `NSWindow` 开启 Metal 在屏幕上出非空白帧并验证 `Close` 释放。G8 更新后 `api.mdx`/`api-freeze.json`/窗口文档/`performance.md`/`website/README.md` 同步，`npm run doc:check` 退出码 0。

## 非目标

- 不做 earcut 路径三角化 mesh 渲染器（`OpPath` 首批按路线图用 CoreGraphics 光栅化进路径纹理 LRU 缓存后作为纹理 quad 绘制，像素与 CG 一致；Path 的 `Bounds()` 用于外扩描边/阴影余量定位光栅化矩形，变换后的 path 在同一纹理上由实例变换映射）。
- 不改变默认后端（不开启 opt-in 时仍是 CoreGraphics + RetainedPainter，既有全部像素 golden 不变）。
- 不接 Metal 到 P3 的 `CVDisplayLink` 之外的新增后台渲染线程（渲染提交仍在主线程，CPU 逻辑线程契约不变）。
- 不在本轮跑完整 2h 交互 soak（长时 soak 单独评估并如实标 `未执行`）；不做 macOS <12 外平台 Metal 支持。

## Domain Spec 同步说明

- 不触碰组件分层 Domain Spec；`app` 纯增量 `SetMetalRenderer` 方法属 minor 允许新增，`api-freeze.json`、`api.mdx` 与 `stability.md` 同步。

## 验证

- `CGO_ENABLED=0 go test -race ./internal/macos ./app ./ui`、`CGO_ENABLED=0 go test ./... -count=1`、build/vet、darwin/arm64 与 linux/windows 交叉 `build` 与交叉 `go vet ./app`；产物 `otool -L` 与 `go version -m` 核验 `CGO_ENABLED=0`；`cd website && npm run doc:check`。

## 完成记录（2026-12-30）

- 全 15 个既有 `OpKind` 均在 Metal 管线支持（`OpPath` 按路线首批走 CoreGraphics 光栅化纹理缓存），组透明度走池化离屏 FBO + alpha 合成并支持 `Trim()`，文字走 CoreText 黑字白底提取精确 R8 掩码（换色 0 重光栅化）与 emoji BGRA 双模式；不支持/非法 LIFO/旋转 clip 自动回退 CG。`(*app.Window).SetMetalRenderer` opt-in 已接线并在 `forget()` 完整释放。
- G8 快照比对：1768 → 1769，新增恰 `github.com/amuluze/kite/app|method|*Window.SetMetalRenderer` 1 项，removed=0、changed=0；`api.mdx` 已重生成，`AGENTS.md`/`stability.md`/`programming-model.md`/`performance.md` 已同步。
- 实测（Apple M1 Pro）：4401 Ops 场景纯 CPU 实例命令构建 0.462 ms（满足 <1ms 目标）；200 阴影场景 Metal 1.05 ms vs CG 14.08 ms（13.4×）；文字 scale 1/2 匹配 99.05%/99.42%；组重叠不双重混色。3 处变异全部抓出并恢复。
- 验证中额外发现并修复两处系统/工程细节：`CVDisplayLinkCreateWithActiveCGDisplays` 在部分系统状态下返回 `-6661`（`kCVReturnInvalidArgument`），改为优先按显式 `CGMainDisplayID`/`CGDirectDisplayID` 创建（重试与回退保留），`-race` 与原生冒烟恢复稳定；Metal 纹理 CPU 上传按 256 字节行跨度对齐填充。完整门禁与最终 `doc:check` 见最终回复与 `website/README.md` 记录。
