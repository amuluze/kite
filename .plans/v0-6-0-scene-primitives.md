# v0.6.0 绘制原语、图像与自定义外观（P2-A）实施 Plan

> 状态: done（2026-12-24 完成 WP1–WP3 代码、测试、基准、6 路变异、实机冒烟与文档收口；提交、PR、tag 与 Release 未获本轮授权，标 `未执行`）
> task-id: v0-6-0-scene-primitives
> 最后更新: 2026-12-24
> 来源: 用户 2026-12-24 要求「按路线图开始实现 v0.6.0」；规格为 `.plans/roadmap-v0-2-v1.md` §3.5 与 §4.4（`Op` 在 v0.6 一次性定好布局、OpKind 只追加、Node 新状态放旁表）。

## 范围与硬约束

- 基线：`main` `cc04b33`（`v0.5.0` 已发布），本机 macOS arm64（Apple M1 Pro），纯 Go、`CGO_ENABLED=0`、零 `import "C"`、零新增第三方依赖（图像解码仅用标准库 `image/png`、`image/jpeg`、`image/gif`）。布局基准 `BenchmarkLayout` 基线 5 次中位 **89,057 ns/op**，0 B/op、0 allocs/op。
- 子代理复核：`reviewer` 模型在 v0.4/v0.5 持续报 429 `Token Plan 用量上限`（Token Plan 外部配额未恢复），本轮不再空耗启动请求；独立子代理复核项按四态如实标 `不可验证`，由主 Agent 自审 + 原生位图像素验证 + 6 路隔离破坏性变异补足。
- 非目标严格不做：Metal/GPU、3D shader、SVG 全规范运行时 XML 解析器（图标预编译为纯 Go `Path`）、视频解码、内阴影（只交付 outer shadow）、网络 URL 直接下载进核心（由应用 `Async` 下载字节后 `LoadImage` 解码）。节点 `.Style()` 外观仍走 v0.3 `StyleWhen` 体系，不造第二套样式机制。
- 安全约束：C 库绝不长期持有 Go 切片指针（`NSData initWithBytes:length:` 同步拷贝像素 + `runtime.Pinner` 保护调用期，`CGDataProviderCreateWithCFData` 持 Foundation 内存，`CGGradientCreateWithColorComponents` 调用期间 Pin 数组）；跨帧 `Scene` 全部平台无关 Go 值与切片，不存 `CGPath`/`CGContext` 指针；Canvas 回调期间禁止 `Signal.Set`（检测到抛带说明的 panic，`Peek` 读取允许）。

## 冻结契约：`Op` / `OpKind` / `Scene` 布局（§4.4 一次性定好，1.0 冻结）

- 既有 `OpKind` 数值 `0..5`（`OpRect`、`OpStrokeRect`、`OpText`、`OpLine`、`OpClip`、`OpUnclip`）原样不动；在末尾**追加**：
  `OpPath = 6`、`OpImage = 7`、`OpShadow = 8`、`OpLinearGradient = 9`、`OpPushLayer = 10`、`OpPopLayer = 11`、`OpPushTransform = 12`、`OpPopTransform = 13`。
- `Op` 既有 11 个字段（`Kind, Rect, Radius, Color, Width, X, Y, X2, Y2, Text, FontSize, FontWeight`）类型与顺序不变；末尾**只追加 3 个通用字段**并冻结（GoDoc 声明 1.0 布局冻结，新 op 专用载荷一律进 `Scene` 表由 `Ref` 索引，不再往 `Op` 加字段）：
  - `Ref int`：类型专用表索引（`OpPath` → 同时索引 `Scene.Paths` 与平行 `Scene.PathStyles`；`OpImage` → `Scene.Images`；`OpLinearGradient` → `Scene.Gradients`；`OpPushTransform` → `Scene.Transforms`）。其他 Op 该值无意义为 0。
  - `Value float64`：通用标量参数（`OpPushLayer` 的不透明度 alpha，生成时 clamp 到 `[0,1]`）。其余 Op 为 0。
  - `LetterSpacing float64`：字符间距（pt，0 为默认字距），供 `OpText` 在绘制时设置字距而不进入 CTLine 缓存 key；文字宽度测量同步加上 `max(0, runeCount-1)*LetterSpacing` 保证排版宽度一致。
- `Scene` 追加切片表：`Paths []Path`、`PathStyles []PathStyle`、`Images []ImageOp`、`Gradients []LinearGradient`、`Shadows []Shadow`、`Transforms []AffineTransform`（`PathStyles` 与 `Paths` 下标一一对应平行切片）。`Engine` 用与 `sceneBufs [2]` 相同的双缓冲方式交替复用这些切片，保持既有场景生命周期契约（上一次 Scene 保持到其后第二次重建调用才覆盖）。
- `api.mdx` 中的 `type Op struct {...}` 与 `type Scene struct {...}` 内联签名同步更新（`check-docs.mjs` 对 struct 字段名与顺序强校验）。

## 平台无关类型与公开签名设计

- **`AffineTransform`（`[a b c d tx ty]` 六参数，映射约定 `x' = a*x + c*y + tx`，`y' = b*x + d*y + ty`）**：
  - `IdentityTransform() AffineTransform`、`Translate(dx, dy float64) AffineTransform`、`Scale(sx, sy float64) AffineTransform`、`Rotate(radians float64) AffineTransform`、`RotateAround(radians, cx, cy float64) AffineTransform`、`ScaleAround(sx, sy, cx, cy float64) AffineTransform`（方法/函数名已核对无冲突，若 `Translate/Scale/Rotate` 包级冲突则带 `Transform` 后缀，写 Plan 实测代码前 grep 确认）。
  - 方法：`(t AffineTransform) Mul(u AffineTransform) AffineTransform`（复合：先施加 `u` 再施加 `t`，即 `t∘u`）、`Inverse() (AffineTransform, bool)`（`|det| < 1e-12` 或 NaN/Inf 返回 false 拒绝奇异矩阵）、`Apply(x, y float64) (float64, float64)`、`ApplyRect(r Rect) Rect`（四角变换后的包围盒，供 AX 与 caret rect）、`IsIdentity() bool`。
  - 绘制 CTM 共轭：后端 CG 坐标为左下原点而 UI 为左上原点，把 UI 矩阵 `M` 共轭为 CG CTM 用矩阵 `C = F·M·F`（`F` 为绕 `viewH/2` 的 Y 翻转）：`a'=a, b'=-b, c'=-c, d'=d, tx'=c*viewH+tx, ty'=viewH*(1-b)-ty`（用纯平移/旋转公式推导并在原生像素与旋转 90° 点击测试中实证）。
