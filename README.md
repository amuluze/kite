# Kite

纯 Go、**无 cgo** 的 macOS 原生桌面框架。Kite（鸢）取名自翱翔的猛禽，不是纸鸢；标识是一只在飞行中的鸢。它吸收 MyGo 1.0 beta 原生 UI 的视图只运行一次与信号模型，以及 Viva 的组件链式外观与主题 token 思路：状态绑定到属性、无反射驱动视图、无运行时样式表解析；窗口与绘制直接走系统 API，产物是单个可执行文件。

当前版本：`v1.5.0-rc.1`（预发布候选 `prerelease`：12 个 `ui/<domain>` 可选组件包、核心 `Sheet`/`Drawer` 与自 `v1.4.0` 以来的增量全部纳入 G8 稳定面，G8 与公开导出均为 **1766**、**0** 个 `Experimental:`；桌面壳层包一次性由 module 根 `package kite` 迁至 `github.com/amuluze/kite/app`（`package app`），仓库根目录零 `.go` 文件。与 `v1.4.0` 相比含**壳层导入路径迁移**，详见下文与 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)；未验证/不可验证非关键边界沿用 2026-12-24 签字豁免并写入 Release Notes）。<br>
`v1.5.0-rc.1` 与当前 `main`（2026-12-29）：公开导出符号与 G8 冻结基线均为 **1766**（自 `v1.4.0` 的 901 纯增量演进，0 删除、0 既有签名变更），`Experimental:` 导出符号为 **0** 个（全部公开导出 100% 纳入 G8）。`v1.4.0` 之后的主要增量包括：剩余诊断/剪贴板/缓存等辅助接口转正，`TableMulti`/`CopyText`、`Typeahead` 与平滑滚动/滚动条自动隐藏经 dogfooding 后转正，`RichText` 跨 Span 只读拖选，原生 AX 元素池/通知/焦点与 `AXTab`/`AXList` 层级嵌套，以及 12 个按需引入且已纳入 G8 的可选组件包 `ui/<domain>`（`display`、`feedback`、`overlay`、`inputs`、`navigation`、`media`、`data`、`calendar`、`chart`、`command`、`markdown`、`code`，覆盖差距分析中的 90 个补齐组件，文档提供包概览页与生成组件条目页）和核心 `Sheet`/`Drawer`。可选组件文档由 `website/scripts/optional-components.json` 与 `node scripts/generate-optional-component-pages.mjs` 维护；`examples/gallery` 提供 `optional` 演示页，RepoLens 接入 `ui/display.Badge` dogfooding。逐批 G8 演进与未验证边界见[稳定性承诺与迁移](website/src/content/docs/docs/stability.md)，带日期的实测证据见 `website/README.md` 验证记录。<br>
当前已发布正式版：`v1.4.0`（source tag；`v1.3.0` 为上一 minor，`v1.1.1` 为上一 patch，`v1.0.0` 为首个 major 正式版；最新预发布候选为 `v1.5.0-rc.1`）。Copyright 2026 amuluze；许可证：[Apache License 2.0](LICENSE)。

```go
count := ui.NewSignal(0)

view := func() {
	ui.Column().Fill().Pad(24).Gap(12).Children(func() {
		ui.Textf("%d", count).FontSize(44).Bold()
		ui.PrimaryButton("Increment").OnClick(func() {
			count.Update(func(v int) int { return v + 1 })
		})
	})
}

app.Run(app.Config{Title: "Counter", Width: 420, Height: 320}, view)
```

## 取向对照

| 来源 | 吸收的优点 | 在 Kite 中的落点 |
|---|---|---|
| MyGo 1.0 beta（`v1.0.0-beta.16` 系列，上游尚无正式 `v1.0.0` tag） | 视图只运行一次 + signals | `ui.Signal` / `ui.Memo` / `ui.Effect` / `Bind`、`Text`/`Background` 等属性自动跟随信号、`Show` 动态分支 |
| MyGo 1.0 beta | 原生 UI 桌面端无 cgo、purego 调系统 API | `internal/macos` 用 purego + Objective-C runtime；`CGO_ENABLED=0` 可构建 |
| MyGo 1.0 beta | 无窗口测试界面 | `ui.NewTester` 驱动真实布局、场景与事件，不需要打开窗口 |
| Viva | 组件函数 + 链式样式与主题 token | `ui.Column/Row/Flow/Stack/Center/Text/Wrap/RichText/Button/TextInput/TextArea/Checkbox/Select/Switch/Slider/Progress/Scroll/Divider/Spacer/Each/Grid`，`.Fill()/.Pad()/.Gap()/.Margin()/.Grow()/.Background(...)`；`ui.Theme` 明暗颜色 token 成对，`ui.Theme.Metrics` 与 `ThemeMode` 支持运行时切换 |
| Kite 自身取舍（与 Viva 路线不同） | 纯 Go 极低依赖与纯 CPU 绘制路径 | Go 侧唯一直接依赖是 `github.com/ebitengine/purego`（Viva 为 6 个直接依赖且在 macOS 使用 cgo，其 CPU 兜底为自研软件光栅器）；Kite 只有 CoreGraphics + CoreText CPU 绘制这一条路径（无 Metal/GPU 主路径，系统合成器上屏），不依赖 WebView |

## 特性

