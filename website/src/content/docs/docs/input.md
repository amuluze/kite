---
title: 事件与输入
description: 指针、焦点、文本编辑、滑块拖动与键位映射。
---

Kite 的输入处理全部在平台无关的 `ui.Engine` 中完成：macOS 的 `KiteView` 只负责把 AppKit 事件转换为点坐标或 `ui.KeyEvent`，之后的命中测试、焦点、悬停、按下、拖拽与文本编辑都由引擎驱动，因此无窗口 `Tester` 可以复用同一套逻辑。

## 事件流

```text
AppKit KiteView (mouseMoved / mouseDown / mouseUp / keyDown ...)
        ↓ 转换坐标（点，左上角原点）或 KeyEvent
ui.Engine
  ├─ hitTest：从绘制顺序末尾向前，返回最深/最上层可交互节点
  ├─ 更新 hovered / pressed / focused / dragSlider 状态
  ├─ 调用 OnClick / OnSubmit 或写入绑定的 Signal
  └─ 标记布局脏 + 调用 Invalidate → NSView setNeedsDisplay:
        ↓ 下一次 drawRect
ui.Engine.Scene → macos.PaintScene (CoreGraphics / CoreText)
```

窗口无事件时不会运行任何定时器或帧循环；`Signal.Set` 或输入事件是唯一的重绘触发源。

## 指针

| 动作 | 引擎行为 |
| --- | --- |
| 移动 | 命中可交互节点（Button、TextInput、Checkbox、Slider，以及任何挂了 `OnClick` 的节点）并更新悬停状态；悬停与按下颜色：普通按钮与可点击节点用 `Hover` / `Pressed`，主按钮用 `AccentHover` / `AccentPressed`。 |
| 按下 | 文本输入框获得焦点；滑块进入拖拽并立即跳到按下位置；按钮、复选框与任何挂了 `OnClick` 的节点进入按下状态。 |
| 释放 | 只有释放点仍位于按下的节点内时才触发 `OnClick` 或切换布尔信号；滑块结束拖拽。 |
| 拖拽 | 滑块继续跟随指针 X 位置并写入信号。 |
| 离开窗口 | AppKit `mouseExited:` 触发 `HandleMouseLeave()`，清除悬停状态。 |

鼠标坐标以点为单位，原点在内容区左上角。引擎在 AppKit 未翻转视图中把左下角坐标转换为左上角坐标；窗口缩放由 `windowDidResize:` 触发重绘，`Scene` 收到新尺寸后重新布局。

## 文本输入

`TextInput(value)` 绑定 `*Signal[string]`，点击后获得焦点并显示插入光标：

```go
name := ui.NewSignal("Kite")

ui.TextInput(name).Key("name").FillWidth().OnSubmit(func() {
	// 按 Enter 时调用
})
```

| 按键 | 行为 |
| --- | --- |
| 可打印字符 | 在光标位置插入并写入信号；视图自动更新。 |
| `Backspace` | 删除光标前一个字符。 |
| `Delete` | 删除光标后一个字符。 |
| `Left` / `Right` | 光标左移/右移一个字符。 |
| `Home` / `End` | 光标移到文本开头/末尾。 |
| `Enter` | 调用 `.OnSubmit`（如果有），不插入换行。 |
| `Tab` | 焦点移到下一个 `TextInput`；循环回到第一个。 |
| `Escape` | 输入框失焦。 |
| 点击空白区域 | 清除焦点。 |

焦点在输入框获得时位于文本末尾；光标位置以 rune 计数保存。输入框是单行控件，超过宽度的内容不会滚动或裁剪，也没有占位符、禁用、密码掩码或选中文本 API。

**当前边界**：输入法组合输入（IME）、剪贴板快捷键（⌘C / ⌘V / ⌘A）和多行文本尚未接入。原生 `keyDown:` 会把 `characters` 文本交给引擎；带 `Command` 或 `Control` 修饰键的按键不会作为普通文本插入（`⌘Q` 会请求退出应用）。

## 滑块

```go
volume := ui.NewSignal(40.0)

ui.Slider(volume, 0, 100).Key("volume").FillWidth()
```

- 点击轨道任意位置立即把 X 坐标转换为数值并写入信号。
- 按住后拖动持续写入；释放后结束拖拽，命中区域为滑块整个 22 pt 高的外框。
- 数值在写入前 clamp 到 `[min, max]`；外部 `volume.Set(200)` 后显示被 clamp 到 100。
- 轨道左右各留 8 pt 给 16 pt 直径的滑块；当前仅支持水平方向，没有步进、刻度或键盘步进。

## 复选框

`Checkbox(value, label)` 的可交互区域是整行（方框 + 标签）。点击切换 `*Signal[bool]` 并立即重绘；驱动的 `Show` 分支会在同一次事件处理中重建。

## 按钮与可点击节点

`Button` / `PrimaryButton` 的点击语义是指针在按钮内按下并释放。任意节点挂了 `OnClick` 后同样如此：指针在节点内按下并释放触发一次，按下后把指针移出节点再释放不会触发。`TextInput` 与 `Slider` 也接受 `OnClick`，同时保留各自的聚焦与拖拽行为。

悬停与按下状态由引擎维护并在场景中自动切换颜色：

- 普通按钮与其它可点击节点：原背景（普通按钮为 `SurfaceAlt`）→ `Hover`（悬停）→ `Pressed`（按下）。
- 主按钮：`Accent` → `AccentHover`（悬停）→ `AccentPressed`（按下）。
- 释放后指针仍在节点内时回到悬停色；离开后恢复原背景。

**当前边界**：Tab 焦点链只包含 `TextInput`；按钮不支持键盘激活（Enter/空格），也没有禁用、加载中或图标 API。

## KeyEvent 与修饰键

原生后端把关键键码映射为命名的 `ui.KeyEvent.Key`：

| 键码 | Key | 键码 | Key |
| --- | --- | --- | --- |
| 51 | `Backspace` | 48 | `Tab` |
| 117 | `Delete` | 53 | `Escape` |
| 36 / 76 | `Enter` | 123 / 124 | `Left` / `Right` |
| 125 / 126 | `Down` / `Up` | 115 / 119 | `Home` / `End` |

其余按键的可打印字符通过 `KeyEvent.Text` 传入。修饰键使用位掩码：`ui.ModShift`、`ui.ModCtrl`、`ui.ModAlt`、`ui.ModCmd`，来自 AppKit 的 `modifierFlags`（1<<17 到 1<<20）。

## 主线程约束

AppKit 事件回调在主线程执行，`ui.Engine` 的状态更新也在同一线程完成；`Signal.Set` 同步刷新绑定并触发 `Invalidate`，所以每次事件处理完成后窗口只重绘一次。当前不支持在后台 goroutine 直接写 UI 状态；需要异步结果时，请让后台任务把结果发送回主线程后再写入信号。
