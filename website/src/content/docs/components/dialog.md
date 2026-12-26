---
title: Dialog 模态对话框
description: 窗口级模态对话框：暗色遮罩拦截背景点击、Escape/遮罩关闭策略、Tab 焦点圈定与关闭后焦点恢复。
---

`(*Node).Dialog(open, opts, content)` 在调用节点的 owner 作用域上绑定一个窗口级模态对话框。对话框挂载在窗口浮层层（`overlayLayer`）中，根面板为覆盖全窗口的 `RGBA(0,0,0,90)` 半透明黑色遮罩，卡片在其中水平垂直居中。`Dialog`、`DialogOptions`、`DialogCloseReason` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）。

[页面 API 源码（ui/dialog.go）](https://github.com/amuluze/kite/blob/main/ui/dialog.go)

## 示例

### 新建分支表单对话框

```go
open := ui.NewSignal(false)
branchName := ui.NewSignal("feature/login")

openDialog := ui.Button("New branch").OnClick(func() {
	open.Set(true)
})
_ = openDialog

ui.Column().Dialog(open, ui.DialogOptions{
	Title: "New branch",
	Width: 440,
	// 默认 CloseOnScrim=false（点遮罩只拦截不关闭）、Escape 可关闭。
	OnClose: func(reason ui.DialogCloseReason) {
		if reason == ui.DialogClosedEscape {
			// 用户按 Escape 放弃输入时可在此还原草稿。
		}
	},
}, func() {
	ui.TextInput(branchName).Placeholder("Branch name").Width(380)
})
```

### 允许点击遮罩关闭并隐藏关闭按钮

```go
open := ui.NewSignal(true)
ui.Column().Dialog(open, ui.DialogOptions{
	Title:           "About RepoLens",
	CloseOnScrim:    true,
	HideCloseButton: true,
	OnClose: func(reason ui.DialogCloseReason) {
		if reason == ui.DialogClosedScrim {
			// 本次由遮罩点击关闭，open 已被回写为 false。
		}
	},
}, func() {
	ui.Text("RepoLens — native Git workbench")
})
```

## 交互、焦点与生命周期契约

### 关闭路径与原因回写

每个打开的实例只回调一次 `opts.OnClose`（非 nil 时），回调触发前 `open` 信号已按规则同步：

| 触发方式 | 回调 `DialogCloseReason` | `open` 信号变化 |
| --- | --- | --- |
| 外部 `open.Set(false)`（含 Effect 同步关闭） | `DialogClosedProgrammatic` | 外部已设为 `false`，不重复 Set |
| 标题栏右侧 `"✕"` 关闭按钮（Key 为 `ui-dialog-close`） | `DialogClosedProgrammatic` | 回写为 `false` |
| `Escape`（未设 `DisableEscape`） | `DialogClosedEscape` | 回写为 `false` |
| 点击卡片外遮罩且 `CloseOnScrim == true` | `DialogClosedScrim` | 回写为 `false` |
| 点击卡片外遮罩且 `CloseOnScrim == false`（默认） | 不关闭 | 保持 `true` |
| 宿主 owner 释放（如外层 `Show` 分支移除、父作用域销毁） | `DialogClosedOwnerDisposed` | 不写 `open`（保留原值） |
| `Engine.Close()` 窗口关闭 | `DialogClosedProgrammatic` | 关闭清理时回写为 `false` |

- **点击遮罩拦截**：根面板整窗可命中且消费遮罩按下，背景按钮不会收到这次点击。点击卡片内部不会触发遮罩关闭，也不会干扰卡片内的按钮、输入框等子控件。
- **叠层与嵌套下拉**：多个 Dialog 叠开时按挂载顺序后者在上。`Escape` 每次只关闭当前最上方允许 Escape 的非穿透浮层（例如先关掉 Dialog 里打开的 Combobox 下拉，再轮到 Dialog）。在 Dialog 内打开 Combobox 等下拉后，点击下拉项只选中并收起下拉，不会误关下层 Dialog；点击 Dialog 卡片空白处会正常收起下拉面保留 Dialog。`onPointerDownOverlays` 的外部按下关闭对位于被点击弹层上方的非模态项生效，绝不因点击上层弹层而关闭其下方的弹层。
- **窗口失焦**：`HandleFocusLoss` 只收起 `dismissOnBlur` 为 true 的浮层（如 Combobox 下拉与 Tooltip）；Dialog 固定 `dismissOnBlur=false`，切到其他应用再切回不会丢失正在填写的表单状态。`CancelActiveGestures` 仍照常执行。

### 模态焦点圈定与恢复

- 存在打开的非穿透 `modal` 弹层时，`e.focusables()` 只遍历**最上方** modal 面板子树（含面板自身若可聚焦）；没有 modal 时完全保持原页面根遍历行为，不影响 Combobox 等非模态浮层的既有 Tab 行为。
- Dialog 打开时记录当时的 `e.focused` 到 overlay entry 的 `restoreFocus`，并立即聚焦卡片内第一个可聚焦后代节点（卡片根本身 `.Focusable()`，若无后代可聚焦则聚焦卡片根）。
- Dialog 打开期间 `Tab` / `Shift+Tab` 只在最上方 Dialog 内循环，不会跳到背景页面输入框。
- 关闭时若关闭前焦点位于该 Dialog 内，且 `restoreFocus` 仍 attached（`nodeAttached`）、未 detached、未 disabled 且当前已无其它打开的 modal 弹层，则把焦点恢复到 `restoreFocus`；若仍有上层/其它 modal，不抢其焦点。

### 样式、尺寸与测试定位

- 卡片背景 `ThemeSurface`、1 pt `ThemeBorder` 边框、圆角取 `Theme.Metrics.RadiusLarge`，内边距 16、行间距 12。宽度取 `opts.Width`（`<=0` 默认 `440`）；`opts.Height > 0` 时固定卡片高度，`<=0` 时按内容自然高度。
- 标题行在 `opts.Title != ""` 时渲染：粗体标题文本、弹性弹簧与（除非 `HideCloseButton`）右侧 `"✕"` 关闭按钮。
- 稳定 `.Key` 命名（均在浮层节点上）：根遮罩 `ui-dialog-scrim`、卡片 `ui-dialog-card`、标题文本 `ui-dialog-title`、关闭按钮 `ui-dialog-close`（多个 Dialog 叠开时每个实例各有一个同名关闭 key，顶层靠后绘制）。
- **测试注意**：浮层挂在窗口 `overlayLayer` 下而不在 `root.children` 中，`Tester.FindKey`/`ClickKey` 只遍历 `root`。在 `ui` 包外测试可用 `tt.HasText(...)` 验证文本渲染、对卡片外坐标（如窗口角落）或标题坐标 `tt.Click` 验证遮罩行为，或直接操作 `open.Set(...)` 与 `tt.Press("Escape")`。

### Owner 与 content 执行纪律

- 弹层使用 `mountOverlay(nil, n.owner, ...)` 挂载到 `n.owner` 下的独立子 owner。`content()` 在每次挂载的 `build` 中执行**恰好一次**，内部创建的绑定与 `OnCleanup` 归属于该次打开的 owner；关闭或宿主 owner 释放时自动执行 `OnCleanup` 并释放全部节点与计算。
- 运行期间修改未被 `content` 内部显式绑定的无关信号不会重建 `content`，也不会增加 `ViewRuns` / `Remakes`。
- `n == nil || open == nil || content == nil` 时 `Dialog` 安全返回 `n` 不 panic。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| DialogCloseReason | `type DialogCloseReason uint8` | 对话框关闭原因枚举。 |
| DialogClosedProgrammatic 等 | `DialogClosedProgrammatic` · `DialogClosedEscape` · `DialogClosedScrim` · `DialogClosedOwnerDisposed` | 关闭原因常量（`uint8`，依次 0..3）。 |
| DialogOptions | `type DialogOptions struct { Title string; Width, Height float64; DisableEscape bool; CloseOnScrim bool; HideCloseButton bool; OnClose func(reason DialogCloseReason) }` | 对话框配置：标题、宽高、Escape/遮罩策略、关闭按钮开关与关闭回调。 |
| Dialog | `func (n *Node) Dialog(open *Signal[bool], opts DialogOptions, content func()) *Node` | 在 n 的 owner 作用域绑定窗口级模态对话框。 |

`DialogOptions` 字段约束：

- `Title string`：非空时显示标题行与标题文本。
- `Width float64`：卡片宽度，`<=0` 取默认 `440`。
- `Height float64`：卡片固定高度，`<=0` 取内容自然高度。
- `DisableEscape bool`：`true` 时 `Escape` 不关闭本对话框。
- `CloseOnScrim bool`：`true` 时点卡片外遮罩关闭（`DialogClosedScrim`），默认 `false` 只拦截不关闭。
- `HideCloseButton bool`：`true` 时不渲染标题栏关闭按钮（标题仍显示）。
- `OnClose func(reason DialogCloseReason)`：每个打开实例关闭时恰好调用一次；回调内可安全触发新的信号写入，但避免在回调中立刻重开同一实例导致重入混乱（推荐在下一帧或事件后重开）。

## 相关组件

- [Popover 非模态浮层](/components/popover/)
- [Toast 通知栈](/components/toast/)
- [Combobox 可输入下拉](/components/combobox/)
- [Tooltip 悬浮提示](/components/tooltip/)
