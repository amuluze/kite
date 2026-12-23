---
title: 编程模型
description: 视图只运行一次，状态与派生值用信号和 Memo 表达。
---

视图只运行一次，状态与派生值用信号和 Memo 表达。

## 视图只运行一次

Kite 的视图是一个 `func()`：窗口创建时执行一次，用于构造 `ui.Node` 树。之后的重绘只会把当前已绑定的属性与文本重新写入绘制列表，不会再次调用视图函数。

```go
count := ui.NewSignal(0)

view := func() {
	ui.Column().Fill().Pad(24).Gap(12).Children(func() {
		ui.Textf("Count: %d", count)
		ui.PrimaryButton("Increment").OnClick(func() {
			count.Update(func(v int) int { return v + 1 })
		})
	})
}
```

- 控件在 `.Children(func(){ ... })` 回调中创建时会自动追加到当前容器，顺序就是声明顺序。
- 绑定在属性、`Text`、`Textf` 与回调闭包中的信号引用会一直有效；视图函数只执行一次，闭包捕获的变量不会丢失。
- 需要根据条件增删界面时使用 [`Show`](/components/show/)；不要让视图函数本身在每次重绘时重新构造整棵树。

## Signal：应用状态

`ui.Signal[T]` 保存唯一事实来源。相同值（`==`）的 `Set` 不会唤醒任何读者。

```go
name := ui.NewSignal("Kite")   // *ui.Signal[string]
count := ui.NewSignal(0)      // *ui.Signal[int]
enabled := ui.NewSignal(false)
volume := ui.NewSignal(40.0)
```

| 方法 | 作用 |
| --- | --- |
| `Get()` | 读取值；在计算（Memo / Effect / 绑定）中读取时建立订阅。 |
| `Peek()` | 读取值但不订阅；用于事件回调和初始化。 |
| `Set(v)` | 写入值；值变化时标记读者并同步刷新。 |
| `Update(fn)` | 用当前值计算新值后写入。 |
| `Notify()` | 原地修改（切片、map 等）后手动唤醒读者。 |

切片、map 等不可比较值使用 `ui.NewSignalFunc(v, equal)`；`equal` 为 `nil` 时每次 `Set` 都会通知。

## Memo：派生值

`Memo[T]` 从信号或其它 Memo 派生值。它在被读取且依赖变脏时重算，只有结果变化时才继续唤醒下游绑定。

```go
first := ui.NewSignal("Kite")
last := ui.NewSignal("UI")

full := ui.NewMemo(func() string {
	return first.Get() + " " + last.Get()
})

ui.Textf("Hello, %s", full)
```

`Memo.Get()` 会订阅当前计算，`Memo.Peek()` 不订阅。`NewMemoFunc(fn, equal)` 可为结构体等自定义相等判断。Memo 的计算是惰性的：没有读者时不会主动运行。

## Effect 与 Bind

`NewEffect(fn)` 立即运行一次 `fn`，记录读取过的 Signal / Memo，并在它们变化时重新运行；`Effect.Stop()` 退订并释放本次运行拥有的子计算与清理回调（幂等）。`Bind(read, write)` 是 Effect 的常见封装：首次立即写入，之后只有 `read()` 结果变化时才调用 `write`。

### 运行作用域与 OnCleanup

Effect 或 Memo 的每一次执行都拥有独立的 run scope：在这次执行期间创建的子 `NewEffect`、`NewMemo` 以及通过 `OnCleanup(fn)` 注册的清理函数都归属本次 run。在下一次重跑开始前（或在 `Effect.Stop`、分支移除、`Engine.Close` 销毁时），框架先释放上一轮 run scope 的内容，再执行新一次 `fn`。