- **原生 macOS 窗口与菜单**：AppKit `NSApplication` / `NSWindow` / `NSView`，真实标题栏、缩放、激活与关闭语义；`App.SetMenu` 创建原生应用菜单栏、子菜单、快捷键与勾选态；`Window.Alert` 显示原生模态 `NSAlert`；`Window.OpenFile` / `Window.SaveFile` 弹出原生文件打开/保存面板；任意节点可挂 `.OnDropFiles(fn)` 接收 Finder 文件拖入（悬停 Accent 描边反馈）；输入框悬停自动显示 I 型光标，链接悬停显示手型光标。
- **macOS 桌面壳层（v0.7）**：`NewApp` 默认安装标准主菜单（`DefaultMainMenu`：App/Edit/Window，Quit 走 `terminate:` 与 `OnShouldClose` 策略、Close 走 `performClose:`，可用 `SetDefaultMenu`/`SetMenu` 控制）；`MenuHandle` 按 `MenuItem.Key` 原地更新勾选/禁用/标题不重建菜单，支持原生 `Selector` 选择子；非阻塞 `AlertSheet`/`OpenFileSheet`/`SaveFileSheet` 与 `ShowFormModal` 自定义表单弹窗（子 `ui.Engine` 跑 `owner` 树生命周期、Escape/Enter）；窗口位置/尺寸/置顶/全屏请求/窗口透明度/`Show`/`Hide`/`Focus` 与按调用方指定路径的 `SaveWindowFrame`/`RestoreWindowFrame`（异常显示器回退居中夹取），可配最后窗口关闭退出策略与 Dock `OnReopen`；状态栏 `StatusItem` 原生菜单图标、本地通知（未打包二进制优雅返回 `ErrNotificationsUnavailable` 不抛系统异常）、触控板捏合/轻扫回调、惯性滚动相位保护程序化 `ScrollTo`、Ctrl+click 触发右键菜单、应用/窗口失活自动 `CancelActiveGestures` 清理拖拽与按压。
- **受控状态过渡（v0.7）**：`Transition` 只驱动 paint-only 的背景/前景/边框色与透明度（默认 150ms、上限 300ms、easeOutCubic），中途改目标从当前显示值起算不排队；`Show` 移除/关闭取消，尊重 macOS Reduce Motion（开启立即跳终值），全部完成后停止 timer 且不再标记 `paintDirty`（空闲窗口零帧循环）。同时修复了 `Icon` Path 图标在非原点布局位置绘制到屏幕左上角的位置偏移问题。
- **原生绘制与 v0.6 绘制原语**：CoreGraphics 画圆角矩形、描边、线段与纯 Go `Path`（NonZero/EvenOdd 填充、线帽/连接/虚线）、位图（`LoadImage` 标准库解码 PNG/JPEG/GIF，`FitContain/Cover/Stretch/Original` 与圆角裁剪，后端有界 LRU `CGImage` 缓存不逐帧重建）、外阴影、多色线性渐变、`BeginTransparencyLayer` 子树组透明度与 2D 仿射变换；CoreText 绘制文字（CTLine 缓存与颜色解耦，绘制时设置填充色与字距），布局与绘制共用同一套度量。`Op` 布局在 v0.6 一次性定好供 1.0 冻结（新 `OpKind` 只追加、专用载荷进 `Scene` 表由 `Ref` 索引），`PaintScene` 严格断言状态栈平衡。
- **签名、公证与 DMG 分发（v0.8）**：`kite build` 支持 hardened runtime（Developer ID 默认开）、timestamp（非 ad-hoc 身份默认开）与 entitlements，`-info-plist` 类型化合并且显式参数/受保护核心键优先，默认写 `LSMinimumSystemVersion=12.0`（拒绝 `<12.0`），图标经 magic+`iconutil` 双重校验；staging 验签后采用同卷 `rename` + 备份回滚严格原子替换（失败不丢旧包）；新增 `kite dmg`（HFS+/APFS、固定 `/Applications` 链接、原子输出）与 `kite notarize`（`keychain-profile` 或 App Store Connect API Key，拒绝明文 `--password`，`submit`→有界 `wait`→`info` 确认 `Accepted`→`stapler`→`spctl`，超时带 submission ID 可续查）及受保护 Environment `release` 的 `release.yml` 流水线；根包提供 `Version`/`ResolveVersion()` 支持链接期版本注入。
- **事件驱动、空闲零帧**：只有状态变化或输入事件才 `setNeedsDisplay`，没有帧循环与轮询。
- **响应式**：`Signal`、`Memo`、`Effect`、`Bind`、`Batch`、`OnCleanup`；写入相等值不触发；Memo 值未变时截断传播。Effect 每次重跑或 `Stop` 前释放本次运行创建的子 Effect/Memo 与清理回调；`Show`/`Each`/`Dynamic` 分支或行移除、窗口关闭均释放所属 owner。
- **细粒度数据与异步模型**：`Context`/`CurrentContext` 窗口作用域上下文与窗口私有投递队列；`Watch`/`WatchOn`、`Selector`（按 `Is(k)` 翻转精确唤醒）、键级 `Set`；`Store` + `Field` 字段级缓存与按 key 复用旧引用的 `Reconcile`、`ListValueFunc`；键控 `Async`（取消、`context.Context` 传递、generation 丢弃迟到结果、同 key SWR）与 `Loading`/`Errored` 边界（普通 panic 与内部 pending 严格分离）。
- **可选组件包（`ui/<domain>`）**：12 个 opt-in 域包提供 90 个补齐组件，仅依赖公开 `ui` 与标准库，不进入核心-only 应用的依赖闭包；12 个可选包均已转正纳入 G8 稳定面；文档见组件目录「可选组件包」分组，示例见 `examples/gallery` 的 `optional` 页。
- **跨线程投递**：`Engine.Post(fn)` 与 `Context.Post(fn)` 使用窗口私有队列并只唤醒所属窗口（多窗口互不错执行、互不抢唤醒）；`ui.Post(fn)` 保留为进程级兼容队列。AppKit 主线程唤醒后执行，无窗口测试用 `Tester.Pump()` 或 `Scene()` 排空。
- **控件集**：`Column`、`Row`、`Flow`（横向换行容器，也可 `.Flow(on)` 开关）、`Grid`（固定列数等宽网格，隐式自动行）、`Stack`、`Center`、`Text`、`Wrap`、`RichText`、`Textf`、`Title`、`Button`、`PrimaryButton`、`Tabs`、`TextInput`（别名 `TextField`）、`TextArea`、`Checkbox`、`Select`、`RadioGroup`（roving tabindex 单选组）、`Switch`、`Slider`、`Progress`、`ColorPicker`、`Divider`、`Spacer`、`Scroll`、`HorizontalScroll`、`List`（固定行高虚拟列表）、`Splitter`（两栏拖拽/键盘比例分栏）、`FormField`（标签/帮助/错误字段容器）、`Combobox`（可输入子串过滤单选）、`Table`（可排序多列虚拟表格，支持 `Resizable` 列宽拖拽与 `MinWidth`）、`Tree`（虚拟层级树）/`TreeMulti`（多选树，普通/Cmd+点击/Shift 范围）、`Icon`（`Path` 或 `*Image` 图标）、`ImageView`（位图组件）、`Show`、`Each`。窗口内弹层与提示 `(*Node).Dialog`（模态弹窗、焦点圈定、Escape/外部点击规则）、`(*Node).Popover`（锚点非模态浮层）、`ui.NewToaster`（窗口级 Toast 通知栈）与 `Tooltip`（窗口级悬停气泡，鼠标穿透）同样已纳入 G8 稳定基线（自 `v1.3.0` 起正式生效）。文本节点支持 `.Monospace()` 系统等宽字体（`OpTextMono` 布局与 CoreText 绘制同源，配套可选 `MonospaceMeasurer`），语义色有 `ThemeSuccess`/`ThemeWarning`；`DateInput`（`YYYY-MM-DD` 日期输入与校验/步进）同样可用；其中 `DateInput`、`.Monospace()`/`MonospaceMeasurer` 与 `update.UpdatePrompt*` 自 `v1.4.0` 起转入 G8 稳定基线（常规 UI 组件已无 `Experimental:`）。

