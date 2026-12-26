---
title: Table 表格
description: 基于虚拟 List 的多列表格：按权重分列、可排序表头、固定行高与按 key 选中。
---

`Table` 用固定高度的表头与内嵌虚拟 `List` 组合成多列表格，适合几十到数万行的数据浏览。它按 `Weight` 比例分配列宽，按行 key 跟踪选中项，排序通过不修改调用方数据的方式完成。`Table`、`TableColumn`、`TableSort` 已纳入 G8 稳定 API 基线（随 `v1.3.0` 正式生效）；`TableMulti`（多选变体）与行复制格式自定义 `.CopyText(...)` 在 `v1.4.0` 之后的 `main` 引入并经 RepoLens 多选复制 dogfooding 后也已纳入 G8 稳定基线（`main` G8 921，未打新 tag；`v1.4.0` tag 中不含这两个符号）。

[页面 API 源码（ui/table.go）](https://github.com/amuluze/kite/blob/main/ui/table.go)

## 示例

### 带数值排序的多列表格

```go
import "strconv"

type Package struct {
	Name  string
	Lines int
}
items := []Package{{"ui", 210}, {"bundle", 340}, {"update", 290}}
selected := ui.NewSignal("ui")
cols := []ui.TableColumn[Package]{
	{Title: "Package", Weight: 2, Sortable: true, Value: func(p Package) string { return p.Name }},
	{Title: "Lines", Weight: 1, Sortable: true, Value: func(p Package) string {
		return strconv.Itoa(p.Lines)
	}, Less: func(a, b Package) bool { return a.Lines < b.Lines }},
}

ui.Table(cols, items, func(p Package) string { return p.Name }, selected).Width(420).Height(180)
```

## 列宽、表头与排序

- **列宽公式**：`Weight <= 0` 按 `1` 计算；各列外框宽度为内容宽度乘以 `weight_i / Σweight`，均匀铺满 Table 宽度（表头与行内单元格使用同一比例与左右各 8 pt 内边距，垂直分隔线按列边界绘制）。`Table` 是纵向 `Column` 容器：表头固定高度 `ControlHeight`（默认 28 pt）、不可收缩，下面内嵌 `List` 填充剩余高度；Table 外层 `Height` 为 Auto 时内嵌 List 的自然高度规则同 `List`（`min(内容高, 240)`），数据表格建议显式 `.Height` 或 `.Fill()`。
- **单元格渲染**：每列文本来自 `col.Value(item)`（`Value == nil` 时显示空串），字号为正文 `FontSizeBody`，单行显示；超出列宽时以 `…` 省略并通过裁剪避免溢出到相邻列。
- **排序规则**：只有 `Sortable == true` 的列响应表头点击：首次点击切到该列升序，再次点击同一列切换降序（**不会取消排序**）。比较规则为 `col.Less` 非空时按 `Less`（降序交换参数且保持稳定排序），否则按 `Value` 字符串字典序稳定排序。表头当前排序列绘制 `↑`（升序）或 `↓`（降序）箭头。表头文字使用 `FontSizeCaption` 与 `WeightMedium`、颜色 `Muted`。
- **`TableSort`**：编程设置排序列与方向（`descending` 省略为 `false`）。与表头点击不同，`TableSort` 对任意合法列索引生效（**忽略 `Sortable` 标志**）；越界列号、非 Table 节点与 `nil` 接收者均安全忽略。

## 列宽拖拽（Resizable）

- **启用方式**：`TableColumn[T]` 上的 `Resizable: true` 开启该列的**右边界**拖拽；`MinWidth` 设该列最小像素宽度（`<=0` 默认 48）。最后一列没有右邻列，不参与拖拽。
- **交互**：在表头中拖拽某可调列右边界（±4 pt 命中区）时按像素位移调整该列与右邻列权重（两者之和保持不变，其余列像素宽度不变），夹取保证两列各自不小于 `MinWidth`；拖拽期间指针捕获，即使移出表头仍持续更新，释放结束。命中边界时不会触发该列排序点击；非边界点击仍按 `Sortable` 规则排序。
- **状态**：列宽比例保存在 Table 内部（不修改调用方传入的 `columns` 切片），排序、选中、数据替换与滚动后保持；`Resizable` 默认 `false` 时行为与无拖拽表完全一致。

```go
rows := []string{"main", "feature/demo"}
selected := ui.NewSignal("")
ui.Table([]ui.TableColumn[string]{
	{Title: "名称", Weight: 2, Resizable: true, MinWidth: 120, Value: func(s string) string { return s }, Sortable: true},
	{Title: "备注", Weight: 1, Resizable: true, MinWidth: 80, Value: func(s string) string { return s }},
}, rows, func(s string) string { return s }, selected).Key("branches-table")
```

## 选择与虚拟化

- **按 key 选择**：`key` 提取行唯一 key（不可为 `nil`，否则构造时 panic），`selected` 是 `*Signal[K]`（可传 `nil` 仅做内部行高亮）。点击行或在内层 `List` 获得焦点时按 `Up`/`Down`/`Home`/`End`/`PageUp`/`PageDown`（按视口行数减 1 翻页，首尾夹取）移动选中行，会把该行 key 写入 `selected`；外部写入 `selected.Set(k)` 会把高亮移到对应行并自动 `EnsureVisible` 滚入视口。
- **跨排序保持与 key 消失**：排序或源数据重排时，选中状态映射到**同一个 key 的新行号**而不是旧行号。当 `selected` 对应的 key 从数据中消失时，表格只清除行高亮，**不改写外部 `selected` 信号**。
- **行高与多选**：默认行高取构造时的 `Metrics.RowHeight`；链式 `.RowHeight(h)` 会转发给内层 List，并返回**外层 Table 节点**本身以便继续链式调用。`Table` 为单选（未启用内层 List 的 `MultiSelect`）；多选使用 [`TableMulti`](#多选表格-tablemulti)（已纳入 G8）。通用行选区复制与全选规则见[输入指南 · 数据容器选区复制](/docs/input/#数据容器选区复制与全选)。
- **无障碍**：内嵌 List 以 `AXList`/`AXRow` 暴露可见行，行携带 `AXSelected`、`PosInSet` 与 `SetSize`（数据刷新或过滤后的位置均按当前可见序计算）。源数据更新接收 `[]T`、`*Signal[[]T]`、`*Memo[[]T]`、`func() []T`（`ListValue[T]`），传入切片始终只读拷贝。

## 多选表格 TableMulti

`TableMulti(columns, items, key, selected)` 与 `Table` 共用同一套表头、列宽（`Weight`/`Resizable`/`MinWidth`）、排序（含 `.TableSort`）与虚拟化实现（内部共用 `newTable` 控制器），差异仅在选中模型：`selected` 为 `*Signal[[]K]`（可传 `nil` 仅做内部选区）。

- **选择手势与键盘**：普通点击替换选区；`Cmd/Ctrl+Click` 切换该行且不移动锚点；`Shift+Click` 选锚点到目标行的闭区间；`Up`/`Down`/`Home`/`End`/`PageUp`/`PageDown` 移动活动光标（`Shift` 从锚点扩展范围）；`Cmd/Ctrl+A` 或 `MenuActionSelectAll` 选中当前全部可见行。表头拖拽调宽与点击排序手势与 `Table` 完全一致。`Table` 与 `TableMulti` 外层节点均支持 `.Typeahead(true)`（`Experimental:`，默认关闭）开启可见行前缀跳转（匹配文本取 `CopyText` 覆盖或默认各列 `Value` 文本，前缀自然落在首列），跳转后按单选更新选中并同步 `selected`（多选表光标移动并收拢选中行键集合）。
- **信号同步与排序重排**：用户交互后把选中的 key 按**当前显示（含排序后）顺序**去重写回 `selected`；重排排序不会丢失已选 key，只会按新顺序更新内部高亮索引。外部 `selected.Set(...)` 高亮匹配的可见行并把活动光标放到第一个可见命中行（忽略未知/重复 key）；当行从数据中移除时只裁剪内部高亮，**不改写外部 `selected`**。行选区复制时输出的是内部高亮对应的可见行（按当前显示顺序）。

```go
import (
	"slices"
	"strconv"
)

type BranchRow struct {
	Name  string
	Ahead int
}
branches := []BranchRow{{Name: "main", Ahead: 0}, {Name: "feat/ui", Ahead: 3}, {Name: "fix/scroll", Ahead: 1}}
selectedKeys := ui.NewSignalFunc[[]string](nil, slices.Equal)
branchCols := []ui.TableColumn[BranchRow]{
	{Title: "分支", Weight: 2, Sortable: true, Value: func(r BranchRow) string { return r.Name }},
	{Title: "领先提交", Weight: 1, Sortable: true, Value: func(r BranchRow) string { return strconv.Itoa(r.Ahead) }},
}

ui.TableMulti(branchCols, branches, func(r BranchRow) string { return r.Name }, selectedKeys).
	CopyText(func(r BranchRow) string { return r.Name + "\t" + strconv.Itoa(r.Ahead) }).
	Height(180).Width(360)
```

## API

### 类型与构造函数

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| TableColumn | `type TableColumn[T any] struct { Title string; Weight float64; Value func(T) string; Less func(a, b T) bool; Sortable bool; Resizable bool; MinWidth float64 }` | 列描述：标题、相对宽度权重、取值函数、自定义升序比较器、表头可排序标志与列宽拖拽（`Resizable`/`MinWidth`）配置。 |
| Table | `func Table[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[K]) *Node` | 创建按权重分列、可排序与 key 单选的虚拟表格。 |
| TableMulti | `func TableMulti[T any, K comparable, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[[]K]) *Node` | 创建多选虚拟表格（`selected` 为 `[]K` 绑定信号，可传 nil；已纳入 G8 稳定基线，`main` G8 921）。 |

### 方法

| 名称 | 签名 | 说明 |
| --- | --- | --- |
| TableSort | `func (n *Node) TableSort(column int, descending ...bool) *Node` | 编程设置排序列与升降序（不受 `Sortable` 限制，越界忽略；`Table` 与 `TableMulti` 均支持）。 |
| CopyText | `func (n *Node) CopyText(fn any) *Node` | 设置行复制文本格式（传 `func(T) string` 覆盖默认列值 TSV，`nil` 恢复默认；已纳入 G8 稳定基线）。 |
| RowHeight | `func (n *Node) RowHeight(h float64) *Node` | 设置固定行高（转发给内层虚拟 List 并返回外层节点）。 |

## 相关组件

- [List 虚拟列表](/components/list/)
- [Tree 树](/components/tree/)
- [Splitter 分栏容器](/components/splitter/)