- **`Path` 与填充/描边类型**：
  - `type Path struct { cmds []pathCmd }` 不可变值语义（每次构建方法复制切片后追加，分支不串改）：`MoveTo(x,y)`、`LineTo(x,y)`、`QuadTo(cx,cy,x,y)`、`CubicTo(c1x,c1y,c2x,c2y,x,y)`、`Close()`、`Rect(r Rect)`、`Circle(cx,cy,r float64)`（4 段三次贝塞尔精确近似）、`Arc(cx,cy,r,startRad,endRad float64, clockwise ...bool)`（拆成 ≤π/2 的三次贝塞尔段）与 `Empty() bool`、`Contains(x,y float64, rule ...FillRule) bool`（曲线细分折线化后 NonZero 环绕数/EvenOdd 奇偶射线法，纯 Go 可跨平台测试）。
  - `type FillRule uint8`：`FillNonZero`（0，默认）、`FillEvenOdd`；`LineCap`：`CapButt`（0）、`CapRound`、`CapSquare`（映射 CG `CGLineCap` 0/1/2）；`LineJoin`：`JoinMiter`（0）、`JoinRound`、`JoinBevel`（映射 CG 0/1/2）。
  - `type PathStyle struct { FillColor Color; FillRule FillRule; StrokeColor Color; StrokeWidth float64; LineCap LineCap; LineJoin LineJoin; Dash []float64; DashPhase float64 }`：`FillColor.A > 0` 填充，`StrokeWidth > 0 && StrokeColor.A > 0` 描边；若填充用 NonZero 无洞或 EvenOdd，两者同时存在时后端按先填充后描边实现（使用非破坏填充 `CGContextDrawPath` 或 fill 后 `cgAddPath` 重放同一 CGPath 再 stroke）。`Canvas.DrawPath` 拷贝 `Dash` 切片（浅拷贝头部切片前复制元素）保证跨帧路径数据不被外部切片后续改写。
- **`Image`、`ImageView` 与 Fit/Smoothing**：
  - `type Image struct { w, h int; pix []byte }`（内部存 premultiplied RGBA，外部传入 straight-alpha RGBA 字节按 `(c*a+127)/255` 预乘一次后不可变，跨帧共享安全）。`NewImage(width, height int, rgba []byte) (*Image, error)`：宽高 ≤0、`width*height*4 != len(rgba)`（防溢出先用 `int64` 校验）返回 error 不 panic；`LoadImage(r io.Reader) (*Image, error)`：标准库 `image.Decode` 解码 PNG/JPEG/GIF 转 NRGBA 再预乘，解码错误原样返回 error（nil reader 返回 error）。方法 `Width() int`、`Height() int`。
  - `type ImageFit uint8`：`FitContain`（0，默认）、`FitCover`、`FitStretch`、`FitOriginal`；`ImageSmoothing`：`SmoothAuto`（0）、`SmoothLinear`、`SmoothNearest`；`type ImageOp struct { Img *Image; Fit ImageFit; Smoothing ImageSmoothing }`（`OpImage` 的 `Op.Rect` 为目标框、`Op.Radius` 为圆角 clip 半径、`Ref` 索引 `Scene.Images`）。
  - 组件：`ImageView(img *Image) *Node`（`Image` 类型名占用包级标识符，故组件函数命名 `ImageView`，自然宽高取图像 `w×h`、内部用 `Draw` 按节点内容区绘制图像）；`Icon(src any, size ...float64) *Node`（`src` 为 `Path` 时用当前解析后的前景色 `Foreground` 填充绘制并随主题/`.Foreground` 更新，默认 20×20；`src` 为 `*Image` 时默认取图片自然宽高并以 `FitContain` 居中绘制；其他类型构造期 panic 清晰信息；用普通 `kindBox` 走 `Draw` 回调实现，避免污染按钮 click 逻辑）。
- **其他 Scene 载荷**：
  - `type Shadow struct { Color Color; Blur, OffsetX, OffsetY, Spread float64 }`（外阴影；`Spread` 扩展形状矩形，`Blur` 映射 CG shadow blur，`OpShadow` 用 `Op.Rect` 形状框、`Op.Radius` 圆角、`Ref` 索引 `Scene.Shadows`）。
  - `type GradientStop struct { Color Color; Position float64 }`（`Position` 夹取 `[0,1]` 并由 `EffectiveStops()` 返回排序后的只读副本，不足两个 stop 时退化为纯色），`type LinearGradient struct { StartX, StartY, EndX, EndY float64; Stops []GradientStop }`（起止点为 `Op.Rect` 内归一化坐标 `0..1`，`0,0,0,0` 退化全零时按 `(0,0)→(1,0)` 处理），`OpLinearGradient` 用 `Op.Rect` 填充矩形、`Op.Radius` 圆角、`Ref` 索引 `Scene.Gradients`。
