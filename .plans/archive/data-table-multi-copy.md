# 第一批数据控件包：TableMulti、行选区复制与原生菜单联动

> 状态: done（2026-12-26 完成 TableMulti、行选区复制/全选、ContextMenuAt 浮层命中修复、RepoLens dogfooding 与文档同步；本地全量 Go 门禁与完整 npm run doc:check 均退出 0，随分支 feat/data-table-multi-copy 的 PR 合入 main，合并 PR 号与 squash 提交见 GitHub 记录）
> task-id: data-table-multi-copy
> 基线: `main` `2d287ecf2922f0bcd0571a09c4d796d56a7ef6fb`（`v1.4.0` 已发布，tag 对应 `b0f0643`；`main` G8 基线 916，全部 916 个既有公开符号均在 G8 内）

## 目标与范围

按用户批准的「第一批数据控件包」实施（不发布 `v1.5.0`、不打 tag）：

1. **Table 多选**：新增 `TableMulti[T, K, V ListValue[T]](columns []TableColumn[T], items V, key func(T) K, selected *Signal[[]K]) *Node`（`Experimental:` 起步，与 `TreeMulti` 首次引入时的节奏一致）。内部与 `Table` 共用 `newTable(..., singleSel, multiSel, multi)` 实现（表头、列宽 `Weight`/`Resizable`/`MinWidth`、排序 `TableSort` 完全同源）。
   - 交互语义对齐 `TreeMulti` 与 `List.MultiSelect(true)`：普通点击替换选区；Cmd/Ctrl+Click 切换单行（不清锚点）；Shift+Click 选锚点到目标行范围；Up/Down/Home/End（Shift 扩展）；新增多选态 `Cmd/Ctrl+A` 全选当前可见行；表头排序重排后保持按 key 选中与光标，写回 `selected` 为当前显示顺序去重后的 key；`selected == nil` 仅内部选区；外部写入 `selected` 高亮存在的可见行并设光标；行消失只裁剪内部高亮、不回写清空外部 `selected`（沿用 `TreeMulti` 契约）。
2. **三类数据容器行选区复制**（`List`、`Table`/`TableMulti`、`Tree`/`TreeMulti`，统一走内部 List 的 `listState` 按 `selectedIndices` 当前视觉顺序以 `\n` 拼接行文本）：
   - 默认行文本：`Table`/`TableMulti` 用各列 `Value(row)` 以 `\t` 拼接（`Value == nil` 输出空字段以保持列对齐）；`Tree`/`TreeMulti` 用 `label(item)`；`List` 对元素底层类型为 `string` 时直接用元素本身。
   - 新增 `(*Node).CopyText(fn any) *Node`（`Experimental:`）：传 `func(T) string` 自定义行文本，传 `nil` 恢复默认（`List` 非 string 默认恢复为无复制提供器）；在 `Table`/`Tree` 外层包装节点调用时转发到内部 List；错误类型忽略不 panic。
   - `List` 非 string 类型若未调用 `.CopyText`，视为未配置行复制（不输出 `fmt.Sprint` 结构体垃圾文本）。
   - **键盘 `Cmd/Ctrl+C`**：在 `Engine.HandleKey` 非文本控件分支（不拦截 `TextInput`/`TextArea`；若焦点是可拖选 `Text`/`Wrap` 且自身有非空文本选区则让 `staticKey` 处理）沿焦点向上找最近的数据 List 容器，写入 `e.clipboard`（经 `e.clipboard.WriteText`）。
   - **菜单动作**：`PerformMenuAction`/`CanPerformMenuAction` 支持非文本焦点下数据容器的 `MenuActionCopy` 与多选容器的 `MenuActionSelectAll`（`Cmd/Ctrl+A` 键盘同样支持多选列表/树/表格）；因此主菜单 Edit、AppKit `copy:`/`selectAll:` selector 以及 `Node.ContextMenu`/`App.SetMenu` 中 `MenuItem{Action: ui.MenuActionCopy}` 自动可用。文本控件既有菜单动作行为逐字保留。
   - 容器 `effectiveDisabled()`、无选中行、未配置行复制提供器或未挂载剪贴板时不复制，`CanPerformMenuAction` 返回 `false`。
   - **右键不改变选区**：`HandleMouseDownWithMods` 对 `button != 0` 保持现状不消费；右键菜单 `MenuActionCopy` 作用于现有选区（写入文档避免误解）。
