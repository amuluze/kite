---
title: "New 终端网格视图"
description: "终端网格（terminal）可选组件 New 终端网格视图。"
---

`New` 来自可选组件包 `github.com/amuluze/kite/ui/terminal`，需显式 import 后才参与构建；导出符号在稳定化前标 `Experimental:`。

[页面 API 源码（ui/terminal/view.go）](https://github.com/amuluze/kite/blob/main/ui/terminal/view.go)

## 示例

以下为可编译的使用示例；完整组件组合与交互边界以 [终端网格（terminal）概览](/components/terminal/) 与源码测试为准。

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/terminal"
)

ui.Column().Fill().Children(func() {
	grid := terminal.New(terminal.Options{
		Palette: terminal.Palette{Foreground: ui.RGB(0, 0, 0), Background: ui.RGB(250, 250, 250)},
		Metrics: terminal.Metrics{FontSize: 13},
		MinCols: 80,
		MinRows: 24,
	})
	grid.Node().Pad(8)
})
```

## API

### 构造器

| 符号 | 签名 | 说明 |
| --- | --- | --- |
| `New` | `func New(opts ...Options) *View` | Experimental: New builds the grid node inside the current container and returns its state handle. The node carries the key "kite-terminal", the AXTextArea role with the visible text as its value, and takes keyboard focus on pointer press. |

### `Options`

Experimental: Options configures a View.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Screen` | `Screen` | Screen is what the grid shows; nil paints an empty grid. |
| `Driver` | `Driver` | Driver receives input; nil makes the view read-only and bubbles keys. |
| `Palette` | `Palette` | Palette is the content color space; zero fields fall back to Theme tokens. |
| `Metrics` | `Metrics` | Metrics is the cell geometry; zero fields derive from the Theme caption size. |
| `MinCols` | `int` | MinCols and MinRows bound the smallest grid the view requests; defaults 20 and 5. |
| `MinRows` | `int` | MinCols and MinRows bound the smallest grid the view requests; defaults 20 and 5. |
| `KeyFilter` | `KeyFilter` | KeyFilter overrides the default key routing; nil uses Meta chords bubble except Meta+V, which pastes. |

### `View`

Experimental: View is a focusable, input-method-aware character-grid node. Create it inside the parent's Children closure and style the node returned by Node like any other node.

#### 方法

| 方法 | 签名 | 说明 |
| --- | --- | --- |
| `CommitText` | `func (v *View) CommitText(text string, _ ui.TextRange)` | Experimental: CommitText sends committed input-method text to the driver and clears the preedit. |
| `IMESurfaceState` | `func (v *View) IMESurfaceState() ui.IMESurfaceState` | Experimental: IMESurfaceState reports the preedit and the caret at the grid cursor. |
| `Node` | `func (v *View) Node() *ui.Node` | Experimental: Node returns the grid node for styling (background, padding, context menu). |
| `SetDriver` | `func (v *View) SetDriver(d Driver)` | Experimental: SetDriver replaces where input goes. |
| `SetMarkedText` | `func (v *View) SetMarkedText(text string, _, _ ui.TextRange)` | Experimental: SetMarkedText updates the input-method preedit. The range arguments are ignored because a grid has no text selection. |
| `SetMetrics` | `func (v *View) SetMetrics(m Metrics)` | Experimental: SetMetrics replaces the cell geometry and repaints; a grid that no longer fits is requested from the driver on the next paint. |
| `SetPalette` | `func (v *View) SetPalette(p Palette)` | Experimental: SetPalette replaces the content color space and repaints. |
| `SetScreen` | `func (v *View) SetScreen(s Screen)` | Experimental: SetScreen replaces what the grid shows, refreshes the accessibility value and repaints. |
| `UnmarkText` | `func (v *View) UnmarkText()` | Experimental: UnmarkText clears the preedit without committing. |

### `Screen`