- **文本与样式链式**：
  - `LineHeight(h float64) *Node`（设最小多行行高覆盖进 `multiLineHeight` 既有 `max(..., minLH)` 逻辑，存 `inter.lineHeight`）、`LetterSpacing(pt float64) *Node`（存 `inter.letterSpacing`，绘制 `OpText.LetterSpacing` 与测宽 `e.measureTracked` 同步）；`Opacity(v float64) *Node`？路线图 `Opacity(v)` 指 `OpPushLayer` 层透明度——除 Canvas 的 `PushOpacity` 外，为节点提供 `.Opacity(v float64)`（作用于整个子树绘制：`OpPushLayer`/`OpPopLayer` 包裹 `n` 子树，存 `inter.opacity` 默认 1；子树层叠用 `BeginTransparencyLayer`/`EndTransparencyLayer` 保证组透明度）。

## 四链路同步的 Transform 与 hitTest / caret / AX 设计

- 坐标模型事实：Kite 布局计算出的 `n.abs` 与 `n.children[i].abs` 在同一布局坐标空间 `S`；`paintNode` 在节点 `n` 入口若有 `Transform T_n` 就先 `OpPushTransform(T_n)` 再画 `n` 自身背景/文本/子节点最后 `OpPopTransform`，因此 `n.abs` 与所有后代的 `abs` 都处在 **`T_n` 作用前的父空间 `S`**。节点 `n`（含自身变换）的映射矩阵为 `M_n`（根 view 坐标 = `M_n` × `n.abs` 空间坐标），递归关系：
  - 初始 `root`：`M_root = I`（根无 transform）；对每个节点在 `n` 的子树绘制局部空间里，对子节点 `c` 传入矩阵 `M_c = M_n · T_c`（`T_c` 为 `c` 的 transform 或 I）。
  - 逆变换命中：从根往下递归传矩阵 `M`（值传递，零分配）与视图根点 `(vx, vy)`，在节点 `n` 计算局部点 `lp = M_n⁻¹ · (vx, vy)`（其中 `M_n = M_parent · T_n`）：用 `lp` 判断 `n.abs`/`contentRect` 包含关系；递归子节点 `c` 时传入**同一个根点 `(vx,vy)`** 和 `M_c = M_n · T_c`（每个子树独立算自己的逆，数学上严格等价于沿路径级联逆变换，且 `M` 只沿树路径传递无需为兄弟重算逆——只对当前节点存一份 `M_n.Inverse()` 供子节点命中递归使用即可）。奇异矩阵（`Inverse()` 失败）时该子树既跳过交互命中也安全跳过绘制变换（绘制端亦检测非法矩阵不 push）。
  - 命中入口统一改造并共享递归矩阵 helper：`hitNode`（hover/press）、`pointerNodeAt`（`pointer_selection.go`）、`scrollChainAt`（滚轮/滚动条）、`contextMenuNodeAt`、`dropTargetAt`（文件拖放）以及光标查询路径（确认 `CursorKindAt` 内部调用哪个 hit 函数一并走变换版）。滚轮增量本身在变换子树内按原始点路由即可（文档注明缩放下滚轮像素步长按屏幕点计）。
  - 需要具体节点局部坐标的处理点统一先经 `e.viewPointToLocal(n, vx, vy)`（内部沿 `parent` 链或缓存矩阵计算 `M_n` 再 `Inverse`）转换后再调既有函数：文本点击定位 `textIndexAtPoint` 调用处（`moveTextCaretToPoint`、`beginTextMouseSelection`、`beginTextShiftClickSelection`、`dragTextSelectionToPoint`）、`CharacterIndexForPoint`（IME 点查询）、滑块点击/拖动 `setSliderFromPoint` 与 `setSliderValue` 鼠标路径、scrollbar 命中/拖拽（`beginScrollbarDrag`/`updateScrollbarDrag`）、tabs/color picker 等内部坐标命中分支——**统一策略**：在 `HandleMouseDownWithMods`/`HandleMouseMove`/`HandleMouseUp` 把视图事件先按目标节点 `n` 换算出 `(lx,ly)` 用于目标相关的坐标计算，冒泡 `PointerEvent` 的 `LocalX/LocalY` 同样以局部点减 `n.abs` 计算（检查 `makePointerEvent` 现有算法确认一致）。
  - 正向矩阵转换（局部布局坐标 → 根 view 坐标）：提供 `(n *Node) visualMatrix() AffineTransform`（从根到 `n` 依次 `M = M.Mul(T_node)`，最多深度次整数运算、零分配）与 `(e *Engine) mapRectToView(n *Node, r Rect) Rect`。
    - **AX**：`AccessibilitySnapshot` 中 `Bounds: b` 改为 `e.mapRectToView(n, n.Bounds())`（`n` 在变换空间，四角变换取 bbox 后再由后端 `axScreenRect` 转屏幕坐标）。
    - **IME caret 矩形**：`FocusedCaretRect()` 计算完局部 `(x, top, w, h)` 后返回 `e.mapRectToView(n, localRect)`；`CharacterIndexForPoint` 先用 `e.viewPointToLocal` 将 `(x,y)` 转为局部点再走原公式，保证 IME 输入命中同样随变换同步。
  - `Node.Transform(t AffineTransform) *Node` 链式方法（仅非 `kindRoot` 普通节点，传 NaN/Inf 或非有限参数忽略或归一？奇异矩阵允许设置用于测试拒绝行为：绘制跳过或退化处理、命中按规则跳过/用父变换——明确规则：非有限参数 panic 或直接存但 `valid` 标记 false 忽略变换并文档写明忽略非法矩阵；奇异 `det==0` 矩阵绘制不输出变换 push（避免压平后用户看不见也点不到造成幽灵可点区）且命中同样跳过该子树或按父矩阵命中？选择一致规则：**奇异/非有限 Transform 既不应用绘制也不应用命中子树（跳过该子树的绘制与交互，仅背景不透明部分亦不画）或忽略整个变换矩阵**。最简单且无副作用惊吓：**非法/奇异矩阵直接忽略 `Transform`（视为未设置变换），单元测试 `Transform` 奇异输入验证退化忽略且 `Inverse` 返回 false**，在文档写清退化规则——这样绘制与命中仍天然一致，不会产生“看得到点不到”的鬼影！采用此规则。