3. **RepoLens dogfooding**：给 RepoLens 清理本地分支 Dialog 内的 `TreeMulti`（`view.go` `rl-cleanup-tree`）添加右键菜单项 `复制选中分支名`（`Action: ui.MenuActionCopy`、`Shortcut: "C"`、`Modifiers: ui.ModCmd`），在 `view_test.go` 用 `NewTester` + `SetClipboard` 做真实视图集成断言。
4. **顺手修两处文档口径**（已获用户批准）：`README.md` 滚动边界把「无惯性」澄清为「无自绘橡皮筋回弹与鼠标滚轮物理惯性（触控板原生 `momentumPhase` 惯性尾抑制已支持）」；`real-app.md` 把 `Monospace`「并于 `main` 从实验区转正」改为「已于 `v1.4.0` 转正」。
5. **G8 与文档门禁**：G8 基线保持 **916** 不变（两个新增符号均标 `Experimental:`，自动单列进 `api.mdx` 实验区）；`node scripts/generate-api-reference.mjs` 重生成 `api.mdx`；同步 `table.md`、`list.md`、`tree.md`（含 `## API` 表）、`input.md`（键盘快捷键/菜单动作表）、`real-app.md`、`README.md`，必要时同步 `stability.md` 实验区说明；完整验证后归档 Plan 至 `.plans/archive/`（正文引用旧路径同步清理）。

## 非目标

- 不做类型查找（type-ahead）、不做 `Table` 列拖拽重排、不改右键点击选中逻辑、不做滚动橡皮筋或 `RichText` 拖选（属于后续批次）。
- 不改动既有 `Table`/`Tree`/`TreeMulti` 的单选/多选选中语义与签名，不改动文本输入控件复制/剪贴板语义，不碰 AppKit 原生后端文件（除非纯文档同步）。

## 实施顺序（TDD）

1. 先写 `ui/table_multi_test.go` 与 `ui/data_copy_test.go`（使用 `NewTester`、`ClickWithMods`、`PressWithMods`、假 `Clipboard`），运行确认 RED（`TableMulti`/`CopyText` 未定义导致编译失败）。
2. `ui/list.go`：`listState` 增加 `copyRowDefault`/`copyRowCustom`、`copySelectionText() (string, bool)`、`canSelectAll()`/`selectAllRows()` 等内部能力；`handleListKey` 在多选态支持 `Cmd/Ctrl+A`。
3. `ui/table.go`：拆出内部 `newTable` 并让 `Table` 与 `TableMulti` 共用；`Table` 默认 TSV 复制闭包注入内部 `listState`；`(*Node).CopyText` 实现在 `ui/list.go`（覆盖直接 List 节点与 `innerList` 转发）。
4. `ui/tree.go`：`newTree` 给内部 `listState` 注入默认 `labelOf` 行文本（多选与单选均可复制）。
5. `ui/engine.go` 与 `ui/menu_action.go`：`HandleKey` 非文本分支支持 `Cmd/Ctrl+C` 行复制；`PerformMenuAction`/`CanPerformMenuAction` 非文本分支支持 `MenuActionCopy` 与多选 `MenuActionSelectAll`；同步更新 `ui/menu.go` 常量注释。
6. 跑 `ui` 与相关根包测试转 GREEN；做破坏性自检（临时改错复制分隔符或忽略修饰键确认测试变红后恢复，或针对关键断言核对其能区分错误实现）；接入 RepoLens dogfooding 与 `appui` 测试。
7. 同步文档与重生成 `api.mdx`，跑全量 Go 门禁 + `npm run doc:check`；归档 Plan 后复跑 `check:docs`；随后提交分支、开 PR、走必需 CI 合入 `main`（仅在用户要求下，本次用户已明确「走完整流程合入 main」）。

## 证据映射

| 验收 | 证据类型 | 命令 / 位置 | 通过判据 |
| --- | --- | --- | --- |
| TableMulti 点击/修饰键/键盘/外部 Signal/排序保持/内部模式 | unit | `CGO_ENABLED=0 go test ./ui -run 'TableMulti' -count=1` | 全部通过 |
| 五类列表/树/表格行复制默认格式、自定义 CopyText、Cmd+C、菜单动作与文本控件优先级 | unit | `CGO_ENABLED=0 go test ./ui -run 'DataCopy\|CopyText\|MenuAction' -count=1` | 全部通过 |
| 既有 Table/Tree/List 无回归 | unit | `CGO_ENABLED=0 go test ./ui -count=1` | 全包 `ok` |
| RepoLens 真实视图 ContextMenu `MenuActionCopy` dogfooding | live（无窗口 Tester 跑真实 App 视图） | `CGO_ENABLED=0 go test ./apps/repolens/... -count=1` | 全部通过 |
| G8 916 不变、Experimental 单列、文档签名对账 | static | `cd website && npm run doc:check` | 退出码 0 |
| PR 必需 CI 与合并后 main CI | live（CI） | GitHub Actions `go`/`docs` check-runs | 均 `completed/success` |

