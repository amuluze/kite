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
volume := ui.NewSignal(0.5)
enabled := ui.NewSignal(true)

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
count := ui.NewSignal(1)
name := ui.NewSignal("old")
enabled := ui.NewSignal(true)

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

## 窗口作用域 Context 与投递隔离

视图只运行一次和主线程单线程模型下，多窗口应用的后台任务不能共用一个「谁先来谁执行」的全局队列。Kite 区分两层投递 API：

- **`Engine.Post(fn) bool` 与 `Context.Post(fn) bool`（推荐，窗口隔离）**：只把任务放进所属 `Engine` 的私有队列，且只调用该窗口的唤醒回调（原生窗口即 `native.Invalidate` → 对应 `KiteView` 的 `kiteInvalidate:` → `OnWake` → 该引擎的 `DrainPosted`）。窗口 A 的投递绝不会被窗口 B 的 `Scene`、输入处理或 `DrainPosted` 执行，也不会唤醒 B 的原生视图。`Engine.Close()`（窗口关闭时自动调用）会清空私有队列、注销私有唤醒回调，之后 `Post` 立即返回 false，已排队未执行的任务也不会运行。
- **`ui.Post(fn) bool` 与 `ui.DrainPosted()`（进程级兼容 API）**：保留给单窗口或进程级广播场景。它会唤醒所有注册的原生窗口，并由第一个执行 `Scene`/输入/`DrainPosted` 的引擎排空全局队列——多窗口应用中若任务属于特定窗口，请改用 `Context.Post` 或 `Engine.Post`。无窗口测试里 `Tester.Pump()` 同时排空所属引擎私有队列与全局兼容队列。

`ui.CurrentContext() *Context` 在以下上下文内返回非 nil：视图函数与 `.Children` 构建、`Show`/`Each`/`Dynamic` 分支构建、`Effect`/`Memo` 计算执行、以及 `Engine` 的鼠标、键盘、滚轮、菜单动作与无障碍动作回调；其余位置返回 nil。它携带所属引擎（`ctx.Engine()`）和 owner：在视图或 `Effect` 中 `ctx.Cleanup(fn)` 等价于 `OnCleanup(fn)`；在事件回调里没有 active owner 时，`ctx.Cleanup` 会挂在该窗口的根 owner 上，在窗口 `Close` 时执行清理。

```go
// 在视图或事件回调里拿到窗口上下文，从后台 goroutine 回到正确的窗口：
status := ui.NewSignal("就绪")
ui.Button("后台检查").OnClick(func() {
	ctx := ui.CurrentContext() // 携带当前窗口 engine
	status.Set("检查中…")
	go func() {
		time.Sleep(200 * time.Millisecond) // 模拟后台 IO（不要在 goroutine 里直接 Set UI 信号）
		ctx.Post(func() {
			status.Set("检查完成") // 只投到本窗口队列，只唤醒本窗口
		})
	}()
})
```

`Signal.Set` 与 UI 节点修改本身**不是并发安全的**：后台 goroutine 必须通过 `Context.Post`/`Engine.Post` 把写信号与改视图的工作送回 UI 线程。跨 goroutine 构造视图同样非法：引擎在首次 `Build`/`Scene` 记录构建 goroutine，之后若在其他 goroutine 触发 `Show`/`Each`/`Children`/动态分支重建，会直接 panic（提示使用 `Context.Post`/`Engine.Post`）。

## 细粒度派生：Watch、Selector 与 Set

当列表选择、多选集合或需要比较新旧值的副作用出现时，不必让所有读者都订阅同一个粗粒度信号。

- **`Watch(read, apply)` / `WatchOn(init, read, apply)`**：`Watch` 等价于 `WatchOn(false, ...)`，首次运行不调用 `apply`；之后当 `read()` 的返回值按 `==` 变化时才调用 `apply(v, prev)`（`apply` 内的信号读取在 untracked 下执行，不会变成新的订阅源）。`WatchOn(true, ...)` 会在首次运行也调一次 `apply(v, 零值)`。相等性判断针对 `read()` 的返回值：例如读 `a.Get() + b.Get()` 时，只要和不变就不触发 `apply`。返回值是 `*Effect`，可 `Stop()`，也随外层 owner 销毁停止。
- **`Selector`（`NewSelector(source)`）**：监听一个 `comparable` 的键来源，提供键级 `Is(k)` 读取。`Is(k)` 只订阅键 `k` 的桶：键从 `A` 移到 `B` 时只有 `Is(A)` 和 `Is(B)` 的读者重跑，所有 `Is(C)`（C 既不是旧键也不是新键）的读者连重算都不会发生。`Peek(k)` 不订阅，`Stop()` 幂等退订。
- **`Set`（`NewSet(keys...)`，`var s ui.Set[string]` 零值也可用）**：按 key 分桶的响应式集合。`Has(k)` 只在 `k` 的成员关系翻转时唤醒读者（`PeekHas` 不订阅）；重复 `Add`、删除不存在的 key、清空空集合都不唤醒任何人；`Toggle`、`Delete`、`Replace`（去重并保留首次出现顺序）、`Clear`、`Keys()`（插入序副本）与 `Len()`。`Keys`/`Len` 订阅集合级变化，而 `Replace` 仅改变顺序时只唤醒集合读者、不唤醒结果未变的 `Has` 读者。

