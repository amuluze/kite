---
title: 无窗口测试
description: 用 ui.NewTester 驱动真实布局、场景与事件。
---

`ui` 包不依赖 macOS，也不打开窗口。`ui.NewTester(view, width, height)` 会构建视图、完成首次布局与场景生成，然后让你用与原生后端相同的事件入口驱动它。布局、命中测试、焦点、绑定与绘制列表都与真实窗口一致，适合作为常规 `go test` 回归。

## 第一个测试

```go
package ui_test

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCounter(t *testing.T) {
	count := ui.NewSignal(0)

	view := func() {
		ui.Column().Fill().Pad(20).Gap(12).Children(func() {
			ui.Textf("Count: %d", count)
			ui.PrimaryButton("Increment").OnClick(func() {
				count.Update(func(v int) int { return v + 1 })
			})
		})
	}

	tt := ui.NewTester(view, 320, 240)
	if !tt.HasText("Count: 0") {
		t.Fatalf("initial texts: %v", tt.Texts())
	}

	if !tt.ClickText("Increment") {
		t.Fatal("increment button not found")
	}
	if !tt.HasText("Count: 1") {
		t.Fatalf("after click: %v", tt.Texts())
	}
}
```

`HasText` 检查当前场景中绘制出的文本操作，`ClickText` 查找标签匹配的可交互控件并点击其中心。

## Tester 方法

| 方法 | 说明 |
| --- | --- |
| `NewTester(view, w, h)` | 构建视图并完成初始布局；使用确定性启发式文本度量。 |
| `Scene()` / `Texts()` | 重建并返回当前显示列表 / 所有绘制文本。 |
| `HasText(s)` / `HasTextContaining(s)` | 断言文本完全匹配 / 包含子串。 |
| `FindKey(key)` / `FindText(text)` | 按 `Key` 或可交互控件标签查找节点；`FindKey(...).Bounds()` 返回最近一次布局的绝对矩形。 |
| `ClickText(text)` / `ClickKey(key)` | 点击目标控件中心；未找到或未布局返回 `false`。 |
| `Click(x, y)` / `Move(x, y)` | 派发点击（移动 + 按下 + 释放）或悬停移动。 |
| `Drag(x1, y1, x2, y2)` | 派发按下、移动、释放，用于滑块拖拽。 |
| `Type(text)` | 向当前聚焦输入框插入文本。 |
| `Press(key)` | 发送命名按键：`Backspace`、`Delete`、`Left`、`Right`、`Home`、`End`、`Enter`、`Tab`、`Escape`。 |
| `FocusedKey()` | 返回当前聚焦节点的 `Key`。 |
| `Resize(w, h)` | 修改视口并重新布局。 |
| `Pump()` | 排空 `ui.Post` 队列并重建场景。 |
| `Scroll(dy)` / `ScrollKey(key, dy)` / `ScrollDeltaKey(key, dx, dy)` | 向视口中心或指定滚动容器派发垂直或二维滚轮增量并刷新场景；按滚动容器主轴与边界状态路由。 |
| `Engine()` | 访问底层 `*ui.Engine`，用于高级断言或驱动自定义后端。 |

## 测试文本输入

```go
func TestTextInput(t *testing.T) {
	name := ui.NewSignal("")
	submitted := 0

	view := func() {
		ui.Column().Fill().Pad(10).Gap(8).Children(func() {
			ui.TextInput(name).Key("name").OnSubmit(func() { submitted++ })
			ui.Textf("Hello, %s!", name)
		})
	}

	tt := ui.NewTester(view, 320, 200)
	if !tt.ClickKey("name") {
		t.Fatal("input not found")
	}
	if tt.FocusedKey() != "name" {
		t.Fatalf("focused = %q", tt.FocusedKey())
	}

	tt.Type("Ada")
	if name.Peek() != "Ada" || !tt.HasText("Hello, Ada!") {
		t.Fatalf("name=%q texts=%v", name.Peek(), tt.Texts())
	}

	tt.Press("Backspace")
	if name.Peek() != "Ad" {
		t.Fatalf("after backspace: %q", name.Peek())
	}
	tt.Press("Enter")
	if submitted != 1 {
		t.Fatalf("submitted = %d", submitted)
	}
}
```

