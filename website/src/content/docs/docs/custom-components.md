---
title: 自定义组件
description: 用 Focusable、键盘/指针处理器、StyleWhen、无外观 Base 控件与自定义无障碍 Role/Value 构建行为完整、可换肤的自定义控件。
---

Kite 组件扩展协议让你只用公开 API 写出可 Tab 聚焦、键盘可达、支持指针拖拽捕获、屏幕阅读器可读且可自由换肤的自定义控件，而不必把内置控件拼凑后只挂一个点击回调。本指南中的组合已在 `NewTester`、原生主线程 AX 桥与 CoreGraphics 像素测试中被直接验证。

## 心智模型与组合顺序

一个可复用自定义控件由四层正交能力组合而成：

1. **行为与状态**：普通 `Signal` / `Memo` / `OnCleanup` 保存状态，`*Node` 本身就是引用句柄（`Ref` 等价于保存 `*Node`）。
2. **焦点与事件**：`.Focusable()` 让节点进入 Tab 链；`.OnKey`、`.OnPointerDown`、`.OnPointerMove`、`.OnPointerUp`、`.OnHover` 接收输入。
3. **外观与状态样式**：`.BaseStyle(...)` 声明组件默认外观，随后用户 `.Style(...)` / 链式属性覆盖它；`.Style(ui.StyleWhen(cond, ...))` 声明悬停、按下、聚焦或业务条件触发的状态外观。
4. **无障碍**：用 `.Role(...)`、`.AccessibilityLabel(...)`、`.AccessibilityValue(...)`、`.AccessibilityHint(...)` 声明语义，内置 Press、Increment/Decrement 与 SetValue 动作桥接回你的行为代码。

典型声明顺序如下（完整示例见下文「完整示例：星级评分」）：

```go
keyHandler := func(e ui.KeyEvent) bool { return false }
downHandler := func(e ui.PointerEvent) bool { return true }
axLabel := "3"
hoverColor := ui.RGB(220, 235, 255)

ui.Column().Key("stars").Width(120).Height(28).Focusable().
    OnKey(keyHandler).            // func(ui.KeyEvent) bool，返回 true 消费按键
    OnPointerDown(downHandler).   // func(ui.PointerEvent) bool，返回 true 捕获指针
    Role(ui.AXRoleSlider).
    AccessibilityValue(axLabel).
    BaseStyle(ui.Background(ui.ColorClear)). // 默认基础外观
    Style(ui.StyleWhen(ui.Hovered(), ui.Background(hoverColor))) // 条件外观
```

其中 `keyHandler`、`downHandler`、`axLabel`、`hoverColor` 由调用方在自己的作用域中定义（分别对应 `ui.KeyHandler`、`ui.PointerHandler`、`string` 信号与 `ui.Color`）；`*Node` 返回值可以直接保存为变量作为引用句柄。

## 焦点与身份（Ref）

- **`Focusable(enable ...bool) *Node`**：显式把节点加入或移出 Tab 焦点链（不传参默认 `true`）。适用于 `Column`、`Row` 等普通容器或 Base 控件；`Focusable(false)` 也可禁止内置可聚焦节点参与 Tab。被禁用（含祖先禁用）或空 `Tabs`/`Select` 不会进入焦点链。
- **`RequestFocus() *Node` / `Focus() *Node`**：请求焦点。内部检查引擎存活、节点未 `detached`（未被 `Show`/`Each` 摘除）、仍挂在当前引擎根树下且 `focusable()`；不满足条件时保持原焦点不变。
- **`Blur() *Node` / `IsFocused() bool` / `FocusedSig() *Signal[bool]`**：移除本节点焦点、读取当前焦点布尔态、获取随焦点变化同步的信号。`FocusedSig` 可放进派生 `Memo` 或用 `.Style(ui.Focused()...)` 驱动样式（推荐直接用 `StyleWhen` 的 `Focused()` 条件）。

## 键盘事件、指针事件与冒泡

公开处理器类型：

- `KeyHandler`：`func(KeyEvent) bool`（类型定义在代码块展示：`type KeyHandler func(KeyEvent) bool`）。
- `PointerHandler`：`func(PointerEvent) bool`。
- `HoverHandler`：`func(bool)` 的类型别名。

`PointerEvent` 字段：`X, Y` 为视图坐标（pt，左上角原点，与 `Bounds()` 同坐标系）；`LocalX, LocalY` 为相对接收该回调节点的 `Bounds()` 左上角偏移；另有 `Button`、`ClickCount`、`Mods`。

### 键盘规则

