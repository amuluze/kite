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
  │    ├─ Config / App / Window / Run
  │    └─ 绑定 ui.Engine 与 internal/macos.Window
  │
  ├─ ui（平台无关，可独立测试）
  │    ├─ reactive     Signal / Memo / Effect / Bind / Batch
  │    ├─ binding.go   StringValue / BoolValue / NumberValue / ColorValue
  │    ├─ element.go   Node 树、Children 构建上下文、Show 动态容器
  │    ├─ widgets.go   Column / Row / Stack / Text / Button / TextInput ...
  │    ├─ style.go     Attr、链式样式、Dim / AlignMode / JustifyMode
  │    ├─ theme.go     Light / Dark 语义 token
  │    ├─ layout.go    measure（自然尺寸）→ place（绝对坐标）
  │    ├─ paint.go     Scene 绘制列表（OpRect / OpStrokeRect / OpLine / OpText）
  │    ├─ text.go      TextMeasurer 接口与启发式兜底
  │    └─ engine.go    命中测试、焦点、输入、场景构建
  │
  └─ internal/macos（darwin && !ios）
       ├─ objc.go      purego、Objective-C runtime、msgSend 包装
       ├─ app.go       NSApplication / NSWindow / KiteAppDelegate
       ├─ view.go      KiteView：鼠标 / 键盘 / drawRect 回调
       ├─ paint.go     CoreGraphics + CoreText 绘制 Scene
       └─ text.go      CoreText 文本度量
```

`ui` 不导入任何 macOS 包；`internal/macos` 只依赖 `purego`、系统框架与 `ui` 的公开类型（`Scene`、`KeyEvent`、`Color`、`FontWeight`、`TextMetrics`）。第三方无法导入 `internal/macos`，自定义后端可以直接实现 `ui.TextMeasurer` 并消费 `ui.Scene`。

## 响应式模型

- **Signal** 持有值、相等函数与订阅者集合。`Set` 递增版本号并标记订阅它的计算为脏。
- **Memo** 是带缓存的惰性计算：读取时若依赖已变脏则重算，只有结果变化才唤醒下游。
- **Effect / Bind** 立即运行并收集读取过的 Signal / Memo；依赖变化时进入队列，由同步 `flush` 统一执行。
- **Batch** 通过延迟队列刷新合并多次写入；`Signal.Set` 在批次外会立即刷新。
- **Owner 树** 在构建视图与 `Show` 分支时记录清理回调；`Show` 分支切换时释放旧分支的 Effect、Memo 与订阅，避免泄漏（当前没有引擎销毁 API，根 owner 随进程存活）。

响应式绑定直接更新节点字段并调用 `Engine.contentChanged()`：设置 `layoutDirty` 并触发安装的 `Invalidate` 回调。绑定不重建节点树，因此视图函数不会再次运行。

## 布局与场景

引擎在 `Scene(width, height, scale)` 时按需执行：

1. `ensureBuilt()`：首次调用时运行视图函数，创建 `Node` 树并挂到合成根节点。
2. `ensureLayout()`：若 `layoutDirty`，递归 `measure` 计算自然尺寸，再 `place` 计算每个节点的绝对矩形。文本测量通过 `TextMeasurer`；原生后端使用 CoreText，Tester 使用确定性启发式度量。
3. `buildScene()`：深度优先遍历节点，把背景、圆角、边框、文本、滑块、复选框与分隔线转换为 `ui.Op` 列表。场景坐标以点为单位，原点在左上角；引擎交替复用两块 `[]Op` 缓冲，稳态下每帧不分配新的绘制列表，上一帧场景在下一帧构建后仍可读取。

场景只有四种操作：`OpRect`（填充圆角矩形）、`OpStrokeRect`（描边圆角矩形）、`OpLine`（线段与光标）和 `OpText`（基线文本）。原生后端不需要理解控件语义，只按顺序绘制。

## macOS 原生后端

- **加载**：`purego.Dlopen` 打开 Foundation、AppKit、CoreGraphics、CoreText 与 CoreFoundation；`purego.RegisterLibFunc` 绑定 C 函数；`objc_msgSend` 通过 `purego.SyscallN` 调用。
- **类注册**：`objc.RegisterClass` 动态注册 `KiteView`（NSView 子类）与 `KiteAppDelegate`（NSApplicationDelegate / NSWindowDelegate），方法回调由 purego 生成 trampoline。
- **窗口**：`NSApplication sharedApplication` + Regular 激活策略；`NSWindow` 内容视图为 `KiteView`，设置 `Titled / Closable / Miniaturizable` 与可选 `Resizable`。
- **事件循环**：`App.Run()` 调用 `AppKit` 的 `run`，阻塞主线程直到退出；窗口事件通过回调进入 `ui.Engine`。`App.Quit` 在非主线程时通过 `performSelectorOnMainThread:` 派发 `terminate:`。
- **绘制**：`drawRect:` 取得 `NSGraphicsContext` 的 `CGContext`，由 `macos.PaintScene` 把左上角场景坐标翻转到 CoreGraphics 的左下角坐标；文字使用 CoreText `CTLineCreateWithAttributedString` / `CTLineDraw` 在基线位置绘制。
- **重绘**：`Window.Invalidate` 在主线程调用 `setNeedsDisplay:`，跨线程时使用 `performSelectorOnMainThread:` 调 `kiteInvalidate:`。只有状态变化或输入事件才会触发。

## 无 cgo 约束

- 源码中没有 `import "C"`；`CGO_ENABLED=0 go build ./...` 与 `CGO_ENABLED=0 go test ./...` 是常规验证命令。
- `purego` 自身在 darwin 上使用汇编 trampoline 与内部 `purego/internal/fakecgo` 兼容层；这是纯 Go 实现，不需要 C 编译器，也不链接 cgo 运行时。可用 `go version -m` 确认产物为 `CGO_ENABLED=0`。
- Go 模块只有 `github.com/ebitengine/purego v0.11.1` 一个直接依赖；系统框架在运行时加载，不需要在构建时链接。

## 主线程与状态

AppKit 要求 UI 调用在主线程。`macos.NewApp` 调用 `runtime.LockOSThread()`；`NewWindow` 与 `Run` 检查当前是否为主线程并返回错误。响应式刷新是同步的，因此事件处理器写入信号后，绑定在同一调用栈内更新节点并请求重绘；下一次 `drawRect:` 生成最新场景。当前没有跨线程消息队列，后台 goroutine 不应直接修改 UI 状态。

## 当前边界

| 范围 | 已支持 | 尚未支持 |
| --- | --- | --- |
| 平台 | macOS 桌面（arm64 验证） | Linux、Windows、iOS |
| 绘制 | CoreGraphics 圆角矩形/描边/线段、CoreText 单行文本、Retina 点坐标 | Metal 自定义管线、阴影、渐变、动画 |
| 文本 | 单行、系统字体回退、CoreText 精确度量 | 自动换行、富文本、文本选中 |
| 输入 | 鼠标、悬停/按下/拖拽、文本编辑、Tab 焦点、Enter 提交、滑块 | IME 组合输入、剪贴板、按钮键盘激活、禁用态 |
| 组件 | 布局、文本、按钮、输入框、复选框、滑块、分隔线、Spacer、Show | 滚动容器、列表、菜单、弹窗、日期/颜色选择等 |
| 工程 | `CGO_ENABLED=0` 单文件、无窗口测试、CoreText 测试 | 打包签名、安装器、自动更新、无障碍语义树 |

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
