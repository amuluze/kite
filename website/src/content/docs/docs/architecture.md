---
title: 架构与边界
description: ui 场景层、purego AppKit 后端与无 cgo 约束。
---

Kite 由一个平台无关核心 UI 层（`ui`）、桌面应用/窗口壳层包（`app`）和一个 macOS 原生后端组成。它采用“视图只运行一次 + 信号驱动绑定”的编程模型与组件链式样式/主题 token 体系，由 Kite 自身的纯 purego AppKit 后端与 CoreGraphics/CoreText CPU 绘制路径实现，目标是在 `CGO_ENABLED=0` 下交付单个原生可执行文件：无 WebView、无前端构建链、无 Metal/GPU 自定义管线，Go 侧唯一直接依赖是 `purego`。

## 分层

```text
应用 main
  │
  ├─ app（壳层公开包，github.com/amuluze/kite/app）
  │    ├─ Config / App / Window / Run / App.SetMenu
  │    └─ 绑定 ui.Engine 与 internal/macos.Window；app/menu.go 声明 Menu 并将 MenuItem 别名为 ui.MenuItem
  │
  ├─ ui（平台无关，可独立测试）
  │    ├─ reactive     Signal / Memo / Effect / Bind / Batch
  │    ├─ binding.go   StringValue / BoolValue / NumberValue / ColorValue
  │    ├─ element.go   Node 树、Children 构建上下文、Show / Each / Scroll 容器
  │    ├─ widgets.go   Column / Row / Stack / Center / Scroll / Text / Wrap / Button / TextInput ...
  │    ├─ style.go     Attr、链式样式、Dim / AlignMode / JustifyMode
  │    ├─ theme.go     Light / Dark 语义 token、ThemeColor 令牌、运行时主题广播
  │    ├─ layout.go    measure（自然尺寸）→ place（绝对坐标）
  │    ├─ paint.go     Scene 绘制列表（15 种 OpKind：矩形/文字/等宽文字/线段/裁剪/路径/位图/阴影/渐变/透明层/变换）
  │    ├─ text.go      TextMeasurer 接口与启发式兜底
  │    └─ engine.go    命中测试、焦点、输入、场景构建
  │
  ├─ 按需公开包（显式 import 后才参与构建，不进核心-only 闭包）
  │    ├─ ui/<domain>  13 个组件域包（display/feedback/overlay/inputs/navigation/media/data/calendar/chart/command/markdown/code/terminal；terminal 为 Experimental）
  │    └─ update       Ed25519 appcast、验签下载、helper 原子切换回滚与 UpdatePromptView/UpdatePrompt
  │
  └─ internal/macos（darwin && !ios）
       ├─ objc.go      purego、Objective-C runtime、msgSend 包装
       ├─ app.go       NSApplication / NSWindow / KiteAppDelegate（含菜单动作路由）
       ├─ menu.go      AppKit NSMenu / NSMenuItem 构建、快捷键掩码与 tag 回调表
       ├─ alert.go     AppKit NSAlert 配置、runModal 与按钮下标映射
       ├─ dialog.go    AppKit NSOpenPanel / NSSavePanel 配置、扩展名过滤、runModal 与 URL 路径提取
       ├─ view.go      KiteView：左/右键鼠标、滚轮 / 键盘 / drawRect 回调
       ├─ paint.go     CoreGraphics + CoreText 绘制 Scene
       ├─ text.go      CoreText 文本度量
       └─ ax.go        原生 AX 元素池、通知、父子层级与动作桥接（另有 window_shell/sheet/notify/status_item 等壳层文件）
```

`ui` 不导入任何 macOS 包；`internal/macos` 只依赖 `purego`、系统框架与 `ui` 的公开类型（`Scene`、`KeyEvent`、`Color`、`FontWeight`、`TextMetrics`）。第三方无法导入 `internal/macos`，自定义后端可以直接实现 `ui.TextMeasurer` 并消费 `ui.Scene`。

打包与分发工具链独立于运行时：`internal/bundle`（纯 Go 标准库）与 `cmd/kite` 只在构建/发布机器上运行，通过 `os/exec` 调用 Go 工具链（强制 `CGO_ENABLED=0`）生成二进制、合并自定义 XML `Info.plist`（含 `NSHighResolutionCapable=true` 与默认 `LSMinimumSystemVersion=12.0`），在 staging 目录完成 `codesign`（支持 hardened runtime、entitlements 与 timestamp）与 `codesign --verify --deep --strict` 后用同文件系统 rename+备份回滚替换 `.app`；`kite dmg` 生成含 `/Applications` 链接的 HFS+/APFS DMG，`kite notarize` 调 `xcrun notarytool`/`stapler`/`spctl` 做非明文密码的有界公证 staple，受保护的 `.github/workflows/release.yml` 负责签名分发。它们不会链接进最终应用，也不给应用引入 cgo。