## 测试滑块、复选框与 Show

```go
func TestInteractive(t *testing.T) {
	enabled := ui.NewSignal(false)
	volume := ui.NewSignal(25.0)

	view := func() {
		ui.Column().Fill().Pad(10).Gap(8).Children(func() {
			ui.Checkbox(enabled, "Mute")
			ui.Slider(volume, 0, 100).Key("slider")
			ui.Show(enabled, func() {
				ui.Text("shown")
			}, func() {
				ui.Text("hidden")
			})
		})
	}

	tt := ui.NewTester(view, 320, 220)
	if !tt.HasText("hidden") {
		t.Fatalf("initial: %v", tt.Texts())
	}

	tt.ClickText("Mute")
	if !enabled.Peek() || !tt.HasText("shown") {
		t.Fatal("checkbox did not toggle Show branch")
	}

	// 点击滑块中心 → 值应落在 0–100 的中点附近。
	tt.ClickKey("slider")
	if volume.Peek() < 49 || volume.Peek() > 51 {
		t.Fatalf("volume = %v, want ~50", volume.Peek())
	}
}
```

仓库中的 `ui/ui_test.go` 包含完整可运行用例，覆盖：

- 悬停/按下状态与场景绘制断言；
- 行、列、填充、对齐与间距的布局坐标断言；
- 滑块从左端拖到右端的值断言；
- `Show` 分支切换；
- 输入框焦点、编辑、提交与失焦。

## 切换后如何刷新

`Click*`、`Type`、`Press`、`Drag` 等方法在派发事件后都会刷新并保存当前场景；在测试里自己调用 `Engine().Handle...` 后，调用 `tt.Scene()` 或 `tt.Texts()` 重新构建场景即可。`Scene` 与输入处理会先排空 `ui.Post` 队列，`tt.Pump()` 则提供显式的“后台投递完成 → 刷新一帧”同步点：

```go
func verifyPostPump(t *testing.T) {
count := ui.NewSignal(0)
view := func() { ui.Textf("%d", count) }
tt := ui.NewTester(view, 320, 200)
go func() {
	ui.Post(func() {
		count.Set(1) // 在 UI 线程执行
	})
}()
// 等待后台 goroutine 完成投递后：
tt.Pump()
if !tt.HasText("1") {
	t.Fatalf("after pump: %v", tt.Texts())
}
}
```

## 与原生后端的差异

- **文本度量**：Tester 使用固定的启发式度量（ASCII 约 0.52–0.56 × 字号，CJK 为字号）；原生后端使用 CoreText 度量。精确文本尺寸依赖系统字体的测试应放在 `internal/macos` 中（参见 `internal/macos/text_test.go`）。
- **窗口系统**：Tester 不创建 `NSApplication`、窗口或焦点环，只覆盖 `ui` 层的布局、场景与输入逻辑。
- **绘制**：`Scene` 是平台无关的绘制列表；CoreGraphics 绘制只由 macOS 后端验证。

## 自定义度量与引擎

需要更精确的文本度量时，可以直接使用引擎：

```go no-compile 依赖测试自定义 TextMeasurer 替身 myMeasurer，展示 Engine 手动装配接口
view := func() { ui.Text("hi") }
e := ui.NewEngine(view, 480, 320)
e.SetTextMeasurer(myMeasurer)   // 实现 ui.TextMeasurer
e.SetInvalidator(func() { /* 请求重绘 */ })
e.Build()
scene := e.Scene(480, 320, 1)
```

`Scene(width, height, scale)` 在尺寸变化时重新布局；`SetInvalidator` 在节点内容或样式变化时被调用，并作为 `Post` 的主线程唤醒回调。窗口关闭时 `Engine.Close()` 释放根 owner 的绑定并注销唤醒；Tester 无需安装 Invalidator，`Pump` / `Scene` 直接排空队列。`Scene` 与 `LastScene` 返回的 `Ops` 切片归引擎所有并在两块缓冲间交替：若需跨多次 `Scene` 调用保留场景，请自行拷贝切片。

## 运行测试

```sh
CGO_ENABLED=0 go test ./...
```

项目测试覆盖 `ui` 行为与 `internal/macos` 的 CoreText 度量；文档站构建与检查命令见 `website/README.md`。