## 自定义绘制入口（Canvas / Draw / DrawOver / Icon / ImageView）

- 旁表 `nodeInteraction` 增字段：`drawFn, drawOverFn func(*Canvas, Rect)`、`lineHeight, letterSpacing, opacity float64`、`transform AffineTransform`、`transformSet bool`、`pathCache map[string]pathCacheEntry`（记录 `w,h` 与构建出的 `Path`）。普通 Node 零字段膨胀（§4.4）。
- 绘制顺序：节点背景/边框/内建内容 → `Draw`（在子节点之前，或节点自带内容之上）→ 子节点 → `DrawOver`（所有子节点之后）。
  - 为让 `Transform` 包裹整个 `n` 子树（含自身背景），重构 `paintNodeClipped` 为外层包装：检查 `T_n`（有限且 `Inverse` 可逆且非 Identity）→ 往 `Scene.Transforms` append 并发射 `OpPushTransform` → 调内部 `paintNodeBody`（含原早退分支）→ 发射 `OpPopTransform`（用包装函数自然保证任何 return 路径都 pop）。
  - `Opacity(v)`（`0<=v<1` 生效，默认 1 不推层）同样在 `paintNodeClipped` 外层包装发射 `OpPushLayer`/`OpPopLayer`；与 `Transform` 顺序固定先 PushLayer 再 PushTransform、退出反向 Pop，形成良好嵌套栈。
- Canvas 包装节点发射：每次调用 `fn(c, n.contentRect())` 创建栈上小 `Canvas`（无堆逃逸或每个绘制回调仅 1 次小分配），维护本地未配对 push 计数：回调返回时用 `defer` 自动补齐未弹出的 `PopOpacity`/`PopTransform`（保证用户漏 pop 也不破坏后续兄弟节点的状态与栈平衡），对多余 pop（无对应 push）在 `Canvas` 本地深度钳制为 0 忽略。用包级 `paintCallbackDepth int`（或 `canvasCallbackDepth`）在进入用户 `fn` 时 +1、defer -1；在 `Signal.Set`/`Update` 顶部检测 `paintCallbackDepth > 0` 时 panic（文案含 `Draw` 与 `Peek` 提示）。
- `Canvas.CachedPath(key string, build func() Path) Path`：在 `n.inter.pathCache` 按 `key` 存 `{w, h, path}`，节点 `abs.W/H` 未变直接返回缓存的 `Path` 值（零重算），尺寸变化重新调 `build()`。另提供 `Canvas` 便捷方法：`FillRect`、`StrokeRect`、`FillPath`、`StrokePath`、`DrawPath`、`DrawImage`、`FillGradient`、`DrawShadow`、`PushOpacity`、`PopOpacity`、`PushTransform`、`PopTransform`。

## CoreGraphics 后端改造（`internal/macos`）

- 新增纯go C 函数绑定（在 `objc.go` 声明并在 `load()` 用 `purego.RegisterLibFunc` 注册，不新增 `import "C"`）：
  - 状态与层：`cgConcatCTM`（`CGAffineTransform` 48B 结构体按值参数用 RegisterLibFunc，先在原生测试验证 arm64 ABI 传递正确；若有 ABI 问题则用 `unsafe.Pointer` 指向 48B struct 的 trampoline? purego RegisterLibFunc 支持 struct 参数）、`cgSetAlpha`、`cgBeginTransparencyLayer`(`CGContextBeginTransparencyLayer` 参数 ctx, auxiliaryInfo 0)、`cgEndTransparencyLayer`、`cgClip`、`cgSetInterpolationQuality`、`cgSetCharacterSpacing`、`cgSetShadowWithColor`（参数 ctx, CGSize, colorRef uintptr；另设 `cgSetShadow` 可选）、`cgSetBlendMode`（如需）。
  - Path：`cgPathCreateMutable`、`cgPathMoveToPoint`? CGPath C API 用 `CGPathMoveToPoint(path, m, x, y)` / `CGPathAddLineToPoint(path, m, x, y)` / `CGPathAddQuadCurveToPoint(path, m, cx, cy, x, y)` / `CGPathAddCurveToPoint(path, m, c1x, c1y, c2x, c2y, x, y)`（CGPath 是 C 可变结构体非 ObjC，`CGPathMoveToPoint` 导出的符号名确认：`CGPathMoveToPoint` 在 macOS libCG 导出 —— 若符号不可用则改用 `CGPathAddLines` 或先构建 NSBezierPath 再 `bezierPath.CGPath`? 更稳妥零符号风险方案：**用 `NSBezierPath`（AppKit 已在内存）构建路径**：`[NSBezierPath bezierPath]` 后 `moveToPoint:` / `lineToPoint:` / `curveToPoint:controlPoint1:controlPoint2:` / `curveToPoint:controlPoint:` / `closePath`，`CGContextAddPath` 接受 `bezierPath.CGPath` —— 注意 NSBezierPath 是 ObjC 对象非 `CGPathRef` 直接指针！`[NSBezierPath CGPath]` 返回真实 `CGPathRef`（只读借用，NSBezierPath 存活期间有效，画完释放 NSBezierPath）——`CGPathAddCurveToPoint` 和 `CGPathMoveToPoint` 在 CoreGraphics 都是标准导出函数，直接用纯 C `CGPathCreateMutable`/`CGPathMoveToPoint`/`CGPathAddLineToPoint`/`CGPathAddQuadCurveToPoint`/`CGPathAddCurveToPoint`/`CGPathCloseSubpath`/`CGPathAddRoundedRect`/`CGContextAddPath`/`CGContextDrawPath`/`CGContextFillPathWithFillRule`/`CGContextStrokePath`/`CGContextSetLineDash`/`CGContextSetLineJoin`/`CGPathAddEllipseInRect` —— 实现时用 `mustSym` 预检查这些符号在本机 libCG 存在再注册，不存在的名字退回 `Dlsym` 报错前替换。选 C `CGPath*` 系列最直接，之后 `cfRelease(path)` 释放。
  - Gradient：`cgGradientCreate`（`CGGradientCreateWithColorComponents(space, components, locations, count)`）与 `cgContextDrawLinearGradient`（参数 ctx, grad, start, end 为 CGPoint 两参数 float64 对? C `CGPoint` 16 字节 struct 参数用 NSPoint 类型已验证 RegisterLibFunc 可用）、`CGColorSpaceCreateDeviceRGB`（已有在测试里注册过一次，产品代码统一在 `load()` 注册全局一次）。
  - Image：`cgDataProviderCreateWithCFData`、`cgImageCreate`（参数多：width, height, bitsPerComponent, bitsPerPixel, bytesPerRow size_t, colorSpace uintptr, bitmapInfo uint32, provider uintptr, decode nil(0), shouldInterpolate bool/int32? C `bool` 参数 purego 用 bool 或 uint8 —— purego 支持 bool 参数）、`CGContextDrawImage(ctx, rect NSRect, img uintptr)`、`cgSetInterpolationQuality(ctx, quality)`。
