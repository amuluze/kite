---
title: 样式与主题
description: 类型化样式属性、链式修饰器、Flex 布局与主题颜色/Metrics token。
---

Kite 的样式不经过 CSS 解析或反射：每个样式都是 Go 值或属性函数，直接修改节点的已解析样式状态。组件默认颜色与默认尺寸/字号/圆角来自 `ui.Theme` 的颜色 token 和 `Theme.Metrics`；明暗主题按成对颜色设计。

## 颜色

`ui.Color` 使用 `[0, 1]` 范围的 sRGB 分量 `R、G、B、A`：

```go
ui.RGB(0, 122, 255)                         // 不透明 sRGB
ui.RGBA(0, 122, 255, 128)                   // 带透明度
ui.Hex("#007aff")                           // #RRGGBB 或 #RRGGBBAA
ui.ThemeAccent                              // 语义主题令牌，按当前引擎主题解析
ui.DefaultTheme.Accent.WithAlpha(0.5)       // 具体颜色可带透明度
```

包级颜色变量有 `ui.ColorClear`、`ui.ColorWhite`、`ui.ColorBlack`。语义令牌（`ui.ThemeBackground`、`ui.ThemeSurface`、`ui.ThemeMuted`、`ui.ThemeAccent`、`ui.ThemeError`、`ui.ThemeSuccess`、`ui.ThemeWarning` 等，共 19 个）可在 `Background` / `Foreground` / `BorderColor` / `Border` 中使用，并在运行时主题切换时自动重解析。`ThemeSuccess` 与 `ThemeWarning` 不新增 `Theme` 冻结字段，而是按当前主题背景明暗解析出可读的浅/深语义色（例如 Diff 的新增行）。具体 `ui.Color` 是固定值，可与信号或函数绑定用于状态驱动的颜色覆盖：

```go
ok := ui.NewSignal(true)

ui.Text("Status").Foreground(func() ui.Color {
	if ok.Get() {
		return ui.RGB(0, 122, 255)
	}
	return ui.RGB(215, 0, 21)
})
```

## 主题颜色 token

`ui.Theme` 定义以下语义颜色；`ui.DefaultTheme` 与 `ui.DarkTheme` 提供明暗两套值，`ui.Theme*` 常量是可在样式中使用的语义令牌：

| 字段 / 令牌 | Light | Dark | 用途 |
| --- | --- | --- | --- |
| `Background` / `ThemeBackground` | `#ffffff` | `#1e1e1e` | 窗口与根背景 |
| `Surface` / `ThemeSurface` | `#f5f5f7` | `#2a2a2c` | 次级表面 |
| `SurfaceAlt` / `ThemeSurfaceAlt` | `#e8e8ed` | `#3a3a3c` | 普通按钮背景 |
| `Text` / `ThemeText` | `#1d1d1f` | `#f5f5f7` | 默认前景色 |
| `Muted` / `ThemeMuted` | `#6e6e73` | `#98989d` | 弱化文字 |
| `OnAccent` / `ThemeOnAccent` | `#ffffff` | `#ffffff` | 主色上的文字 |
| `Accent` / `ThemeAccent` | `#007aff` | `#0a84ff` | 主操作、选中、滑块 |
| `AccentHover` / `ThemeAccentHover` | `#147efb` | `#409cff` | 主按钮悬停 |
| `AccentPressed` / `ThemeAccentPressed` | `#0062cc` | `#006edb` | 主按钮按下 |
| `Border` / `ThemeBorder` | `#d2d2d7` | `#48484a` | 边框、分隔线、轨道 |
| `Hover` / `ThemeHover` | `#e5e5ea` | `#3a3a3c` | 普通按钮与其它可点击节点悬停 |
| `Pressed` / `ThemePressed` | `#d1d1d6` | `#48484a` | 普通按钮与其它可点击节点按下 |
| `Field` / `ThemeField` | `#ffffff` | `#2c2c2e` | 输入框与未选框体 |
| `Track` / `ThemeTrack` | `#d2d2d7` | `#48484a` | 滑块轨道背景 |
| `Focus` / `ThemeFocus` | `#007aff` | `#0a84ff` | 输入框与普通按钮聚焦 |
| `CheckMark` / `ThemeCheckMark` | `#ffffff` | `#ffffff` | 复选框勾线 |
| `Error` / `ThemeError` | `#d70015` | `#ff453a` | 错误文本与校验提示 |
| `ThemeSuccess`（追加常量，按背景明暗解析） | `#1a7f37` | `#3fb950` | 成功/新增等语义提示 |
| `ThemeWarning`（追加常量，按背景明暗解析） | `#9a6700` | `#d29922` | 警告语义提示 |

