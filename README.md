<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="website/src/assets/logo-lockup-dark.svg" />
    <img src="website/src/assets/logo-lockup.svg" alt="Kite" height="76" />
  </picture>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="Apache 2.0 License" />
  <img src="https://img.shields.io/badge/platform-macOS%2012%2B-informational" alt="macOS 12+" />
  <img src="https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.25+" />
  <img src="https://img.shields.io/badge/cgo-disabled-success" alt="CGO disabled" />
</p>

纯 Go、**无 cgo** 的 macOS 原生桌面框架。Kite（鸢）取名自翱翔的猛禽；品牌标识采用 Squircle Cut——圆角方形内嵌 45° 圆角负空间槽的抽象符号，不以具象鸟形或纸鸢表现：采用「视图只运行一次 + 信号驱动绑定」的编程模型与链式组件样式/主题 token，通过 purego 直接调用 AppKit，用 CoreGraphics 与 CoreText 完成 CPU 绘制，交付单个原生可执行文件——无 WebView、无前端构建链、无运行时样式表解析。

当前版本：`v1.5.1`（性能与渲染管线优化版：新增 P1/P2 默认生效的 CPU 绘制快路径与自适应损伤局部重绘、P3 默认对齐显示器 vsync 的 `CVDisplayLink` 动画显示时钟（空闲 0 定时器、隐藏/最小化暂停、虚拟时钟不变），以及默认关闭、通过 `(*app.Window).SetMetalRenderer(true)` opt-in 的 P4 纯 purego Metal GPU 渲染后端（不支持或异常场景自动回退 CoreGraphics）；公开导出与 G8 冻结基线由 `v1.5.0` 的 **1766** 纯增量增至 **1769**（新增 3 个非 `Experimental:` 方法，0 删除、0 既有签名变更、**0** 个 `Experimental:`），壳层导入路径保持 `github.com/amuluze/kite/app`（`package app`）不变；高频交互 2h soak 已于 2026-12-29 修复后按原参数复跑 `通过`，接入 P1–P4 并开启 Metal 的 2h 交互 soak（`soakprobe -metal`）已于 2026-12-30 补跑 `通过`（tag 发布当时 Release Notes 如实写 `未执行`，纯 `-mode idle` 2h 在 P1–P4 后未重跑））。运行要求：macOS 12+、Go 1.25+。许可证：[Apache License 2.0](LICENSE)（Copyright 2026 amuluze）。

| 发布通道 | 版本与状态 | 获取命令 | 说明 |
| --- | --- | --- | --- |
| 正式版（推荐生产钉版） | `v1.5.1`（`/releases/latest` 指向它） | `go get github.com/amuluze/kite/app@v1.5.1` | 壳层包 `github.com/amuluze/kite/app`（`package app`），`ui`/`update`/`ui/<domain>` 导入不变；G8 与公开导出均为 **1769**（较 `v1.5.0` 纯增量 +3 方法、0 删除 0 签名修改）、**0** 个 `Experimental:` |
| 上一正式版 | `v1.5.0` | `go get github.com/amuluze/kite/app@v1.5.0` | 壳层包位于 `github.com/amuluze/kite/app`，12 个可选包转正；G8 与公开导出为 **1766**、`0` 个 `Experimental:` |
| 早期正式版（旧根包布局） | `v1.4.0` | `go get github.com/amuluze/kite@v1.4.0` | 壳层包在 module 根 `import "github.com/amuluze/kite"`（`package kite`），核心 UI 为 `github.com/amuluze/kite/ui`；G8 稳定面 **901** 个符号 |