### 仓库包与目录职责边界

仓库目录按“公开 API 稳定性”与“运行时/构建期职责”分层：
- **可选组件包（`ui/<domain>/`）**：`display`/`feedback`/`overlay`/`inputs`/`navigation`/`media`/`data`/`calendar`/`chart`/`command`/`markdown`/`code`/`terminal` 13 个按需引入的公开包；只依赖公开 `ui` 与标准库、无平台后端依赖，不进入核心-only 应用的依赖闭包；前 12 个可选包均已转正纳入 G8，`terminal`（[字符网格视图](/components/terminal/)）的全部导出符号标 `Experimental:`、待 gallery 与真实应用验证后再稳定化；文档见组件目录「可选组件包」分组。

- **公开包（非 `Experimental:` 符号全部进入 G8 稳定承诺）**：即 `check-docs.mjs` 中 `GO_PACKAGES` 覆盖的公开包集合——`github.com/amuluze/kite/app`（`app` 包：窗口/菜单/通知/状态栏/原生 `Alert` 与文件面板/原生 sheet/`FormModal` 壳层）、`/ui`（平台无关 UI 引擎、核心组件、`Sheet`/`Drawer`、响应式、场景、`Scene`/`TextMeasurer` 契约、`Tester`）、`/update`（显式 opt-in 自动更新，不进入 `ui` 依赖闭包）以及上一项的 13 个 `/ui/<domain>` 可选组件包（`terminal` 仅以 `Experimental:` 符号出现）。module 根路径 `github.com/amuluze/kite` 不再对应 Go 包。上述公开包路径在 2026-12-29 一次性预采用期布局迁移后重新冻结，受 G8 与 UI001 保护（迁移映射与例外记录见 [稳定性承诺与迁移](/docs/stability/) 与 `.specs/domain/component-extension.md`）。
- **`internal/` 顶层只放库包（非 `package main`）**：`internal/macos`（macOS 原生运行时后端）、`internal/bundle`（`.app`/`universal2`/codesign/DMG/公证/`replaceBundleAtomically` 严格原子替换库）与 `internal/iconc`（构建期 SVG → `ui.Path` 编译库，供 `kite icon` 调用）。`internal/updatetool` 已迁入 `internal/tools/updatetool`，不再混在库包顶层。
- **内部 `package main` 辅助工具统一收在 `internal/tools/`**：`updatetool`（更新 appcast 签名工具，被 `release.yml` 构建执行）、`apidump`（G5/G8 公开导出 AST 清单）、`docblockwrap`（文档 Go 片段编译包装，`knownImports` 中 `app` 映射到 `github.com/amuluze/kite/app`）、`gen_grapheme`（Unicode 字素表生成器）、`perfprobe`（原生冷启动/空闲/过渡测量）与 `soakprobe`（idle/interactive soak 采样与判据）。这些工具不链接进用户应用运行时；对外产品 CLI 只有 `cmd/kite`（`kite build`/`dmg`/`notarize`/`icon`）。
- **测试夹具随消费者内聚**：`update` 进程级 helper E2E 的测试二进制放在 `update/internal/testapp/`（仅 `update` 测试构建；Go `internal` 可见性规则阻止外部包误 import）；`apps/repolens` 内部子包同理放在 `apps/repolens/internal/` 下，并由 `TestImportBoundary` AST 门禁禁止该应用 import 任何 `kite/internal/...`。
- **module 根目录零 Go 文件，壳层代码全部位于 `app/`**：根目录普通文件仅保留 8 个锚点——`README.md`、`LICENSE`、`go.mod`/`go.sum`（GitHub 与 Go module 约定）、`AGENTS.md`（Agent 协作发现约定）以及 `DESIGN.md`/`DOCUMENT.md`/`TEST.md`（被 `.omp/skills` 技能的「项目根 `DOCUMENT.md`/`TEST.md`」解析规则与门禁直接引用，见 `DOCUMENT.md` §0.6）。`app/` 内部文件组织如下（只合并同一 build tag 的文件，绝不跨平台合并实现或测试）：
  - 跨平台类型与纯逻辑：`config.go`（`Config`、`ThemeMode`、`Version`/`ResolveVersion`）、`window.go`（`Point`、`SwipeDirection`、`TitleBarStyle` 与 frame 几何恢复计算）、`dialog.go`（`AlertOptions`、`FileDialogOptions`、`FormModal` 类型与纯视图）、`menu.go`（`Menu`、`DefaultMainMenu`、`MenuHandle`）与 `desktop.go`（本地通知与 `StatusItem` 类型句柄）。
  - 平台实现与桩分开：`app_darwin.go`/`window_shell_darwin.go`/`desktop_darwin.go`（macOS 实现），`app_other.go`（非 darwin 同名桩），以及保留独立三件套的 `native_stats.go`/`native_stats_darwin.go`/`native_stats_other.go`（跨平台转发与平台实现接缝）。
  - 测试按 build tag 分组：跨平台测试 `config_test.go`/`window_test.go`/`menu_test.go` 与全仓 AST 无 cgo 扫描 `nocgo_test.go`（从模块根 `..` 遍历并跳过隐藏目录）；darwin 测试 `app_darwin_test.go`/`menu_darwin_test.go`/`window_shell_darwin_test.go`/`app_new_thread_darwin_test.go`，以及持有唯一 `TestMain` 子进程入口的 `main_thread_smoke_test.go`。darwin-only 辅助函数（如 `nativeMenuItems`）只允许在 `_darwin_test.go` 中引用，CI 的 linux/windows 交叉 `go vet ./app` 对此做类型检查兜底；CI 的 `TestNoCgoImportsAST` 同样针对 `./app` 运行。
