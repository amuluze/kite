---
title: "Each 动态列表"
description: "按 key 复用列表行；列表变化时保留未变行、重建变化行并释放移除行的绑定。"
---

`Each(items, key, row)` 根据列表创建一组行，返回布局透明的动态片段。行内节点直接参与最近的非动态父容器（`Column`/`Row`/`Scroll`/`HorizontalScroll` 等）的排列方向与 `Gap`。`items` 可以是切片、`func() []T`、`*Signal[[]T]` 或 `*Memo[[]T]`；`key` 为每一行生成稳定 key，`row` 只在新行或同 key 但 item 变化的行上运行。条目 `T` 必须是可比较类型，列表变化按 key 与 `==` 判断保留、重建或移除。

[页面 API 源码（ui/each.go）](https://github.com/amuluze/kite/blob/main/ui/each.go)

## 示例

### 增删改与顺序

```go
type Todo struct {
	ID    int
	Title string
}

todos := ui.NewSignalFunc([]Todo{{ID: 1, Title: "Milk"}}, slices.Equal)

ui.Column().Gap(8).Children(func() {
	ui.Each(todos, func(t Todo) int { return t.ID }, func(t Todo) {
		ui.Row().Key(fmt.Sprintf("todo-%d", t.ID)).Children(func() {
			ui.Text(t.Title)
		})
	})
})
```

`todos.Set` 为新的列表时，未变化的 key（item 也相等）保留原节点与焦点；同 key 的 item 变化会重建该行；被移除的行会从树中摘除并释放行内绑定。

### 由信号派生列表

`items` 传函数时，函数内读取的信号会被追踪：

```go
filter := ui.NewSignal(true)
items := []string{"Alpha", "Beta", "Gamma"}

ui.Column().Children(func() {
	ui.Each(func() []string {
		if filter.Get() {
			return items
		}
		return items[:1]
	}, func(s string) string { return s }, func(s string) {
		ui.Text(s)
	})
})
```

## 行为与边界

- 每行的构建作用域拥有独立的 owner：行内 Effect、Memo、`OnCleanup` 与绑定随该行移除或父容器销毁而释放。
- 行节点（包括一行回调创建的多个根节点）按列表顺序拼入最近非动态父容器的布局序列，主轴方向与 `Gap` 由父容器决定。需要一行内部横向排列多个控件时，用 `Row()` 包裹该行；需要纵向列表用 `Column()` 或垂直 `Scroll()` 作父容器，横向列表用 `Row()` 或 `HorizontalScroll()`。
- 返回的 Each 节点 `.Bounds()` 为当前全部行节点的并集矩形（列表为空时为零值矩形）。若希望一组行在父 `Row` 中仍作为单独一个纵向块排列，请在 `Each` 外层显式包一层 `Column()`，或在 `row` 内用 `Column()` 包裹。
- 列表切片本身若放入信号，请使用 `ui.NewSignalFunc(initial, slices.Equal)`，因为切片不可用 `==` 比较。
- `T` 必须可比较；含切片/映射的条目请使用指针或不含不可比较字段的记录类型。

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Each | `func Each[T comparable, K comparable, V ListValue[T]](items V, key func(T) K, row func(T)) *Node` | 创建键控动态列表容器；支持切片、函数、Signal 与 Memo。 |

## 相关组件

- [Show 条件渲染](/components/show/)
- [Column 列](/components/column/)
- [Row 行](/components/row/)
- 键控列表与 `Reconcile` 行复用说明见 [编程模型](/docs/programming-model/)
- 万行级大规模列表（只挂载窗口行、固定行高虚拟化、`row.Item()` 信号更新）请改用 [List 虚拟列表](/components/list/)：`Each` 挂载全部行且同 key 的 item 值变化会重建该行，`List` 只挂载窗口行且同 key 复用行 owner、仅更新 `row.Index()`/`row.Item()` 信号（`List` 的 `T` 也不要求 comparable，`Each` 的 `T` 仍为 `comparable`）。