- `OnCleanup` 覆盖典型资源回收：关闭 goroutine 的 `cancel()`、停止 ticker、注销外部订阅。不需要手写配对清理时传 `OnCleanup(nil)` 是安全的 no-op；非 nil 回调在没有 active owner 的上下文（例如事件回调里直接调用，而不是在视图构建、`Show`/`Each` 分支构建或 Effect/Memo 执行体内）调用会 panic。
- 清理按 LIFO（后注册先执行）运行。清理回调执行期间 `currentOwner` 为 `nil`：不要在清理回调里新建 UI 绑定或再次注册 `OnCleanup`（再次注册非 nil 回调会 panic）。
- 即使某个清理回调发生 panic，框架仍会尝试执行同一 owner 下其余子作用域和清理回调，全部释放完毕后重抛首个 panic；`Show` 容器会先摘除旧节点引用并标脏布局/Scene，再运行清理，因此异常后缓存场景不会继续画旧分支、容器保持可重试状态。清理期间由 `Signal.Set` 触发的队列刷新也会作为批次推迟到该 owner 清理完毕后再执行，避免在销毁中途重跑同树内的兄弟 Effect。

```go
stop := ui.NewEffect(func() {
	fmt.Println("volume:", volume.Get())
})
defer stop.Stop()

// 组件属性内部也使用同样的绑定机制（返回具体 Color；语义令牌见样式页）：
ui.Background(func() ui.Color {
	if enabled.Get() {
		return ui.RGB(0, 122, 255)
	}
	return ui.RGB(245, 245, 247)
})
```

## Batch：合并刷新

在 `Batch` 内连续修改多个信号时，受影响的绑定会等到 `fn` 返回后统一刷新一次：

```go
ui.Batch(func() {
	count.Set(0)
	name.Set("Kite")
	enabled.Set(false)
})
```

视图的响应式队列是同步的：`Signal.Set` 返回前，读取该信号的绑定已经完成更新，并已调用窗口的 `Invalidate` 请求重绘。

## 属性绑定值约束

组件属性与方法接受具体值，也接受函数、`Signal` 或 `Memo`。类型约束定义在 `ui/binding.go`：

| 约束 | 允许的值 |
| --- | --- |
| `StringValue` | `string`、`func() string`、`*Signal[string]`、`*Memo[string]` |
| `BoolValue` | `bool`、`func() bool`、`*Signal[bool]`、`*Memo[bool]` |
| `NumberValue` | `int`、`float64`、`func() float64`、`func() int`、`*Signal[float64]`、`*Signal[int]`、`*Memo[float64]`、`*Memo[int]` |
| `ColorValue` | `Color`、`ThemeColor`、`func() Color`、`*Signal[Color]`、`*Memo[Color]` |
| `LengthValue`（Width/Height） | `Dim`、`int`、`float64`、字符串 `"fill"`、`func() Dim`、`func() float64`、`func() int` 及对应的 `*Signal[...]`/`*Memo[...]` |

顶层 `ui.Width(...)`/`ui.Height(...)` 由泛型 `LengthValue` 在编译期约束输入并支持响应式更新；后声明的静态尺寸会接管属性所有权，屏蔽更早的尺寸绑定。链式 `.Width(any)`/`.Height(any)`/`.FontSize(any)`/`.Background(any)`/`.Foreground(any)`/`.Border(w, any)` 因 Go 方法不支持自有类型参数保留 `any` 参数，但同样覆盖上述类型集合并对不支持的类型在声明时 panic，不再静默忽略。

例如 `ui.TextInput` 的值是 `*Signal[string]`，`ui.Checkbox` 与 `ui.Switch` 的值是 `*Signal[bool]`，`ui.Slider` 与 `ui.Progress` 的值是浮点数值（`Progress` 也接受 `int`、`float64` 等 `NumberValue`），而 `ui.Textf` 会读取格式化参数中的任何 Signal / Memo。

## Show：条件结构

`Show(cond, then, otherwise...)` 只在条件选中的分支创建子元素；条件变化时销毁旧分支的绑定、Effect 与 `OnCleanup`，再重建新分支。`Show` 与 `Each` 都是**布局透明片段**：子项直接排进最近非动态父容器的方向与 `Gap`，不额外形成一层纵向包裹盒（见 [`Show`](/components/show/) 与 [`Each`](/components/each/) 页的迁移说明）：

```go
showAdvanced := ui.NewSignal(false)

ui.Column().Gap(10).Children(func() {
	ui.Checkbox(showAdvanced, "Advanced settings")
	ui.Show(showAdvanced, func() {
		ui.Text("Advanced settings are visible.")
	}, func() {
		ui.Text("Enable the option to reveal more settings.")
	})
})
```

