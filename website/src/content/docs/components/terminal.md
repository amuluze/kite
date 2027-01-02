---
title: "可选组件包：终端网格（terminal）"
description: "Kite Experimental 可选组件包 ui/terminal：字符网格视图 New，Screen 只读拉取接口、Driver 输入路由、IME 表面与 resize 协议；全部导出符号在稳定化前标 Experimental。"
---

`ui/terminal` 提供按需引入的字符网格视图：把一个只读的 `Screen` 画成等宽单元格网格，并把键盘、粘贴与输入法输入转成 `Driver` 调用。视图不持有屏幕数据，也不接触进程或 PTY——嵌入方决定显示什么、输入去哪里，并通过 `Palette` 与 `Metrics` 决定单元格如何呈现；本包只依赖公开 `ui` 与标准库。**本包全部导出符号在 GoDoc 首行标 `Experimental:`，尚未纳入 G8 稳定面**，待 gallery 与真实应用验证后再稳定化；实时清单见 [API 参考 · 实验区](/api/#实验区experimental-api)。

源码：[ui/terminal/doc.go](https://github.com/amuluze/kite/blob/main/ui/terminal/doc.go) · [ui/terminal/view.go](https://github.com/amuluze/kite/blob/main/ui/terminal/view.go) · [ui/terminal/cell.go](https://github.com/amuluze/kite/blob/main/ui/terminal/cell.go) · [ui/terminal/keys.go](https://github.com/amuluze/kite/blob/main/ui/terminal/keys.go) · [ui/terminal/palette.go](https://github.com/amuluze/kite/blob/main/ui/terminal/palette.go)

## 示例

### 最小嵌入：静态 Screen 与接收输入的 Driver

```go
import (
	"github.com/amuluze/kite/ui"
	"github.com/amuluze/kite/ui/terminal"
)

// helloScreen 是一个 12×2 的只读字符网格；真实应用由终端模拟器按帧提供。
type helloScreen struct{}

func (helloScreen) Size() (cols, rows int) { return 12, 2 }

func (helloScreen) Cell(row, col int) terminal.Cell {
	line := [2]string{"$ kite run", "build ok"}
	if col >= len(line[row]) {
		return terminal.Cell{}
	}
	cell := terminal.Cell{R: rune(line[row][col])}
	if row == 0 {
		cell.FG, cell.Attr = terminal.PaletteColor(10), terminal.Bold
	} else if col < 5 {
		cell.FG = terminal.TrueColor(13, 188, 121)
	}
	return cell
}

func (helloScreen) Cursor() terminal.Cursor {
	return terminal.Cursor{X: 10, Y: 0, Visible: true, Style: terminal.CursorBlock}
}

func (helloScreen) Ended() bool { return false }

// ptyDriver 把用户操作转交给嵌入方（通常是进程的 PTY 写入端）。
type ptyDriver struct{}

func (ptyDriver) WriteKey(ev terminal.KeyEvent) {}
func (ptyDriver) WriteText(text string)        {}
func (ptyDriver) Paste(text string)            {}
func (ptyDriver) SetPreedit(text string)       {}
func (ptyDriver) Resize(cols, rows int)        {}

ui.Column().Fill().Children(func() {
	ui.Text("Terminal").Bold()
	grid := terminal.New(terminal.Options{
		Screen: helloScreen{},
		Driver: ptyDriver{},
		Palette: terminal.Palette{
			Foreground: ui.RGB(0, 0, 0),
			Background: ui.RGB(250, 250, 250),
		},
	})
	grid.Node().Pad(8)
})
```

`New` 在父容器的 `Children` 闭包内创建节点并返回状态句柄 `*View`：`Node()` 取节点做样式（节点 key 为 `NodeKey`，即 `"kite-terminal"`），`SetScreen` 在新帧到达时替换显示内容（例如在 `ui.Effect` 或 `Context.Post` 回调中调用），`SetDriver`、`SetPalette`、`SetMetrics` 在运行期替换输入去向、内容色彩空间与单元格几何。

## 使用边界

- **只读与默认按键路由**：`Driver` 为 nil 时视图只读——所有按键向上冒泡，也不发起 resize 请求。提供 `Driver` 后默认按 `KeyForward` 路由：按键经 `WriteKey` 交给嵌入方；带 `Meta`（macOS 为 Command）的组合键冒泡给应用当快捷键，唯一例外是 Meta+V——读取引擎剪贴板并调用 `Paste`（是否按 bracketed paste 处理由嵌入方决定）。`Options.KeyFilter` 可覆盖默认路由，把和弦交还应用（`KeyBubble`）、吞掉（`KeySwallow`）或改为粘贴（`KeyPaste`）。
- **会话结束**：`Screen.Ended()` 返回 true 后视图保留最后一帧、隐藏光标并停止转发输入——除 Meta 组合键与 Escape 继续冒泡外，其余按键被吞掉（此时不再咨询 `KeyFilter`），便于嵌入方用 Escape 或快捷键关闭已退出的终端。
- **resize 协议**：绘制时按内容框与单元格几何计算能放下的 `cols×rows`（下限为 `MinCols`/`MinRows`，默认 20×5），与当前 `Screen.Size()` 不一致时向 `Driver.Resize` 发起请求。请求经 `Context.Post` 延迟到窗口队列执行以保持绘制无副作用；同一时刻只允许一个请求在途，且在内容框或屏幕尺寸再次变化前不会重复同一请求——嵌入方收到 `Resize` 后应让下一帧的 `Screen.Size()` 返回新尺寸。`SetMetrics` 改变单元格几何后同样在下次绘制重新请求。
- **IME 表面**：节点实现 `ui.IMESurface`——caret 矩形取网格光标所在单元格（`Screen.Ended()` 后不再报告 caret）；`SetMarkedText`/`UnmarkText` 更新预编辑文本、重绘并经 `Driver.SetPreedit` 回显给嵌入方；`CommitText` 把提交文本经 `Driver.WriteText` 发送并清空预编辑。网格没有文本选区，所以 replacement range 参数被忽略；预编辑文本绘制在网格光标处。
- **颜色来源**：单元格**内容色**由 `Palette` 决定——`Color` 零值为默认色（前景/背景分别落到 `Palette.Foreground`/`Background`），`PaletteColor` 的 0–15 号索引查 `Palette.ANSI`（零项用内置 xterm 表），16–255 号恒用 xterm 色立方与灰阶公式，`TrueColor` 为 24 位 sRGB。网格**外观色**来自 `ui.Theme` token：光标在 `Palette.Cursor` 留零时用 `Text`，默认背景/前景在 `Palette` 留零时用 `Background`/`Text`，预编辑背景与文字恒用 `Field`/`Accent`。零值 `Metrics` 由主题 caption 字号推导：字号取 caption 字号，格宽取等宽字体在该字号下的实测步进（`Canvas.MonoAdvance`；macOS 上系统等宽字体为 0.618 em，无测量器的无头环境为 0.6 em），行高 1.6 em——格宽来自字体而非固定比例，长行末尾的光标与高亮才不会偏离文字。
- **渲染的属性**：`Bold`、`Underline`、`Strikethrough`、`Inverse`、`Hidden` 与宽字符 `WideHead`/`WideTail` 直接绘制；`Dim` 把前景色向该格背景色混一半（在 `Inverse` 交换颜色之后），`Italic` 以基线为轴做 0.2 的水平切变合成斜体——Kite 等宽文字批次没有更轻的字重，也没有斜体字面；`Blink` 仅为完整性保留，视图不渲染。背景、下划线、删除线各按连续同色单元格合成一个矩形绘制；连续宽字符不合并，每个宽字符自成一个 span、从自己的列起画。回退字体里宽于所占单元格的字形按缩小字号画入、不越过下一列——Apple Color Emoji 为 1.46 em，两格只有 1.24 em——`DrawMonoLine` 实测含非 ASCII 字符的 span，超出预留宽度时二分出放得下的最大字号（结果按文本、字号、预留宽度记忆，网格逐帧重绘不重复测量）。光标形状支持 `CursorBlock`、`CursorUnderline`、`CursorBar`。
- **无障碍与焦点**：节点为 `AXTextArea` 角色、以可见文本（各行去掉尾部空白后按行拼接）为无障碍值，指针按下时取得键盘焦点。
- **未提供**：鼠标选区/复制/搜索与滚轮回看（wheel scrollback）——Kite 核心尚无公开的滚轮事件与拖拽选区契约；本包也不包含进程/PTY 管理、ANSI 解析或终端状态机，屏幕内容完全由嵌入方提供。

## API

全部导出符号标 `Experimental:`；精确签名由 `go doc` 对账。

| 组件 | 构造器/类型 | 说明 |
| --- | --- | --- |
| New | `func New(opts ...Options) *View` · `type Options struct { Screen Screen; Driver Driver; Palette Palette; Metrics Metrics; MinCols, MinRows int; KeyFilter KeyFilter }` | 在当前容器内构建网格节点并返回状态句柄；`MinCols`/`MinRows` 默认 20×5 |
| View | `func (v *View) Node() *ui.Node` · `func (v *View) SetScreen(s Screen)` · `func (v *View) SetDriver(d Driver)` · `func (v *View) SetPalette(p Palette)` · `func (v *View) SetMetrics(m Metrics)` | 节点样式与运行期替换屏幕、输入去向、色彩空间与单元格几何 |
| View（IME 表面） | `func (v *View) IMESurfaceState() ui.IMESurfaceState` · `func (v *View) SetMarkedText(text string, _, _ ui.TextRange)` · `func (v *View) UnmarkText()` · `func (v *View) CommitText(text string, _ ui.TextRange)` | 实现 `ui.IMESurface`：caret 跟随网格光标，预编辑回显与提交 |
| Screen | `type Screen` | 只读字符网格拉取接口：`Size() (cols, rows int)`、`Cell(row, col int) Cell`、`Cursor() Cursor`、`Ended() bool`；只在 UI 线程被调用，实现无需加锁 |
| Driver | `type Driver` | 嵌入方接口：`WriteKey(ev KeyEvent)`、`WriteText(text string)`、`Paste(text string)`、`SetPreedit(text string)`、`Resize(cols, rows int)` |
| Cell / Attr | `type Cell struct { R rune; FG Color; BG Color; Attr Attr }` · `type Attr uint16` | 单元格（`R == 0` 画为空白）与属性位集：`Bold`、`Dim`、`Italic`、`Underline`、`Blink`、`Inverse`、`Hidden`、`Strikethrough`、`WideHead`、`WideTail` |
| Color / ColorKind | `type Color uint32` · `type ColorKind uint8` · `func PaletteColor(index uint8) Color` · `func TrueColor(r, g, b uint8) Color` · `func (c Color) Kind() ColorKind` · `func (c Color) Index() uint8` · `func (c Color) RGB() (r, g, b uint8)` | 单元格颜色：零值默认色（`ColorDefault`）、256 色索引（`ColorPalette`）或 24 位 RGB（`ColorTrue`） |
| Cursor / CursorStyle | `type Cursor struct { X, Y int; Visible bool; Style CursorStyle }` · `type CursorStyle uint8` | 网格坐标光标与形状：`CursorBlock`、`CursorUnderline`、`CursorBar` |
| KeyEvent / Key / Modifiers | `type KeyEvent struct { Key Key; Mods Modifiers; Repeat bool; Text string; Typed string }` · `type Key uint16` · `type Modifiers uint8` | 终端词汇的按键事件（与宿主窗口工具包无关）；修饰键 `Shift`、`Ctrl`、`Alt`、`Meta` |
| KeyFilter / KeyDecision | `type KeyFilter func(ev KeyEvent) KeyDecision` · `type KeyDecision uint8` | 按键路由：`KeyForward`、`KeyBubble`、`KeySwallow`、`KeyPaste` |
| Palette / Metrics | `type Palette struct { ANSI [16]ui.Color; Foreground ui.Color; Background ui.Color; Cursor ui.Color }` · `type Metrics struct { FontSize float64; CellWidth float64; LineHeight float64 }` | 内容色彩空间与单元格几何（逻辑像素） |

## 相关组件

- [New 终端网格视图](/components/terminal-view/) · [API 参考 · 实验区](/api/#实验区experimental-api)
- 同为文本类视图：[CodeEditor](/components/code-editor/) · [TextArea](/components/textarea/)
- 焦点链与输入法规则：[输入](/docs/input/)；可聚焦节点与无障碍角色：[自定义组件](/docs/custom-components/)