- 所有像素坐标、圆角 clip、CTM 共轭都用现有 `toCGRect(r, viewH)` 与推导出的 `C = F·M·F` 公式；`PaintScene` 维护局部 `gstateDepth`（`SaveGState` +1 / `RestoreGState` -1，绝不低于初始基线，遇到无配对 Pop 类操作不弹外层 gstate 而是标记错误）与 `layerDepth`（`BeginTransparencyLayer` +1 / `EndTransparencyLayer` -1），函数末尾检查 `gstateDepth` 回到初始值且 `layerDepth == 0`：若有残留则恢复到初始深度后 `panic`（严格断言栈平衡）；非法越界 pop 也在末尾触发 panic 防止静默吞掉外层状态。顶层原有 `PaintScene` 外层自带的 1 次 `SaveGState/RestoreGState` 保持并把内部计数基准设为 0。
- `OpPath`：从 `Path` 构建 `CGPathRef`（每次使用创建并在画完 `cfRelease`，或加小型 LRU 路径 CGPath 缓存 —— 路线图为防每帧分配只强制 CGImage 缓存；对 `1k path` 基准可做一个按 `Path` 命令内容 hash 的小型 LRU `cgPath` 缓存（上限 256）降低 CGPath 重建开销，记录命中）。填充规则 NonZero → `CGContextDrawPath` 或 fill 用 fillRule 枚举 `kCGPathFill` / `kCGPathEOFill`（`CGContextDrawPath(ctx, mode)` mode 常量：`kCGPathFill=0, kCGPathStroke=1, kCGPathFillStroke=2, kCGPathEOFill=3, kCGPathEOFillStroke=4` —— 直接 `CGContextDrawPath` 一个 mode 同时搞定 fill-only / stroke-only / fill-stroke 与 NonZero/EvenOdd！圆角路径与普通路径统一 `cgAddPath` 进 context 再 `CGContextDrawPath(mode)` 或 `CGContextEOFillPath`）。虚线用 `CGContextSetLineDash(ctx, phase, lengthsPtr, count)`（Pin slice 期间调用）。
- 透明度组（`OpPushLayer`）：先实测验证「在 BeginTransparencyLayer 之前 `cgSaveGState` + `CGContextSetAlpha(ctx, alpha)` 再 `CGContextBeginTransparencyLayer(ctx, 0)`」是否在 CoreGraphics 中使整组以 alpha 合成（像素测试重叠不透明红矩形不二次加深）。若实测不符预期，用已验证能达成组 alpha 的 `CGContextBeginTransparencyLayer` + 设置 group alpha 组合调整，直至重叠区像素与单层透明度混合结果一致。
- `Image` 缓存与绘制：全局带 `sync.Mutex` 的 `cgImageCache`（`map[*ui.Image]*imgCacheEntry` + `lastUsed uint64` 计数时间戳 LRU，上限 `64` 个条目与 `32 MiB` 像素字节预算，超出时循环淘汰 `lastUsed` 最小项并 `cfRelease(cgImage)`），测试可观察 `len(cache)`、累计 `createdCount` / `releasedCount`（确保 `created - released == 当前缓存项数` 零泄漏）；通过 `NSData initWithBytes:length:`（Pin 输入切片，拷贝后立即 Unpin）+ `CGDataProviderCreateWithCFData` + `CGImageCreate`（`kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big` = `4<<12 | 1`，与测试位图格式一致）构建一次后缓存，避免每帧重建。绘制时 `SaveGState` → `clip` 到目标圆角/矩形 → `interpolationQuality` → 局部 Y 翻转矩阵把 CGImage 正立绘入目标 draw rect（用红上蓝下测试图实测像素方向）→ `RestoreGState`。
- CTLine 颜色解耦：`lineKey` 移除 `color`（保留 `text, size, weight`），`makeLine` 不再放入 `NSForegroundColorAttributeName`，`PaintScene` 在 `OpText` 绘制前 `cgSetRGBFillColor` 设置当前填充色；删除无用 `nsColorAttrName` 加载（若确认没有其他文件引用）。测试连续画同色/异色同字符串后 `lineCache` 条目数与 `lineFor` 指针相同且像素颜色随 `op.Color` 改变。

## 验收证据映射（四态：`通过`/`失败`/`未执行`/`不可验证`）