## Theme.Metrics（尺寸、字号、圆角、间距 token）

`Theme.Metrics` 为 `ui.ThemeMetrics` 值，明暗默认主题的 `Metrics` 相同（因此纯明暗切换不触发布局变化，只改颜色时保持 paint-only）：

| 字段 | 默认值 | 组件默认消费与语义 | 零值 / 非法值规则 |
| --- | --- | --- | --- |
| `FontSizeBody` | `14` | 未显式 `.FontSize` 的 Text/Wrap/Button/输入框/Checkbox/Switch/Select/Tabs/RichText 默认字号 | `<=0` 回退 14 |
| `FontSizeCaption` | `12` | 次级/说明字号 token；`Tooltip` 气泡、`FormField` 标签/帮助/错误、`Table` 表头默认使用 | `<=0` 回退 12 |
| `FontSizeTitle` | `26` | 页面标题字号 token；`Title` 组件默认使用（显式 `FontSize` 可覆盖） | `<=0` 回退 26 |
| `RadiusSmall` | `4` | Checkbox 方框默认圆角（未显式 `.Radius` 时） | `<0` 归 0，`0` 直角有效 |
| `RadiusControl` | `6` | Button、TextInput、TextArea、Select 默认圆角（未显式 `.Radius` 时） | `<0` 归 0 |
| `RadiusLarge` | `10` | 卡片/大面板圆角 token（普通容器默认仍为 0 圆角）；`Combobox` 下拉浮层面板默认使用 | `<0` 归 0 |
| `SpaceXS` | `4` | 紧凑间距尺度 token；`FormField` 内部间距、`Tooltip` 气泡垂直内边距默认使用 | `<0` 归 0，`0` 有效 |
| `SpaceSM` | `8` | Checkbox 与 Switch 的标签间距（测量与绘制一致） | `<0` 归 0 |
| `SpaceMD` | `14` | Button 默认水平内边距（未显式 `Padding`/`Pad` 时） | `<0` 归 0 |
| `SpaceLG` | `24` | 区块/表单节奏间距 token；`FormField` 默认下外边距使用（`.Margin` 可覆盖） | `<0` 归 0 |
| `ControlHeight` | `28` | Button 默认自然最小外高（取 `max(ControlHeight, 行高+上下内边距)`）以及 `Table` 固定表头高度 | `<=0` 回退 28 |
| `RowHeight` | `30` | Tabs 标签条自然高度，以及 `List`/`Table`/`Tree` 构造时的默认固定行高 | `<=0` 回退 30 |
| `LineHeight` | `0` | Wrap / TextArea 最小行高 pt（自然高度、绘制、滚动、光标、选区与 IME 命中共用） | `0` 表示自动 `ceil(ascent+descent)`，`<0` 归 0 |

未显式设置的组件尺寸会随 `Metrics` 更新；显式调用过的 `.FontSize(...)`、`.Radius(...)` 和 `.Pad(...)`/`ui.Padding...` 按属性所有权保留，不被 `SetTheme` 覆盖（Checkbox 显式 `.Radius` 也会作用于其方框圆角）。

主题可在运行时切换：**仅颜色 token 变化只重绘、不重新布局；`Theme.Metrics` 变化会重新测量并触发布局重排**：