需要跨分支切换保留的状态（如输入框内容），请在视图函数外创建信号；分支构建函数每次切换都会重新执行。

## 事件处理

事件处理器（`OnClick`、`OnSubmit`、文本编辑、滑块拖动）在 UI 线程运行，直接读写 Signal 即可：

```go
ui.PrimaryButton("Save").OnClick(func() {
	saved.Set(true)
})
```

信号更新后，只有读取该信号的绑定会重新运行，节点树不会重建。颜色、圆角、禁用等纯绘制样式只标记重绘；尺寸、间距、字号、文本内容、滚动与结构变化会沿变更节点到根的路径标记 `layoutDirty`/`measureDirty`。布局只重新测量受影响的自然尺寸并重新放置脏路径；紧邻的兄弟若分配矩形未变会直接跳过，其子树测量缓存、文本测宽缓存与绝对坐标继续复用；纯位置变化（如滚动偏移、插入节点导致的下移）通过平移子树更新，不递归重算内部布局。结构变化（`Show`/`Each`）会重建新分支并把容器路径标脏，清理已移除的子树。有布局或绘制变化时 `Scene` 重建绘制列表并在两块缓冲间轮换；没有变化时直接复用上次场景。`list[v].OnClick` 等闭包捕获的普通变量也可以使用，但如果希望变化驱动界面，请把状态放到 Signal / Memo 中。

## 应用菜单

`App.SetMenu` 使用 AppKit 原生 `NSMenu` / `NSMenuItem`，不会把菜单替换为自绘皮肤。它必须在主线程调用，通常在 `NewApp` 与 `Run` 之间安装；回调在主线程执行，可直接读写信号。非 macOS 平台的同名方法返回不支持错误。

菜单类型来自根包 `kite`，修饰键常量来自 `ui`：

```go
a := kite.NewApp()
err := a.SetMenu(
	kite.Menu{Title: "Kite", Items: []kite.MenuItem{
		{Title: "Quit", Shortcut: "q", OnClick: a.Quit},
	}},
	kite.Menu{Title: "Edit", Items: []kite.MenuItem{
		{Title: "Bold", Shortcut: "b", Modifiers: ui.ModCmd, Checked: true, OnClick: toggleBold},
		{Separator: true},
		{Title: "Share", Items: []kite.MenuItem{
			{Title: "Mail", OnClick: shareMail},
		}},
	}},
)
```

- 第一个 `Menu` 位于 macOS 应用菜单槽位（菜单栏上该位置的标题由系统管理，子菜单 `title` 仍按 `Menu.Title` 构建）。`MenuItem.Items != nil` 创建嵌套子菜单（空非 nil 切片也表示空子菜单），其 `OnClick` 忽略；`Separator` 优先渲染为分隔线。
- `Shortcut` 传给 AppKit `keyEquivalent`；非空 `Shortcut` 搭配零 `Modifiers` 时默认映射为 `Cmd`，显式 `Modifiers` 则按 `ModShift/ModCtrl/ModAlt/ModCmd` 组合映射。菜单启用 AppKit 的 `autoenablesItems` 并由 `KiteAppDelegate` 实现 `validateMenuItem:`：普通项（`Action == MenuActionNone`）`Disabled` 始终按声明状态生效，`Checked` 按声明状态绘制；内置 `Action` 项在 `Disabled` 之外还会按当前聚焦文本控件状态动态启用/禁用。
- 再次调用 `SetMenu` 会整体替换主菜单并注销旧菜单项回调（旧菜单残留项的 tag 不再命中新回调）；需要更新勾选态或禁用态时，重新传入更新后的菜单结构。菜单是原生 AppKit 对象，不属于 `ui.Scene`，不能用 `ui.NewTester` 查找菜单项；可单独测试传给 `OnClick` 的业务函数。
- **内置编辑命令（`Action`）**：`MenuItem.Action` 可设为 `ui.MenuActionUndo` / `Redo` / `Cut` / `Copy` / `Paste` / `SelectAll`，非 `MenuActionNone` 时覆盖同一项的 `OnClick`（子菜单与分隔线忽略 Action）。通过 `App.SetMenu` 使用时，命令交给当前 `keyWindow`（退回 `mainWindow` 或最近仍打开且支持菜单的窗口）的聚焦 TextInput/TextArea；通过 `Node.ContextMenu` 使用时直接交给该菜单所属窗口的聚焦文本控件。快捷键文字仍需在 `Shortcut` 上声明（例如 Undo 用 `"z"`、Redo 用 `"z"` + `Modifiers: ui.ModCmd | ui.ModShift`）。命令复用键盘编辑路径：密码框会拒绝 Cut/Copy（返回 false），单行粘贴仍规范换行，Undo/Redo 与输入法提交历史保持一致。无可用焦点文本控件时命令安全空转，返回的布尔值由 `Engine.PerformMenuAction(action)` 提供。菜单项的 `Disabled` 仍是静态快照，如需随焦点启用/禁用请重建菜单或保持启用并由目标路由安全空转。