- **壳层路径迁移（自 `v1.5.0` 起，`v1.5.0-rc.1` 候选已提前包含）**：原根包 `github.com/amuluze/kite`（`package kite`）一次性迁入 `github.com/amuluze/kite/app`（`package app`），导出签名不变；从旧根包迁移时把 import 改为 `github.com/amuluze/kite/app`、前缀 `kite.` 改为 `app.`（或写别名 `kite "github.com/amuluze/kite/app"` 免改调用处），`-ldflags -X` 路径改为 `github.com/amuluze/kite/app.Version`。包级 `go get github.com/amuluze/kite/app@v1.5.0` 会同时写入 `purego` 校验和到 `go.sum`，无需额外 `go mod tidy`。完整映射见 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)。
- **已关闭的高频交互 soak 缺陷**：原 2026-12-28 高频交互 soak `失败` 的根因已定位并修复（`internal/tools/soakprobe` 的 `proc_pid_rusage` 采样缓冲区越界写堆），新增回归测试 `TestSampleProcDoesNotOverflowStruct`，2026-12-29 按原参数 2h 复跑 `通过`（`SOAK_VERDICT ok=true`，退出码 0）；正式 `v1.5.0` 已包含该修复，详见下方 [当前边界与已知风险](#当前边界与已知风险)。

**导航**：[第一个窗口](#第一个窗口) · [快速开始](#快速开始) · [设计取向](#设计取向) · [核心能力](#核心能力) · [API 速览](#api-速览) · [打包与分发](#打包与分发) · [架构](#架构) · [当前边界与已知风险](#当前边界与已知风险) · [测试与文档站](#测试与文档站) · [目录](#目录) · [仓库治理](#仓库治理) · [许可证](#许可证)

## 第一个窗口

下面是完整可编译程序（`package main`），复制为 `main.go` 后执行 `go mod init example.com/hello` 与上方的 `go get` 即可运行：

```go
package main

import (
	"github.com/amuluze/kite/app"
	"github.com/amuluze/kite/ui"
)

func main() {
	count := ui.NewSignal(0)

	view := func() {
		ui.Column().Fill().Pad(24).Gap(12).Children(func() {
			ui.Textf("%d", count).FontSize(44).Bold()
			ui.PrimaryButton("Increment").OnClick(func() {
				count.Update(func(v int) int { return v + 1 })
			})
		})
	}

	// 视图函数只在窗口创建时运行一次；count 变化时只重算读取它的文本绑定。
	if err := app.Run(app.Config{Title: "Counter", Width: 420, Height: 320}, view); err != nil {
		panic(err)
	}
}
```

## 快速开始

**环境要求**：macOS 12+、Go 1.25+；不需要 Node、Rust、Xcode 命令行工具或 cgo。

在仓库检出目录中构建、测试并运行示例（作为外部依赖引入时使用上方的 `go get` 命令）：

| 命令 | 用途 |
| --- | --- |
| `CGO_ENABLED=0 go build ./...` | 构建全部包与示例 |
| `CGO_ENABLED=0 go test ./...` | 运行全部测试 |
| `CGO_ENABLED=0 go run ./examples/counter` | 入门计数器/表单示例（只用核心 `ui`） |
| `CGO_ENABLED=0 go run ./examples/gallery` | 综合组件库 + `optional` 可选组件演示页 |
| `CGO_ENABLED=0 go run ./apps/repolens -repo .` | 非示例真实 Git 工作台（详见 [real-app 指南](website/src/content/docs/docs/real-app.md)） |
| `CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter` | 构建单文件产物并核对是否无 cgo |

确认产物确实不含 cgo：

```bash
go version -m /tmp/kite-counter | grep CGO_ENABLED
```

## 设计取向

| 维度 | Kite 的设计选择 | 实现落点 |
|---|---|---|
| 编程模型 | 视图函数只运行一次，属性绑定信号，只重算读取变化源的绑定 | `ui.Signal` / `ui.Memo` / `ui.Effect` / `Bind`、`Text`/`Background` 等属性自动跟随信号、`Show` 动态分支 |
| 原生桌面壳层 | 纯 Go 直连 macOS AppKit，不引入 cgo 与 WebView | 壳层包 `app` 与后端 `internal/macos` 用 purego + Objective-C runtime；`CGO_ENABLED=0` 可构建 |
| 组件与样式 | 组件构造函数 + 链式样式 + 统一主题 token | `ui.Theme` 明暗颜色 token 成对，`ui.Theme.Metrics` 与 `app.ThemeMode` 支持运行时切换；链式 `.Pad()`/`.Gap()` 与可复用 `ui.Style(...)` 并存 |
| 绘制路径 | 默认 CoreGraphics + CoreText CPU 绘制与自适应局部损伤重绘；动画显示时钟默认对齐 vsync（`CVDisplayLink`）；可选 opt-in 纯 purego Metal GPU 渲染器 | 唯一直接 Go 依赖是 `github.com/ebitengine/purego`；文字度量与布局共用 CoreText；`(*app.Window).SetMetalRenderer(true)` 开启 Metal（内部 `internal/macos` 运行时编译 MSL），异常/不支持场景自动回退 CG |
| 测试与验证 | 无窗口驱动真实布局/场景/事件，配合原生主线程冒烟与手工压力探针 | `ui.NewTester` 无窗口测试、`app`/`internal/macos` 原生测试、`internal/tools/perfprobe` 与 `soakprobe` 探针 |

## 核心能力

| 能力域 | 包含内容 |
| --- | --- |
| 窗口与桌面壳层 | 原生 `NSWindow`/`NSView`、明暗 `ThemeMode`（含原生标题栏外观）、`MenuHandle` 原地更新菜单与原生 `Selector`、标准 `DefaultMainMenu`（Quit 尊重 `OnShouldClose`）、非阻塞 `AlertSheet`/`OpenFileSheet`/`SaveFileSheet`、`ShowFormModal` 自定义表单弹窗、`SaveWindowFrame`/`RestoreWindowFrame` 显示器异常回退、`StatusItem` 状态栏、本地通知（未打包二进制优雅返回 `ErrNotificationsUnavailable`）、`TitleBarHidden` + `.WindowDrag()` 自绘标题栏、触控板捏合/轻扫、文件拖入 `.OnDropFiles` |
| 响应式与异步 | `Signal`/`Memo`/`Effect`/`Bind`/`Batch`/`OnCleanup`（相等写入不触发、owner 随分支移除释放）；`Context`/`Watch`/`Selector`/`Store`/`Field`/`Reconcile`；键控 `Async`（取消、迟到结果丢弃、SWR）与 `Loading`/`Errored` 边界；`Engine.Post`/`Context.Post` 窗口私有队列（多窗口互不抢唤醒）与进程级 `ui.Post` |
| 布局 | `Column`/`Row`/`Flow` 换行/`Grid` 等宽网格/`Stack`/`Center`/`Scroll`/`HorizontalScroll`；`Px`/`Fill`/`Percent`/`Min*`/`Max*`、`Grow`/`Shrink`/`Basis`/`Justify*`/`AlignSelf`；两阶段线性 Flex、`Margin` 外占位；`Show`/`Each` 布局透明片段；Scroll/Wrap/TextArea 可视区裁剪与绘制剔除 |
| 核心控件与弹层 | `Text`/`Wrap`/`RichText`/`Textf`/`Title`、`Button`/`PrimaryButton`/`Tabs`、`TextInput`（别名 `TextField`）/`TextArea`/`Checkbox`/`Select`/`RadioGroup`/`Switch`/`Slider`/`Progress`/`ColorPicker`/`DateInput`/`Divider`/`Spacer`/`Icon`/`ImageView`；`List` 虚拟列表、`Table` 多列虚拟表格（列宽 `Resizable`/`MinWidth`）、`Tree`/`TreeMulti`、`Combobox`、`FormField`、`Splitter`；`(*Node).Dialog`（焦点圈定）、`(*Node).Popover`、`ui.NewToaster`、`Tooltip`；`.Monospace()` 等宽字体与 `ThemeSuccess`/`ThemeWarning` 语义色 |
| 样式与主题 | `Style(attrs...)` 复用、`LengthValue`/`NumberValue` 泛型响应式尺寸、`BaseStyle` + `StyleWhen`（`Hovered()`/`Pressed()`/`Focused()`）状态外观、链式类型非法时构造期 panic、`ui.Theme*` 令牌随窗口主题解析、`Metrics` 变化触发重排并保留显式 `.FontSize`/`.Radius`；`Transition` 仅驱动 paint-only 颜色/透明度（150ms 默认、尊重 Reduce Motion、空闲停 timer） |
| 绘制与自定义组件 | 圆角/描边/纯 Go `Path`（填充规则/线帽/虚线）、位图 `LoadImage`（PNG/JPEG/GIF）与 `ImageView` 有界缓存、阴影、多色线性渐变、组透明度层与 2D 仿射变换；`.Draw`/`.DrawOver` 通过 `Canvas` 自绘（`CachedPath` 按尺寸缓存，绘制回调内用 `Peek` + `Repaint()` 禁 `Set`）；`.Transform`/`.Opacity` 同步绘制、逆矩阵命中、IME caret 与无障碍 Bounds；无外观 `ButtonBase`/`CheckboxBase`/`SwitchBase`/`SliderBase`/`TextFieldBase` 与 `Focusable`/`OnKey`/指针捕获冒泡协议 |
| 输入、IME 与无障碍 | 指针捕获与禁用不穿透、双击选词/三击选行、Option 按词/Cmd 行编辑、撤销重做、快捷键与 Tab 焦点链；NSTextInputClient 预编辑/提交、`replacementRange`（UTF-16）、子选区与 `characterIndexForPoint`；`.Selectable()` 支持 Text/Wrap/RichText 跨 Span 只读拖选与复制；Unicode 16.0 UAX #29 字素簇光标与 `rune`/UTF-16/grapheme 互转；原生 AX 元素池稳定复用、值/标签/焦点变更通知、`AXTab`/`AXRow` 层级嵌套、`accessibilityHitTest` |
| 测试与诊断 | `ui.NewTester` 无窗口驱动 `ClickText`/`ClickKey`/`Drag`/`Type`/`Press`、虚拟时钟 `SetClock`/`Advance`、修饰键 `HoldModifiers`/`ReleaseModifiers`、`AssertTexts`/`WaitFor`；编程模型诊断 `Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects` 与 AX 诊断 `FindAX`/`PressAX`（仅在 `NewTester` 采集，生产 `NewEngine` 零开销） |
| 可选组件包与自动更新 | 12 个 `ui/<domain>` 可选包（`display`、`feedback`、`overlay`、`inputs`、`navigation`、`media`、`data`、`calendar`、`chart`、`command`、`markdown`、`code`，共 90 个扩展组件）只依赖公开 `ui` 与标准库、不进核心依赖闭包，全部纳入 G8（文档见组件目录「可选组件包」分组，`examples/gallery` `optional` 页演示）；`update` 包提供显式 opt-in 的 Ed25519 appcast 验签、HTTPS 下载核对、同卷切换/崩溃回滚与 `UpdaterModel`/`UpdatePrompt` |

## API 速览

### 应用与窗口

`NewApp`、`NewWindow`、`Run` 必须在初始 OS 主 goroutine 调用；`NewWindow` 必须在 `Run` 前创建，或窗口已在主线程事件循环中运行时创建。

```go
a := app.NewApp()
w, err := a.NewWindow(app.Config{
	Title:     "Counter",
	Width:     480,
	Height:    520,
	MinWidth:  320,
	MinHeight: 240,
	Resizable: true,
	// ThemeMode 默认 app.ThemeSystem 跟随系统明暗（可运行时用 w.SetThemeMode 切换）；
	// TitleBarHidden + 头部容器 .WindowDrag() 可实现自绘标题栏。
}, func() {
	ui.Text("Hello Kite")
})
if err != nil {
	panic(err)
}

w.SetTitle("Counter App")
// w.Resize / w.SetMinSize / w.Close / w.Engine；w.Close() 绕过 OnShouldClose 直接关闭并释放引擎绑定
idx, err := w.Alert(app.AlertOptions{Title: "确认", Message: "继续吗？", Buttons: []string{"继续", "取消"}})
_, _ = idx, err

if err := a.Run(); err != nil { // 阻塞直到退出
	panic(err)
}
```

常用窗口能力还包括 `OnShouldClose func() bool`（用户关闭拦截，返回 false 取消；程序调用 `w.Close()` 绕过）与 `OnClosed func()`、`w.OpenFile`/`w.SaveFile` 原生文件面板，以及无窗口 `OpenFileSheet`/`SaveFileSheet`。也可以直接用 `app.Run(cfg, view)` 一步创建单窗口应用。

### 菜单与上下文菜单

在 `NewApp` 后、`Run` 前的主线程调用 `a.SetMenu` 安装应用菜单；再次调用会整体替换并注销旧菜单回调。

```go
a := app.NewApp()
_ = a.SetMenu(
	app.Menu{Title: "App", Items: []app.MenuItem{
		{Title: "Quit", Shortcut: "q", OnClick: a.Quit}, // Shortcut 非空且 Modifiers 为 0 时默认 Cmd
	}},
	app.Menu{Title: "Edit", Items: []app.MenuItem{
		{Title: "Undo", Shortcut: "z", Action: ui.MenuActionUndo},
		{Title: "Redo", Shortcut: "z", Modifiers: ui.ModCmd | ui.ModShift, Action: ui.MenuActionRedo},
		{Separator: true},
		{Title: "Copy", Shortcut: "c", Action: ui.MenuActionCopy},
		{Title: "Paste", Shortcut: "v", Action: ui.MenuActionPaste},
	}},
)
```

标准编辑命令使用 `ui.MenuAction` 预设（Undo/Redo/Cut/Copy/Paste/SelectAll），自动路由到当前焦点窗口的文本输入框并同样作用于右键菜单。任意节点可直接挂原生右键菜单（`ui.MenuItem` 与 `app.MenuItem` 为同一类型别名），未挂菜单的后代节点继承父级菜单：

```go
count := ui.NewSignal(0)

ui.Column().Pad(8).ContextMenu(
	ui.MenuItem{Title: "Reset", OnClick: func() { count.Set(0) }},
	ui.MenuItem{Separator: true},
	ui.MenuItem{Title: "Increment", Shortcut: "i", OnClick: func() { count.Update(func(v int) int { return v + 1 }) }},
).Children(func() {
	ui.Text("Right-click me")
})
```

### 状态与异步投递

```go
n := ui.NewSignal(0)
doubled := ui.NewMemo(func() int { return n.Get() * 2 })

ui.Textf("%d", doubled) // 跟随参数中的信号/Memo；仅重算读取了变化源的绑定
ui.Column().Style(ui.Background(ui.ThemeBackground)) // 接受 Color、ThemeColor、函数、信号或 Memo

ui.Batch(func() { n.Set(1); n.Set(2) }) // 合并一次刷新

// 后台 goroutine 不直接写 Signal，投递回 UI 队列执行
go func() {
	ui.Post(func() { n.Set(3) })
}()
ui.DrainPosted() // 手动排空进程级队列；Scene、输入与 Tester.Pump 会自动排空
```

`Signal` 本身按主线程单线程模型设计：`Engine.Post`/`Context.Post` 投递到指定窗口私有队列并只唤醒该窗口；`Engine.Close()`（窗口关闭时自动调用）释放根 owner 绑定并注销唤醒回调，关闭后 `Engine.Post` 返回 `false`。

### 组件与样式

```go
name := ui.NewSignal("Kite")
submitted := ui.NewSignal("")
enabled := ui.NewSignal(false)
volume := ui.NewSignal(40.0)
color := ui.NewSignal(ui.Hex("#007AFF"))

ui.Column().Fill().Pad(24).Gap(14).Children(func() {
	ui.Text("Name").FontSize(12).Foreground(ui.ThemeMuted)
	ui.TextInput(name).Key("name").FillWidth().OnSubmit(func() { submitted.Set(name.Peek()) })
	ui.Textf("Submitted: %s", submitted)
	ui.Checkbox(enabled, "Enable extra option")
	ui.Slider(volume, 0, 100).Width(260)
	ui.ColorPicker(color).Swatches(ui.Hex("#007AFF"), ui.Hex("#34C759"), ui.Hex("#FF3B30"))
	ui.Show(enabled, func() {
		ui.Text("Extra option is enabled.")
	}, func() {
		ui.Text("Extra option is disabled.")
	})
	ui.Spacer()
})
```

样式既可链式调用，也可编译为可复用的 `ui.Style`：

```go
page := ui.Style(ui.Width("fill"), ui.Height("fill"), ui.Padding(24), ui.Gap(12))
ui.Column().Style(page...).Children(func() {
	ui.Text("Reusable style")
})
```

### 无窗口测试

```go
count := ui.NewSignal(0)
view := func() {
	ui.Column().Pad(12).Children(func() {
		ui.Textf("Count: %d", count)
		ui.PrimaryButton("Increment").Key("inc").OnClick(func() { count.Update(func(v int) int { return v + 1 }) })
	})
}

tt := ui.NewTester(view, 320, 240)
tt.ClickText("Increment")
if !tt.HasText("Count: 1") {
	panic("click by text failed to update rendered text")
}

tt.ClickKey("inc") // 也可按 Key 点击；Bounds() 提供绝对布局矩形
_ = tt.FindKey("inc").Bounds()
tt.Pump()
```

## 打包与分发

仓库内置纯 Go CLI `cmd/kite`，提供 `kite build`、`kite dmg`、`kite notarize` 与构建期 SVG 资源编译子命令 `kite icon`（把 SVG 子集编译为纯 Go `ui.Path` 源码，运行时零 XML 解析；参数、支持子集与 `-check` 用法见 [Icon 组件页](website/src/content/docs/components/icon.md)）。

```sh
# 1. 本地 ad-hoc 签名（无需证书）
go run ./cmd/kite build -o dist/Counter.app -name "Kite Counter" \
  -id com.amuluze.kite.counter -version 1.0.0 -build-version 1 \
  -sign - ./examples/counter

# 2. Developer ID universal2（默认开 hardened runtime 与 timestamp）+ DMG
go run ./cmd/kite build -universal -sign "Developer ID Application: Your Org (TEAMID)" \
  -entitlements ./entitlements.plist -o dist/Counter.app ./examples/counter
go run ./cmd/kite dmg -o dist/Counter.dmg -sign "Developer ID Application: Your Org (TEAMID)" dist/Counter.app

# 3. 公证 staple（keychain profile 或 App Store Connect API Key；拒绝明文 --password）
go run ./cmd/kite notarize -keychain-profile my-profile dist/Counter.dmg
```

- **架构与硬化**：`-universal` 用 `lipo -create` 合并 arm64+x86_64，合并后先 `lipo -verify_arch` 再签名；签名后以 `codesign --verify --deep --strict` 校验。hardened runtime 与 timestamp 为三态开关（`auto`：hardened runtime 仅 Developer ID Application 开启，timestamp 仅非空非 ad-hoc 身份开启，可用 `=true`/`=false` 覆盖）。
- **系统版本与图标**：默认写入 `LSMinimumSystemVersion=12.0` 并拒绝 `<12.0`；`.icns` 图标校验 `icns` magic/长度并经 `iconutil` 实转验证。`-info-plist` 支持类型化合并（核心受保护键与显式参数优先），另有 `-lsui-element`、`-document-types`（JSON 内联或文件）与 `-ldflags` 透传（`app` 包的 `Version` 变量与 `ResolveVersion()` 支持 `-X github.com/amuluze/kite/app.Version=...` 注入与 BuildInfo/`dev` 回退）。
- **严格原子替换与目录保护**：staging 构建验签通过后先把旧 `.app` rename 到同级备份目录再 rename 新包就位，发布失败立即回滚（回滚失败保留备份并返回其路径）；绝不覆盖缺少 `Contents/Info.plist` 的普通目录或符号链接。DMG 只创建固定指向 `/Applications` 的符号链接并原子替换已存在的普通 `.dmg` 文件。
- **发布流水线（`release.yml`）**：推送 `v*` tag 触发 preflight（严格 SemVer、`origin/main` 祖先、`README` ``当前版本：`tag` `` 匹配——可用 `README_VERSION_CHECK=0` 关闭、目标提交 `go`/`docs` CI 最新均为 `success`、防资产覆盖）。框架仓 `KITE_SIGNED_RELEASE` 未设置时只跑 preflight + 无证书 ad-hoc universal2 `dry-run` 打包验证，不自动创建 Release；`KITE_SIGNED_RELEASE=true` 时才进入受保护 Environment `release` 的签名公证发布，首次向 0 资产纯源码 Release 无 `--clobber` 上传产物且不覆盖既有 Notes。

完整 30 个 CLI 参数、默认值与 secrets 配置见 [打包、签名与公证分发](website/src/content/docs/docs/packaging.md)。

## 架构

```text
应用 main
  ├─ app（github.com/amuluze/kite/app：应用 / 窗口 / 菜单 / 对话框 / 通知壳层）
  ├─ ui（与平台无关）
  │   ├─ reactive: Signal / Memo / Effect / Bind / Batch
  │   ├─ element + widgets + style + theme
  │   ├─ layout: 自然尺寸测量 → place 绝对布局
  │   ├─ scene: 平台无关绘制列表（15 种 OpKind：OpRect..OpUnclip、OpPath..OpPopTransform、OpTextMono）
  │   └─ engine: 命中测试、焦点、输入、Tester
  └─ internal/macos（darwin && !ios）
      ├─ purego + objc runtime：NSApplication / NSWindow / KiteView
      ├─ CoreGraphics / CoreText：场景绘制与文字度量
      └─ 回调：鼠标、键盘、缩放、AX → ui.Engine
```

`ui` 不依赖 macOS，只通过 `ui.Scene` 与回调接口与后端交互；平台后端负责消费绘制列表、把输入交回 `ui.Engine`，因此布局、交互与响应式可直接在 `go test` 中无窗口验证。除核心 UI 外，自动更新位于显式 opt-in 的 `update` 包，扩展组件位于 12 个 `ui/<domain>` 可选子包。

## 当前边界与已知风险

| 领域 | 当前状态与边界 |
| --- | --- |
| 平台与渲染 | 仅支持桌面 macOS（`darwin && !ios`），其它平台编译为明确报错的桩。CI 必需 `go` 在 `macos-15-intel` 原生执行 x86_64 测试并交叉编译 arm64，非阻断 `go-arm64` 在 `macos-latest` 原生执行 arm64 测试与竞态测试（`CGO_ENABLED=0`）。默认绘制走 CoreGraphics/CoreText CPU 路径并带自适应损伤局部重绘与 `CVDisplayLink` 显示时钟；另有默认关闭的 opt-in 纯 purego Metal 后端（`SetMetalRenderer(true)`，不支持场景自动回退 CG），阴影外圈采用解析 SDF 近似，接入 P1–P4 且开启 Metal 的 2h 交互 soak（含周期切回 CG Retained）已于 2026-12-30 `通过`；P1–P4 后的纯 `-mode idle` 2h soak 与窗口边缘拖拽缩放手感为 `未执行`。 |
| 文本与选区 | `Text` 单行、`Wrap` 自动换行、`RichText` 多 Span 行内混排并跨片段换行，支持 `MaxLines`/`…` 省略与 `.Selectable()` 跨 Span 拖选复制；跨控件连续选区与行内图片暂不支持。 |
| 输入法与无障碍 | IME 预编辑/提交、`replacementRange`、局部 marked text 与鼠标字符定位已接入；原生 AX 树桥接（角色、标签、掩码密码值、Press/SetValue/Increment/Decrement、通知与嵌套层级）已通过 selector 级冒烟与跨进程 `AXUIElement`/`AXObserver` IPC 测试（`TestAXSystemClientIPC` `通过`）。**真人开启 VoiceOver 的逐控件听读与第三方/日/韩输入法、Emoji 面板人工矩阵仍为 `未执行`**；自动填充未完整覆盖。 |
| 滚动与过渡 | 支持垂直/横向滚动、叠加滚动条与默认闲置自动隐藏（`ScrollbarAutoHide`）、键盘 reveal/轨道悬停点亮、`ScrollToSmooth`/`ScrollToXSmooth`（尊重 Reduce Motion）与触控板惯性尾抑制；无自绘橡皮筋回弹或鼠标滚轮物理惯性。`Transition` 仅覆盖背景/前景/边框色与透明度。 |
| 专用控件 | `ui/code` 提供基于 `TextArea` 的等宽行号 `CodeEditor` 与 `CodeDiff`/`CodeMerge`（不含语法高亮/LSP，非原生专用代码控件）；纯 UI 日期/时间选择见 `ui/calendar`，原生 `NSDatePicker` 桥接未实现。 |
| 自动更新 | `update` 提供 Ed25519 appcast 签名验证、HTTPS 下载、防降级、大小/SHA-256 核对、codesign Team ID 比对与 stapler/spctl 校验、helper 同卷切换与崩溃/非零退出回滚（本机 ad-hoc 更新与回滚进程级 E2E 为 `通过`）。需应用显式 import 并调用 `Check`/`Download`/`InstallAndRelaunch`；不含 Sparkle XPC 守护。Developer ID 正式签名包的跨版本端到端更新仍为 `未执行`。 |
| 签名与公证（`不可验证`） | 曾于 2026-12-25 用 1 个 Developer ID 身份实测硬签 app/DMG 的 `codesign`/`lipo`/`hdiutil` 通过；当前钥匙串复核为 **0 valid identities** 且无 App Store Connect 凭据，故 Apple 云端公证、`stapler` 票据、带 quarantine DMG 的干净机 Gatekeeper 放行与 Intel 真机/Rosetta 2 实跑正式签名包均为 `不可验证`。 |

### 长时 soak 与四态边界（诚实记录）

- **纯空闲 soak `通过`**：`-mode idle` 2 小时于 2026-12-26 实跑 `7200.008s`、240 个窗口样本，footprint 首尾 10 分钟中位增长仅 `+0.094 MB`、CPU 中位 `25.9 ms/30s`、空闲绘制与活动过渡全程 `0`。
- **高频交互 soak `通过`（2026-12-29 修复后复跑）**：`soakprobe -mode interactive`（生产 `NSApp.run` 主循环 + 目标 25 动作/秒混合输入）2026-12-28 首跑在 `wall=1919.6s` 因 `SIGSEGV` `失败`，根因定位为 `internal/tools/soakprobe` 的 `rusageInfoV4` 只镜像 80 字节、而 `proc_pid_rusage`（`RUSAGE_INFO_V4`）写入完整 296 字节，每次采样越界覆盖相邻 Go 堆对象；已补全 296 字节镜像并新增回归测试 `TestSampleProcDoesNotOverflowStruct`（修复前在偏移 80 抓出越界，修复后通过）。2026-12-29 按原失败命令与参数复跑 2h **`通过`**：`SOAK_VERDICT ok=true wall=7299.5s idle_elapsed=7200.0s samples_idle=240`，footprint 首尾 10 分钟中位 `93.25 → 95.64 MB`（增长 `+2.39 MB`，判据 ≤64 MB），工作 CPU 中位 `9003.2 ms/30s`（判据 ≤10500 ms），达成动作率 `25.00 动作/秒`（`179998` 动作、`293485` 次绘制），步延迟 p95 首/末/最大 `17.82/17.76/19.13 ms`（判据 ≤50 ms 且末段不劣化），冷却后 `ActiveTransitions=0`、3s 静置原生 `OnPaint=1`（判据 ≤2）、`Diagnostics` 稳定、最终 ping 正常绘制、`reasons=[]`。`GOGC=off` 仍**不是修复或给用户的规避建议**。
- **接入 P1–P4 并开启 Metal 的 2h 交互 soak `通过`（2026-12-30 补跑）**：`soakprobe -mode interactive -metal -duration 2h`（其余参数同原参数：`warmup 60s`、`settle 15s`、`cooldown 20s`、`sample 30s`、`rate 25`、`seed 20261228`，`CGO_ENABLED=0` 构建，接入 P3 `CVDisplayLink` 显示时钟与 P4 Metal + CG Retained 周期切换路径）实跑 `SOAK_VERDICT ok=true wall=7301.1s idle_elapsed=7200.0s samples_idle=240`，footprint 首尾 10 分钟中位增长 **`+7.06 MB`**（限 ≤64MB），2h 共执行 **179,942** 次动作（**24.99 动作/秒**）、Metal 原生呈现帧 **258,949**、CG Retained 原生帧 **127,361**、Retained 局部重绘 **42,707** 帧、显示时钟 vsync 回调 **241,698** 次；冷却后有源过渡 **0**、3s 空闲原生绘制 **0** 次、CVDisplayLink 空闲回调增量 **0** 且已停表，`Diagnostics` 稳定、最终 ping `true`。该测试覆盖了开启 Metal 与周期切回 CG 的综合交互场景；纯 `-mode idle` 2h 在 P1–P4 代码上仍未重跑（`未执行`）。完整记录见 `website/src/content/docs/docs/stability.md`「接入 P1–P4 并开启 Metal 的 2h 交互 soak」。
- **CI 绿与豁免的边界**：发布提交 `3cfe4bb` 的 CI run `52553725573` 中 `go`/`docs`/`go-arm64` 全部 `success`，tag `v1.5.0` 触发的 Release workflow run `52556065221` 的 `preflight` 与无证书 universal2 `dry-run` 也均 `success`（`build-signed` 跳过）；`CGO_ENABLED=0 go test ./...` 通过，但 `soakprobe` 探针运行不在这两条路径内（`go test` 只跑其采样缓冲区尺寸回归测试）——CI 绿不能替代 soak 判据，反之 soak 结果也不改变单测门禁结论。2026-12-24 签字豁免仅覆盖上表的 `不可验证`/`未执行` 非关键项（已写入正式版 Release Notes），**绝不豁免 `失败`**。2026-12-29 原参数 2h soak 复跑通过后，该项正式 `v1.5.0` 发布阻塞已解除；`v1.5.0` 已按发布流程发布为公开正式源码 Release。规则细节见 `TEST.md` §5.5 与 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)。

## 测试与文档站

```bash
# 仓库根目录：Go 构建、静态检查、测试与竞态检查
CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui

# 文档站（Astro 6 + Starlight 0.40 默认预设，无 customCss 或布局覆盖；Node >= 22.12 / bun）
cd website
bun install --frozen-lockfile
npm run check:docs    # 快速源级对账（结构/目录/可选清单/go doc/G5/G8/CLI/本地链接）
npm run doc:check     # 门禁自测 + 源级对账 + 代码块实编译 + astro check/build + 链接锚点 + sitemap
npm run preview       # http://localhost:4321
```

`doc:check` 需本机 Go 工具链（供 `go doc` 与 `kite __flags-json` 参数对账及代码块编译）。文档站采用 Starlight 默认布局与主题，标识为 Squircle Cut 抽象符号——圆角方形内嵌 45° 圆角负空间槽，表达界面窗口、上升与方向感（标记、横排 lockup、单色变体与图标位于 `website/src/assets/` 与 `website/public/`，使用规范见 [`DESIGN.md`](DESIGN.md)「品牌标识与资产」）；内容维护、容器部署（`Dockerfile`/`compose.yml`/`nginx.conf`）与带日期的验证记录见 [`website/README.md`](website/README.md)。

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
│       └── assets/                          logo.svg、logo-lockup*.svg、logo-mono.svg 与 counter.png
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

## 仓库治理

- [协作约定（AGENTS.md）](AGENTS.md) — 开发命令、目录地图与关键约束
- [设计意图（DESIGN.md）](DESIGN.md) — 受众、视觉语言、文案语气与禁用套路
- [文档规范（DOCUMENT.md）](DOCUMENT.md) — 事实归属、写作引用与同步矩阵
- [测试规范（TEST.md）](TEST.md) — 分层测试、断言隔离与四态证据
- [文档站维护（website/README.md）](website/README.md) — 站点命令、内容维护、容器部署与验证记录
- [用户文档](website/src/content/docs/)：[快速开始指南](website/src/content/docs/docs/getting-started.md)、[真实应用检验指南](website/src/content/docs/docs/real-app.md)、[无窗口测试指南](website/src/content/docs/docs/testing.md)、[稳定性承诺与迁移](website/src/content/docs/docs/stability.md)、[API 参考](website/src/content/docs/api.mdx)

## 许可证

[Apache License 2.0](LICENSE) © 2026 amuluze