## 实施与验证结果（2026-12-26）

- 代码改动：
  - `ui/table.go`：抽出 `newTable` 共用表头/列宽/排序/虚拟化；新增 `TableMulti`（`Experimental:`），用户交互写回当前显示顺序去重 keys，排序重排保持 keys，外部 `selected` 变化同步高亮与光标，移除项只清内部高亮不改外部 `selected`；内层 List 默认行文本为各列 `Value` 以 `\t` 拼接。
  - `ui/list.go`：`listState` 增加 `copyRowDefault`/`copyRowCustom`/`copyRowAdapter`（解决 `Tree` 内层 item 为 `treeVisibleItem` 与外部 `func(T) string` 的类型包装）；`handleListKey` 多选态支持 `Cmd/Ctrl+A`；新增 `(*Node).CopyText`（`Experimental:`，外层 `Table`/`Tree` 自动转发内层 List）。
  - `ui/tree.go`：为内层 List 注入 `labelOf` 默认复制格式与 `func(T) string` 包装适配器。
  - `ui/clipboard.go` / `ui/menu_action.go` / `ui/engine.go`：非文本焦点下支持数据容器 `Cmd/Ctrl+C` 行复制与 `PerformMenuAction`/`CanPerformMenuAction` 的 `MenuActionCopy`、多选 `MenuActionSelectAll`；焦点在 `TextInput`/`TextArea` 或已有非空文本选区的可拖选 `Text`/`Wrap` 时让位文本复制。
  - **dogfooding 修复**：`Engine.ContextMenuAt` 原先只搜 `e.root` 漏搜 `e.overlayLayer`，导致 `Dialog`/`Popover` 内 `.ContextMenu` 无法命中；已改为先搜浮层再回退页面树（与 `hitTest` 一致），并有 `ui` 单测与 RepoLens Dialog 集成测试守护。
  - RepoLens：`rl-cleanup-tree` 增加右键菜单 `复制选中分支名`（`Action: MenuActionCopy`），在 `TestCleanupBranchesMultiSelectConfirmAndDelete` 中断言 `ContextMenuAt`、`CanPerformMenuAction`、`PerformMenuAction` 与剪贴板文本 `"merged-one\nmerged-two"`。
- 测试与破坏性自检（均 `通过`）：
  - TDD：先写 `ui/table_multi_test.go` 与 `ui/data_copy_test.go` 确认编译 RED（`TableMulti`/`CopyText` 未定义），实现后转 GREEN。
  - 破坏性检查：临时把行连接符改为 `,`、TSV 分隔符改为 `|`，`TestDataCopy*` 如期失败（`single-row TSV copy = "alpha||3"`、`string List copy = "two,three"`），恢复源码后复跑通过。
  - `CGO_ENABLED=0 go test ./ui -count=1` 与 `CGO_ENABLED=0 go test ./apps/repolens/... -count=1` 全部 `ok`。
  - G8：`website/scripts/api-freeze.json` **916 不变**；`apidump` 总导出 918（916 G8 + 2 `Experimental:`）；`api.mdx` 已重生成且 `npm run check:docs` 通过（1080 签名对账、918 反向覆盖缺失 0）。

## 风险与回滚

- `bubbleKey` 在文本分支前执行：行复制键处理必须放在 `HandleKey` 的**非文本分支内**，否则抢走行内 `TextInput` 的 `Cmd+C`（测试覆盖）。
- `Table` 与 `TableMulti` 共用 `newTable`：必须保证单选 `Table` 分支逐行等价（`onSelectionChange` 只在 `multi` 时挂载，既有 `Table` 测试全量回归）。
- `Tree`/`TreeMulti` 折叠或外部 `selected` 含不可见 key：复制只取当前内部高亮（可见行）索引，文本顺序为可见顺序；写入文档。
- 回滚：纯增量提交，revert PR 即可完全移除两个 `Experimental:` 符号与新增菜单分支，无持久状态或迁移。