| 验收项 | 证据与命令（2026-12-24 本机 macOS arm64 Apple M1 Pro、Go 1.25.12） | 实测结果与判据 | 结果 |
| --- | --- | --- | --- |
| Scene 结构冻结与纯 Go 值不变量 | `CGO_ENABLED=0 go test ./ui`（含 `TestSceneFrozenLayoutAndOpKinds`、`TestAffineTransform`、`TestPathValueSemanticsAndContains`）；`CGO_ENABLED=0 go test -race ./ui` | `通过`：旧 `OpKind` 0..5 保持不变，新增 8 个连续追加至 6..13；`Op` 尺寸固定，末三字段 `Ref int`/`Value float64`/`LetterSpacing float64` 且不引入 C 指针；透明度夹取 `[0,1]`；自交五芒星 EvenOdd 中心为 false / NonZero 为 true、非矩形/圆弧/三次贝塞尔 `Contains` 准确；`AffineTransform` 乘逆往返误差 <1e-9，奇异与 NaN/Inf `Inverse` 返回 `false` 且节点退化忽略 | `通过` |
| 图像解码与 CGImage 缓存语义 | unit `TestNewImageAndLoadImageDecode` + native `TestImageRoundedClipOrientationAndCoverOverflow`、`TestCGImageCacheBoundsReuseAndRelease`（跑在 `-race` 下也通过） | `通过`：损坏字节、非图像数据、nil reader 返回 error 不 panic；PNG/JPEG/GIF 解码宽高与预乘像素正确；`NewImage` 非正尺寸/长度不符返回 error；圆形/圆角裁剪四角为背景色、`FitCover` 溢出完全裁在目标框内、上红下蓝图像方向正立；缓存不超 64 条目与 32 MiB 预算，LRU 淘汰释放后 `created - released == len(entries)`，重复帧 `cgImageCreate` 零新增 | `通过` |
| Canvas / Draw / DrawOver 与重放限制 | `TestCanvasDrawOrderAutoBalanceAndSignalGuard`、`TestCanvasCachedPathRepaintAndImageFit` | `通过`：绘制顺序为内建/背景 → `Draw` → 子节点 → `DrawOver`（覆盖在子节点之上）；回调内漏配对的 `PushOpacity`/`PushTransform` 自动补齐且回调 panic 也会补齐，`Signal.Set` 在回调内按文案含 `Peek` 的 panic 拒绝而 `Peek` 正常且 `paintCallbackDepth` 无泄漏；`CachedPath` 同尺寸只构建一次、改尺寸重算一次；`Repaint()` 只重绘触发重放；`c.Theme()` 返回节点解析主题 | `通过` |
| Transform 四链路同步（无降级保留导出） | unit `TestTransformHitTestScaleAndTranslation`、`TestTransformRotationCaretAndAccessibilityBounds`、`TestTransformSingularIgnored`、`TestTransformScrollWheelAndSliderLocalCoords` + native `TestTransformNativePixelAndHitMatch` | `通过`：2×/0.5× 缩放、平移、45°/90° 旋转下仅在变换后位置点击触发 `onClick`（旋转角外与原未变换位置不触发），`FocusedCaretRect` 与 `AccessibilitySnapshot.Bounds` 等于 `matrixToView().ApplyRect(...)`，`CharacterIndexForPoint` 与滑块局部命中在缩放后正确；滚轮路由与点击局部点在缩放容器内生效；原生位图上绘制后的按钮位置与点击命中位置一致、原位置无绘制残影。四链路全部同步，`Transform` 按路线图正式保留导出，无需降级。 | `通过` |
| 原生像素测试（CoreGraphics bitmap） | `CGO_ENABLED=0 go test -count=1 ./internal/macos`（`scene_primitives_test.go` 全组） | `通过`：渐变两端点与中段颜色、外阴影形状外 alpha 扩散且后续矩形无残留阴影、圆角与 Cover 裁剪、Path 像素与 `Contains` 网格采样一致、`PushLayer(0.5)` 重叠区 alpha 与单层一致（组透明度生效）、`OpText` 双色共享同一 `CTLine` 缓存指针且红色像素数显著大于 0、漏 push/多余 pop/交叉 pop 全部触发断言 panic 且恢复后像素不被污染 | `通过` |
| 性能与 CGImage 复用 | `BenchmarkPaintSceneRich`（`-count=5`）与 `BenchmarkLayout`（基线 `cc04b33` 5 次 vs 收口 5 次） | `通过`：Rich 稳态 5 次中位数 `11,609,293 ns/op`（≈11.61 ms/帧，CPU 软件位图上下文 1280×800 下 1,000 Path + 100 Image），`534,447 B/op, 23,327 allocs/op`（分配来自 purego `RegisterLibFunc` 按值浮点/结构体参数装箱；C 端 `CGImage` 与 `CGPath` 按缓存命中复用，`BenchmarkPaintSceneRich` 内建 `createdBefore == createdAfter` 断言确认稳态零 `CGImage` 重建）；`BenchmarkLayout` 基线中位数 `89,057 ns/op` → 收口 `91,535 ns/op`（`+2.78%`，预算 ≤20%，`0 allocs/op` 不变） | `通过` |
| 6 路 `ovnfs` 隔离语义破坏性变异 | 6 个独立 checkout 注入可编译语义改动并定向跑测试（日志 `/tmp/v06-mut-v06mut{1..6}.log`），验证后全部 `ovnfs rm` | `通过`：① 命中跳过逆矩阵、② 去 CoreText 上下文取色属性、③ LRU 淘汰漏 `cfRelease`、④ `mismatched && len(stack)>0` 漏检未闭合 push、⑤ EvenOdd 分支失效、⑥ 非圆角图片漏 `FitCover` 溢出裁剪——6/6 全部编译通过并各自在目标测试断言处失败（非语法/编译错误），其余未列 checkout 未触碰 | `通过` |
| 实机窗口、全量 Go 门禁与交叉构建 | 最终一次 Go 改动后执行：gofmt、零 `import "C"`、`CGO_ENABLED=0 go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race ./ui`、`internal/macos` 原生像素+主线程冒烟 `-race`、`darwin/arm64`/`linux/amd64`/`windows/amd64` 交叉构建；`CGO_ENABLED=0` 构建 `gallery` 二进制实机启动 4s | `通过`：全部门禁退出码 0（含原生主线程隐藏窗口冒烟中携带 6 类新绘制原语与漏配平 PushTransform 自动补齐）。`gallery` 实机窗口存活 4s 无崩溃、stderr 0 字节后 `SIGTERM` 终止，产物 `CGO_ENABLED=0`。可见窗口逐像素肉眼人工巡检与第三方输入法/VoiceOver 人工交互本轮 `未执行` / `不可验证`（已有原生位图像素断言与 AX 快照断言覆盖）。 | `通过` |
| 文档站门禁与文档示例执行 | `cd website && bun run doc:check`（最后一次编辑后复跑确认）；`GOPROXY=off` 临时 module（`replace` 本仓库）执行 3 段新文档代码块；脚本反查全部新增导出符号名在文档可检索 | `通过`：门禁自测 9 pass / 0 fail，40 内容页、39 sidebar、26 组件页、9 指南，460 函数签名与 20 struct 对账一致，41 构建 HTML 页面，3356 链接 0 缺失/0 无效锚点；3 段代码块实跑全部退出码 0；反查 0 缺失 | `通过` |
| 外部 reviewer 子代理独立评审 | v0.4/v0.5 尝试均因模型配额返回 HTTP 429 `Token Plan 用量上限`；本轮未再消耗轮次重复触发已知配额墙 | `不可验证`：外部子模型独立评审受套餐配额限制不可用；已以主代理 TDD + 多轮变异测试 + 原生像素与栈平衡断言 + 全量 race/交叉门禁补偿验证 | `不可验证` |
| 远端 PR/CI/tag/Release | 本轮指令仅实现 v0.6.0，未授权 git commit/push/PR/tag/Release | 所有本地改动保留在工作树中，远端未执行任何写操作 | `未执行`（未授权） |