- **CLI、示例与真实检验应用**：`cmd/kite` 是构建期 CLI 入口（`build`/`dmg`/`notarize`/`icon` 及内部 `__flags-json` 门禁参数导出，不链接进运行时）；`examples/counter` 是只依赖核心 `ui` 的入门示例，`examples/gallery` 覆盖核心控件与 `optional` 可选包演示页；`apps/repolens` 是非示例真实 Git 工作台，其内部实现内聚在 `apps/repolens/internal/`（`appui`、`gitsvc`、`prefs`、`updsvc`、`appbundle`、`appicons`）与 `assets/icons/`，并通过 AST `TestImportBoundary` 禁止 import 框架 `internal/`。
- **文档站目录边界**：`website/` 中 `src/content/docs/` 是 Starlight 内容源，`scripts/` 存放门禁脚本、`*.test.mjs` 正反例自测、`api-freeze.json`、`optional-components.json` 与两个确定性生成脚本；`src/pages/` 只放 `sitemap.xml.ts` 与 `robots.txt.ts` 静态资源端点，不存在自定义布局、样式或页面覆盖。
- **过程产物与长期规格分离**：Domain Spec 长期不变量放在入 git 的 `.specs/domain/`；`.plans/` 顶层只放本地活动 Plan（`.gitignore` 忽略），完成或废弃后连同已完成路线图移入入 git 的 `.plans/archive/`；Task Spec 同理区分本地 `.specs/tasks/*.md`（忽略）与入 git 的 `.specs/tasks/archive/`（`done`/`dropped`）。目录结构、目录地图与计划/Task Spec 存放约定由 `DOCUMENT.md` §2.2/§3.10 和 `check-docs.mjs` 的 `checkRepoLayout` 共同约束（门禁按 git 候选跟踪集核对 `AGENTS.md` 关键目录表、`README.md` 目录树及计划/归档状态）。

## 响应式模型

- **Signal** 持有值、相等函数与订阅者集合。`Set` 用相等函数判断值是否变化，不同才通知订阅它的计算。
- **Memo** 是带缓存的惰性计算：没有读者时依赖变化只标脏、不主动重算；有读者时入队标脏，读者 `Get()` 也会立即拉取重算，只有结果值变化才唤醒下游（队列 flush 时若 Memo 已被读取重算干净则跳过）。
- **Effect / Bind** 立即运行并收集读取过的 Signal / Memo；依赖变化时进入队列，由同步 `flush` 统一执行。`Bind` 的 write 以 untracked 方式运行，不跟随 write 中读取的值；计算运行期间产生的写入延后到当前计算结束再通知下游。
- **Batch** 通过延迟队列刷新合并多次写入；`Signal.Set` 在批次外会立即刷新。
- **Owner 与 run scope**：静态分支与 `Show`/`Each` 拥有 owner 树，每个 Effect/Memo 拥有内嵌的持久 life scope 与每次执行复用的 run scope。Effect 重跑前清空上一轮 run scope 中的子 Effect/Memo 与 `OnCleanup` 回调；`Show` 切换或 `Each` 行移除释放对应子 owner；`Effect.Stop` 或窗口关闭/`Engine.Close()` 释放整棵计算 owner 并注销窗口唤醒回调。公开 `OnCleanup(fn)` 注册到当前 owner（无 active owner 时非 nil 回调 panic），全部清理均被尝试执行后再传播首个 panic。
- **UI 线程投递**：`Engine.Post(fn)` 与 `Context.Post(fn)` 使用各 `Engine` 私有的互斥 FIFO 队列，只唤醒所属窗口，且只由该引擎排空；进程级兼容队列 `ui.Post(fn)` 会唤醒所有已注册窗口，并由首个执行 `DrainPosted`/`Scene`/输入处理/`Tester.Pump` 的引擎顺带排空。多窗口应用需要窗口归属隔离时应使用 `Engine.Post` 或 `Context.Post`。这些队列均可从任意 goroutine 调用且不内联执行；`Signal` 自身仍保持单线程语义，后台更新应通过投递队列回到 UI 线程。