- **样式**：`Style(attrs...)` 可复用；`Width/Height`（顶层 Attr 泛型约束 `LengthValue`，支持响应式）与 `Percent`、泛型 `MinWidth/MaxWidth/MinHeight/MaxHeight`、`Padding*`/`Gap`/`Margin*`（顶层接受 `NumberValue` 响应式，链式 `Pad`/`Gap`/`Margin` 保持 float64）、`Grow/Shrink/NoShrink/Basis/Align/AlignSelf/Justify`、`Background/Foreground/Border/BorderColor/BorderWidth/Radius/FontSize/FontWeightOf/TextAlignment`；显式 `Background` 不被通用 hover 色覆盖；`BaseStyle` + `StyleWhen`（内置 `Hovered()`/`Pressed()`/`Focused()` 或 `Condition`）提供可覆盖的状态外观层；链式样式遇到不支持的 `any` 类型在构造时 panic；`ui.Theme*` 颜色令牌随窗口主题解析，`ui.Theme.Metrics` 提供字号/圆角/间距/控件尺寸尺度；`SetTheme` 仅颜色变化只重绘，`Metrics` 变化触发重排并保留显式 `.FontSize`/`.Radius`。
- **自定义组件协议**：任意容器可 `.Focusable()` 进入 Tab 链（`*Node` 即引用句柄，`RequestFocus`/`Blur`/`FocusedSig`）；`OnKey`/`OnPointerDown`/`OnPointerMove`/`OnPointerUp`/`OnHover` 支持向祖先冒泡、返回 `true` 消费，自定义指针捕获在移出控件但仍在窗口内持续送达、在离开窗口/窗口失焦/Escape/禁用/摘除时释放；`Role`/`AccessibilityValue`/`AccessibilityHint`/`OnAXSetValue` 自定义无障碍，原生动作闭包绑定稳定节点身份并支持原生 `setAccessibilityValue:`；提供无外观 `ButtonBase`/`CheckboxBase`/`SwitchBase`/`SliderBase`（支持垂直）/`TextFieldBase`；`Tabs`/`Select` 支持响应式 options 与通用 `SetOptions`；`PartRect`/`ItemRect` 公开子区域几何。任意节点支持 `.Draw(fn)` / `.DrawOver(fn)` 通过平台无关 `Canvas` 写自定义路径、位图、渐变、阴影、局部透明度/变换层与按尺寸缓存的 `CachedPath`（绘制回调内禁用 `Signal.Set`，用 `Peek` + 外层 `Effect` 调 `Repaint()`）；`.Transform(t)` 同步变换绘制、逆矩阵命中测试、IME `FocusedCaretRect` 与无障碍 `Bounds` 四链路，`.Opacity(v)` 做子树组透明度，奇异矩阵自动退化为恒等。详见文档站「自定义组件」指南。
- **布局**：列/行/等宽 `Grid`/横向 `Flow` 换行/叠层/垂直与横向滚动；`Show`/`Each` 为布局透明片段（类似 CSS `display: contents`）；`Px`/自然/`Fill`/`Percent`（无界滚动主轴退化自然尺寸）、Min/Max 外框夹取；两阶段线性 Flex（Grow、按 `Shrink×Basis` 收缩、min/max 冻结重分配、横向 `min-width:auto` 内容下限、`DimFixed` 默认不收缩）；`Margin` 外占位、`JustifySpaceBetween/Around/Evenly`、`AlignSelf`；滚动容器裁剪、叠加滚动条与贴底跟随；绘制视口剔除只发射与 clip 相交的 Scroll 子树及 Wrap/TextArea 可视行文本与选区。
- **大规模列表与文本/Tester 升级**：`List` 按 key 虚拟化行窗口（固定 `RowHeight`、默认 `overscan=3`、非 comparable `T` 可用，离窗销毁行 owner，`Index`/`Item` 信号原地更新不重建行），单/多选与方向键/Home/End、`EnsureVisible`/`ScrollToIndex`、roving focus 与 `AXRoleList`/`AXRoleRow`（`AXSelected`、1 起 `PosInSet`/`SetSize` 与原生 `AXIndex`）；`TextArea` 默认软换行（`.NoWrap()` 回退）带按段落增量行缓存；Unicode 16.0 UAX #29 grapheme 簇级光标/删除/折行与公开 rune/UTF-16/grapheme 坐标互转函数（BiDi 支持矩阵见 `docs/input.md`）；Tester 手动虚拟时钟 `SetClock`/`Advance`、定时/帧回调队列、修饰键 `HoldModifiers`/`ReleaseModifiers` 与 `Engine.HandleModifiers`（原生 `flagsChanged:` 接入）、`AssertTexts`/`WaitFor`。
- **输入**：鼠标悬停/按下/点击（任意节点可挂 `OnClick`，指针在节点内按下并释放才触发；禁用控件吞掉按下避免穿透）、文本鼠标定位与拖选、Shift+点击扩展选区、双击选词/三击选行与按词/行拖选、滚轮滚动、右键原生上下文菜单（.ContextMenu）、滑块点击与拖拽及方向键/Home/End/PageUp/PageDown、单行/多行文本编辑（字符、Backspace、Delete、方向键、Home/End、Option 按词移动与删除、Cmd 行/文档移动与删除、Shift 选区、Cmd/Ctrl+Z 撤销与 Shift+Cmd+Z/Ctrl+Y 重做、Tab/Shift+Tab 焦点遍历、Escape 失焦；单行 Enter 提交，多行 Enter 换行、Cmd/Ctrl+Enter 提交）、按钮键盘激活（聚焦后按 Enter 或空格）、复选框/开关空格切换、禁用态（指针与键盘忽略、灰化绘制并级联到后代）、IME 组合输入（NSTextInputClient 预编辑/提交与候选窗定位）、剪贴板快捷键（Cmd/Ctrl+A/C/X/V）。
- **无窗口测试**：`ui.NewTester(view, w, h)` 可 `ClickText`、`ClickKey`、`Click`、`ClickWithMods`、`ClickCount`、`Drag`、`Type`、`Press`、`Texts`、`HasText`、`Scene`、`Pump`；`FindKey`/`FindText`/`ClickKey`/`ClickText` 优先搜索最上层窗口弹层并先刷新布局坐标，返回节点的 `Bounds()` 可读绝对布局矩形；`SetClock`/`Advance`/`ClockNow` 驱动虚拟时间，`HoldModifiers`/`ReleaseModifiers` 模拟修饰键，`AssertTexts`/`WaitFor` 提供断言与等待（`WaitFor` 预算为虚拟时钟时间）；编程模型与无障碍诊断 `Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects` 与按无障碍角色查找的 `FindAX`/`PressAX`（均已纳入 `main` 的 G8 稳定基线）仅在 `NewTester` 采集，详见文档站「无窗口测试」与「性能基线与生命周期指标」页。

