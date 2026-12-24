---
title: 架构与边界
description: ui 场景层、purego AppKit 后端与无 cgo 约束。
---

Kite 由一个小型平台无关 UI 层和一个 macOS 原生后端组成。它吸收 MyGo 1.0 的“视图只运行一次 + 信号”模型与 Viva 的类型化组件、主题 token 和 CPU 兜底绘制思路，目标是在 `CGO_ENABLED=0` 下交付单个原生可执行文件。

## 分层

```text
应用 main
  │
  ├─ kite（module github.com/amuluze/kite）
  │    ├─ Config / App / Window / Run / App.SetMenu
  │    └─ 绑定 ui.Engine 与 internal/macos.Window；根 menu.go 声明 Menu 并将 MenuItem 别名为 ui.MenuItem
  │
  ├─ ui（平台无关，可独立测试）
  │    ├─ reactive     Signal / Memo / Effect / Bind / Batch
  │    ├─ binding.go   StringValue / BoolValue / NumberValue / ColorValue
  │    ├─ element.go   Node 树、Children 构建上下文、Show / Each / Scroll 容器
  │    ├─ widgets.go   Column / Row / Stack / Center / Scroll / Text / Wrap / Button / TextInput ...
  │    ├─ style.go     Attr、链式样式、Dim / AlignMode / JustifyMode
  │    ├─ theme.go     Light / Dark 语义 token、ThemeColor 令牌、运行时主题广播
  │    ├─ layout.go    measure（自然尺寸）→ place（绝对坐标）
  │    ├─ paint.go     Scene 绘制列表（OpRect / OpStrokeRect / OpLine / OpText）
  │    ├─ text.go      TextMeasurer 接口与启发式兜底
  │    └─ engine.go    命中测试、焦点、输入、场景构建
  │
  └─ internal/macos（darwin && !ios）
       ├─ objc.go      purego、Objective-C runtime、msgSend 包装
       ├─ app.go       NSApplication / NSWindow / KiteAppDelegate（含菜单动作路由）
       ├─ menu.go      AppKit NSMenu / NSMenuItem 构建、快捷键掩码与 tag 回调表
       ├─ alert.go     AppKit NSAlert 配置、runModal 与按钮下标映射
       ├─ dialog.go    AppKit NSOpenPanel / NSSavePanel 配置、扩展名过滤、runModal 与 URL 路径提取
       ├─ view.go      KiteView：左/右键鼠标、滚轮 / 键盘 / drawRect 回调
       ├─ paint.go     CoreGraphics + CoreText 绘制 Scene
       └─ text.go      CoreText 文本度量
```

`ui` 不导入任何 macOS 包；`internal/macos` 只依赖 `purego`、系统框架与 `ui` 的公开类型（`Scene`、`KeyEvent`、`Color`、`FontWeight`、`TextMetrics`）。第三方无法导入 `internal/macos`，自定义后端可以直接实现 `ui.TextMeasurer` 并消费 `ui.Scene`。

打包与分发工具链独立于运行时：`internal/bundle`（纯 Go 标准库）与 `cmd/kite` 只在构建/发布机器上运行，通过 `os/exec` 调用 Go 工具链（强制 `CGO_ENABLED=0`）生成二进制、合并自定义 XML `Info.plist`（含 `NSHighResolutionCapable=true` 与默认 `LSMinimumSystemVersion=12.0`），在 staging 目录完成 `codesign`（支持 hardened runtime、entitlements 与 timestamp）与 `codesign --verify --deep --strict` 后用同文件系统 rename+备份回滚替换 `.app`；`kite dmg` 生成含 `/Applications` 链接的 HFS+/APFS DMG，`kite notarize` 调 `xcrun notarytool`/`stapler`/`spctl` 做非明文密码的有界公证 staple，受保护的 `.github/workflows/release.yml` 负责签名分发。它们不会链接进最终应用，也不给应用引入 cgo。

## 响应式模型