```go
selected := ui.NewSignal(3)
sel := ui.NewSelector(func() int { return selected.Get() })
	favorites := ui.NewSet("home")

ui.Column().Children(func() {
	// 只有选中项移入或移出 3 时这个条件才重算：
	ui.Text(func() string {
		if sel.Is(3) {
			return "已选中第 3 项"
		}
		return "未选中第 3 项"
	})
	ui.Button("收藏切换").OnClick(func() {
		favorites.Toggle("home")
	})
	ui.Text(func() string {
		if favorites.Has("home") {
			return "home 已收藏"
		}
		return "home 未收藏"
	})
})
```

## Dynamic：按键动态子树

`Show` 根据布尔条件切换两个固定分支；当子树内容跟随一个**标识键**（如当前文档 ID、路由名称、编辑目标）变化时，用 `DynamicOn` 系列更直接：

- `DynamicOn(key func() K, fn func(K))`：`K` 必须 `comparable`。当 `key()` 的返回值按 `==` 变化时销毁旧分支并调用 `fn(新key)`；key 未变时不重建。
- `DynamicOnFunc(key func() K, equal func(a, b K) bool, fn func(K))`：适用于非 comparable 的 `K`（如切片或结构配置），用 `equal` 判断键是否变化；`equal` 为 nil 时每次 effect 触发都重建。
- `Dynamic(fn func())`：由 `fn` 帧内**直接读取**的响应源驱动重建（例如 `if mode.Get() == "a" { ... }`）。子控件属性内部通过 `Bind`/`Effect` 读取的信号属于子计算，**不会**导致整个 `Dynamic` 重建——这与 Kite「视图只运行一次」的细粒度绑定一致。

三者都是布局透明的 `kindDynamic` 容器（同 `Show`/`Each`）。与 `Show` 异常后清空容器不同，`Dynamic`/`DynamicOn`/`DynamicOnFunc` 在构建新分支采用 staged 提交：**若 `fn` 构建 panic，半成品新节点会被摘除并释放其临时 owner，上一已提交的旧分支节点、owner 与绑定保持完整可用**；原始 panic 继续向上抛出（若外层有 `Errored` 边界则由它接管）。

```go
docID := ui.NewSignal("doc-1")
ui.Column().Children(func() {
	ui.DynamicOn(docID.Get, func(id string) {
		// 只有 docID 真的换成另一个字符串时才重新创建以下子树：
		ui.Text("文档：" + id).Key("doc-title")
	})
	ui.Button("切换文档").OnClick(func() { docID.Set("doc-2") })
})
```

## Store、Field 与列表 Reconcile

当状态是一个结构体（如表单草稿、文档模型）时，`Signal[T]` 或 `Update` 按整体唤醒读者；`Store` 配合字段级 `Field` 可以做到**只改某个字段时只有订阅该字段的绑定重跑**，同时不暴露内部字段的裸可变指针：

- `Store[T]` **零值可用**（也可用 `NewStore(v)` 创建）：`Get()` 订阅整个 store 的根变化；`Peek()` 不订阅；`Set(v)` 在运行时值可比较时用 `==` 判等（不可比较值如含切片的 struct 或 `any` 值安全处理不 panic）；`Update(func(p *T) { p.Name = "..." })` 在值上原地调用 `fn` 后通知根读者。
- `Field(store, path, eq...)` 是包级泛型函数（Go 方法不支持自有类型参数），返回 `*Memo[E]`。`path func(T) E` 是只读纯函数路径选择器，如 `func(p Profile) string { return p.Name }`。字段 `Memo` 缓存上一次选出的 `E` 值，store 每次变化后用 `eq`（可选；默认对运行时可比较类型用安全 `==`，slice/map 字段建议传 `slices.Equal` 等比较函数，未传 `eq` 的不可比较类型总视为变化）比较新旧选中值——**值没变就不唤醒该字段的绑定**。修改了从未被读出的字段也不会触发该 `Field` 的读者。

```go
type Profile struct {
	Name string
	Age  int
	Tags []string
}

profile := ui.NewStore(Profile{Name: "Ada", Age: 30})
nameField := ui.Field(profile, func(p Profile) string { return p.Name })
ageField := ui.Field(profile, func(p Profile) int { return p.Age })
_ = ageField

ui.Column().Children(func() {
	ui.Text(func() string { return "姓名：" + nameField.Get() }) // 改 Age 时这里不重跑
	ui.Button("长一岁").OnClick(func() {
		profile.Update(func(p *Profile) { p.Age++ })
	})
})
```

列表数据同样避免「重新解码整个 slice 后所有指针地址都变了，导致 `Each` 把所有行推倒重建」的问题：

- **`Reconcile(prev, next, key, equal...)` 纯数据对齐函数**：把新切片 `next` 按 `key` 与旧切片 `prev` 做 FIFO 配对（同键多条按出现顺序配对）。不传 `equal` 时同 key 直接复用 `prev` 的元素；传了 `equal(a, b)` 时只有内容相等才复用旧元素（如旧 `*Item` 指针），内容变了才用 `next` 的新元素，新出现的 key 用新元素。返回新切片，不修改 `prev` 和 `next`。复用旧指针意味着传给 `Each` 后 `existing.item == item` 成立，**行节点、行内输入状态与行 owner 全部保留**，位置变化只做布局移动而不重建。
- **`ListValueFunc(v, equal...)`**：构造一个切片 `*Signal[[]T]`，Set 时按长度与逐项 `equal`（默认逐项安全 `==`）判等，相等内容的新 slice 不唤醒读者；对非 comparable 元素可传元素比较函数。`Each` 本身的 `T` 约束仍要求 `comparable`（元素是指针时 `*Item` 天然 comparable）。

### 大规模列表：何时用 List 而不是 Each

