<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="website/src/assets/logo-lockup-dark.svg" />
    <img src="website/src/assets/logo-lockup.svg" alt="Kite" height="72" />
  </picture>
</p>

<p align="center">
  <a href="https://github.com/amuluze/kite/actions/workflows/ci.yml"><img src="https://github.com/amuluze/kite/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <img src="https://img.shields.io/badge/platform-macOS%2012%2B-informational" alt="macOS 12+" />
  <img src="https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.25+" />
  <img src="https://img.shields.io/badge/cgo-none-success" alt="No cgo" />
  <img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="Apache 2.0 License" />
</p>

纯 Go、**无 cgo** 的 macOS 原生桌面 UI 框架。通过 `purego` 直接调用 AppKit，用 CoreGraphics / CoreText 绘制，交付单个原生可执行文件——没有 WebView、Node 前端链或运行时样式表解析。

- **编程模型**：视图函数只运行一次，属性绑定 `Signal`/`Memo`，状态变化只重算相关绑定。
- **组件与样式**：链式组件 API、统一 `Theme` 颜色与尺寸 token，内置组件加 13 个可选组件子包（其中 `terminal` 为 `Experimental:`）。
- **绘制与动效**：默认 CoreGraphics 自适应损伤局部重绘与 `CVDisplayLink` vsync 动画时钟；可选 opt-in 纯 purego Metal 渲染后端。

当前版本：`v1.5.3` · 壳层包 `github.com/amuluze/kite/app`（`package app`）· G8 稳定基线 **1769**（7 个 `Experimental:`）· 许可证 [Apache 2.0](LICENSE)

## 快速开始

**环境要求**：macOS 12+、Go 1.25+。推荐以 `CGO_ENABLED=0` 构建与运行；开发桌面应用不需要 Node、Rust 或 Xcode 命令行工具。

作为外部依赖引入时安装当前正式版：

```sh
go get github.com/amuluze/kite/app@v1.5.3   # 自动写入 purego 校验和，无需额外 go mod tidy
```