- **Signal** 持有值、相等函数与订阅者集合。`Set` 用相等函数判断值是否变化，不同才通知订阅它的计算。
- **Memo** 是带缓存的惰性计算：没有读者时依赖变化只标脏、不主动重算；有读者时在 flush 中重算，只有结果变化才唤醒下游。
- **Effect / Bind** 立即运行并收集读取过的 Signal / Memo；依赖变化时进入队列，由同步 `flush` 统一执行。`Bind` 的 write 以 untracked 方式运行，不跟随 write 中读取的值；计算运行期间产生的写入延后到当前计算结束再通知下游。
- **Batch** 通过延迟队列刷新合并多次写入；`Signal.Set` 在批次外会立即刷新。
- **Owner 与 run scope**：静态分支与 `Show`/`Each` 拥有 owner 树，每个 Effect/Memo 拥有内嵌的持久 life scope 与每次执行复用的 run scope。Effect 重跑前清空上一轮 run scope 中的子 Effect/Memo 与 `OnCleanup` 回调；`Show` 切换或 `Each` 行移除释放对应子 owner；`Effect.Stop` 或窗口关闭/`Engine.Close()` 释放整棵计算 owner 并注销窗口唤醒回调。公开 `OnCleanup(fn)` 注册到当前 owner（无 active owner 时非 nil 回调 panic），全部清理均被尝试执行后再传播首个 panic。
- **UI 线程投递**：`ui.Post(fn)` 与 `Engine.Post(fn)` 使用互斥保护的进程级 FIFO 队列，可从任意 goroutine 调用且不内联执行；`Scene`、输入处理、`Tester.Pump` 与原生主线程唤醒都会排空队列。`Signal` 自身仍保持单线程语义，后台更新应通过 `Post` 提交。

响应式绑定直接更新节点字段并标记失效：布局、文本或结构变化沿节点到根的路径设置 `layoutDirty`/`measureDirty`、引擎 `layoutDirty` 与 `paintDirty`，并调用 `Invalidate`；颜色、圆角、禁用等纯绘制样式只设置 `paintDirty` 并调用 `Invalidate`。绑定不重建节点树，因此视图函数不会再次运行。

主题切换使用同一机制：`ui.SetTheme` 更新全局默认并通过弱引用注册表广播到存活引擎，`Engine.SetTheme` 只切换单个引擎；引擎遍历现有节点重算默认色与 `ThemeColor` 语义令牌，显式 `Color` 覆盖保留，仅标记 `paintDirty`。macOS 后端通过 `viewDidChangeEffectiveAppearance` 驱动 `kite.Config.ThemeMode` 的自动明暗切换。

## 布局与场景

引擎在 `Scene(width, height, scale)` 时按需执行：

1. `ensureBuilt()`：首次调用时运行视图函数，创建 `Node` 树并挂到合成根节点。
2. `ensureLayout()`：仅当引擎 `layoutDirty` 时执行增量布局。`Show`/`Each` 作为布局透明片段在 `layoutChildren` 中展平为父容器直接子项（保持原节点与 parent 链不变，并同步片段并集 `Bounds`），因此子项直接参与父主轴、对齐和 Gap；`placeTree` 只进入 `layoutDirty` 或分配矩形发生变化的节点，`measure` 用 `measureDirty`、约束尺寸与测量器 epoch 校验缓存，`placeChildren` 仅重排脏路径，纯位置变化通过子树平移更新绝对坐标；结构变化（`Show`/`Each`）会把祖先路径标脏。文本测量通过 `TextMeasurer`；原生后端使用 CoreText，Tester 使用确定性启发式度量。
3. `buildScene()`：仅当 `paintDirty` 时深度优先遍历节点，把背景、圆角、边框、文本、滑块、复选框与分隔线转换为 `ui.Op` 列表。没有变化时 `Scene` 直接复用上次结果；重建时场景坐标以点为单位、原点在左上角，引擎交替复用两块 `[]Op` 缓冲，稳态下重建不分配新的绘制列表，上一帧场景在本次重建后仍可读取。

场景操作：`OpRect`（填充圆角矩形）、`OpStrokeRect`（描边圆角矩形）、`OpLine`（线段与光标）、`OpText`（基线文本）、`OpClip`（保存状态并与 `Rect` 相交裁剪）与 `OpUnclip`（恢复匹配的保存状态）。原生后端不需要理解控件语义，只按顺序绘制；`OpClip`/`OpUnclip` 必须成对出现。

## macOS 原生后端

