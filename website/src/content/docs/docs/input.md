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
  ├─ 更新 hovered / pressed / focused / dragSlider / dragText 状态
  ├─ 调用 OnClick / OnSubmit 或写入绑定的 Signal
  └─ 标记布局脏 + 调用 Invalidate → NSView setNeedsDisplay:
        ↓ 下一次 drawRect
ui.Engine.Scene → macos.PaintScene (CoreGraphics / CoreText)
```

空闲窗口（无活跃 `Transition` 过渡）不运行任何定时器或帧循环；重绘由 `Signal.Set`、输入事件或活跃过渡期间的有限帧泵触发，过渡一结束定时器即停止、不再请求帧。

## 触控板手势、滚轮惯性与失活手势取消（macOS）

- **Ctrl+click 上下文菜单**：`KiteView` 的 `mouseDown:` 在 `mods & ui.ModCtrl != 0` 时路由到 `OnRightMouseDown`（与右键点击一致弹出 `Node.ContextMenu`），且优先于窗口拖动区域判定与普通左键按下；普通左键点击不受影响。`flagsChanged:` 继续调用 `Engine.HandleModifiers` 实时同步修饰键按下/抬起状态。
- **捏合缩放 `Config.OnMagnify`**：原生 `magnifyWithEvent:` 回调读取事件 `magnification` 增量与视图坐标 `(x, y)` 传给 `Config.OnMagnify(x, y, magnification)`。缩放倍率因子为 `1 + magnification`；应用可用 `Node.Transform(ui.ScaleAround(1+magnification, 1+magnification, x, y).Mul(currentTransform))` 做围绕光标位置的连续缩放（`Engine` 指针命中与绘制已四链路同步）。
- **轻扫 `Config.OnSwipe`**：`swipeWithEvent:` 提取 `deltaX`/`deltaY` 按主轴符号映射为 `SwipeLeft`（`dx<0`）、`SwipeRight`（`dx>0`）、`SwipeUp`（`dy>0`）、`SwipeDown`（`dy<0`）传给 `Config.OnSwipe(dir)`。`OnSwipe` 为 nil（默认）时处理器直接返回、不劫持滑动手势，普通滚动滚动事件（`scrollWheel:`）不受影响。
- **滚轮惯性相位（`momentumPhase`）**：`scrollWheel:` 同时读取 `NSEvent.momentumPhase` 传给 `Engine.HandleScrollDeltaPhase`（`momentumPhase == ScrollPhaseNone(0)` 表示手指接触非惯性滚动，非零为惯性阶段，`ScrollPhaseBegan/Stationary/Changed/Ended/Cancelled` 常量与 AppKit `NSEventPhase` 值一致）。惯性进行中调用程序化 `node.ScrollTo` / `ScrollToX` / `ScrollToIndex` 时，Engine 会抑制后续惯性尾部的滚动增量，避免惯性末尾把程序设定的滚动位置覆盖掉；当收到惯性 `Ended`/`Cancelled` 或新的手指非惯性滚动（`momentumPhase == 0`）时立即恢复响应（手指滚动永不被抑制）。
- **失活自动取消手势（`CancelActiveGestures`）**：当窗口失去 key 焦点、视图 `resignFirstResponder` 或整个应用失活（`applicationDidResignActive:`）时，框架自动调用 `Engine.CancelActiveGestures()`（`HandleFocusLoss` 也统一走它）。它会一次性清理指针捕获、`pressed`、滑块/滚动条/文本拖选/链接等拖拽状态、文件拖入悬停目标、hover 链以及持有的修饰键，且**绝不触发 `OnClick` 或 pointer-up 激活**。因此用户按住按钮或拖动滑块中途切换去别的应用，再松鼠标不会误触发点击或继续拖动。

## 指针

| 动作 | 引擎行为 |
| --- | --- |
| 移动 | 命中可交互节点（Button、TextInput、TextArea、Checkbox、Switch、Select、Tabs、Slider，以及任何挂了 `OnClick` 的节点；Progress 不在其中）并更新悬停状态；继续滑块拖动或文本拖选。悬停与按下颜色：普通按钮与可点击节点用 `Hover` / `Pressed`，主按钮用 `AccentHover` / `AccentPressed`。 |
| 按下 | 文本输入框、TextArea、按钮、复选框、开关与滑块获得焦点；文本控件在指针位置放置光标并开始拖选（按住 `Shift` 点击则从当前锚点扩展选区）；滑块进入拖拽并立即跳到按下位置；按钮、复选框、开关与任何挂了 `OnClick` 的节点进入按下状态。禁用控件不参与悬停/焦点，且其按下会被吞掉（见禁用态）。 |
| 释放 | 结束滑块拖拽或文本拖选；只有释放点仍位于按下的节点内时才触发 `OnClick` 或切换布尔信号。 |
| 拖拽 | 滑块继续跟随指针 X 位置并写入信号；文本控件从按下位置拖到释放位置扩展选区，可跨行或拖出控件裁剪区域。 |
| 离开窗口 | AppKit `mouseExited:` 触发 `HandleMouseLeave()`，清除悬停状态。 |
| 滚轮 / 触控板滚动 | 原生 `scrollWheel:` 读取 `scrollingDeltaX` 与 `scrollingDeltaY`，经 `Engine.HandleScrollDeltaPhase`（`momentumPhase` 传入惯性相位；非 macOS/旧后端回退 `HandleScrollDelta`）按方向交给指针下可移动的垂直/横向 Scroll 或固定尺寸 TextArea；内层该轴无溢出或已到对应方向边界时向外层传递，惯性中程序化 `ScrollTo` 受尾部增量保护。 |

鼠标坐标以点为单位，原点在内容区左上角。引擎在 AppKit 未翻转视图中把左下角坐标转换为左上角坐标；窗口缩放由 `windowDidResize:` 触发重绘，`Scene` 收到新尺寸后重新布局。

## 自定义控件事件、焦点与捕获

自定义控件可通过 `.Focusable()`、`.OnKey`、`.OnPointerDown` / `OnPointerMove` / `OnPointerUp`（含指针捕获与跨祖先冒泡）、`.OnHover` 与 `StyleWhen` 组合实现；释放捕获覆盖离开窗口、窗口失焦、Escape、禁用与分支摘除。完整规则与星级评分示例见 [自定义组件](/docs/custom-components/)。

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
| `Backspace` | 删除光标前一个 **grapheme 簇**（UAX #29 扩展字素簇：emoji ZWJ 家庭序列、旗帜对、组合音标整体删除，不留半个代理对或孤立组合符）。 |
| `Delete` | 删除光标后一个 grapheme 簇。 |
| `Left` / `Right` | 光标左移/右移一个 grapheme 簇（不会停在组合音标或 ZWJ 序列内部）。 |
| `Home` / `End` | 光标移到文本开头/末尾。 |
| `Shift + Left/Right/Home/End` | 扩展选区；光标移动并保留锚点，选区以 `Accent` 25% 高亮。 |
| `Shift + 点击文本` | 从当前选区锚点扩展到点击位置（跨行同理）；按住 Shift 点击后继续拖动也保持该锚点按字符扩展。 |
| `Cmd/Ctrl + A` | 全选当前输入框内容。 |
| `Cmd/Ctrl + C / X / V` | 复制、剪切、粘贴；通过 `Engine.SetClipboard` 注入，macOS 后端使用 NSPasteboard。单行输入框粘贴时换行转为空格。 |
| `Option + Left/Right` | 按词左移/右移光标。 |
| `Option + Backspace/Delete` | 按词删除光标前 / 后的文本。 |
| `Cmd + Left/Right` | 移到当前行首 / 行尾。 |
| `Cmd + Backspace/Delete` | 删除到当前行首 / 行尾。 |
| `Cmd/Ctrl + Z` | 撤销文本编辑（含粘贴、剪切与 IME 提交）。 |
| `Shift + Cmd + Z`、`Cmd/Ctrl + Y` | 重做文本编辑。 |
| `Enter` | 调用 `.OnSubmit`（如果有），不插入换行。 |
| `Tab` / `Shift+Tab` | 焦点在可聚焦控件（Button、TextInput、TextArea、Checkbox、Switch、Select、Tabs、Slider、ColorPicker、List、含可点击链接的 RichText 链接组）以及显式 `.Focusable()` 的自定义容器之间前后移动（List 整体一个停靠点，不逐行 Tab）；循环（ColorPicker 内部 Tab 先在子区域间切换，到末个子区域后离开控件）。 |
| `Left` / `Right` / `Up` / `Down` / `Home` / `End`（RichText 链接组聚焦时） | 在当前 RichText 内的链接片段间移动焦点（方向键首尾不循环），当前链接绘制焦点框；再按 `Tab` 离开链接组到下一控件。若该 RichText 开启 `.Selectable()` 且已有非空文本选区（或按住 Shift，`Left`/`Right`/`Home`/`End`），则优先调整文本选区（`Up`/`Down` 未绑定文本选区时仍切换链接）。 |
| `Enter` / 空格（RichText 链接组聚焦时） | 激活当前链接片段（执行 `OnClick`，否则经 URL 处理器打开 `Span.URL`）。 |
| `Escape` | 输入框失焦。 |
| 点击空白区域 | 清除焦点。 |
| 单击 / 双击 / 三击文本 | 单击在最近的 grapheme 边界放置光标并按住按簇扩展拖选；双击选词（词边界吸附到完整 grapheme 簇，落在非词单元如旗帜/符号上时选中完整簇），三击选整行；双击/三击后继续拖动会按词或按行扩展选区。 |

通过键盘聚焦时位于文本末尾；点击会在最近的 grapheme 簇边界放置光标（点命中测量前缀到簇边界，绝不落在组合序列中间）。内部光标与选区位置以 **rune 索引**保存且恒为 grapheme 簇边界；grapheme 分段遵循 Unicode 16.0.0 UAX #29（GB3–GB13，含 GB9c 印度语辅音连写、GB11 emoji ZWJ、GB12/13 区域指示符配对，纯 Go 区间表零外部依赖）。macOS 原生窗口使用 `NSEvent.clickCount` 区分单击、双击与三击；单击文本按字符单元选择，双击优先选择单词（字母、数字、下划线连续段），三击选择当前行及换行符。输入框是单行控件：超宽文本裁剪在内容区内，聚焦时随光标、鼠标定位与 IME 预编辑自动水平滚动，失焦后回到文本开头。`.Placeholder(text)` 在空值时绘制 `Muted` 提示文字；`.Password()` 将正文与预编辑统一显示为圆点、按圆点宽度定位光标，并禁止复制与剪切到剪贴板（粘贴保留）。

## 多行输入

`TextArea(value)` 同样绑定 `*Signal[string]`，支持显式换行与多行编辑：

- `Enter` 插入 `\n`；`Cmd/Ctrl+Enter` 触发 `OnSubmit`。
- 单击在对应的行与最近字符边界放置光标，双击选词、三击选整行（含换行符），按住或双击/三击后继续拖动可按字符、词或行跨行扩展选区；选区范围限制在文本内，拖出裁剪区域会夹紧到首尾行。
- `Tab` / `Shift+Tab` 在可聚焦控件（Button、TextInput、TextArea、Checkbox、Switch、Select、Tabs、Slider、ColorPicker、List、含链接的 RichText 链接组）以及显式 `.Focusable()` 容器之间切换焦点；`Escape` 失焦（跨组件完整焦点链与 RadioGroup/Combobox 浮层交互见下文「当前边界」）。
- `Up` / `Down` 沿**视觉行**移动并尽量保持行内目标横向位置（软换行下相邻视觉行也按视觉行步进）；`Home` / `End` 移到当前逻辑段落行首/行尾（`Cmd+Up`/`Cmd+Down` 移到文档首/尾）；`Backspace` / `Delete` 按 grapheme 簇删除并可跨越换行。
- `Shift` 加方向/行首尾/词移动键扩展选区；选区跨行绘制高亮；`Cmd/Ctrl+A/C/X/V` 全选/复制/剪切/粘贴，粘贴保留换行；`Cmd+Up/Down` 跳文档首尾，`Option` 与 `Backspace/Delete` 组合按词删除。
- 撤销/重做快捷键同样可用；每个输入框独立保存最近 100 次文本快照，只记录文本变更（纯光标移动不写入历史，新建编辑分支会清空重做栈）。外部程序直接调用 `signal.Set` 写入文本会清空历史，避免把程序化覆盖误撤回到旧输入。
- 不设置高度时按视觉行数自然增高（最小内容高度 60 pt）；固定高度或 `.FillHeight()` 时内容区域裁剪，绘制只生成视口内视觉行的文本行与选区矩形。
- **软换行默认开启（v0.5.0 起）**：超宽文本按内容宽自动折行（折点按 grapheme 簇与空格优先级），`.WrapLines(true)` 显式开启、`.WrapLines(false)` 或 `.NoWrap()` 切回不折行。`.NoWrap()` 下超宽行按内容区裁剪但可通过横向滚轮或光标移动查看；不绘制 `TextArea` 内部可见滚动条。内层滚到边界或该方向无溢出时，后续滚轮增量向外层同类滚动容器冒泡；光标移动/键入/点击/预编辑会按视觉行重新显示光标。迁移注意：v0.4 及以前无软换行的长行行为需加 `.NoWrap()` 恢复。

### 数据容器选区复制与全选

当键盘焦点位于虚拟化数据容器（`List`、`Table`/`TableMulti`、`Tree`/`TreeMulti`）的内层 List 或行内非文本区域时，框架提供统一的选区复制与多选全选能力：

- **复制按键与入口**：`Cmd/Ctrl+C`、`Engine.PerformMenuAction(ui.MenuActionCopy)`，以及主菜单 Edit 菜单、原生 `copy:` selector 或 `ContextMenu`/`App.SetMenu` 中带 `Action: ui.MenuActionCopy` 的菜单项（经 `CanPerformMenuAction` 自动更新可用态）。选区按**当前视觉顺序**的索引升序取行文本，行间用 `\n` 连接、末尾不加换行。
- **默认行文本与 `.CopyText`**（`CopyText` 已纳入 `main` 的 G8 稳定基线，`v1.4.0` tag 尚无该方法）：
  - `Table` / `TableMulti`：默认将各列 `Value(row)` 用 `\t` 连接成 TSV（`Value == nil` 的列输出空字段以保持列对齐，可直接粘贴到电子表格）；`.CopyText(func(T) string)` 覆盖单行格式。
  - `Tree` / `TreeMulti`：默认使用 `label(item)` 文本（不含缩进空格）；`.CopyText(func(T) string)` 接收业务类型 `T`（外层 Tree 节点上的调用会自动包装内层可见行结构）。
  - `List`：元素底层类型为 `string` 时默认直接复制字符串本身；非字符串 `List` 未调用 `.CopyText` 时**不提供行复制**（不会把结构体 `fmt.Sprint` 写入剪贴板）。
  - 给 `.CopyText` 传 `nil` 恢复上述默认；传非 `func(T) string` 的错误类型会被忽略且不 panic。
- **让位规则（不抢文本复制）**：焦点是 `TextInput`/`TextArea` 时由文本控件处理自身 `Cmd/Ctrl+C` 与 `MenuActionCopy`（含密码框禁用策略）；焦点是有非空文本选区的 `.Selectable()` `Text`/`Wrap`/`RichText` 时由该文本选区优先复制（`MenuActionCopy` 同样遵循）。
- **禁用与可用条件**：容器自身或焦点祖先链上有 `effectiveDisabled()`、内部选区为空或未挂载 `Clipboard` 时，不执行复制且 `CanPerformMenuAction(MenuActionCopy)` 返回 `false`。多选容器在焦点下可用 `Cmd/Ctrl+A`、`MenuActionSelectAll` 全选当前可见项；单选容器（`List` 默认、`Table`、`Tree`）的 `MenuActionSelectAll` 保持不可用（返回 `false`）。
- **右键不改变选区**：右键点击（或 Ctrl+click）不会自动选中或聚焦落点行，`HandleMouseDown` 的非左键按下仍被忽略。因此 `ContextMenu` 里带 `MenuActionCopy` 的项作用于**当前已有选区**；若希望右键即改选区，请用自定义 `OnClick` 菜单项自行读写选中信号。

## List 虚拟列表的选择与焦点

[List](/components/list/) 容器本身参与 Tab 焦点链（整体一个停靠点）。单选/多选（`.MultiSelect(true)`）下方向键 `Up`/`Down` 与 `Home`/`End`/`PageUp`/`PageDown`（Page 按视口行数减 1 翻页）移动选中/活动索引并自动把该行 `EnsureVisible`；多选下 `Shift+Up`/`Down`/`PageUp`/`PageDown` 扩选区间，鼠标 `Shift+Click` 选范围、`Cmd/Ctrl+Click` 切换单行。键盘焦点保持在 List 容器上（roving focus）：若焦点原本在行内某个子控件上而该行滚出 overscan 被销毁，引擎会把窗口焦点移到 List 容器并保留选中项，滚动回窗口后按当前选中项继续键盘导航。

前缀跳转（type-ahead，`Experimental:`）：`List`、`Table`/`TableMulti`、`Tree`/`TreeMulti` 默认**关闭**字符前缀跳转（不干扰字母快捷键与自定义 `OnKey`）；链上 `.Typeahead(true)`（或 `.Typeahead()`）后，内层列表聚焦时输入不含 `Cmd`/`Ctrl`/`Alt` 的可打印字符会按 700ms 缓冲做大小写不敏感前缀匹配（规则与 `Select` 的 typeahead 相同：连续相同字符循环单字符前缀匹配项，不同字符续拼多字符前缀，超时开新缓冲，无匹配保持选中并清空缓冲）。跳转与方向键共用选中与滚动露出链路（同步 `Selection`/`selected` 信号、多选收拢为单选命中行并 `EnsureVisible`）；匹配文本取 `CopyText` 覆盖或组件默认行文本（字符串 List 元素本身、Table 各列文本、Tree 的 `label`）。方向/翻页等命名键、焦点切换会清空缓冲，快捷键与 `Cmd/Ctrl+C` 复制不受影响。RepoLens 左侧分支树已默认开启 `.Typeahead(true)`。

## BiDi / RTL 支持矩阵

v0.5 文本折行、光标移动与 grapheme 坐标的主向为 **LTR（从左到右）**。以下矩阵明确本版支持边界（不把半实现的 UAX #9 混排光标宣称为已支持）：

| 场景 / 能力 | v0.5 状态 | 说明 |
| --- | --- | --- |
| LTR 文本（拉丁、CJK、日文、韩文等）排版、折行与光标编辑 | 支持 | 按 LTR 逻辑序贪心折行，grapheme 簇级光标/删除/选区与 IME UTF-16 边界转换完整。 |
| 单行内嵌单向 RTL 单词的字形塑形与视觉字形顺序 | 由 CoreText 处理 | 原生后端绘制 `OpText` 走 CoreText `CTLine` 字体塑形与单向 run 字形映射，常见内嵌短 RTL 单词显示由 CoreText 处理；引擎命中与折行仍以 LTR 逻辑坐标近似。 |
| 纯 RTL 段落或 LTR/RTL 多方向混排的 UAX #9 行级重排 | 未支持 | `wrapText`/`TextArea` 折行按 LTR 逻辑序贪心切分，不实现完整 UAX #9 paragraph direction 与多 run 双向重排。 |
| 多方向混排的双向视觉光标映射（视觉↔逻辑位置双向映射） | 未支持 | 点击坐标与左右方向键按 LTR 逻辑 rune/视觉行模型近似，不保证 RTL 混排行上的视觉列一致。 |
| RTL 系统级完整输入法/阿拉伯语连字承诺 | 未支持（不在本版范围） | CoreText 渲染层可塑形基础阿拉伯字形，但本版未做 UAX #9 + glyph position 级 caret 映射，也未做阿拉伯语 IME 专项实机验收。 |

## 坐标单位与转换函数

公开 API 中字符位置的参数/返回值单位固定如下，禁止同一 `index` 混用：

| 坐标类型 | 含义与所在 API | 转换入口 |
| --- | --- | --- |
| rune 索引（`runeIndex`） | Go rune（Unicode 码点）序号 `0..len([]rune(text))`；`FocusedTextState()` 的 `caret`/`anchor` 与内部编辑光标使用它，保持在 grapheme 簇边界。 | 传给 `UTF16IndexFromRuneIndex(text, runeIndex)` 转 UTF-16 码元偏移。 |
| UTF-16 码元索引（`utf16Index` / `TextRange`） | `NSTextInputClient` 范围单位（一个 BMP 字符 1 个码元，一个星平面 emoji 代理对 2 个码元）；用于 `TextRange`、`FocusedIMERanges()`、`CharacterIndexForPoint()`。 | `RuneIndexFromUTF16Index(text, utf16Index)` 转 rune 索引（落在代理对中间向下夹到该 rune 起点）；在 rune 边界位置 `UTF16IndexFromRuneIndex` 与 `RuneIndexFromUTF16Index` 严格互逆。 |
| grapheme 簇序号（`graphemeIndex`） | UAX #29 扩展字素簇序号 `0..GraphemeCount(text)`；一个簇可含多个 rune（如 `e\u0301` 为 2 个 rune、1 个簇；家庭 emoji ZWJ 为 7 个 rune、1 个簇）。 | `RuneIndexAtGraphemeIndex(text, g)` 返回第 `g` 簇起始 rune 索引（`g == GraphemeCount` 返回总 rune 数）；`GraphemeIndexAtRuneIndex(text, runeIndex)` 返回包含该 rune 位置的簇序号；在每个簇边界严格互逆。 |

### 仿射变换（Transform）下的输入与坐标

节点链式 `.Transform(t)` 同时作用于绘制与交互坐标，不需要业务手动换算命中点：

- 命中测试（`OnClick`/焦点/指针事件冒泡）、滚轮滚动链路由、滚动条拖拽、滑块点击拖动、Tabs/Select/ColorPicker/RichText 链接命中与文本光标定位（内部先经节点矩阵的逆变换把视图点映射回局部布局坐标）都在变换后位置生效；`PointerEvent.X/Y` 保持根视图坐标，`LocalX/LocalY` 为接收节点局部坐标。
- `FocusedCaretRect()` 与 `AccessibilitySnapshot` 的 `Bounds` 把局部矩形经正向矩阵变换为视图坐标后再交给后端转换为 IME 屏幕候选窗位置或 AppKit 屏幕无障碍 frame；IME `CharacterIndexForPoint(x, y)` 先用逆矩阵换算成局部点再查 UTF-16 索引。四链路共用同一矩阵，缩放 0.5×/2×、平移或旋转后点击变换后的可见位置才触发。奇异/非有限矩阵被忽略为恒等变换。

## 输入法组合（IME）

`KiteView` 遵循 `NSTextInputClient`：文本输入聚焦时，可打印按键交给 AppKit 的输入法处理，输入法通过 `setMarkedText:selectedRange:replacementRange:` 更新预编辑文本，通过 `insertText:replacementRange:` 提交最终文本；导航/删除等命令由 `doCommandBySelector:` 映射回 `ui.KeyEvent`。`attributedSubstringForProposedRange:` 现在通过 `Engine.FocusedIMEText()` 返回**含预编辑文本的组合字符串**（与 `selectedRange` 在预编辑期间使用的下标空间一致，密码框返回圆点掩码而非明文预编辑），`characterIndexForPoint:` 将窗口坐标转换到视图坐标后通过 `Engine.CharacterIndexForPoint` 返回对应字符的 UTF-16 下标（点在文本控件外或无文本焦点时返回 `NSNotFound`）。

```text
setMarkedText:  {选区} 临时显示预编辑，不写 Signal；预编辑以 Accent 高亮/下划线标记
insertText:     CommitText 替换选区并写入 Signal，清除预编辑
firstRectFor…:  FocusedCaretRect → convertRectToScreen 定位候选窗
```

引擎侧对应 API：`SetMarkedText(text)`、`UnmarkText()`、`CommitText(text)`、`FocusedTextState()`、`FocusedCaretRect()`；原生后端处理精确范围与预编辑子选区时使用 `SetMarkedTextRange(text, selected, replacement)`、`CommitTextRange(text, replacement)` 与 `FocusedIMERanges()`（坐标为含预编辑组合文本的 UTF-16 码元，`TextRangeNotFound` 表示无对应范围）。无窗口测试可直接调用这些方法验证预编辑、提交与选区替换。

**当前边界**：基础 IME 预编辑、候选窗定位与提交已在 macOS 上用 Sogou（第三方中文输入法）做过单点实机验证（不等于下方稳定性矩阵中的「第三方 + 日/韩 + Emoji 面板完整人工矩阵」，该完整矩阵仍记 `未执行`）；`replacementRange` 精确替换（局部 `setMarkedText` 编辑与 `insertText:replacementRange:`）和预编辑文本内部的 `selectedRange` 子选区已接入引擎并有无窗口测试覆盖；其他输入法与自动填充尚未完整验证。原生 `keyDown:` 的普通可打印键会先经 `interpretKeyEvents:`，命名导航键仍直接交给引擎以保留 Shift 选区与修饰键语义；带 Cmd 的可打印字符作为快捷键输入（`Cmd+Q` 退出应用，`Cmd+A/C/X/V/Z` 编辑文本）。

## 滑块

```go
volume := ui.NewSignal(40.0)