## 快速开始

要求：macOS 12+、Go 1.25+。不需要 WebView、前端构建或 cgo。

作为 Go module 依赖使用时，使用新壳层布局（`app` 包，与当前 `main` 一致）执行 `go get github.com/amuluze/kite/app@v1.5.0-rc.1`（包级 `go get` 会把 `purego` 依赖校验和一并写入 `go.sum`，随后直接 `go build` 即可；module 路径 `github.com/amuluze/kite` 不变，壳层包导入 `github.com/amuluze/kite/app`（`package app`），核心 UI 为 `github.com/amuluze/kite/ui`；壳层导入路径仍为旧根包的正式版 `v1.4.0` 用 `go get github.com/amuluze/kite@v1.4.0`）；在本仓库检出中直接构建与运行：

```bash
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go run ./examples/counter
CGO_ENABLED=0 go run ./examples/gallery   # 组件库、富文本链接、菜单与上下文菜单示例
CGO_ENABLED=0 go run ./apps/repolens -repo .   # 非示例真实 Git 工作台（在当前仓库上运行；详见 website/src/content/docs/docs/real-app.md）
```

验证产物确实没有 cgo：

```bash
CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter
go version -m /tmp/kite-counter | grep CGO_ENABLED
```

## API 速览

### 应用与窗口

```go
a := app.NewApp()                       // 主 goroutine
w, err := a.NewWindow(app.Config{
 	Title:     "Counter",
 	Width:     480,
 	Height:    520,
 	Resizable: true,
 	// ThemeMode 默认 app.ThemeSystem 跟随 macOS 明暗外观（含原生标题栏与菜单外观，可运行时用 w.SetThemeMode 切换）
 }, view)
// cfg 还支持 MinWidth/MinHeight（最小内容尺寸，会同时夹取初始尺寸与 Resize）、
// OnShouldClose func() bool（用户点关闭按钮 / Cmd+W / 关闭菜单时拦截，返回 false 取消关闭，
// 可直接用 w.Alert 弹确认框；程序调用 w.Close() 绕过该钩子）与 OnClosed func()（关闭后回调一次）。
// TitleBarStyle: app.TitleBarHidden 隐藏标题栏并延伸内容到窗口顶部（自绘头部容器加 .WindowDrag() 支持按住拖窗，头部内按钮仍可点击）
// w.Resize / w.SetMinSize / w.SetTitle / w.Close / w.Engine()
// idx, err := w.Alert(app.AlertOptions{Title: "确认", Message: "继续吗？", Buttons: []string{"继续", "取消"}})
// paths, err := w.OpenFile(app.FileDialogOptions{Title: "选择图片", Extensions: []string{"png", "jpg"}, AllowMultiple: true})
// path, err := w.SaveFile(app.FileDialogOptions{FileName: "导出.md", Extensions: []string{".md"}, CanCreateDirectories: true})
// 窗口关闭会释放引擎的响应式绑定与唤醒回调；之后 Engine.Post 返回 false
err = a.Run()                            // 阻塞直到退出
// a.Quit()
```

也可以直接用 `app.Run(cfg, view)` 创建单窗口应用。

自定义应用菜单栏在 `NewApp` 后、`Run` 前的主线程调用 `a.SetMenu` 安装；再次调用会整体替换菜单并注销旧菜单回调：

```go
err = a.SetMenu(
	app.Menu{Title: "App", Items: []app.MenuItem{
		{Title: "Quit", Shortcut: "q", OnClick: a.Quit}, // Shortcut 非空且 Modifiers 为 0 时默认 Cmd
	}},
	app.Menu{Title: "File", Items: []app.MenuItem{
		{Title: "New", Shortcut: "n", OnClick: func() { /* ... */ }},
		{Separator: true},
		{Title: "More", Items: []app.MenuItem{{Title: "Sub", OnClick: func() { /* ... */ }}}},
	}},
)
```

标准编辑命令使用 `ui.MenuAction` 预设，无需手写焦点查找；它们会自动路由到当前焦点窗口中的文本输入框，同样支持右键菜单：

```go
a.SetMenu(app.Menu{Title: "Edit", Items: []app.MenuItem{
	{Title: "Undo", Shortcut: "z", Action: ui.MenuActionUndo},
	{Title: "Redo", Shortcut: "z", Modifiers: ui.ModCmd | ui.ModShift, Action: ui.MenuActionRedo},
	{Separator: true},
	{Title: "Cut", Shortcut: "x", Action: ui.MenuActionCut},
	{Title: "Copy", Shortcut: "c", Action: ui.MenuActionCopy},
	{Title: "Paste", Shortcut: "v", Action: ui.MenuActionPaste},
	{Title: "Select All", Shortcut: "a", Action: ui.MenuActionSelectAll},
}})

ui.Column().ContextMenu(
	ui.MenuItem{Title: "Copy", Shortcut: "c", Action: ui.MenuActionCopy},
	ui.MenuItem{Title: "Paste", Shortcut: "v", Action: ui.MenuActionPaste},
)
```

节点右键菜单直接挂在任意 `ui.Node` 上，弹出原生 AppKit `NSMenu`（参数类型 `ui.MenuItem` 与 `app.MenuItem` 相同）：