- **加载**：`purego.Dlopen` 打开 Foundation、AppKit、CoreGraphics、CoreText 与 CoreFoundation；`purego.RegisterLibFunc` 绑定 C 函数；`objc_msgSend` 通过 `purego.SyscallN` 调用。
- **类注册**：`objc.RegisterClass` 动态注册 `KiteView`（NSView 子类）与 `KiteAppDelegate`（NSApplicationDelegate / NSWindowDelegate），方法回调由 purego 生成 trampoline。
- **窗口**：`NSApplication sharedApplication` + Regular 激活策略；`NSWindow` 内容视图为 `KiteView`，设置 `Titled / Closable / Miniaturizable` 与可选 `Resizable`，支持 `contentMinSize` 与 `MinWidth`/`MinHeight` 尺寸夹取。关闭生命周期：`NSWindowDelegate` 的 `windowShouldClose:` 以 `closing` 原子标志防重入并转发 `Config.OnShouldClose`（返回 false 取消用户关闭）；`windowWillClose:` 原子设置 `closed`、关闭 `ui.Engine`、移除注册表引用并在主运行循环下一轮释放原生 window/view，同时触发一次 `Config.OnClosed`。`TitleBarStyle` 为 `TitleBarHidden` 时在 `styleMask` 中加入 `NSWindowStyleMaskFullSizeContentView` 并设置 `titleVisibility = NSWindowTitleHidden`、`titlebarAppearsTransparent = true`（红绿灯按钮保留可见，内容区延伸到窗口顶部；自绘头部需在左上角预留约 72×28 pt 空间），`Window.SetTitleBarStyle` 在主线程通过 `setStyleMask:` 与上述属性运行时切换。自绘头部容器调用 `.WindowDrag()` 后，`KiteView.mouseDown:` 先调用 `Engine.WindowDragAt` 做命中判定：命中拖拽面时回调进入 `NSWindow performWindowDragWithEvent:` 执行原生拖窗跟踪并直接返回（不进入 `makeFirstResponder` 和普通 `OnMouseDown`，因此不会留下焦点或按下状态）；头部内的交互控件命中判定优先于拖拽面，按钮仍可正常点击。`Window.Close()` 调 `NSWindow.close`（不经 `windowShouldClose:`）因此程序关闭绕过 veto 但仍执行完整清理。

真实主线程窗口冒烟测试（`TestNativeMainThreadWindowLifecycleSmoke`）通过环境变量触发的子进程 `TestMain` 在初始 OS 主线程执行，验证 `NSWindow` 的 `contentMinSize` 夹取、`windowShouldClose:` 否决、标题栏样式（`FullSizeContentView`/`titleVisibility`/透明标题栏的初始与运行时切换）、`drawRect:` 中真实 `CoreText` 布局与 `PaintScene`、主菜单安装与 tag 回调以及 `windowWillClose:` 注册表清理与一次性回调。测试窗口从不 `orderFront`（断言 `isVisible == false`），不会在屏幕上闪现；同一主线程冒烟还验证真实 `KiteView` 的 IME 桥（`setMarkedText`/`selectedRange`/`attributedSubstring` 组合文本一致性/`characterIndexForPoint` 窗口与视图坐标转换/`insertText`/`unmarkText`）以及不进 `runModal` 的真实 `NSOpenPanel`/`NSSavePanel` 属性配置回读。该测试占用包内唯一的 `TestMain`，其他测试文件不要重复定义。
- **事件循环**：`App.Run()` 调用 `AppKit` 的 `run`，阻塞主线程直到退出；窗口事件通过回调进入 `ui.Engine`。`scrollWheel:` 读取 `scrollingDeltaX`/`scrollingDeltaY` 与 `momentumPhase` 并优先经 `OnScrollPhase` 调用 `Engine.HandleScrollDeltaPhase`（未设置 `OnScrollPhase` 时回退 `OnScroll`）；`magnifyWithEvent:`/`swipeWithEvent:` 分别回调 `OnMagnify`/`OnSwipe`（默认 nil 不拦截）；Ctrl+click 在 `mouseDown:` 中路由到 `OnRightMouseDown`；窗口 resign key、视图 resign first responder 与应用失活（`applicationDidResignActive:`）统一调用 `OnFocusLoss` → `Engine.CancelActiveGestures()`；`KiteView` 遵循 `NSTextInputClient` 把 IME 预编辑/提交与 `doCommandBySelector:` 命令转回引擎，并实现 `NSDraggingDestination`（注册 `NSFilenamesPboardType` 与 `public.file-url` 文件类型）：`draggingEntered:`/`Updated:`/`Exited:` 更新 `Engine` 放置目标高亮并返回 `NSDragOperationCopy(1)` 或 `None(0)`，`performDragOperation:` 用 `NSPasteboard.readObjectsForClasses:options:` 读取文件 `NSURL` 路径（回退 `NSFilenamesPboardType`）调用目标 `.OnDropFiles` 回调；`OpClip` 通过 `CGContextSaveGState` + `CGContextClipToRect` 实现，`OpUnclip` 恢复状态。`App.Quit` 在非主线程时通过 `performSelectorOnMainThread:` 派发 `terminate:`；`App.SetMenu` 在主线程构建并替换 `mainMenu`，菜单项通过递增 tag 索引回调表，由 `KiteAppDelegate.kiteMenuItemAction:` 分发；节点右键菜单由 `rightMouseDown:` 查询 `Engine.ContextMenuAt` 后调用模态 `popUpContextMenu:`，返回时清理临时 tag 与 NSMenu。
- **绘制**：`drawRect:` 取得 `NSGraphicsContext` 的 `CGContext`，由 `macos.PaintScene` 把左上角场景坐标翻转到 CoreGraphics 的左下角坐标；文字使用 CoreText `CTLineCreateWithAttributedString` / `CTLineDraw` 在基线位置绘制。
- **重绘**：`Window.Invalidate` 在主线程调用 `setNeedsDisplay:`，跨线程时使用 `performSelectorOnMainThread:` 调 `kiteInvalidate:`；`kiteInvalidate:` 先执行 `OnWake` 排空 `ui.Post` 队列，再请求重绘。空闲窗口下只有状态变化、输入事件或投递唤醒才会触发；仅在有活跃 `Transition` 过渡时启动有限帧泵并在过渡结束后立即停止 timer。