```go
eng := (*ui.Engine)(nil)
customTheme := ui.DefaultTheme

ui.SetTheme(ui.DarkTheme)         // 更新 DefaultTheme 并广播给未 pin 主题的存活引擎
eng.SetTheme(customTheme)         // 切换并固定这一个引擎（含之后的 Show/Each 分支），后续 ui.SetTheme 不覆盖它
```

自定义主题可以直接从 `ui.DefaultTheme` 或 `ui.DarkTheme` 拷贝后改字段，保留完整 Metrics；若从零写 `ui.Theme{...}` 字面量，`Metrics` 中必填正数的字段（`FontSize*`、`ControlHeight`、`RowHeight`）为 0 时会自动回退内置默认值。

`ui.SetTheme` 会遍历尚未调用过 `Engine.SetTheme` 的存活引擎，重算其主题默认颜色、语义令牌与未显式声明的默认 Metrics；显式设置的具体颜色与显式样式保持不变。调用过 `Engine.SetTheme` 的引擎视为显式固定主题（kite 的每个窗口都会按窗口 ThemeMode 显式设定初始主题），后续全局 `SetTheme` 不会覆盖它，也不会改动 `Window.ThemeMode` 或原生 `NSWindow` 外观；`Engine.SetTheme` 本身不修改全局 `DefaultTheme`。macOS 窗口的 `kite.Config{ThemeMode: kite.ThemeSystem}` 会跟随系统外观，`ThemeLight` / `ThemeDark` 可固定主题；默认 `Background` 跟随主题，显式 `Background` 保持不变。`ThemeMode` 同时作用于**原生窗口外观**（标题栏、原生右键/下拉菜单的明暗）：`ThemeDark` 对应 `NSAppearanceNameDarkAqua`，`ThemeLight` 对应 `NSAppearanceNameAqua`，`ThemeSystem` 将 `NSWindow.appearance` 置为 nil 由系统驱动。运行时可在主线程调用 `Window.SetThemeMode(mode)` 同时切换 UI 主题与原生窗口外观，用 `Window.ThemeMode()` 读取当前模式。

## v0.1.0 → v0.2.0 样式与主题迁移要点

- **`Button` 默认圆角**：从硬编码 7 pt 统一为 `Theme.Metrics.RadiusControl`（6 pt），与 `TextInput`/`TextArea`/`Select` 一致；依赖原 7 pt 外观时在按钮上显式 `.Radius(7)`。
- **间距/尺寸 token**：控件默认圆角、字号、标签间距、按钮水平内边距、`ControlHeight` 与 `RowHeight` 改从 `Theme.Metrics` 读取；`SetTheme` 只改颜色时仍只重绘，改 `Metrics` 时自动重排并保留显式 `.FontSize`/`.Radius`/`Padding` 属性。零 `Metrics` 的自定义 `Theme` 字面量会为必填正数项回退默认值，不影响颜色字段。
- **泛型函数值类型**：顶层 `Padding`、`PaddingXY`、`PaddingLTRB`、`Gap` 与 `MinWidth` 等改为泛型函数（`[V NumberValue]` 或 `[V LengthValue]`）。普通调用如 `ui.Padding(12)`、`ui.Gap(sig)` 源码兼容；但若把函数本身赋给具体签名变量（如 `var f func(float64) ui.Attr = ui.Padding`），需显式实例化 `ui.Padding[float64]`。链式 `.Pad`/`.Gap` 签名仍是 `float64`，不受影响。

## 样式属性与链式方法

同一套样式能力有两种写法：

```go
// 链式方法（Viva 风格；间距链式保持 float64）
ui.Column().Fill().Pad(24).Gap(12)
ui.PrimaryButton("Save").Grow(1).Margin(4).Radius(8).FontSize(14)

// 可复用属性（顶层 Padding/Gap/Margin/MinWidth 等支持响应式 NumberValue / LengthValue）
pad := ui.NewSignal(24.0) // 推断为 *Signal[float64]
page := ui.Style(ui.Width("fill"), ui.Padding(pad), ui.MinWidth(ui.Px(200)), ui.Gap(12))
ui.Column().Style(page...)
```

