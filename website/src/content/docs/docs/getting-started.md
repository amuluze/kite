---
title: 开始使用
description: 准备环境，把 Kite 加入 Go 模块，打开第一个窗口。
---

准备环境，把 Kite 加入 Go 模块，打开第一个窗口。

## 环境要求

- **macOS 12 或更新版本。** 当前在 arm64 macOS 上开发验证，CI 必需门禁在 `macos-15-intel` 原生验证 x86_64，另有非阻断 `go-arm64` job 原生验证 arm64；窗口、事件循环与绘制使用 AppKit、CoreGraphics、CoreText。
- **Go 1.25 或更新版本。** `kite` 模块声明 `go 1.25.0`，UI 层使用了泛型值约束。
- **不需要 Xcode 命令行工具，也不需要 cgo。** 原生后端在运行时通过 `purego` 加载系统框架；`CGO_ENABLED=0` 可以直接构建。
- **Node.js 22.12 以上（仅文档站）。** 本地预览 `website/` 使用 Astro 6，与框架本身无关。

## 把 Kite 加入项目

Go module 路径为 `github.com/amuluze/kite`；预发布候选 `v1.5.0-rc.1` 与当前 `main` 的桌面应用/窗口壳层包导入路径为 `github.com/amuluze/kite/app`（`package app`），核心 UI 包为 `github.com/amuluze/kite/ui`；正式 tag `v1.4.0` 的壳层 API 仍在 module 根包 `github.com/amuluze/kite`。当前版本为 `v1.5.0-rc.1`（预发布候选，含 12 个已转正 `ui/<domain>` 可选包与壳层包路径迁移，G8 共 1766 个稳定符号；最新正式版仍为 `v1.4.0`，Apache License 2.0），建议按 tag 获取可复现版本：

```sh
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/amuluze/kite/app@v1.5.0-rc.1   # 包级 go get：同时写入 purego 校验和，导入 github.com/amuluze/kite/app
# 若需钉住正式版（根包 github.com/amuluze/kite）：go get github.com/amuluze/kite@v1.4.0
```

在 Kite 仓库内改框架本身，或者不想发布模块时，用 `replace` 指向本地检出：

```sh
go mod edit -require=github.com/amuluze/kite@v0.0.0 \
  -replace=github.com/amuluze/kite=../kite
```

当前唯一的直接 Go 依赖是 `github.com/ebitengine/purego`（用于调用 Objective-C runtime 与系统 C 函数）。

## 第一个窗口

```go
package main

import (
	"log"

	"github.com/amuluze/kite/app"
	"github.com/amuluze/kite/ui"
)

func main() {
	count := ui.NewSignal(0)

	// view 只运行一次：创建控件，并把属性绑定到信号。
	view := func() {
		ui.Column().Fill().Pad(24).Gap(12).Children(func() {
			ui.Text("Hello, Kite").FontSize(26).Bold()
			ui.Textf("Clicked %d times", count)
			ui.PrimaryButton("Increment").OnClick(func() {
				count.Update(func(v int) int { return v + 1 })
			})
		})
	}

	if err := app.Run(app.Config{
		Title:     "Hello",
		Width:     420,
		Height:    280,
		Resizable: true,
	}, view); err != nil {
		log.Fatal(err)
	}
}
```

运行 `CGO_ENABLED=0 go run .` 会打开一个原生窗口。这个程序展示了 Kite 的核心模型：

- `view` 在窗口创建时只运行一次，创建一棵 `ui.Node` 树；重绘不会重新执行它。
- `count` 是 `*ui.Signal[int]`。按钮的 `OnClick` 修改它，读取它的 `Textf` 绑定会在同一次事件处理中更新文本节点并请求重绘。
- 布局由 `Column` 的 `Fill`、`Pad`、`Gap` 描述，不需要手动写坐标。
- 没有点击或输入时，应用不运行帧循环、不轮询，也不请求重绘。

## 运行与构建