响应式绑定直接更新节点字段并标记失效：布局、文本或结构变化沿节点到根的路径设置 `layoutDirty`/`measureDirty`、引擎 `layoutDirty` 与 `paintDirty`，并调用 `Invalidate`；颜色、圆角、禁用等纯绘制样式只设置 `paintDirty` 并调用 `Invalidate`。绑定不重建节点树，因此视图函数不会再次运行。

主题切换使用同一机制：`ui.SetTheme` 更新全局默认并通过弱引用注册表广播到存活引擎，`Engine.SetTheme` 只切换单个引擎；引擎遍历现有节点重算默认色与 `ThemeColor` 语义令牌，显式 `Color` 覆盖保留，仅标记 `paintDirty`。macOS 后端通过 `viewDidChangeEffectiveAppearance` 驱动 `app.Config.ThemeMode` 的自动明暗切换。

## 布局与场景

引擎在 `Scene(width, height, scale)` 时按需执行：

1. `ensureBuilt()`：首次调用时运行视图函数，创建 `Node` 树并挂到合成根节点；仅在视图正常返回后才标记 `built=true`。若根视图构建中途 panic，本次挂载到根节点的子节点与新增 owner/cleanup 会被清理，后续 `Build`/`Scene` 可在异常被捕获后干净重试。
2. `ensureLayout()`：仅当引擎 `layoutDirty` 时执行增量布局。`Show`/`Each` 作为布局透明片段在 `layoutChildren` 中展平为父容器直接子项（保持原节点与 parent 链不变，并同步片段并集 `Bounds`），因此子项直接参与父主轴、对齐和 Gap；`placeTree` 只进入 `layoutDirty` 或分配矩形发生变化的节点，`measure` 用 `measureDirty`、约束尺寸与测量器 epoch 校验缓存，`placeChildren` 仅重排脏路径，纯位置变化通过子树平移更新绝对坐标；结构变化（`Show`/`Each`）会把祖先路径标脏。文本测量通过 `TextMeasurer`；原生后端使用 CoreText，Tester 使用确定性启发式度量。
3. `buildScene()`：仅当 `paintDirty` 时深度优先遍历节点（Scroll 与非零面积裁剪子树做视口相交剔除），把背景、边框、文本、控件与自定义 `Draw`/`Canvas` 内容转换为 `ui.Op` 列表。没有变化时 `Scene` 直接复用上次结果；重建时场景坐标以点为单位、原点在左上角，引擎交替复用两块 `[]Op` 缓冲，稳态下重建不新分配绘制列表切片，上一帧场景在本次重建后仍可读取（注意：重建是对整棵可绘制树重新发射 Op，不做跨帧 Op diff）。

场景操作共 15 种 `OpKind`（常量值固定，只许末尾追加）：`OpRect=0`（填充圆角矩形）、`OpStrokeRect=1`（描边圆角矩形）、`OpText=2`（基线文本）、`OpLine=3`（线段与光标）、`OpClip=4`（相交裁剪并保存图形状态）、`OpUnclip=5`（恢复匹配的 `OpClip` 状态）、`OpPath=6`（纯 Go 路径填充/描边）、`OpImage=7`（位图与 Fit/圆角裁剪）、`OpShadow=8`（外阴影）、`OpLinearGradient=9`（多色线性渐变）、`OpPushLayer=10` / `OpPopLayer=11`（子树组透明度透明层）、`OpPushTransform=12` / `OpPopTransform=13`（2D 仿射变换）、`OpTextMono=14`（等宽字体文本，`(*Node).Monospace()` 触发，与 `OpText` 同字段语义）。复杂载荷放在 `Scene` 的切片表中由 `Op.Ref` 索引。原生后端不理解控件语义，只按顺序绘制并严格检查 save/restore、clip/transform/layer 栈 LIFO 平衡。

## macOS 原生后端