| 属性函数 | 链式方法 | 说明 |
| --- | --- | --- |
| `ui.Width(v)` / `ui.Height(v)` | `.Width(v)` / `.Height(v)` | 接受 `Dim`（含 `Percent`）、`float64`、`int`、`"fill"`（唯一字符串）及产生它们的函数/Signal/Memo（顶层由 `LengthValue` 约束）。 |
| `ui.MinWidth` / `MaxWidth` / `MinHeight` / `MaxHeight` | `.MinWidth` / `.MaxWidth` / `.MinHeight` / `.MaxHeight` | 外框最小/最大约束（`Px`、数字、`Percent`、`Dim{}` 清除及响应式源）；`"fill"` panic，Min 优先于 Max。 |
| `ui.Fill()` / `ui.FillWidth()` / `ui.FillHeight()` | `.Fill()` 等 | 设置 `DimFill` 尺寸；接入 Flex 隐式 Grow 权重。 |
| `ui.Padding` / `PaddingXY` / `PaddingLTRB` | `.Pad(v)` / `.PadXY(x, y)` | 内边距。顶层接受 `NumberValue` 支持响应式；链式保持 `float64`。 |
| `ui.Gap(v)` | `.Gap(v)` | 子项间距；顶层 `NumberValue` 可响应式，链式 `float64`。 |
| `ui.Margin` / `MarginXY` / `MarginLTRB` | `.Margin` / `.MarginXY` / `.MarginLTRB` | 外框之外的 Margin（外占位推进，不重叠）；顶层 `NumberValue` 可响应式。 |
| `ui.Grow` / `Shrink` / `NoShrink` / `Basis` | `.Grow` / `.Shrink` / `.NoShrink` / `.Basis` | 线性 Flex 权重与外占位基准；`Basis(v Dim)`，其余权重 `float64`。 |
| `ui.Align(a)` / `ui.AlignSelf(a)` / `ui.Justify(j)` | `.Align` / `.AlignSelf` / `.Justify` | 交叉轴容器/单项对齐与主轴分布（含 `JustifyAround`、`JustifyEvenly`）。 |
| `ui.Flow()` | `.Flow(on ...bool)` | 横向换行容器构造 / 在 box 容器上开关水平换行。 |
| `ui.Background(v)` / `ui.Foreground(v)` | `.Background(v)` / `.Foreground(v)` | 背景色与前景色（可响应式或主题 token）。 |
| `ui.Border(width, color)` | `.Border(width, color)` | 边框宽度与颜色。 |
| `ui.BorderWidth(w)` / `ui.BorderColor(v)` | — | 单独设置边框宽度或颜色。 |
| `ui.Radius(v)` | `.Radius(v)` | 圆角半径（pt）；显式设置后 `SetTheme` 不覆盖。Checkbox 方框同样响应。 |
| `ui.FontSize(v)` | `.FontSize(v)` | 字号（pt）；支持 `int`、`float64`、函数、Signal、Memo（显式声明后 `SetTheme` 不覆盖）。 |
| `ui.FontWeightOf(w)` | `.Bold()` | 字重；`.Bold()` 是 `WeightBold` 快捷方式。 |
| `ui.TextAlignment(a)` | `.TextAlign(a)` | `TextStart` / `TextCenter` / `TextEnd`。 |

值约束定义：