- `OnKey` 从当前聚焦节点向上沿父链冒泡，任一处理器返回 `true` 即消费并立即停止（不再调用祖先 `OnKey`，也不执行内置控件动作或 Tab/Escape 默认逻辑）。返回 `false` 继续冒泡；全部返回 `false` 才进入内置控件键逻辑与 Tab 移焦 / Escape 默认处理。
- 对非文本焦点控件，`HandleText` / `Tester.Type` 的可打印文本也通过 `KeyEvent.Text` 进入 `OnKey` 冒泡链。
- Escape 会**始终释放自定义指针捕获并复位 `pressed`**（即使被 `OnKey` 消费）；若未被 `OnKey` 消费，才继续执行默认清除焦点等 Escape 逻辑（文本控件保持原有 Escape 行为）。

### 指针按下、冒泡与捕获

1. 按下位置先做滚动条区域与禁用节点检查（禁用节点仍吞掉按下，不聚焦、不触发祖先点击）。
2. 从命中节点开始向上冒泡 `OnPointerDown`。返回 `true` 的节点成为**指针捕获节点**：事件停止冒泡，捕获节点 `pressed` 置为 true，不再执行内置按钮按下或默认 click 合成。
3. 捕获期间（光标仍在窗口内），所有 `PointerMove` 与最终 `PointerUp` 都发给**捕获节点及其祖先链**（`LocalX/LocalY` 按各自接收节点换算，事件里的 `X/Y` 为实际光标坐标）。把光标拖出控件边界但仍在窗口内不会丢失捕获，适合滑块、拖拽条、星级评分等控件。捕获释放不会自动补发 `onClick`：自定义控件在 `OnPointerDown`/`OnPointerUp` 内自行实现点击或拖拽完成逻辑。
4. 捕获在以下任一情况自动释放并复位 `pressed`：松开鼠标（默认派发完 `PointerUp` 后）、指针离开窗口（`Engine.HandleMouseLeave`）、窗口失去 key 焦点或视图 `resignFirstResponder`（`Engine.HandleFocusLoss`）、Escape（即使被 `OnKey` 消费）、节点或祖先 `Disable`、节点被 `Show`/`Each` 摘除（`Detach`）。
5. 若 `OnPointerDown` 全部未消费（没有返回 true），按下进入原有默认控件逻辑（按钮按下、输入框光标、滑块拖动等）。此时若节点有 `OnPointerUp`（即使只绑了 `OnPointerUp`、没有 `OnClick`），释放时会先冒泡它（在节点内按下、在外部释放也会送达一次释放回调）：返回 `true` 可否决该次默认 `onClick`/切换，返回 `false` 则照常触发。`Engine.PointerCapture() *Node` 可查询当前自定义捕获节点。

### 悬停规则

`OnHover` 与悬停链一致：指针进入某节点或其任意后代时触发外层节点 `true`（进入回调按外→内顺序）；在同一容器内部子区域之间移动不会重复触发容器离开/进入；离开整个子树时按内层→外层顺序触发 `false`。内置 `Hover` 背景只画在指针直接命中的最内层可点击节点上，不会因为悬停在内层按钮上而把外层可点击卡片的背景染成 `Hover`；而 `Hovered()` 条件与悬停信号对祖先链为 true。离开窗口、节点禁用、分支摘除都会清理干净 hover 状态与回调。`StyleWhen(Hovered(), ...)` 让普通容器自动具备 hover 命中能力，无需额外挂 `OnHover`。

## BaseStyle 与 StyleWhen 状态外观

### BaseStyle 与用户 Style 的覆盖顺序

`.BaseStyle(attrs...)` 按调用点应用默认属性；链上遵循 **先 `BaseStyle`，后 `.Style` / 链式属性** 的书写顺序。样式属性按既有 `styleOwners` 后声明胜出：后面的静态或响应式属性都能覆盖 `BaseStyle`（包括 `BaseStyle` 内响应式属性后续的更新）。

### StyleWhen 与内置条件

`ui.StyleWhen(cond, attrs...)` 把一组视觉样式作为条件层应用：`cond` 支持普通 `bool`、`func() bool`、`Condition`、`Signal[bool]` 或 `Memo[bool]`（`BoolValue` 现已包含 `Condition`）。`Condition` 类型为 `func(*Node) bool` 形式的函数类型，在绑定目标节点上下文中求值，因此可以用节点自身信号。

内置条件函数：

