---
title: Popover 非模态浮层
description: 锚定到任意节点的非模态浮层：四方向定位与窗口边界夹取、自然高度测量、外部点击与 Escape 关闭。
---

`(*Node).Popover(open, opts, content)` 把一块非模态浮层锚定在当前节点 `n` 上，挂到窗口级浮层层（不受外层 `Scroll` 裁剪），owner 作用域归属 `n.owner`。`Popover`、`PopoverOptions`、`PopoverPlacement`、`PopoverCloseReason` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）。

[页面 API 源码（ui/popover.go）](https://github.com/amuluze/kite/blob/main/ui/popover.go)

## 示例

### 锚点按钮切换仓库详情 Popover

```go
open := ui.NewSignal(false)
anchor := ui.Button("Repository info").OnClick(func() {
	open.Set(!open.Peek())
})
anchor.Popover(open, ui.PopoverOptions{
	Placement: ui.PopoverBottom,
	Width:     300,
	Offset:    8,
}, func() {
	ui.Text("main · working tree clean").Foreground(ui.ThemeText)
	ui.Text("HEAD 0a89e13").Foreground(ui.ThemeMuted)
})
```

### 固定宽度、自然高度与防误关配置

```go
open := ui.NewSignal(true)
host := ui.Button("Pinned filter").Width(140)
host.Popover(open, ui.PopoverOptions{
	Placement:           ui.PopoverRight,
	Width:               260,
	DisableOutsideClose: true,
	DisableEscapeClose:  false,
	OnClose: func(reason ui.PopoverCloseReason) {
		if reason == ui.PopoverClosedEscape {
			// Escape 关闭时 open 已被回写为 false。
		}
	},
}, func() {
	ui.Text("Only Escape or programmatic close dismisses this panel.")
})
```

## 位置、尺寸与内容测量

### 四方向定位与窗口夹取

- `Placement` 支持 `PopoverBottom`（默认，`iota=0`）、`PopoverTop`、`PopoverLeft`、`PopoverRight`。`Offset` 为与锚点的间距，`0` 取默认 `6`（负值按字面值使用）。
- 面板优先放在锚点对应侧（Top/Bottom 水平居中于锚点，Left/Right 垂直居中于锚点）。首选侧空间不足、而**相反侧**能完整放下且更有利时自动翻到相反侧，最后将 `x/y` 夹取到窗口内（`x ∈ [0, max(0, winW-w)]`，`y ∈ [0, max(0, winH-h)]`）。当锚点居中且窗口足够大时，四个方向面板都不会覆盖锚点内部。

### 宽度、自然高度与样式

- `Width` `<=0` 时默认 `260`，并限制在 `[0, winW]` 内。
- `Height` `>0` 时面板高度固定为 `min(opts.Height, winH)`；`<=0` 时按内容**自然高度**测量：浮层在 `position` 回调里用引擎 `e.measure(body, innerW, unconstrainedMain)` 在与实际布局一致的内部内容宽度 `innerW = w - panel.padX()` 下测量内容容器自然高度，再加上面板上下内边距，从而完整包住多行文本而不裁切。
- 面板（卡片）为 `Column()`，背景 `ThemeSurface`、1 pt `ThemeBorder` 边框、圆角 `Metrics.RadiusLarge`、内边距 `12`，内部内容容器纵向排列（Gap 6）。根面板 Key 为 `ui-popover-panel`。

## 外部点击、键盘、失焦与锚点生命周期

| 事件 | 默认行为（未设 Disable 开关） | 回调原因 | `open` 回写 |
| --- | --- | --- | --- |
| 外部 `open.Set(false)` | 关闭 | `PopoverClosedProgrammatic` | 已 false，不重复 Set |
| 点击面板与锚点之外的区域 | 关闭；**这次点击继续传递给被点的页面控件**（非模态） | `PopoverClosedOutsidePress` | 回写 `false` |
| 点击锚点本身或面板内部 | 不按外部点击关闭 | — | 不变 |
| `Escape` | 在 `dismissOverlaysForEscape` 的非穿透 pass 中按栈序优先关闭最上方可关浮层；若它被上层其它非穿透浮层遮挡则先关上层 | `PopoverClosedEscape` | 回写 `false` |
| 窗口失焦（`HandleFocusLoss`） | 关闭（Popover 的 `dismissOnBlur` 固定为 `true`） | `PopoverClosedProgrammatic` | 回写 `false` |
| 锚点被移除（如 `Show` 切换）或禁用、`n.owner` 被释放 | 自动关闭 | `PopoverClosedAnchorGone` | 不写 `open` |

- **锚点点击豁免（不会先关再开）**：由于 `entry.anchor` 就是 `n`，点击落在锚点矩形内时 `onPointerDownOverlays` 认为命中弹层（`insideAnchor`），不会触发 `PopoverClosedOutsidePress` 抢先关闭。因此锚点自身的 `OnClick` 中写 `open.Set(!open.Peek())` 时：第一次点击 `false→true` 打开，第二次点击正常 `true→false` 关闭一次并回调 `PopoverClosedProgrammatic`（`OnClose` 恰好一次，不会出现外部点击先关、再被 `onClick` 打开的抖动或双回调）。
- **关闭幂等与清理**：所有路径统一走引擎 `dismissOverlay` 与 `entry.closed` 守卫，`opts.OnClose` 每个打开实例只调用一次。关闭时 content 注册的 `OnCleanup` 执行。`content` 每次打开只运行一次，运行期间外部无关信号变化不会重建它。
- **叠层规则**：Popover 为非模态（`modal=false`），可叠在 Dialog 内或独立叠层之上。点在某个弹层（panel 或 anchor）内部时，只会关闭比它更靠上（`i > topHit`）、非模态且 `dismissOnOutside` 的弹层，不会波及下方的 Dialog 或 Popover。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| PopoverPlacement | `type PopoverPlacement uint8` | 首选放置方向类型。 |
| PopoverBottom 等 | `PopoverBottom` · `PopoverTop` · `PopoverLeft` · `PopoverRight` | 放置方向常量（Bottom 为 iota 0，依次递增）。 |
| PopoverCloseReason | `type PopoverCloseReason uint8` | Popover 关闭原因类型。 |
| PopoverClosedProgrammatic 等 | `PopoverClosedProgrammatic` · `PopoverClosedOutsidePress` · `PopoverClosedEscape` · `PopoverClosedAnchorGone` | 关闭原因常量（Programmatic 为 iota 0，依次递增）。 |
| PopoverOptions | `type PopoverOptions struct { Placement PopoverPlacement; Width, Height float64; Offset float64; DisableOutsideClose bool; DisableEscapeClose bool; OnClose func(reason PopoverCloseReason) }` | Popover 配置：方向、宽高、间距与关闭策略。 |
| Popover | `func (n *Node) Popover(open *Signal[bool], opts PopoverOptions, content func()) *Node` | 在锚点 n 上绑定非模态 Popover；`n == nil`、`open == nil` 或 `content == nil` 时安全返回 n。 |

`PopoverOptions` 字段约束：

- `Placement PopoverPlacement`：首选方向，默认 `PopoverBottom`。
- `Width float64`：面板宽度，`<=0` 默认 `260`。
- `Height float64`：面板高度，`>0` 固定，`<=0` 按内容自然测量高度。
- `Offset float64`：与锚点间距，`0` 取默认 `6`。
- `DisableOutsideClose bool`：`true` 时点外部不关闭 Popover。
- `DisableEscapeClose bool`：`true` 时按 `Escape` 不关闭 Popover。
- `OnClose func(reason PopoverCloseReason)`：每次打开实例关闭时恰好调用一次（非 nil 时）。

## 相关组件

- [Dialog 模态对话框](/components/dialog/)
- [Tooltip 悬浮提示](/components/tooltip/)
- [Combobox 可输入下拉](/components/combobox/)