- **加载**：`purego.Dlopen` 打开 Foundation、AppKit、CoreGraphics、CoreText 与 CoreFoundation；`purego.RegisterLibFunc` 绑定 C 函数；`objc_msgSend` 通过 `purego.SyscallN` 调用。
- **类注册**：`objc.RegisterClass` 动态注册 `KiteView`（NSView 子类）与 `KiteAppDelegate`（NSApplicationDelegate / NSWindowDelegate），方法回调由 purego 生成 trampoline。
- **窗口**：`NSApplication sharedApplication` + Regular 激活策略；`NSWindow` 内容视图为 `KiteView`，设置 `Titled / Closable / Miniaturizable` 与可选 `Resizable`，支持 `contentMinSize` 与 `MinWidth`/`MinHeight` 尺寸夹取。关闭生命周期：`NSWindowDelegate` 的 `windowShouldClose:` 以 `closing` 原子标志防重入并转发 `Config.OnShouldClose`（返回 false 取消用户关闭）；`windowWillClose:` 原子设置 `closed`、关闭 `ui.Engine`、移除注册表引用并在主运行循环下一轮释放原生 window/view，同时触发一次 `Config.OnClosed`。`TitleBarStyle` 为 `TitleBarHidden` 时在 `styleMask` 中加入 `NSWindowStyleMaskFullSizeContentView` 并设置 `titleVisibility = NSWindowTitleHidden`、`titlebarAppearsTransparent = true`（红绿灯按钮保留可见，内容区延伸到窗口顶部；自绘头部需在左上角预留约 72×28 pt 空间），`Window.SetTitleBarStyle` 在主线程通过 `setStyleMask:` 与上述属性运行时切换。自绘头部容器调用 `.WindowDrag()` 后，`KiteView.mouseDown:` 先调用 `Engine.WindowDragAt` 做命中判定：命中拖拽面时回调进入 `NSWindow performWindowDragWithEvent:` 执行原生拖窗跟踪并直接返回（不进入 `makeFirstResponder` 和普通 `OnMouseDown`，因此不会留下焦点或按下状态）；头部内的交互控件命中判定优先于拖拽面，按钮仍可正常点击。`Window.Close()` 调 `NSWindow.close`（不经 `windowShouldClose:`）因此程序关闭绕过 veto 但仍执行完整清理。

真实主线程窗口冒烟测试（`TestNativeMainThreadWindowLifecycleSmoke`）通过环境变量触发的子进程 `TestMain` 在初始 OS 主线程执行，验证 `NSWindow` 的 `contentMinSize` 夹取、`windowShouldClose:` 否决、标题栏样式（`FullSizeContentView`/`titleVisibility`/透明标题栏的初始与运行时切换）、`drawRect:` 中真实 `CoreText` 布局与 `PaintScene`、主菜单安装与 tag 回调以及 `windowWillClose:` 注册表清理与一次性回调。测试窗口从不 `orderFront`（断言 `isVisible == false`），不会在屏幕上闪现；同一主线程冒烟还验证真实 `KiteView` 的 IME 桥（`setMarkedText`/`selectedRange`/`attributedSubstring` 组合文本一致性/`characterIndexForPoint` 窗口与视图坐标转换/`insertText`/`unmarkText`）以及不进 `runModal` 的真实 `NSOpenPanel`/`NSSavePanel` 属性配置回读。该测试占用包内唯一的 `TestMain`，其他测试文件不要重复定义。
- **事件循环**：`App.Run()` 调用 `AppKit` 的 `run`，阻塞主线程直到退出；窗口事件通过回调进入 `ui.Engine`。`scrollWheel:` 读取 `scrollingDeltaX`/`scrollingDeltaY` 与 `momentumPhase` 并优先经 `OnScrollPhase` 调用 `Engine.HandleScrollDeltaPhase`（未设置 `OnScrollPhase` 时回退 `OnScroll`）；`magnifyWithEvent:`/`swipeWithEvent:` 分别回调 `OnMagnify`/`OnSwipe`（默认 nil 不拦截）；Ctrl+click 在 `mouseDown:` 中路由到 `OnRightMouseDown`；窗口 resign key、视图 resign first responder 与应用失活（`applicationDidResignActive:`）统一调用 `OnFocusLoss` → `Engine.CancelActiveGestures()`；`KiteView` 遵循 `NSTextInputClient` 把 IME 预编辑/提交与 `doCommandBySelector:` 命令转回引擎，并实现 `NSDraggingDestination`（注册 `NSFilenamesPboardType` 与 `public.file-url` 文件类型）：`draggingEntered:`/`Updated:`/`Exited:` 更新 `Engine` 放置目标高亮并返回 `NSDragOperationCopy(1)` 或 `None(0)`，`performDragOperation:` 用 `NSPasteboard.readObjectsForClasses:options:` 读取文件 `NSURL` 路径（回退 `NSFilenamesPboardType`）调用目标 `.OnDropFiles` 回调；`OpClip` 通过 `CGContextSaveGState` + `CGContextClipToRect` 实现，`OpUnclip` 恢复状态。`App.Quit` 在非主线程时通过 `performSelectorOnMainThread:` 派发 `terminate:`；`App.SetMenu` 在主线程构建并替换 `mainMenu`，菜单项通过递增 tag 索引回调表，由 `KiteAppDelegate.kiteMenuItemAction:` 分发；节点右键菜单由 `rightMouseDown:` 查询 `Engine.ContextMenuAt` 后调用模态 `popUpContextMenu:`，返回时清理临时 tag 与 NSMenu。
- **绘制**：`drawRect:` 取得 `NSGraphicsContext` 的 `CGContext`，由 `macos.PaintScene` 把左上角场景坐标翻转到 CoreGraphics 的左下角坐标；文字使用 CoreText `CTLineCreateWithAttributedString` / `CTLineDraw` 在基线位置绘制。
- **重绘**：`Window.Invalidate` 在主线程调用 `setNeedsDisplay:`（全视图标记重绘，未使用脏矩形 `inRect:`），跨线程时使用 `performSelectorOnMainThread:` 调 `kiteInvalidate:`；`kiteInvalidate:` 先执行 `OnWake` 调用 `Engine.DrainPosted()` 排空该窗口私有队列（及兼容全局队列），再请求重绘。空闲窗口下只有状态变化、输入事件或投递唤醒才会触发；仅在有活跃 `Transition` 过渡时启动有限帧泵（16ms `time.AfterFunc`）并在过渡结束后立即停止 timer。