- `ui.Hovered()`：指针在该节点或其后代内。
- `ui.Pressed()`：节点处于按下状态（内置可点击控件或自定义指针捕获期间）。在普通 `Column`/`Row` 上使用时建议配合 `OnPointerDown` 让按下被显式跟踪。
- `ui.Focused()`：节点拥有键盘焦点。
- 自定义业务条件：`ui.Condition(func(n *ui.Node) bool { return flag.Get() })`。

失效粒度与覆盖规则：

- **只改绘制**的条件属性（`Background`、`Foreground`、`BorderColor`、`BorderWidth`、`Radius` 等）切换只标 paint dirty，不重跑布局；改布局属性（`Width`/`Height`/`Min*`/`Max*`/`Padding*`/`Margin*`/`Gap`/`FontSize`/`FontWeight` 等）才标记重测量与布局。
- **后声明的用户 `.Style` 始终优先**：`StyleWhen` 不会抢回在它之后声明的同名样式属性。若希望条件样式生效，把 `StyleWhen` 放在 `.Style` 之后；若希望用户定制能压过组件条件样式，组件作者把 `StyleWhen` 放在默认 `BaseStyle` 中、用户 `.Style` 写在后面。
- **多层叠加只按声明顺序定优先级**：多层 `StyleWhen` 或与普通 `.Style` 混排时，优先级只由链上声明先后决定（与 `Style(a, b)` 后声明者胜一致：后声明的层在激活时优先于先声明的层和用户前置样式，但与信号谁先打开无关；若想某层永远优先，把它放在链上更靠后的位置）。任意顺序开关都能正确回到当前仍激活的最高优先层。悬停期间基础背景信号发生变化，条件结束后恢复的是最新基础色而不是旧快照。组件分支被 `Show`/`Each` 摘除或窗口关闭时，内部样式绑定随之释放，不泄漏订阅。

显式声明了 `Background`（或 `StyleWhen` 正在生效的背景）的节点不会再被通用 `Hover`/`Pressed` 背景色无条件覆盖（未显式背景的普通按钮保留系统感 Hover/Pressed 反馈；`Select` 的内建悬停叠色同样让位给显式 Background）。

## 无外观 / 最小行为 Base 控件

Base 控件复用对应内置控件在 `Engine` 中的状态机（不复制文本编辑、开关或滑块逻辑），默认去掉主题装饰外观，让你用 `Children` 与样式完全自绘：

| 构造器 | 行为复用 | 默认外观与子内容 |
| --- | --- | --- |
| `ButtonBase()` | 按钮聚焦、`OnClick`、聚焦时 Enter/空格激活、`AXButton` | 无背景、边框、圆角、内边距与强制焦点环；默认水平方向排列 `Children` 并按其自然尺寸加 Padding 测量。未设 Label 时默认可从子 `Text` 拼出无障碍标签。 |
| `CheckboxBase(value)` | 点击/空格切换布尔信号、混合态清理、`AXCheckBox` | 无子节点时画最小 18×18 指示框；提供 `Children` 时只画你的子内容并按其自然尺寸测量。 |
| `SwitchBase(value)` | 点击/空格切换布尔信号、显式 `AXSwitch` 角色 | 无子节点时画标准轨道与滑块；提供 `Children` 时只画你的子内容。 |
| `SliderBase(value, min, max)` | 滑块值信号、`.Step`、点击/拖拽与方向键/Page/Home/End、AX 增减 | 默认水平；`.Vertical()` 切换为垂直（上 max 下 min）。无子节点时画轨道与旋钮；提供 `Children` 时只画你的子内容。 |
| `TextFieldBase(value)` | 完整 TextInput 文本编辑、选区、撤销重做、IME 与文本/光标绘制 | 透明背景、零边框圆角、4 pt 最小内边距；用 `StyleWhen(Focused(), ...)` 加自定义聚焦边框。 |

普通 `Button("...")` 现在也支持 `.Children(...)` 子内容的容器测量与放置（自然高仍保留 `ControlHeight` 下限；`ButtonBase` 不强制该下限）。

## 自定义无障碍（AX）