## Release notes 草稿（供后续发布流程复用）

### 新增：路径、图像与自定义外观（P2-A）

- **绘制原语**：`Path` 纯 Go 不可变值构建器（`MoveTo`/`LineTo`/`QuadTo`/`CubicTo`/`Arc`/`Circle`/`Rect`/`Close`），支持 NonZero/EvenOdd 填充、线帽/连接/虚线描边与纯 Go `Contains(x, y, rule)` 精确命中；`Image` 句柄由 `NewImage(width, height, rgba)` 或标准库 `LoadImage(r io.Reader)`（PNG/JPEG/GIF，损坏输入返回 error 不 panic）创建；支持外阴影 `Shadow`（含模糊半径与扩散）与 `LinearGradient` 多色渐变。
- **图像组件与图标**：新增 `Icon(src, size...)`（`Path` 图标随节点 `Foreground` 与主题令牌着色，`src` 也可为 `*Image`）与 `ImageView(img)`（支持 `FitContain`/`FitCover`/`FitStretch`/`FitOriginal`、圆角裁剪与 `Smoothing` 插值控制）。后端 `CGImage` 缓存按 64 条目 / 32 MiB 有界 LRU 淘汰并正确释放句柄，稳态帧不重复创建原生位图。网络 URL 图片与运行时 SVG 解析明确不在核心范围。
- **自定义绘制与状态**：节点 `.Draw` / `.DrawOver` 接收平台无关 `Canvas`（不暴露 `CGContext`），支持 `CachedPath` 按尺寸缓存几何与 `Repaint()` 只重绘不重排；绘制回调内禁止 `Signal.Set`（会 panic），请用 `Peek()` 配合外层 `Effect` 调用 `Repaint()`。`Canvas` 会自动配平回调内未弹出的 `PushOpacity` / `PushTransform`；后端 `PaintScene` 对 `Scene.Ops` 的未闭合/错序 push-pop 在断言 panic 前先恢复干净图形状态。
- **变换、透明度与文字外观**：`Node.Transform` 与纯 Go `AffineTransform`（`Translate`/`Scale`/`Rotate` 及绕点变体）在绘制、`hitTest`/滚轮与滑块交互、`FocusedCaretRect`/IME 坐标和 AX `Bounds` 四链路同步生效（奇异/非有限矩阵忽略为恒等）。`Node.Opacity` 与 `Canvas.PushOpacity` 使用 CoreGraphics transparency group 做整棵子树组透明度混合，重叠区域不会二次加深。`LineHeight` 与 `LetterSpacing` 支持多行行高覆盖与字距（Wrap 折行断点当前不计额外字距，TextArea 内不应用字距）。

### 兼容性、性能与迁移说明

- `Op` 与 `Scene` 布局在 v0.6 按路线图一次冻结：既有字段顺序与旧 `OpKind` 0..5 不变，仅末尾追加 `Ref`、`Value`、`LetterSpacing` 与 `Scene` 类型表切片（`Paths`/`PathStyles`/`Images`/`Gradients`/`Shadows`/`Transforms`）。自行构造 `Scene` 或 `Op` 的外部代码若按位置构造结构体字面量需改为字段名初始化；`Scene` 及其切片遵循 `Engine.Scene` 双缓冲生命周期（再连续重建两次后即可能被覆盖，需长期持有请拷贝切片）。
- `CTLine` 缓存键移除 `Color`：同一文本/字号/字重不同颜色共享同一个 `CTLine` 缓存项，前景色在绘制时通过上下文填充色施加。图像组件构造函数命名为 `ImageView`（避免与位图句柄类型 `Image` 冲突）。
- 参考机（Apple M1 Pro，CPU 软件位图上下文 1280×800）`BenchmarkLayout` 中位数相对基线变化 +2.78%（`0 allocs/op` 不变）；`BenchmarkPaintSceneRich`（1000 Path + 100 Image）稳态中位约 11.61 ms/帧，`CGImage` 每帧重建数为 0（断言保证）。