- **从 `v1.5.2` 或更早版本升级**：直接执行上面的命令即可，无需改代码（`v1.5.3` 相对 `v1.5.2` 稳定面 G8 保持 **1769** 不变、0 稳定导出增删改；新增 7 个 `Experimental:` 符号与 13 个实验结构体字段，均不纳入稳定承诺）。
- **从 `v1.4.0` 或更早版本升级**：壳层包自 `v1.5.0` 起由根包 `kite` 迁入 `app`（导入 `github.com/amuluze/kite/app`）；钉住上一正式版可用 `go get github.com/amuluze/kite/app@v1.5.2`；更早版本可用 `go get github.com/amuluze/kite/app@v1.5.1` 或旧根包 `go get github.com/amuluze/kite@v1.4.0`。完整迁移映射见 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)。
- **`v1.5.3` 变更说明**：patch 功能增量版——稳定面 G8 保持 **1769** 不变，新增 `kite vet` 静态检查子命令（KV101–KV105）与 `kite build -tags` 构建标签透传；新增 7 个 `Experimental:` 底层能力（自定义 IME 表面 `ui.IMESurface`/`Node.IMESurface`、画布文本批次 `Canvas.DrawText`/`DrawMonoLine`+`MonoSpan`、`Engine.ReadClipboardText`）；可选组件文档页补齐双语标题、源码链接、可编译示例与递归 API 表。核心绘制优化、`CVDisplayLink` 显示时钟与 `w.SetMetalRenderer(true)` Metal opt-in 自 `v1.5.1` 起不变；长时稳定性与验证边界见 [当前边界与已知风险](#当前边界与已知风险)。

在仓库检出目录中快速构建与运行示例：

```bash
CGO_ENABLED=0 go build ./...                              # 构建全部包与示例
CGO_ENABLED=0 go test ./...                               # 运行全部测试
CGO_ENABLED=0 go run ./examples/counter                   # 入门计数器/表单示例
CGO_ENABLED=0 go run ./examples/gallery                   # 组件库与 optional 可选组件演示
CGO_ENABLED=0 go run ./apps/repolens -repo .              # 真实 Git 工作台（见 real-app 指南）

# 确认产物不含 cgo（输出含 CGO_ENABLED=0）
CGO_ENABLED=0 go build -o /tmp/kite-counter ./examples/counter
go version -m /tmp/kite-counter | grep CGO_ENABLED
```

完整指南与打包文档：[快速开始指南](website/src/content/docs/docs/getting-started.md) · [真实应用检验指南](website/src/content/docs/docs/real-app.md) · [打包与分发](#打包与分发)。

## 第一个窗口

下面的完整程序在计数器窗口中演示「视图只运行一次 + 信号驱动更新」：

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

	// view 只在窗口创建时运行一次；count 变化时只重算读取它的文本绑定。
	if err := app.Run(app.Config{Title: "Counter", Width: 420, Height: 320}, view); err != nil {
		panic(err)
	}
}
```

保存为 `main.go` 后执行 `go mod init example.com/hello && go get github.com/amuluze/kite/app@v1.5.3 && CGO_ENABLED=0 go run .` 即可运行。

## 设计取向

- **编程模型**：视图只运行一次，属性绑定信号，只重算读取变化源的绑定（`Signal`/`Memo`/`Effect`/`Bind`、动态分支 `Show`）。
- **原生壳层**：纯 Go 直连 AppKit（`purego` + Objective-C runtime），无 cgo、无 WebView。
- **组件样式**：链式 API 与可复用 `ui.Style` 并存，颜色与尺寸统一来自 `ui.Theme` token。
- **绘制动效**：默认 CoreGraphics/CoreText + Retained 局部重绘 + `CVDisplayLink` 显示时钟；可选 `SetMetalRenderer` Metal 后端，异常自动回退 CG。
- **测试方式**：`ui.NewTester` 无窗口测试（含虚拟时钟）与原生主线程冒烟、手工压力探针分层验证。

## 核心能力

- **窗口与壳层**：原生 `NSWindow`/`NSView`、明暗主题、主菜单原地更新、非阻塞 `AlertSheet`/`OpenFileSheet`/`SaveFileSheet` 与表单弹窗、`StatusItem`、本地通知、窗口尺寸记忆、`TitleBarHidden` + `.WindowDrag()` 自绘标题栏、文件拖入。
- **响应式与异步**：`Signal`/`Memo`/`Effect`/`Batch`/`Store`/`Reconcile`、`Context`/`Watch`/`Selector`；键控 `Async`（取消、丢弃迟到结果、SWR）与 `Loading`/`Errored` 边界；`Engine.Post` 窗口私有队列与 `ui.Post`。
- **布局与控件**：`Column`/`Row`/`Flow`/`Grid`/`Stack`/`Center`/`Scroll` 与 Flex 尺寸/对齐参数；文本、输入、勾选、下拉、单选、开关、滑块、进度、颜色/日期选择；虚拟 `List`/`Table`/`Tree`、`Combobox`、`Splitter`、`Dialog`/`Popover`/`Toast`/`Tooltip`。
- **样式与绘制**：`StyleWhen` 状态样式（Hover/Press/Focus）、paint-only `Transition`（颜色/透明度，尊重 Reduce Motion）；纯 Go `Path`、图像缓存、阴影、渐变、组透明度与 2D 变换；`.Draw`/`Canvas` 自绘与无外观 `*Base` 组件。
- **输入与无障碍**：焦点链与快捷键、指针捕获、双击选词与撤销重做；IME 预编辑、`replacementRange` 与 UAX #29 字素光标；`.Selectable()` 跨 Span 复制；原生 AX 角色/动作与 `AXTab`/`AXRow` 层级。
- **可选组件与更新**：13 个 `ui/<domain>` 可选包（`display`、`feedback`、`overlay`、`inputs`、`navigation`、`media`、`data`、`calendar`、`chart`、`command`、`markdown`、`code`、`terminal`）只依赖公开 `ui` 与标准库，其中 12 个已全部纳入 G8，`terminal`（字符网格视图，全部导出符号标 `Experimental:`）待 gallery 与真实应用验证后再稳定化；`update` 包提供 Ed25519 appcast 验签、HTTPS 下载、切换回滚与 `UpdatePrompt`。
- **测试与诊断**：`NewTester` 无窗口点击/拖拽/输入/按键与 `SetClock`/`Advance` 虚拟时钟；`Remakes`/`ViewRuns` 与 AX 诊断仅在 `Tester` 采集，生产 `Engine` 零开销。

完整组件清单与 API 见 [组件目录](website/src/content/docs/components.mdx)、[文档指南](website/src/content/docs/docs.mdx) 和 [API 参考](website/src/content/docs/api.mdx)。

## API 速览

### 应用与窗口

`NewApp`、`NewWindow`、`Run` 必须在初始 OS 主 goroutine 调用；`NewWindow` 必须在 `Run` 前或窗口已在主线程事件循环运行时创建。

```go
a := app.NewApp()
w, err := a.NewWindow(app.Config{
	Title: "Counter", Width: 480, Height: 520, MinWidth: 320, MinHeight: 240, Resizable: true,
	// ThemeMode 默认跟随系统明暗；TitleBarHidden + 头部容器 .WindowDrag() 可实现自绘标题栏。
}, func() {
	ui.Text("Hello Kite")
})
if err != nil {
	panic(err)
}

w.SetTitle("Counter App")
if _, err := w.Alert(app.AlertOptions{Title: "确认", Message: "继续吗？", Buttons: []string{"继续", "取消"}}); err != nil {
	panic(err)
}
if err := a.Run(); err != nil { // 阻塞直到退出；w.Close() 绕过 OnShouldClose 直接关闭
	panic(err)
}
```

常用窗口能力还包括 `OnShouldClose`（拦截用户关闭，返回 `false` 取消；程序调用 `w.Close()` 绕过）与 `OnClosed`、`w.OpenFile`/`w.SaveFile` 原生文件面板、`w.Resize`/`w.SetMinSize` 与 `w.Engine`。单窗口也可直接用 `app.Run(cfg, view)` 一步启动。

### 菜单与上下文菜单

在 `NewApp` 后、`Run` 前的主线程调用 `a.SetMenu` 安装应用菜单；再次调用会整体替换并注销旧菜单回调。

```go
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

`ui.MenuAction` 标准编辑命令自动路由到当前焦点输入框并作用于右键菜单。任意节点可直接挂原生右键菜单（`ui.MenuItem` 与 `app.MenuItem` 为同一类型别名），未挂菜单的后代继承父级菜单：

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

ui.Textf("%d", doubled) // 跟随信号/Memo；仅重算读取了变化源的绑定
ui.Column().Style(ui.Background(ui.ThemeBackground)) // 接受 Color、ThemeColor、函数、信号或 Memo

ui.Batch(func() { n.Set(1); n.Set(2) }) // 合并一次刷新

go func() {
	ui.Post(func() { n.Set(3) }) // 后台 goroutine 不直接写 Signal，投递回 UI 队列
}()
ui.DrainPosted() // 手动排空进程级队列；Scene、输入与 Tester.Pump 会自动排空
```

`Signal` 按主线程单线程模型设计：`Engine.Post`/`Context.Post` 投递到指定窗口私有队列并只唤醒该窗口；`Engine.Close()`（关窗时自动调用）释放根 owner 绑定并注销唤醒回调，关闭后 `Engine.Post` 返回 `false`。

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

内置纯 Go CLI `cmd/kite`（子命令 `build`、`dmg`、`notarize`、`icon`）：`kite icon` 在构建期把 SVG 子集编译为纯 Go `ui.Path` 源码，运行时零 XML 解析。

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

- **通用包与硬化签名**：`-universal` 用 `lipo` 合并 arm64+x86_64 并校验后签名，`codesign --verify --deep --strict` 复核；hardened runtime 与 timestamp 默认 `auto`（可用 `=true`/`=false` 覆盖）。
- **系统版本、Info.plist 与版本注入**：默认最低 macOS 12.0（拒绝 `<12.0`），`.icns` 校验与 `iconutil` 实转验证；`-info-plist` 类型化合并，支持 `-ldflags "-X github.com/amuluze/kite/app.Version=..."` 注入版本。
- **原子替换与保护**：staging 验签通过后先备份旧 `.app` 再替换，失败自动回滚；不覆盖缺少 `Contents/Info.plist` 的普通目录或符号链接，DMG 原子替换普通文件。
- **发布流水线**：推送 `v*` tag 触发 `release.yml` preflight（严格 SemVer、`origin/main` 祖先、`README` 当前版本匹配、目标提交 `go`/`docs` CI 最新为 `success`、防资产覆盖）与无证书 universal2 `dry-run`；仅当仓库变量 `KITE_SIGNED_RELEASE=true` 时进入 `release` Environment 签名公证并上传产物（框架仓默认只发源码 Release）。

全部 CLI 参数、默认值与 secrets 配置见 [打包、签名与公证分发](website/src/content/docs/docs/packaging.md)；`kite icon` 子集与 `-check` 用法见 [Icon 组件页](website/src/content/docs/components/icon.md)。

## 架构

```text
应用 main
  ├─ app（github.com/amuluze/kite/app：应用 / 窗口 / 菜单 / 对话框 / 通知壳层，自动接入显示时钟）
  ├─ ui（与平台无关）
  │   ├─ reactive: Signal / Memo / Effect / Bind / Batch
  │   ├─ element + widgets + style + theme
  │   ├─ layout: 自然尺寸测量 → place 绝对布局
  │   ├─ scene: 平台无关绘制列表（15 种 OpKind，布局与数值在 v1.x 冻结）
  │   └─ engine: 命中测试、焦点、输入、Tester、外部帧时钟推进
  └─ internal/macos（darwin && !ios）
      ├─ purego + Objective-C runtime：NSApplication / NSWindow / KiteView
      ├─ 绘制与动效：CoreGraphics/CoreText 默认路径（Retained 局部损伤重绘）+ CVDisplayLink 显示时钟；可选 Metal 渲染器
      └─ 回调与输入：鼠标、键盘、触控、缩放、AX → ui.Engine
```

`ui` 不依赖 macOS，只通过 `ui.Scene` 与回调接口与后端交互，因此布局、交互与响应式可直接在 `go test` 中用 `Tester` 验证。自动更新在独立 opt-in 的 `update` 包，扩展组件在 13 个 `ui/<domain>` 子包（`terminal` 为 `Experimental:`）。

## 当前边界与已知风险

- **平台与渲染**：仅支持桌面 macOS（`darwin && !ios`），其它平台为报错桩；CI 必需 `go` 跑 `macos-15-intel` 并交叉编译 arm64，非阻断 `go-arm64` 跑原生 arm64 测试。opt-in Metal 的解析 SDF 阴影外圈与 CG 高斯模糊存在视觉近似，不支持场景自动回退 CG。
- **文本与选区**：支持单行、换行、`RichText` 多 Span 混排省略与跨 Span 拖选复制；暂不支持跨控件连续选区与行内图片。
- **输入与无障碍**：IME 预编辑、`replacementRange` 与原生 AX 桥（跨进程 IPC 测试 `通过`）已接入；**真人 VoiceOver 听读与第三方/日/韩输入法、Emoji 面板人工矩阵为 `未执行`**。
- **滚动与过渡**：支持滚动条闲置自动隐藏与平滑滚动，无自绘橡皮筋回弹；`Transition` 仅覆盖背景/前景/边框色与透明度。
- **专用控件**：`ui/code` 的代码编辑/对比组件不含语法高亮/LSP；日期/时间为纯 UI `ui/calendar` 实现，未桥接原生 `NSDatePicker`。
- **自动更新**：Ed25519 验签、HTTPS/SHA-256/codesign 校验与切换回滚的本机 ad-hoc E2E `通过`；**Developer ID 正式签名包的跨版本端到端更新为 `未执行`**。
- **签名与公证（`不可验证`）**：当前本机为 0 个有效签名身份且无 App Store Connect 凭据，Apple 云端公证、`stapler` 票据与带 quarantine DMG 的干净机 Gatekeeper 放行均为 `不可验证`（ad-hoc 打包与无证书 `dry-run` 已通过）。

### 长时 soak 与四态边界（诚实记录）

手工探针按 `TEST.md` §5.5 四态口径记录，不进 `go test` 或 CI：

- **纯空闲 `-mode idle` 2h** — 2026-12-26 `通过`：跑满 7200s、240 样本，footprint 首尾中位增长仅 `+0.094 MB`、空闲绘制与活动过渡为 0（早于 P1–P4 代码）。
- **高频交互 `-mode interactive` 2h** — 2026-12-29 复跑 `通过`：2026-12-28 首跑因探针 `proc_pid_rusage` 缓冲区越界 `SIGSEGV` `失败`，修复后按原参数复跑 `wall=7299.5s` 通过（footprint `+2.39 MB`、动作率 25.00/s、冷却后 0 过渡）。
- **P1–P4 + Metal `-mode interactive -metal` 2h** — 2026-12-30 补跑 `通过`：`wall=7301.1s`，footprint `+7.06 MB`（限 ≤64MB）、179,942 动作（24.99/s）、Metal 原生帧 258,949、Retained 局部重绘 42,707 次；冷却后 0 过渡、3s 空闲 0 绘制且显示时钟 0 回调。
- **`未执行` 项**：P1–P4 代码后的纯 `-mode idle` 2h soak 未重跑；窗口边缘拖拽实时缩放人工手感、Metal 实机人工观感对比未做。
- **纪律**：CI 全绿不能替代 soak 判据，反之亦然；2026-12-24 签字豁免只覆盖非关键 `未执行`/`不可验证` 项，**绝不豁免 `失败`**；`GOGC=off` 只是定位 GC 相关问题的诊断手段，不是修复或用户配置建议。当前无未解决 soak `失败`，完整根因与历史记录见 [稳定性承诺与迁移](website/src/content/docs/docs/stability.md)。

## 测试与文档站

```bash
# 仓库根目录：Go 构建、静态检查、测试与竞态检查
CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go test -race ./ui/... ./update ./apps/repolens/internal/appui

# 文档站（Astro 6 + Starlight 0.40 默认预设；Node >= 22.12 / bun，需本机 Go 工具链）
cd website
bun install --frozen-lockfile
npm run check:docs    # 快速源级对账（结构/目录/可选清单/go doc/G5/G8/CLI/本地链接）
npm run doc:check     # 门禁自测 + 源级对账 + 代码块实编译 + astro check/build + 链接锚点 + sitemap
npm run preview       # http://localhost:4321
```

文档站使用 Starlight 默认主题与布局；品牌标识为 Squircle Cut 几何标记，资产与规范见 [`DESIGN.md`](DESIGN.md)「品牌标识与资产」；内容维护、容器部署与带日期验证记录见 [`website/README.md`](website/README.md)。

## 目录

```text
.
├── app/                  公开桌面壳层包（package app：App/Window/Config/Menu/Dialog/Notify/StatusItem）
├── ui/                   核心公开跨平台 UI 包，含 13 个可选组件子包
│   ├── display/          可选展示/排版组件包
│   ├── feedback/         可选反馈组件包
│   ├── overlay/          可选浮层组件包
│   ├── inputs/           可选高级表单输入包
│   ├── navigation/       可选导航与页面结构包
│   ├── media/            可选媒体与内容展示包
│   ├── data/             可选数据交互组件包
│   ├── calendar/         可选日历与日期时间选择包
│   ├── chart/            可选图表包
│   ├── command/          可选命令面板包
│   ├── markdown/         可选 Markdown 渲染包
│   ├── code/             可选代码展示/编辑包（无语法高亮）
│   └── terminal/         可选字符网格视图包（Experimental）
├── update/               公开自动更新包（Ed25519 appcast、验签下载、切换回滚、UpdatePrompt）
├── internal/             私有库包与内部工具（顶层只放库包，CLI 工具在 tools/ 下）
│   ├── macos/            purego AppKit/CoreGraphics/CoreText 后端与 Metal 渲染器
│   ├── bundle/           .app、universal2、签名硬化、DMG、公证与原子替换实现
│   ├── iconc/            构建期 SVG 子集到 ui.Path 的编译库
│   ├── vetcheck/         kite vet 静态检查（Post 返回值、后台 Signal 写入、Draw 内写入与跨 goroutine UI 句柄）
│   └── tools/            内部工具：updatetool、apidump、docblockwrap、gen_grapheme、perfprobe、soakprobe、releasenotes
├── cmd/kite/             纯 Go CLI：kite build / dmg / notarize / icon / vet
├── examples/
│   ├── counter/          入门参考应用（只用核心 ui）
│   └── gallery/          综合示例应用（含 optional 可选组件演示页）
├── apps/
│   └── repolens/         真实产品检验应用：本地 Git 工作台（只准 import 公开包与标准库）
├── website/              Astro + Starlight 中文文档站（src/content/docs/ 为内容源，scripts/ 为门禁与生成器）
├── .plans/               Plan 过程产物归档（活动 Plan 在顶层，不入 git；归档在 archive/）
├── .specs/               domain/ 长期 Domain Spec；tasks/archive/ 已归档 Task Spec
├── .github/
│   └── workflows/        ci.yml（Go 与文档门禁）与 release.yml（tag 预检、dry-run 与签名发布）
├── go.mod                module github.com/amuluze/kite（唯一直接依赖 purego，Go 1.25+）
└── README.md / AGENTS.md / DESIGN.md / DOCUMENT.md / TEST.md / LICENSE   项目文档与许可证
```

目录树与 `AGENTS.md` 关键目录地图由门禁 `checkRepoLayout` 按 git 候选跟踪集核对；被 `.gitignore` 忽略的本地活动文件不写入目录树。

## 仓库治理

- [协作约定（AGENTS.md）](AGENTS.md) — 开发命令、目录地图与关键约束
- [设计意图（DESIGN.md）](DESIGN.md) — 受众、视觉语言、文案语气与品牌规范
- [文档规范（DOCUMENT.md）](DOCUMENT.md) 与 [测试规范（TEST.md）](TEST.md) — 事实归属、同步矩阵、分层测试与四态证据
- [文档站维护（website/README.md）](website/README.md) — 站点命令、内容维护、容器部署与验证记录
- 用户文档：[快速开始指南](website/src/content/docs/docs/getting-started.md)、[无窗口测试指南](website/src/content/docs/docs/testing.md)、[稳定性承诺与迁移](website/src/content/docs/docs/stability.md)、[API 参考](website/src/content/docs/api.mdx)

## 许可证

[Apache License 2.0](LICENSE) © 2026 amuluze