## 无 cgo 约束

- 源码中没有 `import "C"`；`CGO_ENABLED=0 go build ./...` 与 `CGO_ENABLED=0 go test ./...` 是常规验证命令。
- `purego` 自身在 darwin 上使用汇编 trampoline 与内部 `purego/internal/fakecgo` 兼容层；这是纯 Go 实现，不需要 C 编译器，也不链接 cgo 运行时。可用 `go version -m` 确认产物为 `CGO_ENABLED=0`。
- Go 模块只有 `github.com/ebitengine/purego v0.11.1` 一个直接依赖；系统框架在运行时加载，不需要在构建时链接。

## 主线程与状态

 AppKit 要求 UI 调用在主线程。`macos.NewApp` 调用 `runtime.LockOSThread()`；`NewWindow` 与 `Run` 检查当前是否为主线程并返回错误。响应式刷新是同步的，因此事件处理器写入信号后，绑定在同一调用栈内更新节点并请求重绘；下一次 `drawRect:` 生成最新场景。后台 goroutine 不直接修改 UI 状态，而是通过 `ui.Post` / `Engine.Post` 把工作交给主线程队列；原生后端由 `kiteInvalidate:` 唤醒主线程并排空队列，无窗口测试由 `Tester.Pump` / `Scene` 排空。

## 当前边界