## 实施顺序（6 步）

1. WP1a 平台无关类型与 Scene 表扩展：先写 `OpKind` 数值、`Path.Contains`（自交星形 EvenOdd/NonZero）、`AffineTransform` 可逆与奇异矩阵、渐变 stops clamp、`NewImage`/`LoadImage` 正常与错误路径 RED 测试；再实现类型与纯 Go 算法。检查：纯 Go 测试 `-race` 通过。
2. WP1b/WP2 Transform 四链路 + Canvas 自定义绘制 + Icon/ImageView/Opacity/LineHeight/LetterSpacing：先写 Canvas 平衡与禁写信号测试、Transform 缩放/旋转命中与 caret/AX 四链路测试 RED；再实现矩阵递归命中与局部点映射、`paintNodeClipped` 包装层、`Draw`/`DrawOver`/`CachedPath`/各 `Canvas` 方法、`Icon`/`ImageView` 与文字属性。检查：ui 相关测试与既有布局/点击测试全绿（`BenchmarkLayout` 无回归）。
3. WP3 原生 CoreGraphics 绘制与 CTLine/图片缓存：注册缺失 C 函数并扩展 `PaintScene` 新 Op 与严格栈深度断言；改 CTLine 去颜色属性、绘制时设填充色；实现图片 LRU 缓存。先写位图像素测试与缓存/栈平衡断言测试 RED（或先补符号绑定验证小步跑通再跑像素 RED）。检查：全部原生像素测试与既有像素测试全绿。
4. 原生四链路与性能验证：原生像素验证变换后按钮绘制位置与 `Tester`/Engine 点击位置一致、`FocusedCaretRect`/`AX Bounds` 一致；写并跑 `BenchmarkPaintSceneRich`（1k path + 100 image）及 CGImage 零每帧重建断言，复测 `BenchmarkLayout` 预算。检查：达标并记录数字。
5. 自审、6 路 `ovnfs` 破坏性变异、全量无 cgo/race/交叉构建门禁；修复全部失败项。检查：所有适用项真实证据齐全。
6. 文档与版本收口：`api.mdx`（Op/Scene struct 精确同步 + 全部新符号与方法）、`components/icon.md`、`components/image-view.md` 新页（sidebar、`components.mdx`、`docs.mdx` 不需要组件页在 docs.mdx，只组件目录）、`custom-components.md` 自定义绘制 Canvas 指南、`components/textarea.md`/`text.md`/`wrap.md` 的 `LineHeight`/`LetterSpacing`、`README.md`/`AGENTS.md`/`getting-started.md` 版本 `v0.6.0`、文档代码块临时 module 实跑、`bun run doc:check`。检查：`doc:check` 退出 0，Plan 改 `done`，远端未授权项标 `未执行`。

## 风险与回滚 / 幂等语义

- **Op/Scene 布局一次冻结做错后返工代价大**：`Op` 仅追加 `Ref int, Value float64, LetterSpacing float64` 三个通用字段（新 OpKind 由 `Ref` 查表，未来扩展类型表或子表索引而无需改 `Op` 尺寸）；表切片全部走与 `Ops` 相同的 `[2]` 双缓冲，防止前一场景被下一帧静默改写。
- **变换矩阵坐标系/ABI 错位**：所有变换在 `ui` 用纯 Go 矩阵数学与单元测试先验证 `Mul`/`Inverse`/`ApplyRect`；CG 端 CTM 严格使用左下原点共轭公式 `F·M·F`，并通过 90° 旋转与平移像素测试锁定；`CGAffineTransform` 按值传参在首个原生测试即验证，若 purego 结构体传参异常立即改用 6 次 `CGContextConcatCTM` 分解等价矩阵（`T(tx,ty)·M·T` 分解为先 Translate 再 Concat 两个固定轴缩放? 标准任意 2x2 可用两个 `CGContextConcatCTM`? 不行，但可用纯 C 函数 `CGAffineTransformMake(a,b,c,d,tx,ty)` —— libCG 导出 `CGAffineTransformMake` 返回 `CGAffineTransform` 结构体 48B 返回值在 arm64/x86_64 结构体返回规则不同；也可直接在 Go 构造 48B 字节 buffer 调用 `CGContextConcatCTM` 通过 `unsafe.Pointer`？C 函数参数是值不是指针；若 purego 48B struct 传参有 ABI 差异，备选方案用 `CGContextTranslateCTM` + `CGContextScaleCTM` + `CGContextRotateCTM` 组合覆盖旋转/缩放/平移/剪切矩阵分解（任意 2x2 可分解 `U·S·R`? 用 QR 分解把矩阵分解成平移·旋转·缩放·正交旋转四个基本 CG 调用，避免 48B 结构体跨 FFI 传参——可作为立即回退）。）
- **透明度层与 CoreGraphics 栈不平衡泄漏**：`PaintScene` 记录独立 `gstateDepth` 与 `layerDepth`，任何 Pop 不越界弹外层；用户 Canvas 漏 pop 自动补齐，恶意多余 pop 在 Canvas 侧钳制；`PaintScene` 结束时恢复残余状态并 panic 保证测试立刻暴露。
- **图片缓存持有内存/句柄泄漏或 GC 指针逃逸**：像素经 `NSData` 拷贝进 Foundation 内存 + `runtime.Pinner` 保护同步调用期，绝不把 Go 切片裸指针交给异步 C 持有；LRU 条目与字节双上限淘汰并逐一 `cfRelease`（测试断言累计创建减释放等于存活缓存项数）。
- **回滚/幂等**：旧 Op 绘制分支语义不变；新能力全部由显式 op/链式方法触发（未调用 Draw/Transform/新组件的既有界面 Scene 输出零变化）；`Transform` 奇异输入统一忽略，图像/路径无效参数返回 error 或跳过绘制不 panic 主线程。