`Each` 是非虚拟化的全量挂载：`items` 有 20,000 项时会构建 20,000 行，适合几十到几百行的动态表单与列表（配合 `Reconcile` 可以按 key 复用未变行）。万行日志或表格使用 [List 虚拟列表](/components/list/)：

- `List` 内部是固定行高的 `kindScroll` 容器，只挂载与视口相交的行加上下 `overscan`（默认 3）行；离开窗口的行连同其行 owner 与 `OnCleanup` 立即销毁，因此挂载节点数与绑定数只与窗口大小有关。
- 行按 `key` 复用：滚动时重叠 key 的行保留 `*Node` 和行内状态，纯滚动不会重跑这些行的 item 绑定；数据源重排或同 key item 内容变化时 `row` 构建函数**不重跑**，而是更新 `row.Index()` 与 `row.Item()` 的内部信号让绑定原地刷新（对比 `Each` 在 item 值不等时会整行重建）。
- `List` 的 `T` 不要求 `comparable`（`ListValue[T]` 约束已放宽到 `T any`，`Each` 自身 `T comparable` 约束不变）；当前只支持固定 `RowHeight`，换取 O(1) 偏移、精确滚动条 `scrollMax` 和稳定窗口预算。详情与键盘/选择模型见 [List 组件页](/components/list/)。

## 异步数据与边界：Async、Loading 与 Errored

`Async` 把「跟随 key 拉取数据」封装为响应式值，底层保持 Kite 的主线程状态红线：所有 `Async` 内部状态只在 UI 线程读写，后台 goroutine 只执行用户 `fetch` 并通过投递把结果送回窗口。

- **创建与并发模型**：`NewAsync[K, T](source func() K, fetch func(context.Context, K) (T, error)) *Async[T]` 在 UI 线程响应式读取 `source()`。key 变化时立即：递增内部 generation → `cancel` 上一个请求的 `context.Context` → 新建 context 并**清空上一 key 的已提交值**（切到不同用户/不同文档时显示新请求的加载态，而不是把上一个 key 的数据继续当新 key 展示）→ 启动新 goroutine 执行 `fetch(ctx, key)`。goroutine 算完后经所属 `Engine.Post`（没有窗口引擎时回退全局 `Post`）投递结果；投递回调在 UI 线程执行时再次核对「未销毁、`gen` 仍是当前代、ctx 未取消」，迟到结果直接丢弃。`fetch` 内部应当响应 `ctx.Done()`，但即使 `fetch` 忽略取消、很晚才返回，过期结果也不会覆盖新值。分支切换、Effect 停止或窗口 `Close` 销毁 owner 时都会取消 in-flight 请求并递增代际。
- **`fetch` 纪律与结果读取**：`fetch` 在后台 goroutine 运行，**不要在 `fetch` 里直接读写 UI Signal 或 `Node`**；数据通过返回值交还给 `Async` 提交。需要副作用触发刷新用 `Refresh()`。UI 绑定写法推荐 `ui.Text(a.Get)`（字符串结果）或 `ui.Text(func() string { return formatValue(a.Get()) })`：这样 `a.Get()` 在 `Text` 内部 `Bind` 的计算内执行并订阅。`Textf("%s", a.Get())` 的参数是**先求值**的普通字符串，不能跟着信号变化（`Textf("%d", countSignal)` 之所以响应是因为传的是 `Signal` 本身，由格式化时调用 `Format` 读取）。
- **读取 API 与 stale-while-revalidate（SWR）**：
  - `Get()`：在 `Effect`/`Memo`/`Bind`/`Show` 条件等计算内读取时订阅值与状态；当已有当前 key 的已提交值时**总是返回最新已提交值**（重验证期间也返回旧值，不闪回退）；无值且 `pending` 时抛**私有内部 sentinel**，无值且有 `err` 时抛携带该 `err` 的私有 sentinel。在非计算上下文（如点击回调里）`Get()` 是普通快照读取（无值返回零值 T，不 panic），可配合 `IsPending()`/`Err()` 判断。
  - `Peek()`：不订阅、不 panic，返回最近已提交值（无已提交值返回零值 T）。
  - `Err() error` / `IsPending() bool`：响应式读取错误与进行中标志（新一轮请求开始时清上一轮 `err` 并置 `pending=true`）。可用 `IsPending()` 在内容旁画轻量刷新提示。
  - `Refresh()`：对**同一个 key** 发起重验证（SWR）。保留已提交旧值与 `body` 内容，只把 `IsPending` 置 true 并触发新 `fetch`；完成后更新为新值。绑定到窗口 Engine 的 `Async` 即使从后台 goroutine 调 `Refresh()` 也会自动投递回该窗口队列执行；无引擎绑定的 `Async` 请在 UI 线程调用。

**内部状态传播与用户 panic 的边界**（二者严格区分）：

- `Async` 的 pending/error 通过私有类型 `asyncSignalPanic` 在计算间传播，框架只在 `computation` 层捕获这个私有类型：持有上一次已提交的绑定结果不写入、`Memo` 继续向外部计算传播同一 sentinel 而**绝不把零值 `T{}` 传给下游**（例如 `a.Get()` 为空再拼接 `"!"` 的 Memo 链在 pending 期间不会把 `"!"` 画出来）。一旦底层信号或状态恢复，相关绑定因保留着订阅自动重算并拿到真实值。如果根本没有 `Loading`/`Errored` 包裹，初始 pending/error 下的 `Bind`/`Effect`/`Show` 也只是保持上一次已提交结果（首次无提交则保持控件默认状态），不会崩溃。
- **普通用户 `panic("...")` 或错误 panic 绝不会被当成加载状态**：`Loading` 不捕获普通 panic；`Errored` 会把普通 panic 转成 `error` 交给 `fallback` 显示；没有任何 `Errored` 边界时，原 panic 值在完成响应式记账后**原样重抛**给调用方。