- 颜色：`ColorValue` = `Color | ThemeColor | func() Color | *Signal[Color] | *Memo[Color]`。
- 数值 `NumberValue`：`int | float64 | func() float64 | func() int | *Signal[float64] | *Signal[int] | *Memo[float64] | *Memo[int]`（用于字号、`Padding*`、`Margin*`、`Gap`）。
- 尺寸 `LengthValue`：`Dim | int | float64 | string | func() Dim | func() float64 | func() int | *Signal[Dim] | *Signal[float64] | *Signal[int] | *Memo[Dim] | *Memo[float64] | *Memo[int]`（`string` 值仅允许 `"fill"`；Min/Max 额外拒绝 `DimFill`）。

## 尺寸类型

```go
ui.Px(120)        // Dim{Mode: ui.DimFixed, Value: 120}
ui.FillDim        // Dim{Mode: ui.DimFill}
ui.Percent(50)    // Dim{Mode: ui.DimPercent, Value: 50}，50%
ui.Dim{}          // Dim{Mode: ui.DimAuto}（对 Min/Max 表示清除约束）
```

链式 `.Width(120)`、`.Width("fill")`、`.Width(ui.Percent(50))`、`.Width(ui.Px(120))` 都会转换为 `Dim`。布局如何解析见 [布局](/docs/layout/)。

## 默认样式与组件局部尺寸

| 属性 | 默认值 |
| --- | --- |
| 宽 / 高、Min/Max、Basis | `ui.Dim{}`（Auto，无约束、无显式 Basis） |
| Margin / Padding / Gap | 0（有组件默认内边距的控件见下） |
| Grow / Shrink / AlignSelf | 按主轴与 `Dim` 决定（DimFixed 默认 Shrink=0，其余弹性项默认 Shrink=1；Fill/Spacer 隐式 Grow=1）；AlignSelf 默认跟随父 `Align` |
| 对齐 / 分布 | `AlignStart` / `JustifyStart` |
| 背景 | 透明（`ColorClear`）；根节点为当前主题 `Background`，按钮/输入框/分隔线按类型取主题 token |
| 前景 | 当前主题 `Text`；主按钮为 `OnAccent` |
| 边框 | 宽 0、颜色零值 |
| 圆角 | 通用容器/文本默认 0；按钮/输入框/Select 取 `RadiusControl`（6），Checkbox 方框取 `RadiusSmall`（4） |
| 字号 / 字重 | 未显式 `FontSize` 的组件取 `FontSizeBody`（14）/ `WeightRegular`（按钮为 `WeightMedium`） |
| 文本对齐 | `TextStart`（按钮为 `TextCenter`） |

组件仍有局部固定几何骨架（不随 Metrics 变化的 chrome 尺寸）：按钮垂直内边距 7 pt（水平内边距取 `SpaceMD`=14 pt）、自然最小外高受 `ControlHeight`=28 约束；输入框水平内边距 9 pt、垂直 7 pt、自然外宽稳定 200 pt（TextArea 220 pt、自然内容高最小 60 pt）；Select 内边距 10×6 pt；Checkbox 方框边长 18×18 pt；Switch 轨道 38×22 pt、滑块 18×18 pt；Slider 自然宽 180、轨道/拇指几何固定；Progress 默认高 8 pt。需要覆盖通用样式时直接链式调用 `.Pad(...)`、`.Radius(...)`、`.Background(...)` 等。

## 不可变与复用

`ui.Style(attrs...)` 返回 `[]ui.Attr`，可被多个节点复用；传给节点时用展开写法 `.Style(page...)`。`Attr` 是声明式函数：应用时把值或绑定写入节点。相同 `Style` 用于多个节点不会共享可变状态。

```go
section := ui.Style(ui.Padding(16), ui.Background(ui.ThemeSurface), ui.Radius(ui.DefaultTheme.Metrics.RadiusLarge))

ui.Column().Gap(10).Children(func() {
	ui.Column().Style(section...).Children(func() {
		ui.Text("Section A").Bold()
	})
	ui.Column().Style(section...).Children(func() {
		ui.Text("Section B").Bold()
	})
})
```

## 受控状态过渡（Transition）