```go
ui.Column().Padding(8).ContextMenu(
	ui.MenuItem{Title: "Reset", OnClick: func() { value.Set(0) }},
	ui.MenuItem{Separator: true},
	ui.MenuItem{Title: "Duplicate", Shortcut: "d", OnClick: duplicate},
).Children(func() {
	// 未设置 ContextMenu 的后代节点继承上面的菜单
	ui.Text("Right-click me")
})
```

### 状态与绑定

```go
n := ui.NewSignal(0)
doubled := ui.NewMemo(func() int { return n.Get() * 2 })

ui.Textf("%d", n)       // 跟随参数中的信号
ui.Textf("%d", doubled) // 跟随参数中的 memo
ui.Column().Style(ui.Background(func() ui.Color { ... })) // 函数、信号、memo 都可绑定

ui.Batch(func() { n.Set(1); n.Set(2) }) // 合并一次刷新

// 后台 goroutine：不直接写 Signal，先投递到 UI 线程
go func() {
	ui.Post(func() { n.Set(3) })
}()
ui.DrainPosted() // 仅 UI/测试线程手动排空；Scene、输入与 Tester.Pump 会自动调用
```

视图函数在窗口打开时只运行一次；`Set`/`Update` 只重跑读取了变化源的绑定，并请求重绘。`Signal` 本身是单线程状态：后台 goroutine 更新 UI 请通过 `ui.Post` 或 `Engine.Post`；`Engine.Close()`（窗口关闭时自动调用）释放根 owner 的绑定并注销唤醒回调。

### 组件与样式

```go
name := ui.NewSignal("Kite")
enabled := ui.NewSignal(false)
volume := ui.NewSignal(40.0)
color := ui.NewSignal(ui.Hex("#007AFF"))
count := ui.NewSignal(0)

ui.Column().Fill().Pad(24).Gap(14).Children(func() {
	ui.Text("Name").FontSize(12).Foreground(ui.ThemeMuted)
	ui.TextInput(name).Key("name").FillWidth().OnSubmit(func() { ... })
	ui.Checkbox(enabled, "Enable extra option")
	ui.Slider(volume, 0, 100).Width(260)
	ui.ColorPicker(color).Swatches(ui.Hex("#007AFF"), ui.Hex("#34C759"), ui.Hex("#FF3B30"))
	ui.Show(enabled, func() {
		ui.Text("Extra option is enabled.")
	}, func() {
		ui.Text("Extra option is disabled.")
	})
	ui.Spacer()
	ui.PrimaryButton("Increment").OnClick(func() { count.Update(func(v int) int { return v + 1 }) })
})
```

样式既可链式调用（Viva 风格），也可复用：

```go
page := ui.Style(ui.Width("fill"), ui.Height("fill"), ui.Padding(24), ui.Gap(12))
ui.Column().Style(page...).Children(...)
```

### 无窗口测试

```go
tt := ui.NewTester(view, 320, 240)
tt.ClickText("Increment")   // 按标签点击控件
tt.HasText("Count: 1")      // 断言绘制出的文本
tt.Drag(x1, y1, x2, y2)     // 拖拽滑块
tt.ClickKey("name")
tt.Type("Ada")
tt.Press("Backspace")
tt.Press("Enter")
tt.Pump() // 执行后台 Post 的工作并重建场景
_ = tt.FindKey("name").Bounds() // 绝对布局矩形
```

## 打包为 .app