- **角色常量**：新增 `AXRoleSwitch`（`"AXSwitch"`）、`AXRoleGroup`（`"AXGroup"`）、`AXRoleTab`（`"AXTab"`）、`AXRoleLink`（`"AXLink"`），与既有 `AXRoleButton`、`AXRoleCheckBox`、`AXRoleTextField`、`AXRoleSlider` 等均为 `AXRole` 字符串。内置 `Switch` 的默认快照角色保持 `AXRoleCheckBox`；`SwitchBase` 显式使用 `AXRoleSwitch`。
- **Role 优先级**：显式 `.Role(...)` 优先于内置或容器默认角色。指定叶角色（非 `AXGroup`/`AXTabGroup`）的节点在快照中是原子的，不会把装饰性子 `Text` 重复暴露成独立静态文本；`AXRoleGroup`/`AXRoleTabGroup` 仍继续遍历子节点。未显式设 Role 的普通容器：`OnClick != nil` 默认 `AXButton`，仅 `Focusable()` 默认 `AXGroup`。
- **Value 与 Hint**：`.AccessibilityValue(v)` 接受字符串、`func() string`、`Signal[string]` 或 `Memo[string]`，覆盖默认 Value；`AccessibilityHint` 映射到原生 `accessibilityHelp`。
- **动作路由**：`Engine.AccessibilityNodeAction(node, action, value...)` 按稳定 `*Node` 身份分发（不受后续快照下标重排影响），原生 `KiteAXElement` 的动作闭包也绑定到节点引用而非快照下标。节点被摘除、禁用、跨引擎或关闭后一律拒绝并返回 `false`。动作映射规则：
  - `"press"`：内置按钮点击、开关切换、输入框聚焦；自定义节点优先调用 `OnClick`，没有 `OnClick` 时向其 `OnKey` 链派发 `Enter` 键。
  - `"increment"` / `"decrement"`：内置 Slider/ColorPicker 按原有步进逻辑；自定义节点向 `OnKey` 链分别派发 `"Right"` / `"Left"` 键。
  - `"setValue"`（携带 `value[0]`）：优先调用 `OnAXSetValue` 处理器并返回其 bool 结果；未设置处理器时，内置 `TextInput`/`TextArea` 写入绑定信号（单行输入去掉换行），设了 `AccessibilityValue(*Signal[string])` 的自定义节点自动回写该字符串信号。
  - `"focus"`：当 `node` 可聚焦（`focusable()`）时把键盘焦点移到该节点并返回 `true`；当 `node` 是虚拟列表行（`AXRoleRow` 对应内层 List 的行节点）时聚焦其所属内层 `List` 容器并返回 `true`。对不可聚焦普通容器、禁用/摘除/跨引擎节点返回 `false` 且不改变原有焦点。

**原生 AppKit 桥（macOS，`internal/macos`）契约**：