## 无 cgo 约束

- 源码中没有 `import "C"`；`CGO_ENABLED=0 go build ./...` 与 `CGO_ENABLED=0 go test ./...` 是常规验证命令。
- `purego` 自身在 darwin 上使用汇编 trampoline 与内部 `purego/internal/fakecgo` 兼容层；这是纯 Go 实现，不需要 C 编译器，也不链接 cgo 运行时。可用 `go version -m` 确认产物为 `CGO_ENABLED=0`。
- Go 模块只有 `github.com/ebitengine/purego v0.11.1` 一个直接依赖；系统框架在运行时加载，不需要在构建时链接。

## 主线程与状态

 AppKit 要求 UI 调用在主线程。`macos.NewApp` 先用 `pthread_main_np` 校验当前为初始 OS 主线程（非主线程直接返回错误且不触碰 AppKit），通过后调用 `runtime.LockOSThread()`；`app` 包 `app.NewApp()` 在非主线程调用时返回携带内部错误的 `*App` 句柄，其 `NewWindow` 与 `Run` 返回该错误，`NewWindow` 与 `Run` 原生入口也各自校验主线程。响应式刷新是同步的，因此事件处理器写入信号后，绑定在同一调用栈内更新节点并请求重绘；下一次 `drawRect:` 生成最新场景。后台 goroutine 不直接修改 UI 状态，而是通过 `ui.Post` / `Engine.Post` 把工作交给主线程队列；原生后端由 `kiteInvalidate:` 唤醒主线程并排空队列，无窗口测试由 `Tester.Pump` / `Scene` 排空。

## 当前边界