- **菜单项动态校验（`CanPerformMenuAction`）**：带 `Action` 的菜单项在打开菜单或匹配快捷键前由 AppKit 调用 `validateMenuItem:` 自动更新可用态：`Undo` 需有撤销历史、`Redo` 需有重做历史、`Cut`/`Copy` 需非密码框且选区非空、`Paste` 需剪贴板文本非空、`SelectAll` 在聚焦可编辑文本控件上可用。也可直接调用 `eng.CanPerformMenuAction(action)` 做无副作用的可用性查询（`PerformMenuAction` 的路由语义保持不变）。

### 节点右键上下文菜单

`Node.ContextMenu` 在任意组件（容器、按钮、行、卡片、文本控件均可）上声明原生右键菜单，条目类型为 `ui.MenuItem`（根包 `kite.MenuItem` 是它的类型别名，因此与 `App.SetMenu` 共用同一结构）：

```go
selected := ui.NewSignal(0)
menuFor := func(id int) []ui.MenuItem {
	return []ui.MenuItem{
		{Title: "Select", OnClick: func() { selected.Set(id) }},
		{Title: "Rename…", OnClick: func() { /* 打开业务重命名 */ }},
		{Separator: true},
		{Title: "Delete", Disabled: id == 0, OnClick: func() { /* 删除 */ }},
	}
}

ui.Column().Gap(6).Children(func() {
	for id := 0; id < 3; id++ {
		ui.Row().ContextMenu(menuFor(id)...).Children(func() {
			ui.Textf("Item %d", id)
		})
	}
})
```

- **命中与继承**：右键点落在子节点上时优先用子节点自身菜单；子节点未设置菜单（或未设置非空菜单）时沿祖先链使用最近一个提供菜单的节点。`Scroll` 视口裁剪外的内容不参与右键菜单查找；禁用节点本身不作为菜单来源。`ContextMenuAt` 返回条目及嵌套子项的深拷贝，修改返回切片不会影响节点配置。
- **原生弹出与清理**：macOS 后端用 `KiteView.rightMouseDown:` 捕获右键事件，调用 `Engine.ContextMenuAt` 后用 `NSMenu popUpContextMenu:withEvent:forView:` 在原事件位置弹出。它不会走普通左键按下/点击路径，因此不会按下或点击底层控件。菜单以模态循环显示，关闭后临时回调 tag 与菜单对象立即清理；菜单项 `OnClick` 在主线程执行。
- **更新与测试**：右键菜单是当前声明时的静态快照；要更新 `Checked`、`Disabled` 或闭包捕获数据，请在状态变化后于 UI 线程重新调用 `.ContextMenu(newItems...)`，或用闭包在点击时读取最新 `Signal` 值（`Peek()` 或信号引用），而不是捕获旧的普通变量。原生菜单不进 `ui.Scene`，无窗口测试可断言 `Engine.ContextMenuAt(x, y)` 返回的条目，并直接调用 `items[i].OnClick()` 验证行为。

### 原生警告弹窗

`Window.Alert` 通过 AppKit 原生 `NSAlert` 显示提示、警告或严重错误对话框。必须在主线程调用；在按钮 `OnClick`、菜单项 `OnClick` 或键盘回调里直接调用即可。它在 AppKit 的模态事件循环中阻塞到窗口关闭，返回所选按钮在 `opts.Buttons` 中的下标（`0` 是第一个按钮），取消或未选按钮关闭会话返回 `-1`；窗口已关闭、不可用或在非主线程调用时返回 `err != nil`。