**`Loading(fallback, body)` 与 `Errored(fallback, body)` 的行为**（都是布局透明片段）：

- `Loading`：只要边界内还有因 `Async` 首次未加载完成而挂起的读取（或 `body` 尚未成功构建），就显示 `fallback`；全部就绪后切到 `body`。挂起时 `body` 分支的 owner 与绑定订阅保持存活（隐藏期间不在当前绘制/布局/命中树中，分支移除时一并销毁）。SWR 重验证期间不进入 pending sentinel，因此**不会**闪回 `fallback`。同窗口内 `body` 隐藏期间若有更新，恢复显示时立即按最新状态重排。
- `Errored(fallback func(err error, reset func()), body func())`：捕获包裹子树的 Async 错误 sentinel 和 `body` 构建期或子绑定后续 flush 中的普通 panic，在出错时才按当前 `err` 构建 `fallback(err, reset)` 并隐藏原 `body` 分支。`fallback` 仅在出错时创建、恢复后释放（不在无错误时产生空 `err` 调用）。`reset` 是传给 `fallback` 的重试闭包：
  - 对失败的 `Async` 源自动调用同 key 重验证（无论 `Async` 创建在 `Errored` 内部还是外部），重试期间 `IsPending` 为 true 时**保留错误 `fallback`** 直到拿到结果；若重试仍失败则更新为最新 `err` 继续显示 `fallback`，成功则隐藏 `fallback` 恢复 `body`。
  - 对非 Async 的普通 panic 失败项重跑失败的计算或重建失败的 `body`（若业务失败条件已在外部状态修好，重跑成功即恢复；若仍会 panic，则再次回到错误 `fallback`）。嵌套组合时推荐 `Loading` 在外、`Errored` 在内：首载统一由外层显示骨架，后续业务失败由内层局部报错和局部重试。

```go
import (
	"context"
	"fmt"
	"time"
)

func loadGreeting(ctx context.Context, id int) (string, error) {
	select {
	case <-time.After(150 * time.Millisecond):
		return fmt.Sprintf("用户 #%d 的问候", id), nil
	case <-ctx.Done():
		return "", ctx.Err() // 响应取消，释放请求
	}
}

// 在窗口 view 中使用：
func buildAsyncGreetingColumn() {
userID := ui.NewSignal(1)
ui.Column().Gap(8).Children(func() {
	greeting := ui.NewAsync(userID.Get, loadGreeting)

	ui.Button("下一位用户").OnClick(func() {
		userID.Update(func(v int) int { return v + 1 }) // 切 key：取消旧请求并显示新 key 加载态
	})
	ui.Button("刷新当前").OnClick(func() {
		greeting.Refresh() // 同 key SWR：保留旧文案同时 IsPending 为 true
	})

	ui.Loading(func() {
		ui.Text("正在加载用户…")
	}, func() {
		ui.Errored(func(err error, reset func()) {
			ui.Text("加载失败：" + err.Error())
			ui.Button("重试").OnClick(reset)
		}, func() {
			ui.Text(greeting.Get)
		})
	})
})
}
```

## 事件处理

事件处理器（`OnClick`、`OnSubmit`、文本编辑、滑块拖动）在 UI 线程运行，直接读写 Signal 即可：

```go
saved := ui.NewSignal(false)

ui.PrimaryButton("Save").OnClick(func() {
	saved.Set(true)
})
```

信号更新后，只有读取该信号的绑定会重新运行，节点树不会重建。颜色、圆角、禁用等纯绘制样式只标记重绘；尺寸、间距、字号、文本内容、滚动与结构变化会沿变更节点到根的路径标记 `layoutDirty`/`measureDirty`。布局只重新测量受影响的自然尺寸并重新放置脏路径；紧邻的兄弟若分配矩形未变会直接跳过，其子树测量缓存、文本测宽缓存与绝对坐标继续复用；纯位置变化（如滚动偏移、插入节点导致的下移）通过平移子树更新，不递归重算内部布局。结构变化（`Show`/`Each`）会重建新分支并把容器路径标脏，清理已移除的子树。有布局或绘制变化时 `Scene` 重建绘制列表并在两块缓冲间轮换；没有变化时直接复用上次场景。`list[v].OnClick` 等闭包捕获的普通变量也可以使用，但如果希望变化驱动界面，请把状态放到 Signal / Memo 中。

## 应用菜单

`App.SetMenu` 使用 AppKit 原生 `NSMenu` / `NSMenuItem`，不会把菜单替换为自绘皮肤。它必须在主线程调用；回调在主线程执行，可直接读写信号。非 macOS 平台的同名方法返回不支持错误。

v0.7 起，`NewApp()` 会默认安装标准主菜单 `DefaultMainMenu()`（App 菜单含 About、Hide/Hide Others/Show All、Quit；Edit 菜单含 Undo/Redo/Cut/Copy/Paste/Select All 与快捷键；Window 菜单含 Minimize、Zoom、Close、Bring All to Front）。用 `SetMenu(...)` 整体替换、`SetDefaultMenu(false)` 关闭标准菜单或 `SetDefaultMenu(true)` 恢复标准菜单；`Config.DefaultMenu`（`*bool`）可为 `NewWindow` 对应的应用指定覆盖。