| 范围 | 已支持 | 尚未支持 |
| --- | --- | --- |
| 平台 | macOS 桌面（arm64 开发验证；CI 必需 `go` 在 `macos-15-intel` 原生验证 x86_64，非阻断 `go-arm64` 在 `macos-latest` 原生验证 arm64） | Linux、Windows、iOS |
| 绘制 | CoreGraphics 圆角矩形/描边/线段、纯 Go `Path`（填充规则/线帽/连接/虚线）、标准库解码位图（Fit/圆角裁剪、LRU `CGImage` 缓存）、外阴影、线性渐变、组透明度、2D 仿射变换（四链路同步）、paint-only `Transition`（尊重 Reduce Motion）；CoreText 文字（CTLine 与颜色解耦、绘制时设填充色与字距）、Retina 点坐标 | Metal 自定义管线、内阴影、全属性 spring / FLIP 布局动画 |
| 文本 | 单行 Text、Wrap 自动换行、RichText 多段行内混排（字号/字重/颜色与主题令牌、MaxLines 省略、`OnClick`/`LinkSpan` 回调链接与 `URLLinkSpan`/`Span.URL` 默认 URL 打开（NSWorkspace）、链接键盘 Tab 聚焦与 Enter/Space 激活）；Text、Wrap 与 RichText 均支持 `.Selectable()` 只读选择（RichText 跨 Span 拖选）与剪贴板复制；Textf 响应式格式化、行数限制与省略号（MaxLines）、选区高亮、系统字体回退、CoreText 精确度量 | 行内图片与富文本编辑 |
| 输入 | 鼠标、悬停/按下/拖拽、文本鼠标定位与拖选、双击选词与三击选行及按词/行拖选、滚轮滚动、单行/多行文本编辑（TextInput 超宽文本裁剪与随光标水平滚动、TextArea 手动横纵滚轮滚动与程序化偏移）、Shift 选区（键盘与 Shift+点击/拖动）、禁用控件吞掉点击不穿透、Option/Cmd 词/行/文档导航与删除、Cmd/Ctrl+Z 撤销与 Shift+Cmd+Z/Ctrl+Y 重做、Cmd/Ctrl+A/C/X/V 剪贴板、IME 预编辑/提交（含 `replacementRange` 精确替换、预编辑内部 `selectedRange` 子选区与局部 `setMarkedText` 编辑）、Tab/Shift+Tab 焦点遍历、按钮 Enter/空格激活与焦点环、Checkbox（含不确定态短横线）/Switch 空格切换、Tabs Left/Right/Home/End 切换、Select 上下/Home/End 与 Space/Enter 弹原生菜单、Slider 方向/Home/End/PageUp/PageDown、禁用态、Enter 提交 | 自动填充与高级密码自动完成、完整 VoiceOver 实机交互覆盖（原生 AX 元素桥接已接入，需辅助功能权限环境实测） |
| 组件 | 布局 Column/Row/Flow/Stack/Center/`Grid`（固定列数等宽网格）、`Splitter`（两栏拖拽/键盘比例分栏）、文本 Text/Wrap/RichText/Textf/`Title`（标题 token）、按钮、TextInput/TextArea、`DateInput`（`YYYY-MM-DD` 校验/范围/步进）、`Combobox`（输入子串过滤单选）、`RadioGroup`（roving tabindex 单选组）、复选框、Switch、Select、Tabs、Slider、Progress、ColorPicker、`FormField`（帮助/错误/AX 提示字段容器）、`Tooltip`（窗口级悬停气泡、鼠标穿透）、Scroll 与 HorizontalScroll（可拖拽叠加滚动条）、虚拟 `List`（固定行高、按 key 复用行 owner）、`Table`/`TableMulti`（权重分列/排序表头/Resizable 列宽拖拽虚拟表格，key 单选与 G8 多选）、`Tree`（拍平可见行的虚拟层级树）/`TreeMulti`（多选树）、Icon/ImageView、Spacer、Divider、Show、Dynamic/DynamicOn、Each、`ButtonBase`/`CheckboxBase`/`SwitchBase`/`SliderBase`/`TextFieldBase` 无外观行为组件、`Draw`/`Canvas` 自定义绘制、`App.SetMenu` 原生应用菜单栏与 `MenuHandle` 原地更新、`Node.ContextMenu` 原生右键菜单、`MenuAction` 内置编辑命令、`Window.Alert` 原生警告框、`OpenFile`/`SaveFile` 面板、`AlertSheet`/`OpenFileSheet`/`SaveFileSheet` 非阻塞 sheet、`ShowFormModal` 自定义表单弹窗、`(*Node).Dialog`（窗口内模态弹窗、Tab 焦点圈定、LIFO Escape 与叠层外部点击规则）、`(*Node).Popover`（锚点非模态浮层、边界翻转与锚点失效回收）、`ui.NewToaster`（窗口级 Toast 栈与虚拟时钟消退）、窗口位置/置顶/全屏/透明度/frame JSON 持久化与 `WindowDrag` 自绘头部拖动、StatusItem 状态栏菜单项、本地通知（非打包返回 `ErrNotificationsUnavailable`）、`.OnDropFiles` 文件拖入与文件拖出 | 原生 `NSDatePicker` 日期/时间选择器桥接（纯 UI 月历、`DatePicker`/`TimePicker` 已在可选包 `ui/calendar` 提供）、Table 跨列固定/跨行与自定义单元格构建器、Tree 拖拽节点移动、代码语法高亮与 LSP/原生专用代码控件（行号等宽 `ui/code.CodeEditor` 与行级 `CodeDiff`/`CodeMerge` 已在可选包 `ui/code` 提供）、Tooltip 富内容自定义视图、NSPopover 内嵌引擎、全局热键、Keychain 凭据、应用内 i18n 框架（未来若新增 `Experimental:` 组件，其签名不进 G8 冻结基线） |
| 工程 | `CGO_ENABLED=0` 单文件、无窗口 `Tester`（含虚拟时钟与修饰键模拟）、CoreText 度量 + CoreGraphics 位图像素测试、`Engine.Post`/`Context.Post` 每窗口私有队列与 `ui.Post` 兼容队列、布局/绘制失效分离与脏路径增量布局、隐藏窗口主线程冒烟（子进程 `TestMain` 模式，随 `go test` 自动运行）、原生 AX 桥接、`kite build`（`.app`/universal2/hardened runtime/entitlements/原子替换）与 `kite dmg`、`kite notarize` CLI、Ed25519 签名 `update` 包（HTTPS/防降级/hash/签名/TeamID 校验、helper 复核与原子替换回滚）、G5 文档反向符号覆盖、文档 Go 代码块实编译、目录/计划/Task Spec 布局门禁（`checkRepoLayout`）与 G8 API 冻结基线门禁、原生生命周期一致性测试（`TestLifecycleConformance`） | 真实 Apple 云端公证与干净机 Gatekeeper 双击放行（缺凭据与干净机，当前 `不可验证`）、Intel/Rosetta 2 实机运行正式公证包（`不可验证`）、bsdiff 增量更新，以及由框架默认自动弹出的更新窗口（opt-in 的 `update.UpdatePrompt`/`update.UpdatePromptView` 已实现，由应用决定挂载时机）、跨平台完整 UI 一致性套件（目前生命周期一致性已在原生 macOS CI 覆盖） |