- **原生动作与属性**：`KiteAXElement` 支持 `accessibilityPerformPress`、`accessibilityIncrement`/`Decrement`、`setAccessibilityValue:` 与 `accessibilityValue`/`accessibilityHelp`；动作闭包生命周期跟随元素实例本身（`dealloc` 清理），节点被摘除后旧引用调用动作会安全拒绝。
- **元素实例池化与身份稳定（`main` 修复）**：桥接层为每个 `KiteAXElement` 按稳定 `AXNode.Target()` 节点引用维护实例池（无 `Target()` 的手工快照按位置键），跨 `Invalidate`、`drawRect:`、数组缓存失效以及兄弟节点插入/移除都**复用同一个 ObjC `KiteAXElement` 实例**（指针不变）；只有真正消失的快照项才从池中释放，窗口关闭时统一清理池与数组所有权（分账配平引用计数，无二次释放）。
- **旧引用实时值与原地同步（`main` 修复）**：`Invalidate`/`kiteInvalidate:`/`drawRect:` 在标记 `axCacheValid = false` 的同时，若池非空会对池内实例原地刷新 Role/Label/Frame/Value/Enabled/Help/Identifier 与值对象，因此**辅助技术不重查 `accessibilityChildren`、只读手里旧 `KiteAXElement` 引用**时，`accessibilityValue` 与 `accessibilityLabel` 也能读到应用最新状态（值对象仅在实际变化时替换并配平 retain/release）。若窗口从未被查询过无障碍（池为空），只写失效标志、**不执行快照计算**，非 AX 使用零额外开销。
- **原生变更通知（`main` 新增，并经跨进程 AX IPC 实测修正）**：通过 `NSAccessibilityPostNotification` 按快照 diff 投递（括号内为 AppKit C 全局 `NSAccessibility*Notification` 常量的真实字符串值，传给 API 的是常量本身）——值/数值状态变化发 `"AXValueChanged"`（`NSAccessibilityValueChangedNotification`，到对应元素），标签变化发 `"AXTitleChanged"`（`NSAccessibilityTitleChangedNotification`，到对应元素），可见 AX 成员增/减发 `"AXLayoutChanged"`（`NSAccessibilityLayoutChangedNotification`，到所属视图），引擎焦点变化发 `"AXFocusedUIElementChanged"`（`NSAccessibilityFocusedUIElementChangedNotification`，把**新焦点元素**作为参数传入，AppKit 按 `NSAccessibility.h` 规则自动投递给 NSApp 上的观察者，见 [NSAccessibilityPostNotification](https://developer.apple.com/documentation/appkit/nsaccessibilitypostnotification)）。**重要修正**：这四个 AppKit C 全局 `NSAccessibility*Notification` 常量的真实字符串值是 `"AXValueChanged"`、`"AXTitleChanged"`、`"AXLayoutChanged"`、`"AXFocusedUIElementChanged"`，不是其符号名；桥接层原先把符号名字符串传给 `NSAccessibilityPostNotification`，导致进程内 selector 断言看得到调用、外部 `AXObserver` 却收不到。现由 `frameworkConst` 在初始化时直接读取 AppKit C 全局 `NSString` 传入，外部 `AXObserver` 可实测收到。**首次建池与无变化的空闲重绘/重复失效投递 0 条通知**（不刷屏）。
- **焦点双向同步与指针命中（`main` 新增，并经跨进程 AX IPC 实测补齐）**：`KiteAXElement` 实现 `accessibilityFocused`/`setAccessibilityFocused:`——外部设置焦点通过 `"focus"` 动作请求 `Engine` 聚焦（焦点规则同 `AccessibilityNodeAction`），App 内键盘焦点移动会实时反映到池元素的 `accessibilityFocused` 读取值并触发焦点通知（`OnAXFocusedNode` 经 `Engine.Focused()` 查询；共享组 `nodeRef` 的 `AXTab` 子项不会全部报告 focused，按精确池槽位匹配）。为了让 AppKit 的 AX server 把系统 `AXFocusedUIElement` 定位到内部子元素而非整个 `KiteView`，`KiteView` 额外实现 `accessibilityFocusedUIElement` 返回引擎焦点对应的池元素，并在 `KiteAXElement` 覆写 `accessibilityAttributeValue:` 显式处理 `AXFocused`（`NSAccessibilityElement` 基类不会把 `AXFocused` 映射到自定义 `accessibilityFocused` 方法，导致系统读取始终为 false）。`KiteView` 实现 `accessibilityHitTest:`（接收屏幕坐标点，按快照 DFS 前序的逆序匹配可见 AX 矩形，无命中返回 `nil`）。
- **跨进程系统 AX 客户端验证（`main` 新增）**：`internal/macos/ax_system_client_ipc_test.go` 的 `TestAXSystemClientIPC` 在真实子进程窗口上用 HIServices C API（`AXUIElementCreateApplication`/`AXUIElementCopyAttributeValue`/`AXUIElementPerformAction`/`AXUIElementSetAttributeValue`/`AXUIElementCopyElementAtPosition` 与 `AXObserver`）经 Mach AX IPC 从外部客户端视角验证（与 VoiceOver 底层同一接口）：`AXTabGroup`/`AXTab` 与 `AXList`/`AXRow` 父子层级、`AXParent` 回指、`AXPress` 切换标签/选中行、持有旧 `AXUIElement` 句柄直读最新 `AXSelected`/`AXValue`、系统命中测试返回 `AXTab`、`AXFocused` 写入与回读及 `AXFocusedUIElement` 一致，以及 `AXObserver` 跨进程收到 `AXValueChanged` 与 `AXFocusedUIElementChanged`。宿主 `AXIsProcessTrusted()` 为 true 时实测 `通过`（含恢复旧通知字符串路径的破坏性变异如期变红、移除 `accessibilityFocusedUIElement` 桥接变异如期变红）；无辅助功能信任的 CI runner 上自动 `t.Skip` 而不冒充通过；宿主控制台屏幕已锁定（`CGSessionCopyCurrentDictionary` 的 `CGSSessionScreenIsLocked=true`）时也自动 `t.Skip`——macOS 安全策略在锁屏会话下会对**所有应用**隐藏窗口 AX 节点（保留菜单栏），锁屏时的跨进程 AX 结果不能当作桥回归失败或锁屏下通过。
- **Tabs 的 `AXTab` 子项与集合容器原生层级（`main` 补齐）**：
  - **`Tabs` 的逐项无障碍节点**：`AccessibilitySnapshot` 在 `Tabs` 的 `AXTabGroup` 项之后，为每个在横向可视区内可见的标签追加一个 `AXRoleTab`（`AXTab`）项（`Label` 为标签文本、`Value` 为空避免与组值重复播报、`Selected` 对应当前选中项、`PosInSet` 从 1 起、`SetSize` 为标签总数、`Bounds` 为与绘制/命中同源并横向裁剪到视口的标签矩形，每个 `AXTab` 的 `Target()` 指向所属 `Tabs` 组节点）。对具体某个 `AXTab` 执行动作请用按快照索引的 **`AccessibilityAction(index, action)`**：支持 `"press"`（选中该标签并聚焦 Tabs 组、触发原有 `selected` 信号绑定）与 `"focus"`（聚焦 Tabs 组）；`Tabs` 禁用、目标摘除或非支持动作返回 `false`。
  - **原生父子层级（`AXList`→`AXRow`、`AXTabGroup`→`AXTab`）**：原生 `KiteAXElement` 支持自身 `accessibilityChildren`，`KiteView.accessibilityChildren` 只返回顶层根元素；其中 `AXList` 的 `accessibilityChildren` 是对应可见 `AXRow` 子行，`AXTabGroup` 的 `accessibilityChildren` 是对应 `AXTab` 子项（不再把行/标签平铺成视图的兄弟节点）。每个子元素的 `accessibilityParent` 指向所属容器元素（顶层根指向 `KiteView`）；普通 `AXGroup` 等布局容器仍平铺为根节点，既有自定义控件标签查询不受影响。同一组内多个 `AXTab` 共享组 `Target()`，桥接层池键以 `(组节点, PosInSet)` 区分，保证每个标签槽位复用各自稳定的 `KiteAXElement` 实例；子 `NSArray` 对子元素强引用、子 `accessibilityParent` 为 AppKit 弱引用（无循环持有，元素释放时一并释放持有数组）。`AXTab` 原生 `setAccessibilitySelected:` 随选中同步，`accessibilityPerformPress` 通过已接线的 `OnAXAction` 按当前快照索引分发到对应标签。`accessibilityHitTest:` 按池键直接返回最深命中的元素（命中 `AXTab`/`AXRow` 时辅助技术可沿 `accessibilityParent` 上溯容器）。
  - **四态边界**：真人 VoiceOver 听读仍 `未执行`；上述层级、池指针稳定与点击切换由下文原生 selector 级冒烟实测验证。
- **验证四态边界**：上述原生桥行为在真实隐藏 `NSWindow` 上由 `TestNativeMainThreadWindowLifecycleSmoke` 中的 `runAXFoundationBridgeSmoke` 做原生 selector 级断言（含实例指针身份不变、旧引用实时值/标签、定向通知与空闲零通知、双向焦点、`accessibilityHitTest:` 命中与界外返回 nil，以及一次真实 `NSAccessibilityPostNotification` C 符号调用），状态为 `通过`；**真人开启 VoiceOver 与辅助功能权限后的逐控件实机听读仍为 `未执行`**（见[稳定性承诺](/docs/stability/)豁免与人工清单），代码底座打通不等于替代人工听读。

## 响应式选项与复合区域几何

- **`Tabs` 与 `Select` options 响应式**：两者的 `options` 构造参数现在接受 `[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string` 或 `nil`（其他类型在声明时 panic）。响应式切片源推荐使用 `ui.NewSignalFunc(initial, slices.Equal)` 构造 `*Signal[[]string]`。选项变化与手动调用 `n.SetOptions(...)` 走同一更新路径（Tabs 与 Select 通用）：重算自然宽度与滚动范围、从绑定的选中信号恢复选中下标（信号值不在新列表中时回退显示第 0 项但不改写信号）、未绑定时夹取当前下标、空列表置为 `-1`。
- **子区域命中几何**：`n.PartRect(part)` 返回部件在视图坐标系中的矩形（与 `Bounds()` 同坐标系、同一布局来源），`n.ItemRect(i)` 返回 Tabs 第 `i` 项矩形。可用于自绘覆盖或命中换算；`Part` 常量：`PartTrack`、`PartThumb`、`PartFill`、`PartBox`、`PartLabel`、`PartArrow`。支持组合见下文 API 表或 `ui/parts.go` 的 GoDoc。

## 完整示例：星级评分

下面示例只使用公开 API：Tab 聚焦后用 Left/Right 调星，鼠标点击第几颗星就设为几星，拖动移出控件边界仍保持捕获，移出窗口、禁用或 `Show` 隐藏自动释放捕获；VoiceOver 可读到自定义角色、`Value` 与 `Hint`，并可用 AX 调节值或执行 Press。

```go
package rating

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

func StarRating(value *ui.Signal[int]) *ui.Node {
	label := ui.NewMemo(func() string {
		return fmt.Sprintf("Rating: %d of 5", value.Get())
	})
	set := func(v int) {
		if v < 0 {
			v = 0
		}
		if v > 5 {
			v = 5
		}
		value.Set(v)
	}
	pressed := false
	var node *ui.Node

	node = ui.Column().Width(120).Height(30).
		Focusable().
		OnKey(func(ev ui.KeyEvent) bool {
			switch ev.Key {
			case "Right", "Up":
				set(value.Peek() + 1)
				return true
			case "Left", "Down":
				set(value.Peek() - 1)
				return true
			case "Enter": // Also receives AX "press" when no OnClick is set.
				set(value.Peek()%5 + 1)
				return true
			}
			return false
		}).
		OnPointerDown(func(ev ui.PointerEvent) bool {
			pressed = true
			node.RequestFocus()
			set(int(ev.LocalX/24) + 1)
			return true
		}).
		OnPointerMove(func(ev ui.PointerEvent) bool {
			if pressed {
				set(int(ev.LocalX/24) + 1)
				return true
			}
			return false
		}).
		OnPointerUp(func(ev ui.PointerEvent) bool {
			pressed = false
			return true
		}).
		Role(ui.AXRoleSlider).
		AccessibilityLabel("Star rating").
		AccessibilityValue(label).
		AccessibilityHint("Use Left and Right arrows, or click a star").
		BaseStyle(ui.Background(ui.ColorClear), ui.Radius(4)).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)),
		).
		Children(func() {
			for i := 1; i <= 5; i++ {
				star := i
				txt := ui.NewMemo(func() string {
					if star <= value.Get() {
						return "★"
					}
					return "☆"
				})
				ui.Text(txt).Width(24).FontSize(18).TextAlign(ui.TextCenter)
			}
		})
	return node
}
```

说明：示例里 `AccessibilityValue(label)` 传的是 `*Memo[string]`（派生只读展示文本），因此无障碍调节走 `increment`/`decrement`（映射到 `OnKey` 的 `Right`/`Left` 修改 `value`）。如果传入的是 `*Signal[string]`，框架会在收到 AX `setValue` 时自动回写该信号，适合自定义文本类控件。

## 从 v0.2.0 升级到 v0.3.0

v0.3.0 向后兼容绝大多数调用（既有按钮/控件默认外观与样式签名保持不变），需要注意以下三处行为与类型变化：

1. **`Tabs` / `Select` 构造 `options` 参数类型**：由 `[]string` 放宽为 `any`（支持响应式 `*Signal[[]string]` 等），`SetOptions` 也支持 `Select`。常规调用源码兼容；把 `ui.Tabs` 或 `ui.Select` 赋给显式函数类型变量时需写包装闭包。
2. **显式 `Background` 优先于通用 hover 背景**：在 `Button`、带 `OnClick` 的节点或 `Select` 上显式设置了 `.Background(...)` 后，悬停/按下不会再被主题 `Hover`/`Pressed` 覆盖。若此前依赖“自定义底色 + 自动变灰悬停”效果，请显式补一层 `StyleWhen(Hovered(), Background(...))`。
3. **自定义 `OnPointerDown` 消费语义**：在节点上挂 `OnPointerDown` 并返回 `true` 表示自定义控件接管本次按下（不再自动触发该节点的 `onClick` 或默认聚焦，捕获释放时不补发 `onClick`）；只想在按下时观察而不接管，返回 `false` 即可继续走原有控件行为。同理 `OnHover` 回调按祖先悬停链触发（外层容器也会收到进入/离开）。

## 自定义绘制（Draw / DrawOver / Canvas）

v0.6 起自定义组件除组合内置控件外，还可以在节点内容区直接绘制矢量路径、位图、线性渐变、外阴影与自定义矩形（全部走平台无关 `Scene` 显示列表，最终由 CoreGraphics 绘制，不接触 `CGContext`）：

```go
// 纯 Go Path 构建一次即可跨帧复用；Draw 回调每次场景重建重放绘制命令。
arcIcon := ui.Path{}.Circle(20, 20, 14)

ui.Column().Width(160).Height(120).Draw(func(c *ui.Canvas, r ui.Rect) {
	c.FillRect(r, c.Theme().Surface, 8)
	c.FillGradient(r, ui.LinearGradient{
		StartX: 0, EndX: 1,
		Stops: []ui.GradientStop{
			{Color: ui.RGB(36, 120, 240), Position: 0},
			{Color: ui.RGB(110, 70, 230), Position: 1},
		},
	}, 8)
	c.FillPath(arcIcon, ui.ColorWhite)
})
```

### 时机、坐标与分层顺序

- `Canvas` 方法的颜色参数接收具体 `ui.Color`：主题色令牌 `ui.ThemeSurface` 等属于样式属性令牌而非 `Color`，自定义绘制里通过 `c.Theme().Surface` 取节点当前明暗主题解析后的颜色（主题切换或 `.SetTheme` 后随场景重绘更新）。
- 绘制顺序固定为：节点背景/边框与内建控件绘制 → `Draw(fn)` → 所有子节点 → `DrawOver(fn)`。因此 `Draw` 适合绘制自定义背景、刻度、进度环、图表网格，`DrawOver` 适合绘制压在子节点之上的标注、游标、手柄与高亮框（包括 Scroll 的内容之上）。
- 回调参数 `Rect` 是节点的内容矩形 `contentRect()`，坐标为**局部布局坐标**（与 `Bounds()` 同一坐标空间，扣除内边距）。节点设置 `.Transform(...)` 时，`Draw` 与 `DrawOver` 发射的坐标随子树一起被变换矩阵变换，而命中测试与 caret/AX 同步逆/正映射。

### 状态读取、Repaint 与几何缓存

- **禁止在 `Draw`/`DrawOver` 内写 Signal**：回调执行期间调用 `Signal.Set` 或 `Signal.Update` 会 panic。读信号请用 `Peek()`（不建立订阅，避免一次绘制内修改信号导致重入）；外部数据变化后需要重绘时，在外层 `Effect` 中订阅信号并调用节点 `.Repaint()` 或 `eng.Repaint()`（只重绘不重排）。
- **自动配平局部 push 栈**：`c.PushOpacity(a)` / `c.PushTransform(t)` 与 `PopOpacity()` / `PopTransform()` 按 LIFO 配对；回调结束时未弹出的 push 由框架自动补齐对应 Pop（回调 panic 也会补齐），多余或错序的 `Pop` 在 Canvas 局部深度内忽略，不会弹掉外层节点的透明度层或裁剪。
- **按尺寸缓存纯几何**：用 `c.CachedPath(key, build)` 缓存依赖节点尺寸的路径（已纳入 `main` 的 G8 稳定基线，`v1.4.0` tag 中仍为 `Experimental:`）；`key` 对应缓存项仅在 `key` 首次出现或回调 `Rect`（原点或宽高）变化时才重新调用 `build`，常规重绘直接复用返回的 `Path` 值。缓存按所属节点隔离、按 `key` 存最新结果（同 key 重算覆盖旧项）；请为每个节点使用有界的语义 key，不要依赖内部对闲置 key 的淘汰策略。`build` 传 `nil` 返回零值 `Path{}`；未挂载到节点的独立 `Canvas` 不缓存、每次直接调用 `build()`。

### Opacity、Transform 与交互四链路

- `.Opacity(v)` 用 `OpPushLayer`/`OpPopLayer` 对整棵子树做组透明度合成，重叠子元素不会因为各自 alpha 叠加而变深。
- `.Transform(t)` 使用纯 Go `AffineTransform`（`Translate`/`Scale`/`Rotate` 与绕点版本 `ScaleAround`/`RotateAround`，用 `.Mul` 组合）。绘制端共轭到 CoreGraphics 左下坐标 CTM，同时命中测试、滚轮目标路由、滑块/滚动条/文本定位的局部点、IME `FocusedCaretRect` 与 `CharacterIndexForPoint`、无障碍 `Bounds` 都同步使用同一矩阵。奇异矩阵或含 NaN/Inf 的矩阵统一忽略为恒等变换。`Text`/`Button`/`Wrap` 的字距用 `.LetterSpacing(pt)` 设置，多行 `Wrap`/`TextArea` 最小行高用 `.LineHeight(h)` 设置；单行文本变色不再使 `CTLine` 缓存新增条目（颜色在绘制时设置）。

## 非目标与边界

- 不包含终端/代码编辑器专用的自定义 IME `TextInputContext` 容器（文本输入需求请优先使用 `TextFieldBase` 或 `TextArea`）。
- 不包含完整表单校验框架；校验提示可用普通 `Signal` + `Text` + `StyleWhen` 组合实现。
- `StyleWhen` 用于视觉样式属性；`Disabled` 请直接用 `ui.Disabled(cond)` 属性以同时驱动禁用交互状态。

## 相关链接

- [事件与输入](/docs/input/)
- [样式与主题](/docs/styling/)
- [编程模型](/docs/programming-model/)
- [API 参考](/api/)