ui.Slider(volume, 0, 100).Key("volume").FillWidth()
```

- 点击轨道任意位置立即把 X 坐标转换为数值并写入信号，并将焦点切到滑块。
- 按住后拖动持续写入；释放后结束拖拽，命中区域为滑块整个 22 pt 高的外框。
- 数值在写入前 clamp 到 `[min, max]`；外部 `volume.Set(200)` 后显示被 clamp 到 100。
- `Tab` / `Shift+Tab` 可聚焦滑块，聚焦时在滑块外绘制 2 pt `Focus` 焦点环。
- `Left` / `Down` 减少 1% 量程，`Right` / `Up` 增加 1% 量程，`PageDown` / `PageUp` 减少/增加 10% 量程，`Home` / `End` 跳到最小/最大值；按住方向键可连续调整。
- 轨道左右各留 8 pt 给 16 pt 直径的滑块；默认水平，链式 `.Vertical()` 切垂直（上 max 下 min），支持 `.Step` 步进配置，没有刻度（Marks）。

## 复选框

`Checkbox(value, label)` 的可交互区域是整行（方框 + 标签）。点击切换 `*Signal[bool]` 并立即重绘，同时获得焦点；`Tab` / `Shift+Tab` 可聚焦复选框，聚焦时在方框外绘制 2 pt `Focus` 焦点环，按空格切换（按住产生的重复按键不会重复切换）。驱动的 `Show` 分支会在同一次事件处理中重建。

## 开关与进度条

`Switch(value, label?)` 同样绑定 `*Signal[bool]`：点击轨道或标签区域（指针在控件内释放）切换信号并获得焦点，`Tab` 可聚焦，聚焦时在轨道外绘制 2 pt `Focus` 焦点环，按空格切换且忽略重复按键；`.Disabled()` 跳过焦点并忽略点击与空格。

`Progress(value, min, max)` 是只读进度条：不参与 Tab 焦点链，指针按下与拖动不会改变数值，数值只由绑定的 `NumberValue` 更新并在 `[min, max]` 内夹取。

## 标签选择条

`Tabs(options, selected)` 作为一个整体获得焦点：点击任一标签在按下时直接写入 `selected` 并聚焦标签条；聚焦后 `Left` / `Right` 选择上一个/下一个标签（首尾不循环），`Home` / `End` 跳到首尾；按 `Tab` 离开到下一个可聚焦控件，不需要逐个标签按 Tab。外部信号写入不在 `options` 中的字符串时界面回退高亮第一项，但不会改写信号，直到用户做出选择。

## 颜色选择器

`ColorPicker(value)` 作为一个整体进入 Tab 焦点链，进入后默认聚焦饱和度/明度色板子区域；在控件内部按 `Tab` / `Shift+Tab` 在色板（SV）、色相条（Hue）、可选透明度条（Alpha）与预设色板之间切换，从最后一个子区域继续按 `Tab` 离开到下一个可聚焦控件，`Escape` 直接失焦。方向键、`Home`/`End` 在子区域内调节颜色分量，步长与边界规则见 [ColorPicker 组件页](/components/color-picker/)。

## 静态文本只读选择

默认 `Text` 与 `Wrap` 的点击会穿透给外层可点击容器。链式加上 `.Selectable()` 后开启只读选择（同样适用于 `RichText`，跨 Span 规则与链接共存细节见 [RichText 组件页](/components/rich-text/)）：单击放锚点、按住拖动选字、双击选词、三击全选该控件文本；按住 `Shift` 点击从锚点扩展到新位置。点击选中的文本获得焦点（无链接时同 Text/Wrap 不进入 Tab 焦点链；含链接的 RichText 仍按链接组参与 Tab），随后可用 `Left`/`Right`/`Home`/`End`（Shift 扩展）移动或调整选区、`Cmd/Ctrl+A` 全选、`Cmd/Ctrl+C` 复制到剪贴板、`Escape` 清除选区并失焦。源文本与绑定信号不会被修改，Cut 和普通字符输入被忽略；禁用或 `Selectable(false)` 时不响应选择（`Selectable(false)` 同时清除已有选区与焦点）。

## 文件拖放到节点（OnDropFiles）

在任意节点上调用 `.OnDropFiles(func(paths []string){ ... })` 即可把它声明为**从 Finder 或其他应用拖入文件的放置目标**（macOS 原生通过 `NSDraggingDestination` 实现，`KiteView` 注册了 `NSFilenamesPboardType` 与 `public.file-url`）：

```go
uploadFiles := func(paths []string) {}