| 范围 | 已支持 | 尚未支持 |
| --- | --- | --- |
| 平台 | macOS 桌面（arm64 开发验证；CI 在 `macos-15-intel` 原生验证 x86_64） | Linux、Windows、iOS |
| 绘制 | CoreGraphics 圆角矩形/描边/线段、纯 Go `Path`（填充规则/线帽/连接/虚线）、标准库解码位图（Fit/圆角裁剪、LRU `CGImage` 缓存）、外阴影、线性渐变、组透明度、2D 仿射变换（四链路同步）、paint-only `Transition`（尊重 Reduce Motion）；CoreText 文字（CTLine 与颜色解耦、绘制时设填充色与字距）、Retina 点坐标 | Metal 自定义管线、内阴影、全属性 spring / FLIP 布局动画 |
| 文本 | 单行 Text、Wrap 自动换行、Text/Wrap 支持 `.Selectable()` 只读选择与剪贴板复制、RichText 多段行内混排（字号/字重/颜色与主题令牌、MaxLines 省略、`OnClick`/`LinkSpan` 回调链接与 `URLLinkSpan`/`Span.URL` 默认 URL 打开（NSWorkspace）、链接键盘 Tab 聚焦与 Enter/Space 激活）、Textf 响应式格式化、行数限制与省略号（MaxLines）、选区高亮、系统字体回退、CoreText 精确度量 | 行内图片与富文本编辑 |
| 输入 | 鼠标、悬停/按下/拖拽、文本鼠标定位与拖选、双击选词与三击选行及按词/行拖选、滚轮滚动、单行/多行文本编辑（TextInput 超宽文本裁剪与随光标水平滚动、TextArea 手动横纵滚轮滚动与程序化偏移）、Shift 选区（键盘与 Shift+点击/拖动）、禁用控件吞掉点击不穿透、Option/Cmd 词/行/文档导航与删除、Cmd/Ctrl+Z 撤销与 Shift+Cmd+Z/Ctrl+Y 重做、Cmd/Ctrl+A/C/X/V 剪贴板、IME 预编辑/提交（含 `replacementRange` 精确替换、预编辑内部 `selectedRange` 子选区与局部 `setMarkedText` 编辑）、Tab/Shift+Tab 焦点遍历、按钮 Enter/空格激活与焦点环、Checkbox（含不确定态短横线）/Switch 空格切换、Tabs Left/Right/Home/End 切换、Select 上下/Home/End 与 Space/Enter 弹原生菜单、Slider 方向/Home/End/PageUp/PageDown、禁用态、Enter 提交 | 自动填充与高级密码自动完成、完整 VoiceOver 实机交互覆盖（原生 AX 元素桥接已接入，需辅助功能权限环境实测） |
| 组件 | 布局/Center、文本/Wrap、按钮、TextInput/TextArea、复选框、Switch、Select、滑块、Progress、ColorPicker（HSV/可选 Alpha/预设色板/键盘子区域导航/`AXColorWell`）、Tabs、分隔线、Spacer、Scroll 与 HorizontalScroll（垂直/横向滚动与可拖拽叠加滚动条）、Show、Each、App.SetMenu 原生应用菜单栏、Node.ContextMenu 原生右键菜单、MenuAction 内置编辑菜单命令（按窗口与焦点路由 + validateMenuItem: 动态启用/禁用校验）、Window.Alert 原生警告弹窗、Window.OpenFile / SaveFile 原生文件打开与保存面板、Icon/ImageView、List、DefaultMainMenu/MenuHandle 原地更新、非阻塞 AlertSheet/OpenFileSheet/SaveFileSheet、Window.ShowFormModal 自定义表单弹窗、Window 位置/置顶/窗口透明度/frame JSON 持久化、StatusItem 状态栏菜单项、本地通知（非打包返回 ErrNotificationsUnavailable） | 日期选择等专项控件、NSPopover 内嵌引擎、跨平台托盘抽象、全局热键 |
| 工程 | `CGO_ENABLED=0` 单文件、无窗口测试、CoreText 测试、CoreText 度量 + CoreGraphics bitmap 多控件像素/裁剪/主题切换测试（Progress/Switch/Checkbox 混合态/Selectable 高亮/滚动条拖拽/RichText 链接下划线与主题变色/省略号宽度与 OpClip 零外溢像素）、`ui.Post` 主线程投递（多生产者并发 FIFO、跨线程原生绘制排空与 Close 后丢弃）、布局/绘制失效分离、增量脏子树布局、原生 CoreText 布局/绘制基准、隐藏窗口主线程全链路冒烟（含真实 `NSAccessibilityElement` 角色/掩码/按下动作断言，子进程 `TestMain` 模式）、`KiteView` 原生 AppKit 无障碍桥接（AXGroup 子树、Press/Increment/Decrement 路由）、`cmd/kite` `.app` 打包、`-universal` universal2（lipo 合并 + 架构校验）与 codesign 签名/校验、响应式反复挂载卸载/行重建零订阅泄漏与中途拆分支手势取消测试、arm64 本机与 x86_64 CI 原生主线程窗口/IME 桥接冒烟（含 `objc_msgSend_stret` 与 SysV 参数槽） | DMG/安装器、Apple 公证与 staple、自动更新 |

这些边界不影响当前已提供 API 的稳定使用，后续新增能力应保持 `ui` 平台无关与 `Scene` 协议不变。

## 验证

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go run ./examples/counter

# 确认无 cgo
CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter
go version -m /tmp/kite-counter | grep CGO_ENABLED
```

文档站独立验证：

```sh
cd website
npm run check
npm run build
```