Experimental: Screen is a read-only view of a character grid that a View paints. The view calls a Screen only on the UI thread, while painting or answering accessibility queries, so implementations need no locking of their own.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `Screen` | `type Screen interface { // Size returns the grid dimensions in cells. Size() (cols, rows int) // Cell returns the cell at row and col; the zero Cell paints as a blank. Cell(row, col int) Cell // Cursor returns the cursor position in grid coordinates. Cursor() Cursor // Ended reports that no further input or output is possible. The view keeps // showing the last frame, hides the cursor and stops forwarding input; // Meta chords and Escape still bubble to the embedder. Ended() bool }` | Experimental: Screen is a read-only view of a character grid that a View paints. The view calls a Screen only on the UI thread, while painting or answering accessibility queries, so implementations need no locking of their own. |

### `Driver`

Experimental: Driver is the embedder's side of the terminal. The view never touches a process or PTY; it only reports what the user did and what size fits. Every method runs on the UI thread.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `Driver` | `type Driver interface { // WriteKey delivers a key press for the embedder to encode and send. WriteKey(ev KeyEvent) // WriteText delivers an input-method commit as text, not as keystrokes. WriteText(text string) // Paste delivers clipboard text; the embedder applies bracketed paste. Paste(text string) // SetPreedit reports that the input-method preedit changed; "" means cleared. SetPreedit(text string) // Resize reports that the content box now fits cols×rows cells. Resize(cols, rows int) }` | Experimental: Driver is the embedder's side of the terminal. The view never touches a process or PTY; it only reports what the user did and what size fits. Every method runs on the UI thread. |

### `Palette`

Experimental: Palette is the content color space of the grid: the colors the program inside the terminal chose. Chrome colors (cursor, preedit, default background) fall back to ui.Theme tokens when left zero.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ANSI` | `[16]ui.Color` | ANSI holds palette indices 0–15. Zero entries use the built-in xterm table; indices 16–255 always use the xterm cube and grayscale formulas. |
| `Foreground` | `ui.Color` | Foreground paints cells whose color is the default; zero means Theme.Text. |
| `Background` | `ui.Color` | Background paints cells whose color is the default; zero means Theme.Background. |
| `Cursor` | `ui.Color` | Cursor paints the cursor; zero means Theme.Text. |

### `Metrics`

Experimental: Metrics is the glyph cell geometry in logical pixels. Zero fields derive from the theme caption size: cell width 0.6 em and line height 1.6 em.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `FontSize` | `float64` | — |
| `CellWidth` | `float64` | — |
| `LineHeight` | `float64` | — |

### `KeyFilter`

Experimental: KeyFilter lets the embedder route chords to the app instead of the driver. When nil, Meta chords bubble except Meta+V, which pastes.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `KeyFilter` | `type KeyFilter func(ev KeyEvent) KeyDecision` | Experimental: KeyFilter lets the embedder route chords to the app instead of the driver. When nil, Meta chords bubble except Meta+V, which pastes. |

### `Color`

Experimental: Color is a cell color. The zero value is the default color, which the view resolves through Palette and the ui.Theme tokens.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `Color` | `type Color uint32` | Experimental: Color is a cell color. The zero value is the default color, which the view resolves through Palette and the ui.Theme tokens. |

#### 方法

| 方法 | 签名 | 说明 |
| --- | --- | --- |
| `Index` | `func (c Color) Index() uint8` | Experimental: Index returns the palette index. Only meaningful when Kind reports ColorPalette. |
| `Kind` | `func (c Color) Kind() ColorKind` | Experimental: Kind reports how c is represented. |
| `RGB` | `func (c Color) RGB() (r, g, b uint8)` | Experimental: RGB returns the 8-bit components. Only meaningful when Kind reports ColorTrue. |

### `Cursor`

Experimental: Cursor is the cursor position in grid coordinates.

#### 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `X` | `int` | — |
| `Y` | `int` | — |
| `Visible` | `bool` | — |
| `Style` | `CursorStyle` | — |

### `ColorKind`

Experimental: ColorKind distinguishes the three cell color representations.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `ColorKind` | `type ColorKind uint8` | Experimental: ColorKind distinguishes the three cell color representations. |

### `CursorStyle`

Experimental: CursorStyle selects the shape the view draws for the cursor.

| 符号 | 类型声明 | 说明 |
| --- | --- | --- |
| `CursorStyle` | `type CursorStyle uint8` | Experimental: CursorStyle selects the shape the view draws for the cursor. |

## 相关组件

- [终端网格（terminal）概览](/components/terminal/)