```sh
# 运行
CGO_ENABLED=0 go run .

# 构建单个可执行文件
CGO_ENABLED=0 go build -o /tmp/hello .

# 确认产物没有启用 cgo
go version -m /tmp/hello | grep CGO_ENABLED
# build	CGO_ENABLED=0
```

源码中没有 `import "C"`。`go list -deps` 里出现的 `purego/internal/fakecgo` 是 purego 的纯 Go 兼容层名称，不是 cgo；构建时设置 `CGO_ENABLED=0` 即可确认。

## 主线程要求

AppKit 要求 UI 在主线程创建和驱动：

- `app.NewApp()`、`App.NewWindow`、`App.Run` 以及便捷函数 `app.Run` 都必须在主 goroutine 调用。
- `app.NewApp()` 对应的原生实现先用 `pthread_main_np` 确认处于初始 OS 主线程，再调用 `runtime.LockOSThread()` 把主 goroutine 锁定到该线程；若从非初始主线程的 goroutine 调用，`NewApp` 不会触碰 AppKit（`app.NewApp()` 签名保持返回 `*App`），之后调用 `NewWindow` 或 `Run` 会返回 `NewApp must be called on the main thread` 错误。
- 当前的响应式写入与事件回调按主线程单线程模型设计；不要在后台 goroutine 直接 `Signal.Set` 或修改视图树。

## 未保存更改关闭确认

`Config.OnShouldClose` 接到 AppKit 窗口的 `windowShouldClose:` 委托：用户点击红色关闭按钮、按 Cmd+W 或触发标准窗口关闭动作时，于主线程同步调用，返回 `false` 取消关闭。可在回调中同步调用 `Window.Alert` 弹原生确认框（回调内不要调用 `Window.Close`）：

```go
application := app.NewApp()
var err error
edited := ui.NewSignal(false)
view := func() {}

var win *app.Window
win, err = application.NewWindow(app.Config{
    Title: "Editor", Width: 640, Height: 480, Resizable: true,
    MinWidth: 480, MinHeight: 360,
    OnShouldClose: func() bool {
        if !edited.Peek() {
            return true
        }
        idx, err := win.Alert(app.AlertOptions{
            Title: "有未保存更改", Message: "放弃未保存的修改吗？",
            Buttons: []string{"放弃更改", "取消"}, Style: app.AlertWarning,
        })
        return err == nil && idx == 0
    },
}, view)
```

注意：程序调用 `Window.Close()` 会绕过 `OnShouldClose` 直接关闭；自定义菜单中直接调用 `w.Close()` 的“关闭”项同样绕过该钩子。若自定义菜单项直接调用 `w.Close()` 又希望弹出确认，请在菜单项的 `OnClick` 中先执行确认逻辑，再决定是否调用 `Window.Close()`。

## 试试示例程序

仓库自带两个参考应用：

- `examples/counter`：最小计数器，覆盖文本输入、勾选、条件渲染与滑块。
- `examples/gallery`：综合组件示例，覆盖 Tabs、Select、Switch、Slider.Step、Progress、ColorPicker、富文本链接、静态文本选择、文件拖放、原生菜单栏与右键菜单。

```sh
CGO_ENABLED=0 go run ./examples/counter
CGO_ENABLED=0 go run ./examples/gallery
```

![Kite Counter 示例窗口](../../../assets/counter.png)

## 接下来

- [编程模型](/docs/programming-model/)：视图、信号、Memo、Effect、绑定与 Show。
- [组件目录](/components/)：全部组件的示例代码、行为与键盘说明以及 API 表格（文档站展示代码块，不提供 Web 交互预览）。
- [无窗口测试](/docs/testing/)：用 `ui.NewTester` 在 `go test` 中验证交互与布局。
- [架构与边界](/docs/architecture/)：purego 后端、场景绘制与当前限制。
- [打包与代码签名](/docs/packaging/)：用 `kite build` 生成 `.app`、执行 codesign 签名并验证 Retina 与无 cgo 配置。