ui.Column().Width(360).Height(120).Border(1, ui.ThemeBorder).Pad(12).
	OnDropFiles(func(paths []string) {
		// paths 为绝对路径切片拷贝，可安全修改或留存
		uploadFiles(paths)
	}).Children(func() {
		ui.Text("拖拽文件到此上传")
	})
```

规则与状态：

- **内层优先、外层兜底**：嵌套放置目标取鼠标位置下最内层启用的目标；未挂 `OnDropFiles` 的普通子控件（如普通 `Text` 标签）不会阻挡，落在外层放置目标区域内时归外层目标接收。禁用节点（或禁用祖先内的节点）不接受文件拖放；被 `Scroll` 视口裁剪到区域外的目标也不响应。
- **悬停高亮**：文件拖入悬停在有效目标上时，框架在该目标矩形内缘绘制 `2.5 pt` 的 `Accent` 描边环；移出目标、拖离窗口（`draggingExited:`）或完成放置后高亮自动清除。
- **路径提取**：原生层优先用 `NSPasteboard.readObjectsForClasses:options:` 读取文件 `NSURL` 并取 `path`（兼容真实多文件拖放与 UTF-8 百分号编码路径），无结果时回退读取 `NSFilenamesPboardType` 路径字符串列表。
- **隔离与语义**：传给回调的 `paths` 是拷贝；一次回调只触发一个目标（不向祖先重复冒泡），处理器内重入调用 `HandleDropFiles` 会被忽略以防死循环。非文件文本拖入目前不处理；点击 `OnDropFiles(nil)` 可移除目标身份并清除高亮。
- **无窗口测试**：`Engine.HandleFilesDragMove(x, y)`（返回是否有目标并刷新高亮）、`Engine.HandleFilesDragExit()`、`Engine.HandleDropFiles(x, y, paths)`（直接派发模拟放置）可在 `Tester` 中直接调用，无需原生拖拽会话。原生窗口坐标在 `draggingLocation`（窗口坐标）经 `convertPoint:fromView:` 转到视图坐标后交给引擎。

## 自定义窗口头部拖动（WindowDrag）

使用 `TitleBarHidden` 隐藏标题栏后，在自绘头部容器上链式调用 `.WindowDrag()` 即可让该区域支持原生窗口拖动（底层走 AppKit `performWindowDragWithEvent:`，系统负责窗口位置跟踪与拖动手感）。规则：

- 头部内的 `Text` 等非交互标签也作为拖拽区的一部分（按住文字可拖窗）。
- 头部内的按钮、输入框、Switch、Slider、Tabs、Select 或带 `OnClick` 的交互节点**优先于拖拽**——点击它们执行各自原有动作，不会触发窗口移动。
- 被 `Scroll` 视口裁剪掉的区域、已禁用节点或设置了 `.WindowDrag(false)` 的节点不触发窗口拖动。
- 命中拖拽区按下时直接交给系统拖窗循环，不经过引擎的普通按下/焦点状态，因此松手后不会在头部残留按下样式。

## 指针光标（macOS 原生）

原生 `KiteView` 在 `mouseMoved:`、`mouseDragged:` 与 `mouseExited:` 中根据 `Engine.CursorKindAt(x, y)` 自动切换 AppKit `NSCursor`：

- **I 型光标（`CursorIBeam`）**：悬停在启用的 `TextInput`、`TextArea` 或开启 `.Selectable()` 的 `Text`/`Wrap`/`RichText`（非链接区域）上；正在拖动选择文本时即使指针移出输入框仍保持 I 型光标。
- **手型光标（`CursorPointingHand`）**：悬停在 `RichText` 中可点击的链接 Span 文字上（非链接片段未开启 `.Selectable()` 或链接禁用时不变成手型，前者开启 `.Selectable()` 后为 I 型光标）。普通按钮按 macOS 习惯保持箭头，不改成手型。
- **箭头（`CursorArrow`）**：其余区域（含禁用输入框、空白、按钮、复选框、滑块等）。指针移出视图时恢复箭头光标。

自定义后端或不支持光标切换的平台可忽略该信息；`Engine.CursorKindAt` 是纯几何查询，无窗口测试中可直接断言。

## 下拉选择

`Select(options, selected)` 作为单个焦点项参与 Tab 链。鼠标在控件内按下并释放会弹出原生 AppKit 菜单（当前项带勾选）；取消或移出后释放不修改信号。聚焦时按 `Up`/`Down` 直接切换前后选项（首尾夹紧不循环），`Home`/`End` 跳首尾而不打开菜单；按非重复的 `Space` 或 `Enter` 打开原生菜单。聚焦时直接输入可打印字符还支持**前缀跳转（type-to-select）**：大小写不敏感，700 ms 内不同字符拼成多字符前缀，重复同一字符循环匹配同首字母选项；空格、方向键、焦点切换或超时清空前缀，Ctrl/Cmd/Alt 组合键忽略。无窗口测试通过 `Engine.SetSelectPopupHandler` 注入同步模拟弹出器来测试“弹出选择/取消”分支，或直接测试键盘选择与 `Tester.Type` 前缀跳转。

## 按钮与可点击节点

`Button` / `PrimaryButton` 的点击语义是指针在按钮内按下并释放。任意节点挂了 `OnClick` 后同样如此：指针在节点内按下并释放触发一次，按下后把指针移出节点再释放不会触发。`TextInput` 与 `Slider` 也接受 `OnClick`，同时保留各自的聚焦与拖拽行为。

按钮通过指针点击或 `Tab` / `Shift+Tab` 获得焦点；聚焦后按 `Enter` 或空格触发 `OnClick`，按住产生的重复按键不会重复触发。普通按钮聚焦绘制 2 pt `Focus` 焦点环，主按钮绘制 2 pt `OnAccent` 焦点环。点击按钮与文本输入框都会把焦点切到该控件，点击其他不可聚焦区域清除焦点。

悬停与按下状态由引擎维护并在场景中自动切换颜色：

- 普通按钮与其它可点击节点：原背景（普通按钮为 `SurfaceAlt`）→ `Hover`（悬停）→ `Pressed`（按下）。
- 主按钮：`Accent` → `AccentHover`（悬停）→ `AccentPressed`（按下）。
- 释放后指针仍在节点内时回到悬停色；离开后恢复原背景。

**当前边界**：Tab 焦点链包含 `Button`、`TextInput`（含 `Combobox`）、`TextArea`、`Checkbox`、`Switch`、`Select`、`Tabs`、`Slider`、`ColorPicker`、`List`（含 `Table`/`Tree` 的内嵌 List）、`RadioGroup`（整组 roving 一个停靠点）、`Splitter` 分隔条以及含链接的 `RichText` 链接组（`Progress` 与默认静态文本不参与焦点链）。`RadioGroup`/`Combobox`/`Tree`/`Table`/`Splitter`/`Tooltip` 的方向键、Escape、关闭恢复等细节以各自组件页为唯一事实源（见 [RadioGroup](/components/radio-group/)、[Combobox](/components/combobox/)、[Tree](/components/tree/)、[Table](/components/table/)、[Splitter](/components/splitter/)、[Tooltip](/components/tooltip/)）；按钮暂不支持加载中或图标 API。`Tooltip` 的悬停延迟由窗口级气泡呈现，不属于 Tab 焦点链。

**窗口弹层的焦点与关闭分层**：`(*Node).Dialog` 打开模态弹层时，Tab / Shift+Tab 只在最上层模态弹层内部可聚焦控件间循环（不会跳到背景页面），关闭后恢复打开前聚焦的控件；`Escape` 先释放自定义指针捕获；若未被聚焦控件的 `OnKey` 消费，则按 LIFO 关闭最上层弹层（如 Dialog 内打开的 `Combobox` 下拉或 `Popover` 先关闭，再按一次才关宿主 Dialog）；点击上层弹层内部只关闭比它更上层的非模态浮层，不会把下层 Dialog 一并关掉；窗口切到后台（焦点丢失）只收起标记 `dismissOnBlur` 的临时浮层（下拉、Tooltip、默认 Popover），保留正在输入的模态 Dialog。各组件开关回调、外部点击开关与遮罩细节以 [Dialog](/components/dialog/)、[Popover](/components/popover/) 与 [Toast](/components/toast/) 组件页为唯一事实源；无窗口测试可直接用 `ClickKey`/`ClickText` 点击弹层内控件（`Tester` 查找已包含窗口弹层）。

## 禁用态

节点通过 `.Disabled()`（无参数等价于 `Disabled(true)`，传入 `false` 恢复）静态禁用，或通过 `.Style(ui.Disabled(v))` 响应式禁用（`v` 可为 bool、信号、memo 或函数）。禁用状态级联到所有后代：

- 禁用节点与后代不参与悬停、按下、拖拽、文本焦点与 Tab 遍历；变为禁用时引擎立即清除其焦点、悬停、按下、滑块拖拽、文本拖选与下拉按压状态。指针左键按下若落在禁用控件区域，会被该控件吞掉：不清除已有焦点、不选中文字、不改变值，也不会穿透触发外层带 `OnClick` 容器的回调。
- `Tester.FindText` / `ClickText` 跳过禁用节点；`ClickKey` 仍可定位节点坐标但点击会被吞掉（不改变文本/数值、不触发回调，也保留当前其他控件焦点）。
- 禁用控件忽略指针与键盘输入：按钮不触发 `OnClick`，输入框不接受字符与提交，复选框不切换，滑块不改变数值。
- 视觉上禁用控件使用 `Muted` 文字；按钮（含主按钮）背景统一为 `SurfaceAlt` 且不显示悬停/按下/焦点环；复选框方框与滑块使用 `Track` / `Border` 灰化。
- 禁用态与样式属性共享覆盖顺序：后应用的方法或响应式属性决定最终状态。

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