仓库内置纯 Go 打包与资源工具 `cmd/kite`，提供 `kite build`、`kite dmg`、`kite notarize`（构建侧强制 `CGO_ENABLED=0` 编译，外部命令以独立 argv 调用、不经 shell）以及构建期 SVG 资源编译子命令 `kite icon`（把 SVG 子集编译为纯 Go `ui.Path` 源码，运行时零 XML 解析、无额外依赖；用法、支持子集与 `-check` CI 校验见 [Icon 组件页](https://github.com/amuluze/kite/blob/main/website/src/content/docs/components/icon.md)）：

```sh
# 1. 本地 ad-hoc 签名（适合本机运行，无需证书）
go run ./cmd/kite build -o dist/Counter.app -name "Kite Counter" \
  -id com.amuluze.kite.counter -version 1.0.0 -build-version 1 \
  -sign - ./examples/counter

# 2. Developer ID universal2 签名（默认开 hardened runtime 与 timestamp）+ DMG
go run ./cmd/kite build -universal -sign "Developer ID Application: Your Org (TEAMID)" \
  -entitlements ./entitlements.plist -o dist/Counter.app ./examples/counter
go run ./cmd/kite dmg -o dist/Counter.dmg -sign "Developer ID Application: Your Org (TEAMID)" dist/Counter.app

# 3. 公证 staple（使用 keychain profile 或 App Store Connect API Key；不支持明文 -password）
go run ./cmd/kite notarize -keychain-profile my-profile dist/Counter.dmg
```

主要能力与 v0.8 迁移注意点：
- `-universal` 用 `lipo -create` 合并 arm64+x86_64 并在签名前执行 `lipo <bin> -verify_arch` 双架构校验；签名后验证升级为 `codesign --verify --deep --strict`。
- `LSMinimumSystemVersion` 从 v0.7 的“默认不写入”改为默认写入 `12.0`，传入低于 `12.0` 的值在预检直接拒绝（`Options` 新增字段追加在末尾，按位置构造字面量需改用字段名）。
- `.icns` 图标除扩展名外还会校验 `icns` magic/长度并经 `iconutil` 实转验证；`-hardened-runtime` 与 `-timestamp` 是三态开关（`auto` 默认规则：hardened runtime 仅 Developer ID Application 身份开启，timestamp 仅非空非 `-` 身份开启，可用 `=true`/`=false` 覆盖）。
- `-info-plist` 支持类型化合并自定义键（核心受保护键与显式参数优先，其余键保留），另有 `-lsui-element`、`-document-types`（JSON 内联或文件）和 `-ldflags` 透传；`app` 包导出变量 `Version`（`var Version = ""`）与 `ResolveVersion()` 支持 `-ldflags "-X github.com/amuluze/kite/app.Version=..."` 注入与 BuildInfo/`dev` 回退（当前 `main` 起壳层包由根包迁至 `app`，`v1.4.0` tag 仍为根包导入，见文档站稳定性迁移说明）。
- 严格原子替换：staging 构建验签通过后先把旧 `.app` `Rename` 到同级备份目录再 `Rename` 新包，发布失败立即回滚旧包（回滚再失败则保留备份并在错误中给出路径），不会覆盖没有 `Contents/Info.plist` 标记的目录或符号链接。DMG 生成只创建固定指向 `/Applications` 的符号链接并原子替换已存在的普通 `.dmg` 文件。
- `.github/workflows/release.yml` 提供 tag 祖先/CI/README（可用 `README_VERSION_CHECK=0` 关闭）preflight 与 `workflow_dispatch` 无证书 dry-run。tag push 在 preflight 通过后总会跑真实 ad-hoc universal2 `dry-run`；仅当仓库 Variable `KITE_SIGNED_RELEASE=true` 时才进入绑定 GitHub Environment `release` 的 `build-signed` 签名公证发布。同名 Release 不存在时由流水线 `gh release create`；已存在但没有任何资产（纯源码 Release）时用无 `--clobber` 的 `gh release upload` 首次上传资产且不改动既有 Release Notes；已有任意资产则拒绝覆盖。产物名前缀 `APP_SLUG` 与包路径 `APP_PACKAGE` 等通过 job `env` 配置，appcast 下载地址指向当前应用仓库自身。

打包命令完整 30 个 CLI 参数、默认值（由 `doc:check` 自动与 CLI 对账）与 `release.yml` secrets 说明见文档站“打包、签名与公证分发”页（站点路径 `/docs/packaging/`，源文件 `website/src/content/docs/docs/packaging.md`）；`kite icon` 参数另见 Icon 组件页。

## 架构

```text
应用 main
  ├─ app（github.com/amuluze/kite/app：应用 / 窗口 / 菜单 / 对话框 / 通知壳层）
  ├─ ui（与平台无关）
  │   ├─ reactive: Signal / Memo / Effect / Bind / Batch
  │   ├─ element + widgets + style + theme
  │   ├─ layout: 自然尺寸测量 → place 绝对布局
  │   ├─ scene: 平台无关绘制列表（OpRect..OpUnclip 与 OpPath..OpPopTransform、OpTextMono，共 15 种 OpKind）
  │   └─ engine: 命中测试、焦点、输入、Tester
  └─ internal/macos（darwin && !ios）
      ├─ purego + objc runtime：NSApplication / NSWindow / KiteView
      ├─ CoreGraphics / CoreText：场景绘制与文字度量
      └─ 回调：鼠标、键盘、缩放 → ui.Engine
```

`ui` 不依赖 macOS，平台后端只消费 `ui.Scene` 并把输入交回 `ui.Engine`。因此布局/交互/响应式可直接在 `go test` 中验证，原生层只负责窗口、事件与绘制。

`Engine.Post`/`Context.Post` 投递到各窗口 `Engine` 的私有队列，只唤醒对应窗口视图并在该引擎的 `Scene`、输入处理、`Tester.Pump` 或原生 `OnWake` 中排空；`ui.Post` 的全局队列是进程级兼容队列，同样由这些入口排空。

## 当前边界

- 仅桌面 macOS（arm64 本机开发验证；CI 必需 `go` 在 `macos-15-intel` 原生执行 x86_64 测试并交叉编译 arm64，另有非阻断 `go-arm64` 在 `macos-latest` 原生执行 arm64 测试与竞态测试，均 `CGO_ENABLED=0`）；其它平台编译为明确报错的桩。
- 绘制走 CoreGraphics/CoreText（系统合成器可加速），暂未实现 Metal 自定义管线或 GPU 特效。
- `Text` 为单行文本，`Wrap` 支持按内容宽度自动换行，`RichText` 支持多个 Span 行内混排字号、字重与颜色/主题令牌并跨片段换行；三者支持 `MaxLines` 行数限制与 `…` 省略（Text 限 1 行），Text、Wrap 与 `RichText`（`main` 扩展，支持链接共存）支持 `.Selectable()` 只读拖选与 `Cmd/Ctrl+C`/`MenuActionCopy` 复制（RichText 另支持 `LinkSpan` 回调链接与 `URLLinkSpan`/`Span.URL` 链接点击（默认经 `NSWorkspace openURL:` 打开 URL，可用 `Engine.SetURLOpener` 覆盖）；含链接时支持 Tab 聚焦链接组并用方向键切换、Enter/Space 激活（含 URL 链接）；跨控件连续选区与行内图片暂不支持）。
- IME 预编辑/提交、`replacementRange` 精确替换（UTF-16 组合文本坐标空间）、预编辑内部 `selectedRange` 子选区与局部 `setMarkedText` 编辑、组合文本上下文查询（`attributedSubstring` 与 `selectedRange` 同下标空间）、鼠标点选字符索引（`characterIndexForPoint`）已接入；无障碍已提供语义快照并桥接原生 AppKit 无障碍树（角色、标签、值、启用状态、屏幕坐标与 Press/Increment/Decrement 动作，密码控件值以掩码暴露；`main` 另补齐原生元素池化身份稳定与旧引用实时值原地同步、值/标签/布局/焦点变更通知、`"focus"` 动作与 `accessibilityFocused` 双向焦点及 `accessibilityHitTest:`，并补齐 `Tabs` 的 `AXTab` 逐项节点与 `AXList`/`AXTabGroup` 原生父子层级嵌套，经真实窗口 selector 级冒烟验证）；自动填充与真人开启 VoiceOver 的逐控件实机听读（需在辅助功能权限环境人工验证）仍未执行/未完整覆盖。
- 滚动容器支持垂直与横向滚动及可拖拽叠加滚动条（`main` 默认闲置自动隐藏、滚轮/键盘选中 reveal/轨道悬停均点亮，可用已纳入 G8 的 `ScrollbarAutoHide` 关闭；`ScrollToSmooth`/`ScrollToXSmooth` 平滑程序化滚动亦已纳入 G8 并尊重 Reduce Motion；无自绘橡皮筋回弹或鼠标滚轮物理惯性，触控板原生 `momentumPhase` 惯性尾抑制已支持，见文档站输入指南）；受控过渡仅覆盖背景/前景/边框色与透明度（v0.7 `Transition`）；打包侧 `kite build`/`kite dmg`/`kite notarize` 与 `release.yml` 已实现 codesign 硬化参数、DMG、notarytool/stapler 调用与受保护发布流水线，曾于 2026-12-25 在本机使用 1 个 `Developer ID Application` 身份实测 universal2 硬签 app/DMG 的 `codesign --verify --deep --strict`、`lipo` 双架构与 `hdiutil verify` 通过（`TeamIdentifier=<redacted>`、hardened runtime + timestamp；当前钥匙串复核已为 0 个身份，见下条），但真实 Apple 公证、干净 Mac Gatekeeper 放行与正式签名更新链路在缺少 App Store Connect 公证凭据、`release` Environment secrets 与干净测试机的环境仍属于未验证（`不可验证`）。代码编辑与差异展示可由可选包 `ui/code` 提供（`CodeEditor` 为基于核心 `TextArea` 的等宽、行号、支持 IME/选区/撤销重做与只读/禁用编辑的包装，另有行级 `CodeDiff`/`CodeMerge`，均不含语法高亮或 LSP，也不是原生专用代码控件）；原生 `NSDatePicker` 日期/时间选择桥接未实现（纯 UI 月历与日期/时间选择见可选包 `ui/calendar`）。自动更新已由显式 opt-in 的独立包 `github.com/amuluze/kite/update` 提供（不进 `ui` 依赖闭包；Ed25519 签名 JSON appcast、HTTPS 强制、严格 SemVer 防降级、流式 size/SHA-256 核对、ZIP/DMG 提取、codesign `--deep --strict` 与 Team ID 比对及 stapler/spctl 票据校验、`__kite_updater_helper` 纯 Go 同卷 rename 切换与崩溃/非零退出自动回滚；helper 安装前校验 `0600` job 文件/`0700` 目录与结果路径边界，并在切换前按现有目标包身份复核新包 codesign、TeamID/ad-hoc 与 BundleID），另提供可选 `UpdaterModel`，不含 Sparkle XPC 守护，要求应用显式 import 并主动调用 `Check`/`Download`/`InstallAndRelaunch` + `App.Quit()`。自 `v1.0.0` 起正式 API 冻结（`v1.0.0-rc.1` 起候选冻结；`Experimental:` 符号与 `internal/` 除外）。

以下 `v1.0.0` / `v1.1.0` / `v1.1.1` / `v1.2.0` / `v1.3.0` / `v1.4.0` 全量实机矩阵的非关键边界按 `TEST.md` §8.1 四态如实标为 `不可验证` 或 `未执行`（**无任何必需项处于 `失败`**）。项目负责人已于 2026-12-24 明确签字豁免以下全部未验证/未执行非关键边界，该豁免继续适用于 `v1.4.0`，豁免不改变四态且已逐条写入 `v1.4.0` Release Notes；本版本正式分发以源码与 Go module 为主（GitHub Release 无二进制资产）（不藏脚注，完整逐项环境/日期/证据路径见文档站 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)）：

