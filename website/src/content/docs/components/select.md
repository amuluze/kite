---
title: "Select 下拉选择"
description: "绑定字符串信号的下拉选择控件，点击或空格/Enter 弹出原生 AppKit 菜单并支持方向键直接选择。"
---

`Select(options, selected)` 创建绑定到 `*Signal[string]` 的下拉选择框。`options` 为选项文字与选择键切片（构造时拷贝），`selected` 保存当前选中项字符串。选择后只更新信号与控件标签，不重建视图。点击控件在鼠标按下并**在控件内释放**时弹出原生 AppKit `NSMenu`（使用 `popUpMenuPositioningItem:atLocation:inView:` 定位），选中菜单项后写入信号。

[页面 API 源码（ui/select.go）](https://github.com/amuluze/kite/blob/main/ui/select.go) · [原生弹出实现（internal/macos/select_menu.go）](https://github.com/amuluze/kite/blob/main/internal/macos/select_menu.go)

## 示例

```go
flavor := ui.NewSignal("vanilla")

ui.Column().Gap(10).Children(func() {
	ui.Select([]string{"vanilla", "chocolate", "matcha"}, flavor).Key("flavor").Width(180)
	ui.Textf("Selected: %s", flavor)
})
```

## 交互、键盘与状态

| 操作 / 状态 | 行为 |
| --- | --- |
| 鼠标按下并在控件内释放 | 弹出原生菜单（弹出项为全部 `options`，当前选中项带系统勾选标记）。取消菜单不改写信号。 |
| 按下后移出再释放 | 不弹出菜单，清除按下高亮。 |
| `Tab` / `Shift+Tab` | 作为一个整体焦点项参与 Tab 焦点链；空 `options` 或禁用时跳过。聚焦时 1 pt 边框变为 `Focus` 色。 |
| `Up` / `Down` | 不打开菜单，直接选择上一个/下一个选项（首尾夹紧，不循环）并写入信号。 |
| `Home` / `End` | 不打开菜单，直接选中第一个/最后一个选项。 |
| `Space` / `Enter` | 弹出原生菜单；按住产生的重复按键不重复触发。 |
| 输入可见字符（首字母/前缀跳转） | 聚焦时直接键入字符（无需打开菜单）：按前缀在选项间向前查找并环绕，大小写不敏感，支持中文等 Unicode 字符；700 ms 窗口内（距上次按键不足 700 ms；满 700 ms 即重置前缀，可用 `Tester.SetClock` + `Advance` 做无 sleep 时间窗测试）连续输入不同字符拼成多字符前缀（如 `bl` 跳到 `Blueberry`），连续按同一字符在同一首字母的选项间循环。按空格/Enter、方向/Home/End、切换焦点或超时后前缀清空；按住 Ctrl/Cmd/Alt 的组合键不触发。未匹配任何选项时清空前缀且不改变当前选择。 |
| 外部 `selected.Set(...)` | 立即更新显示标签；若字符串不在 `options` 中，回退显示第一项但**不改写**信号，直到用户下次选择。 |
| `.Disabled()` / `Disabled(sig)` | 跳过焦点、忽略鼠标与键盘；标签和箭头用 `Muted` 颜色。 |

## 外观、度量与弹出实现

- 外观类似输入框：默认内边距 `10×6 pt`、默认圆角 `Theme.Metrics.RadiusControl`（6 pt）、默认字号 `FontSizeBody`（14 pt）、`Field` 背景、1 pt `Border` 边框（聚焦变 `Focus`），右侧绘制双线段下箭头 `Muted`；文字与箭头区域共用内容区 `OpClip` 裁剪。未显式声明 `Background` 时，悬停/按下绘制 `Hover`/`Pressed` 浅层叠色（禁用时关闭；自定义显式背景不被叠色覆盖，可用 `StyleWhen` 自定义悬停外观）。
- 自然宽度根据**所有选项中最长文字**加右侧箭头空间计算（最小外宽 120 pt），不会因切换选项而改变控件自然宽度；显式 `Width` / `FillWidth` 覆盖宽度。内容高度按字行高度加默认内边距计算。
- macOS 后端通过 `KiteView` 的 `ui.Engine` 注册 `SetSelectPopupHandler` 回调，在菜单跟踪模态循环中同步返回用户选择；菜单项仍走统一的 `KiteAppDelegate.kiteMenuItemAction:` tag 回调路由，弹出结束即清理临时 tag 与 NSMenu。原生菜单属于 AppKit 窗口层，不进入 `ui.Scene`。

## 边界与无窗口测试

- `options` 支持静态 `[]string` 或响应式 `*Signal[[]string]`、`*Memo[[]string]`、`func() []string`（重复字符串以第一个匹配项为准），也可调用 `SetOptions` 原地替换并自动同步选中下标与自然宽度；不支持富文本项、图标项、打开菜单后的实时搜索过滤框、动态分页或自绘弹出层（弹出外观由系统菜单决定；关闭状态下聚焦下拉框支持上述键盘前缀跳转）。
- 无窗口测试无法也不应打开阻塞式原生菜单。测试请通过 `Engine.SetSelectPopupHandler` 注入同步模拟弹出器（参数为锚点矩形、当前下标、选项拷贝，返回 `(index, ok)`），或者直接用 `Tester` 键盘上下移动验证选择逻辑。原生菜单的锚点视觉位置与跟踪手感需在真实窗口实测。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Select | `func Select(options any, selected *Signal[string]) *Node` | 创建绑定字符串信号的下拉选择控件；`options` 为 `[]string`、`*Signal[[]string]`、`*Memo[[]string]`、`func() []string` 或 nil，切片被拷贝（其它类型声明时 panic）。 |
| SetOptions | `func (n *Node) SetOptions(options []string) *Node` | 替换选项列表（拷贝），从选中信号同步选中下标或夹取未绑定下标并触发重测量（与 `Tabs` 通用）。 |
| SetSelectPopupHandler | `func (e *Engine) SetSelectPopupHandler(fn SelectPopupHandler)` | 安装或替换弹出呈现器；macOS 窗口由框架自动安装，测试/自定义后端可注入模拟实现。 |
| SelectPopupHandler | `type SelectPopupHandler func(anchor Rect, current int, options []string) (index int, ok bool)` | 同步返回用户选择的下标与是否选中（`ok=false` 表示取消）。 |

## 相关组件

- [Tabs 标签选择](/components/tabs/)
- [TextInput 输入框](/components/text-input/)
- [Button 按钮](/components/button/)