这些边界不影响当前已提供 API 的稳定使用，后续新增能力应保持 `ui` 平台无关与 `Scene` 协议不变。

以下三段转正记录为对应发布版本时点的历史快照（当前 `main` 状态见其后；完整承诺与矩阵见 [稳定性承诺与迁移](/docs/stability/)）：

第二梯队原语与转正（已在 `v1.2.0` 发布）：`Splitter`/`RadioGroup`/`FormField`/`Title` 已从实验区转正（G8 冻结基线 809 → 817）；新增 `Experimental:` 等宽文本（`.Monospace()`、可选 `MonospaceMeasurer`、追加 `OpTextMono=14`）、`ThemeSuccess`/`ThemeWarning` 语义令牌、`DateInput`、`Table` 可调列宽（`Resizable`/`MinWidth`）、`TreeMulti` 与 `update.UpdatePromptView`/`UpdatePrompt`。

第三梯队组件收敛（已在 `v1.3.0` 发布，详见 [稳定性承诺与迁移](/docs/stability/)）：`Table`/`TableColumn`/`TableSort`、`Tree`/`TreeMulti`/`ExpandAll`/`CollapseAll`、`Combobox`、`Tooltip`/`TooltipDelay` 以及 `Dialog`/`Popover`/`NewToaster` 弹层体系（含对应 Options 与原因/方向/类型枚举）已从实验区转正并纳入 G8 稳定基线（G8 由 817 纯增量增至 **866**，0 删除/0 签名变更）。

第四批原语收敛（已在 `v1.4.0` 发布，详见 [稳定性承诺与迁移](/docs/stability/)）：`DateInput`/`DateInputOptions`、`.Monospace()`/`MonospaceMeasurer`（`OpTextMono` 常量同步去 `Experimental:` 尾注）与 `update.UpdatePromptView`/`UpdatePrompt`（含 `UpdatePromptOptions`/`UpdatePromptLabels`）已从实验区转正，G8 基线由 866 纯增量增至 **901**（+35 项，0 删除/0 签名变更）；`v1.4.0` 时点常规 UI 组件与更新提示组件全部进入 G8，当时实验区仅剩 `Tester` 诊断、白盒/底层剪贴板与缓存键/序列化辅助句柄。

正式版 `v1.5.0`（2026-12-29 发布，与当前 `main` 一致）：剩余辅助接口、`TableMulti`/`CopyText`、`ScrollbarAutoHide`、`ScrollToSmooth`/`ScrollToXSmooth` 与 `Typeahead` 均已在 dogfooding 后全部转正，核心新增 `Sheet`/`Drawer`，12 个 `ui/<domain>` 可选包全部纳入 G8——公开导出符号与 G8 冻结基线均为 **1766**，`Experimental:` 导出符号为 **0** 个。同时新增 `RichText` 跨 Span 只读拖选、`List`/`Table`/`Tree` 的 `PageUp`/`PageDown` 翻页，以及原生 AX 元素池身份稳定、变更通知、双向焦点、`accessibilityHitTest:` 与 `AXTab`/`AXList` 原生嵌套。各批 G8 数值变化链与归档计划索引见 [稳定性承诺与迁移](/docs/stability/)。

非示例真实应用 dogfooding：仓库 `apps/repolens/` 是内置的本地 Git 工作台产品（非 `examples/` 教学示例），强制只 import `app`（`github.com/amuluze/kite/app`）、`ui`、`update` 公开包与标准库，覆盖三栏 Splitter + Table/Tree/Combobox、Async 数据加载、多窗口设置、菜单/快捷键、窗口状态持久化与 `update` 自动更新闭环。应用内弹层 `(*Node).Dialog`、`(*Node).Popover` 与 `ui.NewToaster` 在该产品面上完成 dogfooding，现已与 `Table`/`Tree`/`Combobox`/`Tooltip` 一并纳入 G8 稳定基线。完整架构映射、dogfooding 修复的框架缺陷（overlay 叠层误关、失焦误关模态、Tab 焦点圈定与 Tester 弹层查找）与真实更新证据见 [真实应用检验：RepoLens](/docs/real-app/)。

可选组件包 dogfooding 落点：`apps/repolens/` 的 import 边界已扩展到 `kite/ui/...` 可选组件子包，当前工具条接入 `ui/display.Badge` 验证主题/AX/布局行为；只使用核心 `ui` 的 `examples/counter` 依赖闭包仍不包含任何可选包（由依赖检查守护）。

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
bun install --frozen-lockfile
npm run check:docs   # 快速源级对账（需本机 Go 供 go doc / apidump / CLI 参数核对）
npm run doc:check    # 完整门禁：自测、源级对账、代码块实编译、类型检查、构建、链接/锚点与 sitemap
```