菜单类型来自壳层包 `app`（`github.com/amuluze/kite/app`），修饰键常量来自 `ui`：

```go
toggleBold := func() {}
shareMail := func() {}

a := app.NewApp()
err := a.SetMenu(
	app.Menu{Title: "Kite", Items: []app.MenuItem{
		{Title: "Quit", Shortcut: "q", OnClick: a.Quit},
	}},
	app.Menu{Title: "Edit", Items: []app.MenuItem{
		{Title: "Bold", Shortcut: "b", Modifiers: ui.ModCmd, Checked: true, OnClick: toggleBold},
		{Separator: true},
		{Title: "Share", Items: []app.MenuItem{
			{Title: "Mail", OnClick: shareMail},
		}},
	}},
)
```

- 第一个 `Menu` 位于 macOS 应用菜单槽位（菜单栏上该位置的标题由系统管理，子菜单 `title` 仍按 `Menu.Title` 构建）。`MenuItem.Items != nil` 创建嵌套子菜单（空非 nil 切片也表示空子菜单），其 `OnClick` 忽略；`Separator` 优先渲染为分隔线。
- `Shortcut` 传给 AppKit `keyEquivalent`；非空 `Shortcut` 搭配零 `Modifiers` 时默认映射为 `Cmd`，显式 `Modifiers` 则按 `ModShift/ModCtrl/ModAlt/ModCmd` 组合映射。菜单启用 AppKit 的 `autoenablesItems` 并由 `KiteAppDelegate` 实现 `validateMenuItem:`：普通项（`Action == MenuActionNone`）`Disabled` 始终按声明状态生效，`Checked` 按声明状态绘制；内置 `Action` 项在 `Disabled` 之外还会按当前聚焦文本控件状态动态启用/禁用。
- 再次调用 `SetMenu`（或 `SetDefaultMenu`）会整体替换主菜单、注销旧菜单项回调 tag 并使旧 generation 的 `MenuHandle` 失效（返回 false）。**原地更新单个菜单项不需要重建菜单栏**：给 `MenuItem.Key` 设置非空唯一标识后，通过 `App.MenuHandle(key)` 获取句柄调用 `SetChecked` / `SetDisabled` / `SetTitle`，只修改对应 `NSMenuItem`，菜单 generation 不变；`SetDisabled` 同时更新 `validateMenuItem:` 使用的禁用标记，不会被自动校验覆盖。菜单是原生 AppKit 对象，不属于 `ui.Scene`，不能用 `ui.NewTester` 查找菜单项；可单独测试传给 `OnClick` 的业务函数。
- **`MenuItem.Selector` 原生选择子**：当 `Selector` 非空且 `Action == MenuActionNone` 时，菜单项使用原生 AppKit action selector 且 `target = nil`（走 AppKit first responder 响应链，如 `terminate:`、`hide:`、`performClose:`、`orderFrontStandardAboutPanel:`），`OnClick` 忽略。`KiteView` 同时实现了 `undo:`/`redo:`/`cut:`/`copy:`/`paste:`/`selectAll:` 标准编辑选择子并转发到窗口 `MenuAction` 处理路径。
- **快捷键与退出路径**：菜单快捷键由 AppKit 在主菜单 `keyEquivalent` 阶段匹配，优先于 `KiteView.keyDown`。`Quit` 走 `terminate:`（触发 `applicationShouldTerminate:`，框架会依次询问各打开窗口的 `OnShouldClose`，任一返回 false 则取消本次退出），`Close` 走 `performClose:`（触发 `windowShouldClose:` → `OnShouldClose`），因此 Cmd+Q 与 Cmd+W 都遵循同一 `OnShouldClose` 策略。`KiteView.keyDown` 中旧的硬编码 Cmd+Q 已移除。程序调用 `Window.Close()` 仍绕过 `OnShouldClose` 直接关闭并触发 `OnClosed`。

