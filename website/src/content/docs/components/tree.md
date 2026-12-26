---
title: Tree 树形视图
description: 拍平可见节点的虚拟化树：展开/收起、缩进、三角开关、方向键导航与 key 选中。
---

`Tree` 把层级数据按当前展开状态拍平成先序可见行，由内嵌虚拟 `List` 渲染，因此即使数据量大也只挂载可见窗口与 overscan 行。`Tree`、`TreeMulti`、`ExpandAll`/`CollapseAll` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）；无障碍角色沿用 List 的 `AXList`/`AXRow`。

[页面 API 源码（ui/tree.go）](https://github.com/amuluze/kite/blob/main/ui/tree.go)

## 示例

### 文件目录树

```go
type Node struct {
	ID    string
	Name  string
	Kids  []Node
}
nodes := []Node{{
	ID: "src", Name: "src",
	Kids: []Node{{ID: "src/main.go", Name: "main.go"}},
}}
sel := ui.NewSignal("")

ui.Tree(nodes, func(n Node) []Node { return n.Kids },
	func(n Node) string { return n.ID }, func(n Node) string { return n.Name }, sel).
	Width(260).Height(240)
```

## 展开与行布局

- **初始状态与展开状态**：所有节点初始收起；展开状态按 `key` 保存在组件内部，切换分支或重排后同一 key 的展开记忆随组件存活期保留。`ExpandAll()` 展开所有可达非叶节点，`CollapseAll()` 收起全部节点；两者只对 Tree 生效，其它节点与 `nil` 调用安全返回原节点。
- **行内结构**：从左到右为 `depth × 16 pt` 非弹性缩进、`20 pt` disclosure 区（有子节点时为可点击的三角按钮，无子节点时为同宽占位）以及占满剩余宽度的标签 `Text`（`Grow(1)`，超宽单行 `…` 省略）。缩进块与占位块显式关闭 flex grow，因此不同长度的文本标签在同一深度下始终左对齐。展开态三角朝下、收起态朝右。
- **拍平与数据更新**：支持 `roots` 为 `ListValue[T]`（切片、函数、Signal 或 Memo），`childrenOf` 提供子节点（为 `nil` 时全部视为叶子），`label` 提供显示文字（`nil` 显示空串）。`key` 提取唯一 key（`nil` 时构造 panic）。若数据中存在环（子列表指回祖先 key），拍平跳过指向当前祖先的边以避免死循环。

## 鼠标与键盘导航

| 操作 | 行为 |
| --- | --- |
| 点击 disclosure 三角按钮 | 切换该节点展开/收起，**不改变当前选中项**，操作后焦点回到 Tree 的 List 容器便于继续键盘操作。 |
| 点击行标签/空白区 | 由 List 选中该行并更新 `selected` 对应 key，不改变展开状态。 |
| `Up` / `Down` / `Home` / `End` / `PageUp` / `PageDown` | 复用 List 行移动选中（翻页按视口行数减 1 步进）、更新 `selected` 并自动 `EnsureVisible` 滚动露出。 |
| 开启 `.Typeahead(true)` 后的字符输入（`Experimental:`） | 默认关闭；开启后在当前可见展开行中按 `label`（或 `CopyText` 覆盖文本）做 700ms 前缀跳转并更新 `selected`（折叠隐藏的子节点不参与匹配，`ExpandAll` 后可见则可命中）；`Left`/`Right` 展开/收起与方向/翻页键照常生效并清空前缀缓冲。 |
| `Left` | 当前行是已展开父节点时收起它并保持选中该父行；否则（已折叠或叶子）选中其可见父行。 |
| `Right` | 当前行是未展开父节点时展开它并保持选中；已展开且有子节点时选中第一个可见子行。 |

## 选择信号与无障碍

- **选择同步**：`selected` 为 `*Signal[K]`（可传 `nil` 只做内部高亮）。外部写入 `selected.Set(k)`：若 `k` 当前在可见行中则选中并滚入视口；若 `k` 当前因折叠而不可见或不存在，只清除行高亮而**不改写** `selected` 信号的值。
- **行选区复制**：当内层 List（或行内非文本子节点）获得焦点时，`Cmd/Ctrl+C` 或 `MenuActionCopy` 把当前内部高亮的可见行按可见顺序以 `\n` 拼接写入剪贴板；默认行文本为 `label(item)`，可在 Tree 外层节点调用 `.CopyText(func(T) string)` 覆盖（已纳入 G8）。`TreeMulti` 同理复制全部内部高亮的可见行（折叠隐藏的行不在内部高亮内，即使其 key 仍保留在外部 `selected` 信号中）。焦点在 `TextInput`/`TextArea` 或已有文本选区的可拖选 `Text` 上时让位于文本自身复制。完整规则见[输入指南](/docs/input/#数据容器选区复制与全选)。
- **行高与外层尺寸**：默认行高取 `Metrics.RowHeight`；在 Tree 外层调用 `.RowHeight(h)` 会转发给内层 List 并返回外层 Tree 节点。外层为 Auto 高度时使用 List 的自然高度上限，建议使用 `.Height` 或 `.Fill()` 给定视口高度。
- **无障碍与生命周期**：行通过内嵌 List 的 `AXList`/`AXRow` 暴露 `AXSelected` 与 1 起的位置/总数（原生桥中 `AXRow` 作为所属 `AXList` 的子元素嵌套且 `accessibilityParent` 回指列表；不含层级 depth 属性，后续版本再演进 `AXOutline` 映射）。Tree 随 `Show` 分支移除时，所有行 owner、展开重建订阅和选择桥接 Effect 一并释放。

## 多选树 TreeMulti

`TreeMulti(roots, childrenOf, key, label, selected)` 是 `Tree` 的多选变体：视觉、展开/收起、虚拟化、循环保护、键盘导航与 `ExpandAll`/`CollapseAll` 与 `Tree` 相同，`selected` 改为 `*Signal[[]K]`。

- **选择手势**：普通点击选中该行（替换当前选区）并设为活动行；`Cmd/Ctrl+Click` 切换该行；`Shift+Click` 从锚点到该行按可见行范围选择；`Shift+Up`/`Shift+Down` 扩展活动范围。点击展开三角只切换展开，不改变选区。
- **信号同步**：用户交互后把当前可见选中行的 key 按可见行顺序（去重）写回 `selected`；外部写入 `[]K` 会高亮匹配的可见行（忽略未知或重复 key），活动行移到第一个命中的可见行。折叠或 `roots` 更新导致选中行不可见时只移除内部高亮与选区，**不改写外部 `selected`**（与 `Tree` 单选一致）。`selected` 为 `nil` 时仅维护内部选区。
- **键盘**：`Up`/`Down`/`Home`/`End`/`PageUp`/`PageDown` 移动活动行并按 List 多选语义更新选区（Shift 扩展范围）；`Left`/`Right` 与 `Tree` 相同地收起/展开或进入父/子行。

```go
import "slices"

type Branch struct {
	Name string
}
selected := ui.NewSignalFunc[[]string](nil, slices.Equal)
ui.TreeMulti(
	[]Branch{{Name: "main"}, {Name: "feature/demo"}, {Name: "fix/bug"}},
	func(Branch) []Branch { return nil },
	func(b Branch) string { return b.Name },
	func(b Branch) string { return b.Name },
	selected,
).RowHeight(28)
```

## API

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| Tree | `func Tree[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[K]) *Node` | 创建虚拟化可展开树视图。 |
| TreeMulti | `func TreeMulti[T any, K comparable, V ListValue[T]](roots V, childrenOf func(T) []T, key func(T) K, label func(T) string, selected *Signal[[]K]) *Node` | 创建多选虚拟化树视图（普通点击/Cmd 切换/Shift 范围）。 |
| ExpandAll | `func (n *Node) ExpandAll() *Node` | 展开所有可达非叶节点（Tree 与 TreeMulti）。 |
| CollapseAll | `func (n *Node) CollapseAll() *Node` | 收起全部节点（Tree 与 TreeMulti）。 |
| RowHeight | `func (n *Node) RowHeight(h float64) *Node` | 设置固定行高（转发内层 List 并返回外层节点）。 |
| CopyText | `func (n *Node) CopyText(fn any) *Node` | 设置行复制文本格式（传 `func(T) string`，`T` 为 Tree 的业务节点类型而非内部可见行包装；`nil` 恢复 `label`；已纳入 G8 稳定基线）。 |

## 相关组件

- [List 虚拟列表](/components/list/)
- [Table 表格](/components/table/)
- [Splitter 分栏容器](/components/splitter/)