```go
idx, err := w.Alert(kite.AlertOptions{
	Title:   "保存更改？",
	Message: "关闭前是否保存对文档的修改？",
	Style:   kite.AlertWarning,
	Buttons: []string{"保存", "取消"},
})
if err == nil && idx == 0 {
	// 保存并继续
}
```

- `Buttons` 为空时自动使用单个 `"OK"` 按钮；`Buttons[0]` 是 Return 键触发的默认按钮（macOS 通常把它排在最右侧尾随位置，因此不要把返回值当成从左到右的视觉序号，要按 `Buttons` 下标判断）。`Style` 默认 `AlertInfo`（图标/语气映射到 `NSAlertStyleInformational`），另有 `AlertWarning`、`AlertCritical`。
- 返回 `-1` 表示模态会话被取消/中止而未选择按钮，正常点击第 `k` 个按钮返回 `[0, len(Buttons))` 内的下标。`opts.Buttons` 在调用前会被拷贝，调用期间修改原切片不影响本次弹窗。
- 当前实现是应用级模态 `NSAlert`（`runModal`），不是附加到窗口的 sheet，也不是自定义 `NSPanel` 表单；原生弹窗不属于 `ui.Scene`，不能用 `Tester` 点击，测试中请断言返回值分支或把选择后的业务逻辑拆成独立函数验证。

## 文件打开与保存面板

`Window.OpenFile` 与 `Window.SaveFile` 分别在主线程以 `runModal` 运行原生 `NSOpenPanel` 和 `NSSavePanel`，返回选中项的绝对文件路径。与 `Window.Alert` 一样，直接在主线程的按钮 `OnClick`、菜单项 `OnClick` 中同步调用即可，模态期间 AppKit 自己驱动事件循环：

```go
ui.Button("导入图片…").OnClick(func() {
    paths, err := win.OpenFile(kite.FileDialogOptions{
        Title:         "选择图片",
        Prompt:        "导入",
        Extensions:    []string{"png", ".jpg", "jpeg"},
        AllowMultiple: true,
    })
    if err != nil || len(paths) == 0 {
        return // 取消时 paths 为 nil 且 err 为 nil；非主线程或窗口已关闭时 err != nil
    }
    // 处理 paths ...
})
```

- `Extensions` 同时兼容 `".png"` 与 `"PNG"` 写法：内部去除空白与前导点、转小写并去重；留空表示允许所有文件类型。过滤通过 `setAllowedFileTypes:` 传给 AppKit。
- 取消语义：OpenFile 取消返回 `(nil, nil)`，SaveFile 取消返回 `("", nil)`；只有窗口不可用/已关闭、从非主线程调用或面板创建失败才返回非 nil `error`。
- 选项映射：`Directory` 经 `NSURL fileURLWithPath:` 设置初始目录；`FileName` 设置文件名输入框内容；`AllowMultiple` 只影响 OpenFile，`AllowDirectories` 允许 OpenFile 选择目录，`CanCreateDirectories` 允许 SaveFile 新建文件夹。
- 与原生菜单、Alert 一样，面板不在 `ui.Scene` 中，不能用 `Tester` 点击。无窗口测试中不要从非主线程伪造窗口句柄弹面板；建议把路径处理逻辑拆成纯函数单独测试，实机验证面板交互。

## 常见陷阱

- **在 Show 分支里创建信号。** 分支重建时会重新执行构建函数，新信号会重置状态；状态应定义在视图函数外。
- **给 Show 外层设置内部排布样式。** `Show`/`Each` 布局透明，不把子项包进一个可设 `Gap`/`Pad` 的纵向盒子；需要分支内部间距或内边距时，在分支里显式创建 `Column()`/`Row()`。
- **在清理回调里创建新绑定。** `OnCleanup` 运行期间没有 active owner，非 nil 的再注册会 panic；清理回调只释放已有资源。
- **用普通变量代替信号。** 修改普通变量不会触发绑定或重绘。
- **忘记 `Notify`。** 就地修改切片/map 后调用 `Notify()`，或改用不可变值 + `Set`。
- **后台 goroutine 直接写 UI。** 当前主线程单线程模型下，UI 写入应与事件处理一样停留在主线程。