- **`不可验证`（缺公证凭据与干净测试机）**：本机 2026-12-26 复核 `security find-identity -v -p codesigning` 在所有用户钥匙串及 System.keychain 均为 **0 valid identities**（2026-12-24 时曾有 1 个 `Developer ID Application: <redacted> (<redacted>)`，当前钥匙串已不可用），且没有 notarytool keychain profile、`AuthKey_*.p8` 或 `~/.appstoreconnect/private_keys`，GitHub `release` Environment secrets 只读 API 返回 404；因此 Apple 云端公证与 `stapler staple` 真实票据、带 quarantine 的 DMG 在干净 macOS 12 / 最新 macOS 双击 Gatekeeper 放行，以及正式签名 universal2 包在 Intel 真机 / Rosetta 2 上的端到端运行均 `不可验证`（本机 ad-hoc codesign 与跨编译已通过）。
- **2 小时连续实机 soak**：纯空闲 2 小时连续实跑已于 2026-12-26 **通过**（`7200.008s`、240 个 30s 窗口，`proc_pid_rusage` footprint 首尾中位仅 `+0.094 MB`、CPU 中位 `25.9 ms/30s`、空闲绘制与活动过渡全程 `0`、`Diagnostics` 稳定、结束绘制 ping 正常；工具 `internal/tools/soakprobe`）。**程序化高频交互 soak（`soakprobe -mode interactive`，生产 `NSApp.run` 循环 + `Engine.Post` 混合输入）于 2026-12-28 实跑 `失败`**：目标 25 动作/秒下前 30 分钟采样稳定（footprint `96.7–139.0 MB`、窗口步延迟 p95 `15.05–16.89 ms`），在第 `1919.6s`（约 32 分钟）子进程因 `lruCache.getOrAdd` 删除缓存键哈希读到被改写的字符串指针触发 `SIGSEGV`（退出码 2，判据判失败、无 `ok=true`）；根因尚未定位（保留为已知未解决缺陷）。真人在键盘前的人机高频交互 2 小时矩阵仍为 `未执行`。
- **`未执行`（需人工交互、辅助功能权限或物理硬件环境）**：第三方/日/韩输入法和 Emoji 面板的候选窗与重写人工截图核验；开启 VoiceOver 后的逐控件朗读与动作人工核验；多显示器外接拔插与睡眠唤醒跨屏 Retina 人工操作、跨应用真人剪贴板粘贴（跨进程系统 AX 接口 `TestAXSystemClientIPC` 已在解锁且受信任会话实测 `通过`，锁屏会话按系统安全策略自动 Skip；跨进程 AX 接口验证不等于真人听语音）。
- **`未执行`（时序依赖公证凭据与正式签名包）**：旧 Developer ID 正式签名包在干净账户内更新到 rc 的正式链路、`v1.0.0-rc.1 → v1.0.0`（或 `rc.2`）以及 `v1.0.0 → v1.1.0` / `v1.1.0 → v1.1.1` / `v1.1.1 → v1.2.0` / `v1.2.0 → v1.3.0` / `v1.3.0 → v1.4.0` 正式端到端更新与故障包注入演练（本机 ad-hoc 更新成功、非零退出回滚、`SIGKILL` 崩溃回滚与 PID 超时保护已实进程 `通过`）。

## 文档站

`website/` 包含基于 Astro 6 + Starlight 0.40 **默认预设**的中文文档站：指南、组件目录（参考 Viva 组件文档组织）、API 参考、Kite Counter 案例与内置 Pagefind 搜索。站点不自定义样式、颜色与布局，直接使用 Starlight 默认主题、组件、代码高亮和搜索。

