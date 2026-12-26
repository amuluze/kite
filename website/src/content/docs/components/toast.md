---
title: Toast 轻提示通知栈
description: 窗口右下角非模态轻提示栈：自动消退计时（支持虚拟时钟）、5 条栈上限淘汰、手动关闭与按 owner 自动清理。
---

`ui.NewToaster(host)` 创建一个绑定到 `host` 引擎与 `host.owner` 作用域的轻提示管理器。只要还有至少一条通知，它就挂载**单个**贴窗口右下角的非模态浮层统一绘制全部通知；最后一条移除后立刻卸载该浮层。`NewToaster`、`Toaster` 及其方法、`ToastOptions`、`ToastKind` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）。

[页面 API 源码（ui/toast.go）](https://github.com/amuluze/kite/blob/main/ui/toast.go)

## 示例

### 操作结果通知与手动关闭

```go
host := ui.Column()
tr := ui.NewToaster(host)
tr.Push("Workspace ready", ui.ToastOptions{Kind: ui.ToastInfo})
```

```go
host := ui.Column()
tr := ui.NewToaster(host)

// Duration 省略或传 0 默认 4s；Kind 默认 ToastInfo。
id := tr.Push("Branch created", ui.ToastOptions{
	Kind:     ui.ToastSuccess,
	Duration: 3 * time.Second,
})
// 错误详情等需要用户确认的通知可用负 Duration 常驻：
tr.Push("Fetch failed: network offline", ui.ToastOptions{
	Kind:     ui.ToastError,
	Duration: -1,
})

// 用户点击“撤销”或后续状态变化时手动关闭其中一条：
tr.Dismiss(id)
```

### 在视图内构建并绑定交互按钮

```go
ui.Column().Children(func() {
	host := ui.Row()
	tr := ui.NewToaster(host)
	ui.Button("Save").OnClick(func() {
		tr.Push("Saved", ui.ToastOptions{Kind: ui.ToastSuccess})
	})
})
```

## 计时、栈顺序与配色规则

### Duration 与计时源

- `ToastOptions.Duration == 0`：使用默认 `4s`。
- `Duration < 0`：常驻，不设置自动消退计时器，直到手动 `Dismiss`、`Clear` 或 `Close`。
- `Duration > 0`：按指定时长自动消退。
- `opts` 可变参数只读取第一个元素 `opts[0]`，多余参数忽略。
- 计时通过内部 `scheduleUIDelay` 调度：未设虚拟时钟时走真实延时并 `Engine.Post` 回 UI 线程；在测试中调用 `tt.SetClock(...)` 后完全由虚拟时钟队列驱动，用 `tt.Advance(...)` 确定性推进（例如 `Advance(3900*time.Millisecond)` 后默认 4s 通知仍在，再 `Advance(200*time.Millisecond)` 后已消失）。
- 手动 `Dismiss` 或被淘汰、`Clear`、`Close` 时会**取消对应计时器**（cancel 句柄幂等），不会出现旧计时器迟到误删或重复回调。每条 id 全局自增唯一（格式 `toast-<递增序号>`），不会复用旧 id。

### 顺序、上限 5 条与面板位置

- `t.items` 按**时间先后追加**：最早（最旧）一条在栈顶部，最新一条追加在栈**底部**（最靠近屏幕右下角）。`Push` 返回非空唯一 id。
- 活动通知上限为 **5 条**：当 `Push` 后超过 5 条时，自动淘汰**最旧的第 0 条**（最上方那条）并取消其计时器，`Count()` 保持为 5。
- 只有 `Count() > 0` 时才存在浮层面板。面板为非模态（`modal=false`），宽约 `320`（窗口过窄时收缩到窗口内），高度按当前条数 `count*44 + (count-1)*8 + 面板内边距` 计算并夹取在窗口内，贴右下角且留 `16pt` 边距。最后一条被 `Dismiss`/`Clear`/`Close` 移除或宿主 owner 释放时立即卸载面板，空闲时 `overlayLayer.children` 中没有 toaster 面板残留。
- 每条卡片 `Row().FillWidth()` 固定行高 `44`：背景 `ThemeSurface`、1 pt `ThemeBorder` 边框、圆角 `RadiusControl`，左侧 4pt 语义色条 + 中间 `Text(message)` + 右侧 `"✕"` 关闭按钮（点击调用 `Dismiss(id)`）。

### Kind 与 Theme 色 token

不散落硬编码第二套主色，只使用 `ThemeColor` token：

| `ToastKind` | 常量值 | 左侧色条 token |
| --- | --- | --- |
| `ToastInfo`（默认 0） | `iota` | `ThemeAccent` |
| `ToastSuccess` | 1 | `ThemeSuccess` |
| `ToastWarning` | 2 | `ThemeWarning` |
| `ToastError` | 3 | `ThemeError` |

### 非模态穿透、键盘与失焦

- Toaster 浮层 `dismissOnOutside=false`、`dismissOnEscape=false`、`dismissOnBlur=false`：
  - 点击页面其它位置**不会**关闭任何 toast，也不会被 toast 面板挡住（浮层矩形只占右下角 toast 区域，区域外的点击自然命中下面的按钮与输入控件，已在测试中验证背景按钮 `bgClicks` 正常递增）。
  - 按 `Escape` 不关闭 toast，也不会因 Escape 遍历弹层而被误关（`dismissOnEscape` 为 false）。
  - 窗口失焦（`HandleFocusLoss`）不收起 toast，也不影响它的剩余计时时长。

## 生命周期、线程模型与清理

- **UI 线程同步模型**：`Push` / `Dismiss` / `Clear` / `Count` 与 `Signal.Set` 一样要求**在 UI 线程同步调用**（后台 goroutine 请先通过 `Engine.Post` 或 `ui.Post` 切回主线程）。内部不加锁，外部并发调用需自行串行化。
- `NewToaster(host)` 在 `host.owner` 上注册 owner cleanup 自动调用 `Close()`：宿主 owner 释放（如 `Show` 分支移除）时自动取消全部计时器、清空列表并卸载浮层。
- `Close()` 幂等且**终止性**：关闭后 `Count()==0`、`Push` 返回 `""`、`Dismiss` 返回 `false`、`Clear` 为空操作。需要清空后继续使用请用 `Clear()`。
- `NewToaster(nil)`（或 host 无 engine/owner）返回一个已关闭态的空 toaster；`(*Toaster)(nil)` nil 接收器调用各方法同样安全无 panic。

### 稳定 `.Key` 命名（供测试与自动化定位）

- 每条消息文本 `Text`：Key 固定为 `ui-toast-item`（同一面板内多条消息共享该 key，遍历时可匹配多条）。
- 每条右侧 `"✕"` 关闭按钮：Key 为 `"ui-toast-dismiss-" + id`（其中 `id` 就是该条 `Push` 返回的字符串），因此按 `Push` 返回值拼 key 可精确定位任意一条的关闭按钮且不受其它条目插入/移除影响。
- Toaster 根面板 Key 为 `ui-toaster-panel`。
- 与 Dialog 相同：面板在窗口 `overlayLayer` 下而非 `root.children`；`Tester.FindKey`/`FindText`/`ClickKey`/`ClickText` 会先搜索最上层窗口浮层再搜索 `root`，因此可直接点击 Toast 上的关闭按钮或用 `tt.Texts()`/`HasText` 断言文本出现与消失。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| ToastKind | `type ToastKind uint8` | Toast 类型枚举（区分色条 token）。 |
| ToastInfo 等 | `ToastInfo` · `ToastSuccess` · `ToastWarning` · `ToastError` | Toast 类型常量（Info 为 iota 0，依次递增）。 |
| ToastOptions | `type ToastOptions struct { Kind ToastKind; Duration time.Duration }` | 单条 Toast 配置：类型与自动消退时长。 |
| Toaster | `type Toaster` | 通知栈管理器（字段全部非导出；nil 接收器方法安全）。 |
| NewToaster | `func NewToaster(host *Node) *Toaster` | 创建绑定 host 引擎与 owner 的 Toaster，host.owner 释放时自动 Close。 |
| Push | `func (t *Toaster) Push(message string, opts ...ToastOptions) string` | 追加一条 toast 到栈底部并返回唯一 id；超 5 条淘汰最旧一条。 |
| Dismiss | `func (t *Toaster) Dismiss(id string) bool` | 移除指定 id 的 toast 并取消其计时器；不存在返回 false。 |
| Clear | `func (t *Toaster) Clear()` | 清空全部 toast、取消计时器并卸载浮层；之后仍可继续 Push。 |
| Count | `func (t *Toaster) Count() int` | 返回当前活动 toast 条数（关闭态为 0）。 |
| Close | `func (t *Toaster) Close()` | 终止性关闭并清理 toaster（幂等）；之后 Push 返回 `""`。 |

## 相关组件

- [Dialog 模态对话框](/components/dialog/)
- [Popover 非模态浮层](/components/popover/)
- [Button 按钮](/components/button/)
