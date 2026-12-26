# 优先级 3 剩余项：数据容器 opt-in type-ahead 前缀跳转（List / Table / Tree）

> 状态: done
> task-id: data-typeahead-optin
> 基线: `main` `c924f14`（G8 冻结基线 **921**、公开导出 **921**、0 `Experimental:`；最新正式 tag 仍为 `v1.4.0`，不打新 tag）

## 背景与范围

前序审计定义的「优先级 3：小而确定的数据容器键盘增强」包含两项：
1. `PageUp`/`PageDown` 翻页 —— **已于 PR #38 合入 `main`**（`handleListKey` 支持 `max(1, contentRect.H/rowH - 1)` 步进、夹取与 Shift 扩选）。
2. **type-ahead 前缀跳转（opt-in，默认关闭）** —— 本批实现剩余这一半。

要求：不默认开启（避免干扰 Tree 折叠/快捷键、字母菜单快捷键与自定义按键）；G8 稳定冻结基线保持 **921** 不变；按仓库新增实验能力惯例将唯一新增公开链式方法 `(*Node).Typeahead(on ...bool) *Node` 标为 `Experimental:`（进入 `api.mdx` 实验区，总导出 **921 → 922**，`Experimental:` **0 → 1**，G8 **921** 不变，`api-freeze.json` 不动）。

## 设计契约

1. **公开 API（唯一新增符号，GoDoc 首行 `Experimental:`）**：
   `func (n *Node) Typeahead(on ...bool) *Node`
   - `on` 缺省为 `true`（与 `Selectable`/`ScrollbarAutoHide` 一致）；显式 `false` 关闭并清空该列表残留的 typeahead 缓冲。
   - 支持直接链在 `List` 上，或链在 `Table`/`TableMulti`/`Tree`/`TreeMulti` 外层节点上（经既有 `n.inter.innerList` 转发到内层虚拟 List，与 `CopyText` 转发方式一致）；其它类型节点安全 no-op 返回原节点。
2. **行标签来源**：复用列表既有的行文本解析 `rowCopyTextFunc()`（`.CopyText` 自定义优先，否则组件默认：`string` List 的元素本身、Table 各列 `Value` 以 `\t` 连接文本（前缀天然匹配首列）、Tree 的 `label`；非 `string` List 未设 `CopyText` 时回退 `fmt.Sprint(item)`）。
3. **键盘分发与交互规则（`ls.handleListKey` 内聚实现，`engine.go` 已有 `kindScroll` 分支直接覆盖四类组件）**：
   - 仅当 `ls.typeahead` 为 true、列表非禁用且有行、`ev.Key == ""`、`ev.Text` 为非空白可打印文本、且不含 `ModCmd`/`ModCtrl`/`ModAlt`（`Shift` 允许）时处理；否则返回 `false` 不拦截（`Cmd+C` 复制、快捷键、方向/翻页/折叠键均不受影响）。
   - 前缀窗口与缓冲复用 `Engine` 既有非导出 `typeaheadNode`/`typeaheadBuf`/`typeaheadAt`、`clearTypeahead` 与常量 `selectTypeaheadTimeout`（700ms，虚拟时钟 `e.now()` 可确定性推进）：与 `Select` 相同语义——700ms 内不同字符扩展多字符前缀（大小写不敏感、从当前选中下一项起环绕查找），连续相同字符退化为单字符前缀循环切换匹配项，超时或切换焦点后开新缓冲；无匹配保持当前选择并清空缓冲，下一次按键从全新前缀开始。
   - 命中时选中目标可见行（多选列表收成单选该项、清空范围选中并更新 `anchor`），复用抽出的 `commitListKeyboardSelection(next, shiftExtend)`（原 `handleListKey` 选中尾部原样提取）保证 `Selection`/`selected` 外部信号、`selectedSet`、ensure-visible 滚动、滚动条 reveal 与 `onSelectionChange` 行为与 `Up`/`Down` 完全一致。
   - 任何命名按键（`ev.Key != ""`，如 `Up`/`Down`/`PageUp`/`PageDown`/`Home`/`End`/`Enter`）在 `handleListKey` 内先清该列表 typeahead 缓冲；`Tree` 的 `Left`/`Right` 由外层 `OnKey` 消费，在其中同样清缓冲。
4. **Dogfooding**：RepoLens 左侧分支 `Tree`（`Key("rl-refs-tree")`）开启 `.Typeahead(true)`，按分支/标签名前缀直接跳转引用树高亮并触发既有 `treeSelectedSig` 选择同步。

## 测试与证据计划（TDD + 破坏性变异）

- `ui/list_typeahead_test.go`：
  - 默认关闭时不响应字母键；开启后单字符大小写循环、多字符前缀、超时重置、无匹配清空缓冲后续新前缀、Up 方向键清缓冲、修饰键忽略与 `Cmd+C` 复制不受干扰、CJK 提交文本跳转。
  - 60 行虚拟列表跳转命中未挂载的第 42 行并 ensure-visible（行进入 `Texts()`）、多选列表 typeahead 收拢为单选、禁用列表忽略、非 string 行用 `CopyText` 作为匹配文本、`.Typeahead(false)` 关闭。
  - `Table` 与 `Tree` 外层 `.Typeahead(true)` 转发与外部 `selected` 信号同步；`Tree` 折叠隐藏行不参与匹配（`ExpandAll` 后可见则可匹配）；`Tree` 的 `Left`/`Right` 展开折叠行为不被 typeahead 抢占。
- `apps/repolens/internal/appui/typeahead_test.go`：真实 git 仓库夹具下分支树 `.Typeahead(true)` 键盘前缀跳转 `local:main` / `local:feature-a` 并同步 `treeSelectedSig`。
- 破坏性变异：至少 2 组（如忽略多字符缓冲拼接只做单字符匹配、禁用 `Typeahead` 开关判断让默认关闭也生效）确认测试变红后恢复复跑。
- G8 / 文档 / 门禁：重生成 `api.mdx`；同步 `list.md`、`table.md`、`tree.md`、`input.md`（键盘表如适用）、`custom-components.md` 或 `stability.md`（未发布增量小节 + 证据矩阵行，更新第 18 行实验区当前描述）、`AGENTS.md` 尾部、`README.md`；跑完整 `doc:check` 与 CI 对齐的 Go 门禁（G8 **921** 不变、总导出 **922**、Experimental **1**）。