```sh
cd website
bun install --frozen-lockfile   # 与 CI / Dockerfile 一致按 bun.lock 锁定安装
npm run check        # 需要 TypeScript 6
npm run build
npm run doc:check    # 类型检查 + 构建 + 门禁自测 + 站内链接扫描
npm run preview      # http://localhost:4321
```

文档站详情、内容维护与品牌标识约定见 [`website/README.md`](website/README.md)；`doc:check` 会先跑门禁反例自测与源级对账（sidebar/总览/目录双向覆盖、目录/计划布局对账、页面契约、与 `go doc` 的 API 签名/字段核对、G5 反向覆盖、G8 API 冻结与 CLI 参数对账、文档 Go 代码块实编译），再做类型检查、构建和站内链接与 `#` 锚点及 sitemap 扫描（需本机安装 Go 工具链供 `go doc` 与 `kite __flags-json` 参数对账使用）。需要容器化部署时使用 `website/Dockerfile`、`website/compose.yml` 与 `website/nginx.conf`（说明见该 README 的“容器镜像与部署”）。标识为一只展翅、叉尾、带钩喙的鸢（猛禽），不是纸鸢；logo 位于 `website/src/assets/logo.svg`，icon 位于 `website/public/favicon.svg` 与 `website/public/apple-touch-icon.png`。

## 目录

```text
.
├── app/                                     公开桌面壳层包（package app，导入 github.com/amuluze/kite/app）：App/Window/Config/Menu/Dialog/Notify/StatusItem/Version；内部按跨平台类型与 _darwin/桩分文件，根目录不存放 .go 源文件
├── go.mod                                   module github.com/amuluze/kite（唯一直接依赖 purego，Go 1.25+）
├── ui/                                      核心公开跨平台 UI 包（信号、基础组件、Sheet/Drawer、弹层、布局、场景、引擎、Tester）
│   ├── display/                             可选展示/排版组件包（Label/Card/Badge/Tag/Item/...）
│   ├── feedback/                            可选反馈组件包（Alert/Empty/Result/Skeleton/Spinner/...）
│   ├── overlay/                             可选浮层组件包（AlertDialog/DropdownMenu/Popconfirm/HoverCard/Tour）
│   ├── inputs/                              可选高级表单输入组件包（InputNumber/InputOTP/InputTag/Rate/...）
│   ├── navigation/                          可选导航与页面结构组件包（Accordion/Breadcrumb/Sidebar/Menubar/...）
│   ├── media/                               可选媒体与内容展示组件包（Avatar/Carousel/Bubble/Message/...）
│   ├── data/                                可选数据交互组件包（ColumnResize/ReorderList/ReorderGrid）
│   ├── calendar/                            可选日历/日期时间选择包（Calendar/DatePicker/TimePicker）
│   ├── chart/                               可选图表/图形组件包（Chart/ChartArea/ChartBar/Graph/...）
│   ├── command/                             可选命令面板组件包（Command）
│   ├── markdown/                            可选 Markdown 渲染包（Markdown）
│   └── code/                                可选代码展示/编辑包（CodeDiff/CodeMerge/CodeEditor，无语法高亮）
├── update/                                  公开自动更新包（Ed25519 appcast、验签下载、helper 原子切换与回滚、UpdatePrompt）
│   └── internal/testapp/                    updater 进程级测试夹具可执行程序（仅测试构建）
├── internal/                                私有包：顶层只放库包（非 package main），所有内部 CLI 工具统一收在 tools/
│   ├── macos/                               AppKit/CoreGraphics/CoreText 原生后端（purego，无 cgo，含 ax.go）
│   ├── bundle/                              打包分发实现库（.app、universal2、签名硬化、DMG、公证、原子替换）
│   ├── iconc/                               构建期 SVG 子集到 ui.Path 的编译库（供 kite icon 调用）
│   └── tools/                               内部可执行工具：updatetool、apidump、docblockwrap、gen_grapheme、perfprobe、soakprobe
├── cmd/kite/                                纯 Go CLI 入口（kite build / dmg / notarize / icon / __flags-json）
├── examples/
│   ├── counter/                             入门参考应用（计数器/文本框/勾选/滑块/Show；只依赖核心 ui）
│   └── gallery/                             综合示例应用（含 optional 可选组件演示页、菜单与富文本）
├── apps/repolens/                           非示例真实产品检验：本地 Git 工作台（只准 import 公开包与标准库）
│   ├── assets/                              应用图标资源（icons/）
│   └── internal/                            应用私有子包（appui、gitsvc、prefs、updsvc、appbundle、appicons）
├── website/                                 Astro 6 + Starlight 0.40 默认预设中文文档站
│   ├── scripts/                             门禁与自测（*.test.mjs）、api-freeze.json、optional-components.json 与生成器
│   ├── public/                              favicon.svg 与 apple-touch-icon.png
│   └── src/
│       ├── content/docs/                    内容集合：docs/ 指南、components/ 组件与包概览、api.mdx 及根级 mdx 入口页
│       ├── pages/                           仅静态端点 sitemap.xml.ts 与 robots.txt.ts（无自定义页面/布局覆盖）
│       └── assets/                          logo.svg 与 counter.png
├── .specs/
│   ├── domain/                              Domain Spec 长期不变量（component-extension.md，stable）
│   └── tasks/archive/                       已归档 Task Spec（活动 .specs/tasks/*.md 被 .gitignore 忽略，不入 git）
├── .plans/
│   └── archive/                             已完成/废弃 Plan 归档（活动 Plan 放 .plans/ 顶层且不入 git）
├── .github/workflows/
│   ├── ci.yml                               CI：go（macos-15-intel）、go-arm64（非阻断）与 docs（ubuntu-latest）
│   └── release.yml                          受保护的签名公证与 Release 流水线（含无证书 dry-run）
├── README.md / AGENTS.md / DESIGN.md        用户入口、协作入口与视觉设计意图
├── DOCUMENT.md / TEST.md                    Kite 文档规范与测试验证规范
└── LICENSE                                  Apache License 2.0
```
目录门禁 `checkRepoLayout` 按 git 候选跟踪集（`git ls-files --cached --others --exclude-standard`）核对上树路径与 `AGENTS.md` 关键目录；被 `.gitignore` 忽略的本地活动文件（如 `.plans/<task>.md`、`.specs/tasks/<task>.md`、`.omp/skills/`）不进入受管目录地图（详见 `DOCUMENT.md` §2.2/§3.10）。