```go
// 原地勾选/禁用切换示例（不重建菜单栏）：
toggleGrid := func() {}
a := app.NewApp()
_ = a.SetMenu(app.Menu{Title: "View", Items: []app.MenuItem{
	{Title: "Show Grid", Key: "view.grid", Checked: true, OnClick: toggleGrid},
}})
gridMenuItem := a.MenuHandle("view.grid")
gridMenuItem.SetChecked(false) // 原地取消勾选，menu generation 不变
gridMenuItem.SetDisabled(true) // 原地禁用且不被 auto-validation 覆盖
```
- **内置编辑命令（`Action`）**：`MenuItem.Action` 可设为 `ui.MenuActionUndo` / `Redo` / `Cut` / `Copy` / `Paste` / `SelectAll`，非 `MenuActionNone` 时覆盖同一项的 `OnClick`（子菜单与分隔线忽略 Action）。通过 `App.SetMenu` 使用时，命令交给当前 `keyWindow`（退回 `mainWindow` 或最近仍打开且支持菜单的窗口）的焦点目标；通过 `Node.ContextMenu` 使用时交给该菜单所属窗口的焦点目标（右键点击本身不改变焦点与选区）。快捷键文字仍需在 `Shortcut` 上声明（例如 Undo 用 `"z"`、Redo 用 `"z"` + `Modifiers: ui.ModCmd | ui.ModShift`）。焦点在 `TextInput`/`TextArea` 上时命令复用文本编辑路径：密码框会拒绝 Cut/Copy（返回 false），单行粘贴仍规范换行，Undo/Redo 与输入法提交历史保持一致。当焦点不在文本控件上时，仅 `MenuActionCopy` 与 `MenuActionSelectAll` 会在焦点对应的虚拟化数据容器（`List`/`Table`/`TableMulti`/`Tree`/`TreeMulti`）上生效：`Copy` 复制选区行文本（规则见[输入指南](/docs/input/#数据容器选区复制与全选)），`SelectAll` 仅在多选容器上全选当前可见行；其它动作或未满足条件时安全空转并返回 `false`。返回值由 `Engine.PerformMenuAction(action)` 提供。对带 `Action` 的内置编辑项，`Disabled` 是静态禁用前提并叠加 `CanPerformMenuAction` 动态校验；对自定义 `OnClick` 项可用 `MenuHandle(key).SetDisabled` 原地切换禁用态。

- **菜单项动态校验（`CanPerformMenuAction`）**：带 `Action` 的菜单项在打开菜单或匹配快捷键前由 AppKit 调用 `validateMenuItem:` 自动更新可用态：`Undo` 需有撤销历史、`Redo` 需有重做历史、`Cut`/`Copy` 需非密码框且选区非空、`Paste` 需剪贴板文本非空、`SelectAll` 在聚焦可编辑文本控件上可用；非文本焦点下 `Copy` 需数据容器已挂载剪贴板、容器未禁用且有行复制格式与选中行，`SelectAll` 需非空多选容器。也可直接调用 `eng.CanPerformMenuAction(action)` 做无副作用的可用性查询（`PerformMenuAction` 的路由语义保持不变）。

### 节点右键上下文菜单

`Node.ContextMenu` 在任意组件（容器、按钮、行、卡片、文本控件均可）上声明原生右键菜单，条目类型为 `ui.MenuItem`（`app` 包的 `app.MenuItem` 是它的类型别名，因此与 `App.SetMenu` 共用同一结构）：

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

- **命中与继承**：`ContextMenuAt` 与指针命中一样先在 `overlayLayer` 中按浮层层级顺序查找（因此 `Dialog`/`Popover` 内的 `.ContextMenu` 可命中），未命中浮层再回退到底层页面树；在命中的分支内，右键点落在子节点上时优先用子节点自身菜单，子节点未设置菜单（或未设置非空菜单）时沿祖先链使用最近一个提供菜单的节点。`Scroll` 视口裁剪外的内容不参与右键菜单查找；禁用节点本身不作为菜单来源。右键点击不会把焦点或选区移到落点行，所以菜单里带 `Action: ui.MenuActionCopy` 的内置复制项作用于当前焦点选区；需要按右键落点行操作时，用自定义 `OnClick` 闭包读取该行数据。`ContextMenuAt` 返回条目及嵌套子项的深拷贝，修改返回切片不会影响节点配置。
- **原生弹出与清理**：macOS 后端用 `KiteView.rightMouseDown:` 捕获右键事件，调用 `Engine.ContextMenuAt` 后用 `NSMenu popUpContextMenu:withEvent:forView:` 在原事件位置弹出。它不会走普通左键按下/点击路径，因此不会按下或点击底层控件。菜单以模态循环显示，关闭后临时回调 tag 与菜单对象立即清理；菜单项 `OnClick` 在主线程执行。
- **更新与测试**：右键菜单是当前声明时的静态快照；要更新 `Checked`、`Disabled` 或闭包捕获数据，请在状态变化后于 UI 线程重新调用 `.ContextMenu(newItems...)`，或用闭包在点击时读取最新 `Signal` 值（`Peek()` 或信号引用），而不是捕获旧的普通变量。原生菜单不进 `ui.Scene`，无窗口测试可断言 `Engine.ContextMenuAt(x, y)` 返回的条目：自定义项直接调用 `items[i].OnClick()` 验证行为，带内置 `Action` 的项通过 `Engine.CanPerformMenuAction` 与 `Engine.PerformMenuAction` 验证（与菜单呈现时的 `Action` 分发同源）。

### 原生警告弹窗

`Window.Alert` 通过 AppKit 原生 `NSAlert` 显示提示、警告或严重错误对话框。必须在主线程调用；在按钮 `OnClick`、菜单项 `OnClick` 或键盘回调里直接调用即可。它在 AppKit 的模态事件循环中阻塞到窗口关闭，返回所选按钮在 `opts.Buttons` 中的下标（`0` 是第一个按钮），取消或未选按钮关闭会话返回 `-1`；窗口已关闭、不可用或在非主线程调用时返回 `err != nil`。

```go
w := (*app.Window)(nil)

idx, err := w.Alert(app.AlertOptions{
	Title:   "保存更改？",
	Message: "关闭前是否保存对文档的修改？",
	Style:   app.AlertWarning,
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
win := (*app.Window)(nil)

ui.Button("导入图片…").OnClick(func() {
    paths, err := win.OpenFile(app.FileDialogOptions{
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

## 窗口生命周期、位置尺寸与 frame 持久化

- 位置与尺寸：`Window.Position()` / `SetPosition(x, y)` 使用**主屏左上原点**的屏幕点坐标（原生层自动与 AppKit Cocoa 左下原点互换）；`Config.Position`（`*Point`）指定初始位置（nil 默认居中），`Config.Center` 控制居中，`Config.Floating` 让窗口初始处于浮动置顶层级。`Size()` / `SetSize(w, h)` 返回与设置内容尺寸，`SetSize` 是 `Resize` 的别名并受 `MinWidth`/`MinHeight` 夹取。另有 `Center()`、`Minimize()`、`Zoom()`、`IsFullscreen()` / `SetFullscreen(bool)`（读取 `NSWindowStyleMaskFullScreen`，切换调用 `toggleFullScreen:`，全屏 Space 动画为异步，建议在已显示且上屏的窗口上调用）、`SetAlwaysOnTop(bool)` 与窗口级 `SetOpacity(alpha)`（夹取 `[0,1]`，区别于子树组透明度 `Node.Opacity`）。
- 显隐与焦点：`Show()`（`orderFront:` 提到前面但不激活应用）、`Hide()`（`orderOut:` 隐藏窗口，**不关闭窗口、不触发 `OnShouldClose`**）、`Focus()`（`makeKeyAndOrderFront:` 并聚焦内容视图）。
- `TerminateAfterLastWindowClosed`（`Config` 中 `*bool`，nil 默认 true 保持兼容）与 `App.SetTerminateAfterLastWindowClosed` 控制最后一个窗口关闭后是否终止进程。`Config.OnLastWindowClosed` 在最后一个窗口关闭时主线程回调。Dock 图标点击 reopen（`applicationShouldHandleReopen:hasVisibleWindows:`）时：若设置了 `Config.OnReopen` 则调用它（由应用显式决定重建还是显示主窗口），否则默认重显已有隐藏窗口并走标准 AppKit 恢复流程。
- 自动窗口 Tab：`DisableAutomaticWindowTabbing`（`*bool`，nil 默认 true 保持 Kite 既有禁用自动 Tab 的行为）控制 `NSWindow.setAllowsAutomaticWindowTabbing`。
- **可选 Metal GPU 渲染器（opt-in，当前 `main`）**：`SetMetalRenderer(enabled bool) bool` 在窗口主线程开启/关闭纯 purego `Metal` 渲染器（默认关闭，保持 CoreGraphics 绘制；非 macOS 平台恒返回 `false`）。返回 `true` 表示 Metal 已启用；开启失败返回 `false` 并保持原 CoreGraphics 绘制，个别含旋转/斜切状态下的 `OpClip`、非有限变换或异常状态栈的场景帧也会自动回退到 CoreGraphics 绘制而不产生半帧错误。开启期间鼠标/键盘事件与无障碍树仍由原窗口内容视图处理；与 `CVDisplayLink` 显示时钟协同工作。详见[性能指南 · P4](/docs/performance/)。该符号尚未随 `v1.5.0` 等旧 tag 发布。
- **Frame 持久化**：`SaveWindowFrame(path)` 仅用标准库 `encoding/json` 把窗口外框（Cocoa 左下屏幕点坐标，字段 `x`/`y`/`width`/`height`）写到调用方指定的确切路径（权限 `0600`）。框架**绝不自动创建目录、绝不写入 `~/Library` 等用户配置目录**，路径选择由应用负责。`RestoreWindowFrame(path)` 读取该 JSON：若保存的 frame 与当前任何 `NSScreen.visibleFrame` 都无交集（如外接显示器已拔出），自动回退居中到主可见屏并按屏幕尺寸与最小尺寸夹取；部分越界的窗口会被平移回可见框内。空路径、文件不存在（`errors.Is(err, os.ErrNotExist)` 可判）或非法 JSON 返回错误。

## 非阻塞 Sheet 与自定义表单弹窗

- **保留同步 API**：`Window.Alert`、`Window.OpenFile`、`Window.SaveFile` 继续使用 AppKit `runModal` 同步模态返回（适合简单启动脚本）。
- **非阻塞 Sheet（推荐在事件回调里使用）**：`Window.AlertSheet(opts)` 立即返回 `<-chan int`（容量 1），`Window.OpenFileSheet(opts)` / `Window.SaveFileSheet(opts)` 立即返回 `<-chan FileSheetResult`（容量 1）。它们在父窗口上附加 window-modal sheet，**不嵌套 `runModal`、不阻塞外层 Go 回调栈**（避免在菜单或点击回调中重入运行循环）。
  - `AlertSheet` 投递所选按钮下标（0 对应 `Buttons[0]`）或取消 `-1`，随后关闭通道。
  - 文件 sheet 投递一个 `FileSheetResult`（`Paths` 用于打开结果、`Path` 用于保存结果，用户取消时为空字符串/nil 切片且 `Err == nil`）后关闭通道；`OpenFileSheet` 多选结果在 `Paths` 中。通道中结果在原生 UI 完成回调后产生，在消费端如需更新 UI 信号可在读取后正常写入（同主线程事件上下文或切回主线程）。父窗口先关闭时，框架会自动收尾所有未结 sheet 并向其通道投递取消值、关闭通道，不悬挂 goroutine。

```go
// 在按钮点击回调中非阻塞弹出确认 Sheet：
w := (*app.Window)(nil)
statusSig := ui.NewSignal("")
ch, err := w.AlertSheet(app.AlertOptions{Title: "Delete item?", Buttons: []string{"Delete", "Cancel"}})
if err == nil {
	go func() {
		idx := <-ch // 外层事件回调立即返回，不嵌套 runModal
		if idx == 0 {
			// 注意从后台 goroutine 修改 UI 状态请通过窗口 Engine.Post 投递回主线程
			w.Engine().Post(func() { statusSig.Set("Deleted") })
		}
	}()
}
```
（`w` 为 `*app.Window`；后台 goroutine 不直接改 UI 状态，用 `w.Engine().Post` 投递回主线程。）

- **自定义内容表单弹窗 `Window.ShowFormModal(opts)`**：在子窗口中运行独立的 `ui.Engine` 子树，以 window-modal sheet 形式非阻塞呈现。弹窗内部包含 `opts.View` 构建的自定义表单控件，以及底部 Cancel / Confirm 按钮行；主题、CoreText 文本度量与系统剪贴板与父窗口共享。
  - 键盘规则：弹窗挂载时外层容器先获得焦点以接住键盘冒泡；`Escape` 始终以 `confirmed=false` 取消；`Enter`（未按 Shift）触发默认确认 `confirmed=true`；`Shift+Enter` 留给多行输入换行。Cancel/Confirm 按钮点击效果相同。
  - 关闭与清理：`OnClose(confirmed)` 恰好调用一次，`Done()` 缓冲通道收到同一个 bool 后关闭。子窗口关闭时自动调用子 `Engine.Close()`，沿 v0.1 `owner` 树统一释放弹窗内部的 `Signal` 订阅、`Effect` 与清理回调，不复制第二套生命周期。也可通过 `handle.Engine()` 拿子引擎在测试中驱动输入或焦点（macOS 原生窗口内 `KiteView` 的 IME `firstRectForCharacterRange` 候选窗定位同样生效）。

```go
w := (*app.Window)(nil)
titleSig := ui.NewSignal("")
name := ui.NewSignal("")
h, err := w.ShowFormModal(app.FormModalOptions{
	Title:        "Rename",
	ConfirmLabel: "Save",
	CancelLabel:  "Cancel",
	View: func() {
		ui.TextInput(name).Width(260).Height(30)
	},
	OnClose: func(confirmed bool) {
		if confirmed {
			w.Engine().Post(func() { titleSig.Set(name.Peek()) })
		}
	},
})
if err != nil {
	return // 处理非主线程或窗口已关闭等错误
}
_ = h // 也可通过 <-h.Done() 接收结果，或 h.Close() 以取消关闭
```

## 菜单栏状态项（StatusItem）与本地通知

- `App.NewStatusItem(opts)` 在 macOS 系统状态栏创建 `NSStatusItem`（须主线程）：`opts.Title` 显示文本（或 `opts.SymbolName` 指定 SF Symbol 图标，`Tooltip` 悬浮提示），`opts.Menus` 生成点击时弹出的原生 `NSMenu`（与主菜单共用 `MenuItem` 回调、`MenuAction`、`Checked`/`Disabled` 和快捷键机制）。`StatusItem.SetTitle` 改标题、`SetMenu` 原地替换菜单并清理旧 tag；`Close()` 幂等移除状态项并释放所有原生菜单回调 tag 与对象引用。核心不提供跨平台托盘抽象，也未在 v0.7 引入 `NSPopover` 内嵌引擎（先用原生菜单）。
- 本地通知使用 `UNUserNotificationCenter`（系统 UserNotifications 框架）：
  - **环境边界（重要）**：`UNUserNotificationCenter` 要求进程运行在带 `CFBundleIdentifier` 的 `.app` bundle 中。直接在未打包二进制（`go run`、`go test` 裸可执行文件）里访问 `currentNotificationCenter` 会触发系统异常。Kite 所有通知入口都先做环境守卫检查（`bundleIdentifier` 非空 + `bundlePath` 以 `.app` 结尾 + 框架与类可用），任一不满足立即返回匹配 `errors.Is(err, app.ErrNotificationsUnavailable)` 的错误，绝不触碰 `UNUserNotificationCenter`，不会抛异常或弹窗。
  - `App.NotificationAuthorizationStatus()` 异步查询当前授权状态，`App.RequestNotificationAuthorization()` 异步请求 Alert+Sound 权限，两者都返回缓冲通道并投递一个 `NotificationAuthResult`（含 `Status NotificationAuthStatus` 与 `Err`）后关闭。
  - `App.Notify(app.NotifyOptions{Title, Subtitle, Body})` 在已授权且打包环境就绪时提交本地通知请求并返回 `error`。发送真实可见通知需先用 `kite build` 打包为 `.app` 并确保用户授予通知权限；未打包环境只走错误返回分支，不会弹出测试通知。全局快捷键（Carbon EventHotKey）不属于 v0.7 范围。

## 常见陷阱

- **在 Show 分支里创建信号。** 分支重建时会重新执行构建函数，新信号会重置状态；状态应定义在视图函数外。
- **给 Show 外层设置内部排布样式。** `Show`/`Each` 布局透明，不把子项包进一个可设 `Gap`/`Pad` 的纵向盒子；需要分支内部间距或内边距时，在分支里显式创建 `Column()`/`Row()`。
- **在清理回调里创建新绑定。** `OnCleanup` 运行期间没有 active owner，非 nil 的再注册会 panic；清理回调只释放已有资源。
- **用普通变量代替信号。** 修改普通变量不会触发绑定或重绘。
- **忘记 `Notify`。** 就地修改切片/map 后调用 `Notify()`，或改用不可变值 + `Set`。
- **后台 goroutine 直接写 UI 或直接 `Set` 信号。** 当前主线程单线程模型下，UI 写入应与事件处理一样停留在主线程；后台 goroutine 用 `CurrentContext().Post(...)` 或 `Engine.Post(...)` 投递回所属窗口，跨窗口通信也走目标窗口的 `Context.Post`。
- **在非构建 goroutine 改信号触发分支重建。** `Show`/`Each`/`Dynamic` 的重建属于视图构造，跨 goroutine 触发会 panic；后台线程只负责把状态更新投递到主线程执行。
- **在 `Textf` 参数里直接写 `a.Get()` 期望自动响应。** `Textf` 的普通值参数会先求值一次；请用 `ui.Text(a.Get)` 或 `ui.Text(func() string { ... })`，或在 `Memo` 里组合后绑定。