Kite 遵循 `DESIGN.md` 的克制动效原则：禁止装饰性、无限循环或空闲呼吸帧循环，空闲窗口不持续重绘；只允许由状态变化触发、作用在 **paint-only 属性**上的短时过渡。

- **用法**：先给节点声明 `.Transition(duration, props...)`，之后当对应属性目标值改变（例如 `Background(sigColor)`、`.Foreground(...)`、`Border` 颜色或 `Opacity`）时自动动画到目标值：

```go
tint := ui.NewSignal(ui.RGB(37, 99, 235))
ui.Column().Width(180).Height(48).
	Background(tint).
	Transition(0, ui.TransitionBackground, ui.TransitionOpacity) // duration<=0 用默认 150ms
// 外部事件改变目标：节点会从当前显示颜色平滑过渡到新颜色（easeOutCubic）
tint.Set(ui.RGB(147, 51, 234))
```

- **驱动属性白名单**：仅 `TransitionBackground`（背景色）、`TransitionForeground`（前景/文字色）、`TransitionBorderColor`（边框色）、`TransitionOpacity`（组透明度）四种。`props` 为空时四种全启用。`Width`/`Height`/`Padding` 等几何属性**永不**随 Transition 动画（避免 FLIP/重排抖动，需要尺寸变化时用显式数值即时布局）。
- **时长与缓动**：默认时长 150ms，`duration <= 0` 使用默认 150ms，`duration > 300ms` 夹取上限 300ms；缓动曲线固定为 `easeOutCubic`（`1 - (1-t)^3`）。首次挂载直接绘制初始目标值，不做从透明/零开始的入场动画。
- **中途反转与合并**：过渡进行中修改目标属性时，新动画**从当前正在显示的颜色/透明度值**立即开始向新目标过渡，不会先跳回旧起点、也不会把动画排队堆积（每个通道始终最多一段活跃插值）。过渡覆盖值存放在节点旁表，不覆盖 `Style`/`StyleWhen` 的声明优先级；过渡结束移除覆盖值后直接绘制精确目标值。
- **Reduce Motion**：原生窗口启动时读取 `NSWorkspace.accessibilityDisplayShouldReduceMotion`，并监听系统设置变更通知实时同步到 `Engine.SetReduceMotion`。Reduce Motion 开启时，任何目标变化都**立即跳到终值**，不启动任何计时器或帧回调。这一设置同时作用于平滑滚动 [`ScrollToSmooth`/`ScrollToXSmooth`](/components/scroll/#平滑程序化滚动experimental)（`Experimental:`）：开启时平滑滚动立即到位，动画中途开启会把在飞平滑滚动对齐到目标并停掉帧泵。无窗口测试或自定义后端也可显式调用 `eng.SetReduceMotion(true)`（查询用 `eng.ReduceMotion()`）。
- **生命周期与空闲零重绘保证**：通过 `Show` 移除、`Engine.Close()` 或节点 `detached` 时，过渡立即取消且覆盖值清除。所有活跃过渡一结束，真实时间路径的单一 `time.Timer` 立即 `Stop()` 并置空、虚拟时钟不再入队新 frame，Engine 不再标记 `paintDirty` 或请求下一帧；`eng.ActiveTransitionCount()` 此时返回 `0`，可用 `Tester` 虚拟时钟 `SetClock` + `Advance` 在无窗口测试里精确断言中间帧颜色、反转起算值与终态零重绘。

## 设计约束

组件视觉遵循仓库的 `DESIGN.md`：主色只用于主操作、选中态、滑块填充与焦点；不引入装饰性渐变、发光或重投影；新颜色必须在明暗主题中成对登记，字号/圆角/间距尺度优先归属 `Theme.Metrics`。需要自定义外观时用 `.Draw`/`.DrawOver` + `Canvas`（支持 `DrawShadow`/`FillGradient`）绘制、`.Opacity`/`.Transform` 变换子树，或用 paint-only 的 `Transition` 做受状态变化驱动的短时过渡（尊重 Reduce Motion）。
