# 优先级 1：剩余 4 个 Experimental dogfooding 与 G8 清零 + PageUp/PageDown

> 状态: done
> task-id: promote-last-experimental-pageupdown
> 基线: `main` `f6e6a4cc7ecce8ee0e3323b7a2c1745cde2a981d`（`main` G8 基线 **917**，4 个 `Experimental:` 符号：`TableMulti`、`CopyText`、`ScrollToSmooth`、`ScrollToXSmooth`；总导出 **921**；不打新 tag、不发布 v1.5.0）

## 目标与范围

1. **PageUp / PageDown 键盘翻页**（既有行为增量补齐，签名零变更）：
   - `ui/list.go` `handleListKey` 放行 `"PageUp"`、`"PageDown"`；页步进 `pageStep = max(1, int(ls.n.contentRect().H/ls.rowH) - 1)`（`ls.rowH <= 0` 时退化为 1）。
   - `PageUp`：`cur <= 0` → 0，否则 `max(0, cur-pageStep)`；`PageDown`：`cur < 0` → `min(total-1, pageStep)`，否则 `min(total-1, cur+pageStep)`。
   - 直接复用函数后半段既有的 Shift 扩选（`ModShift` 且 `ls.multi` 时以 `ls.anchor` 范围扩选）、`listPendingEnsure` reveal、`markNodeLayout` 与选中信号写回；因上一单已把 `applyPendingScroll` 接入 `scrollbarActivity`，翻页滚动也会自动点亮滚动条。
   - 覆盖 `List`、`Table`/`TableMulti` 内层 List、`Tree`/`TreeMulti` 内层 List（共用 `handleListKey`）。
2. **RepoLens dogfood `TableMulti` + `CopyText` 并转正**：
   - `Model` 新增导出信号字段 `SelectedHashesSig *ui.Signal[[]string]`（与 `SelectedHashSig` 并存；`model.go` 初始化 `ui.NewSignalFunc([]string(nil), slices.Equal)`，确保非 nil）。注意 `model_test.go` 手列 `sigs` 列表只检查非 nil 不限制字段数，把新字段也加入该列表。
   - `buildCommitPane` 中提交表格改为：
     `ui.TableMulti(cols, m.CommitsSig, func(c gitsvc.Commit) string { return c.Hash }, m.SelectedHashesSig).CopyText(func(c gitsvc.Commit) string { return c.Hash }).Key("rl-commit-table").Fill().Grow(1)`（保留 `.Key("rl-commit-table")`、列宽/拖拽/排序/高度与原样不变；外层包装 `tableWrap.ContextMenu` 不变）。
   - 选中双信号单向收敛同步（放在 `MainView` 现有 `ui.Watch(m.SelectedHashSig.Get, ...)` 同一 owner 作用域旁，全部走 `ui.WatchOn`/`ui.Watch` 自带 `untracked` 回调以避免 `OwnedWrites`/`Untracked` 诊断）：
     - 主哈希 → 多选：`ui.WatchOn(true, m.SelectedHashSig.Get, ...)`：空哈希且 `SelectedHashesSig` 非空时设 `nil`；非空哈希且 `!slices.Contains(current, hash)` 时设 `[]string{hash}`（去重判断保证收敛、不打断用户已做的多选）。
     - 多选 → 主哈希：`ui.Watch(func() string { return strings.Join(m.SelectedHashesSig.Get(), "\n") }, ...)`（`Watch` 要求 `T comparable`，哈希为 hex 不含 `\n`，用换行 join 后切回 `[]string`）：`len == 0` 且主哈希非空时清 `SelectedHashSig`；否则取 `keys[0]` 作为详情预览主哈希（仅在不等时写 `SelectedHashSig`）。由于反向同步用 `slices.Contains` 守卫，多选 `[h1,h2]` 触发主哈希写 `h1` 时反向看到 `h1` 已在切片中而不再覆盖，立即收敛。`selectCommit` 同时重置 `diffSpecSig`？现有 `ui.Watch(m.SelectedHashSig.Get, ...)` 已处理 `diffModeCommitFile` 覆盖重置，保留原逻辑不动。
   - `copySelectedHash()` 升级为多选感知：优先取 `SelectedHashesSig.Peek()` 非空项（若为空回退 `SelectedHashSig.Peek()`），用 `\n` 连接写剪贴板；成功时 `len==1` 保持 Toast `"已复制提交哈希"`，`len>1` Toast 用 `fmt.Sprintf("已复制 %d 个提交哈希", len(hashes))`；失败保持 `"剪贴板不可用，未能复制哈希"`。这样「复制完整哈希」按钮与右键菜单保留 Toast 体验，键盘 `Cmd+C` / `MenuActionCopy` 走框架 `CopyText` 复制完整哈希列表（两条路径都真实消费转正目标 API）。
   - dogfooding 集成测试在 `apps/repolens/internal/appui` 验证后去掉 `TableMulti`、`CopyText` 的 `Experimental:` GoDoc 段。
3. **gallery dogfood `ScrollToSmooth` / `ScrollToXSmooth` 并转正**：
   - `examples/gallery/main.go` `layout` tab（`Show` 分支内）在横向卡片条上方加两个按钮：
     - 「平滑右移」（`Key("hcards-smooth-right")`）调用 `hc.ScrollToXSmooth(80)`
     - 「平滑回左」（`Key("hcards-smooth-left")`）调用 `hc.ScrollToXSmooth(0)`
     其中 `hc` 是该分支内局部变量引用现有的 `HorizontalScroll().Key("hcards")...`（6 张 150 宽卡片 + 间距保证横向溢出，固定 `ScrollXSmooth(80)` 小于 `scrollMax`）。
   - 在该分支新增一个固定小视口垂直平滑滚动演示（保证溢出）：
     - 外层 `Row` 放按钮「平滑到底」（`Key("vscroll-smooth-bottom")`，OnClick 调用 `vs.ScrollToSmooth(10000)` 由引擎夹取到 `scrollMax`）与「平滑回顶」（`Key("vscroll-smooth-top")`，OnClick 调用 `vs.ScrollToSmooth(0)`）；
     - `vs := ui.Scroll().Key("vs-smooth-demo").Width(320).Height(90)` 内放 `Column` 约 20 行 `Height(28)` 文本，保证 `scrollMax` 远大于 0。
   - 测试在 `examples/gallery/main_test.go` 新增（`SetClock`/`Advance` 手动时钟）断言：点击后首刻仍在原偏移（未瞬时完成），推进中途偏移严格介于起终点之间，推进足够时间精确到目标；ReduceMotion 开启时立即到目标。dogfood 通过后去掉 `ScrollToSmooth`、`ScrollToXSmooth` 的 `Experimental:`。
4. **G8 基线与实验区清零**：`api-freeze.json` 从 **917 → 921**（恰新增 4 项：`TableMulti` 1 个函数 + `CopyText`/`ScrollToSmooth`/`ScrollToXSmooth` 3 个方法，0 删除 0 既有签名变更），公开导出总数仍为 **921**，G8 覆盖 100%，`main` 再次 **0 个 `Experimental:`**（生成器走既有空实验区说明分支并保留锚点）。
5. **文档同步**：重生成 `api.mdx`；更新 `table.md`（`TableMulti` 章节标题与锚点链接去 `（Experimental）`、API 表、`PageUp`/`PageDown` 键说明）、`list.md`/`tree.md`/`input.md`（`CopyText` 去 Experimental、键盘表补 `PageUp`/`PageDown`、`TableMulti` 已进 G8 921）、`scroll.md`（`### 平滑程序化滚动` 标题去 Experimental 并更新 `styling.md` 链接锚点）、`tabs.md` API 行、gallery/RepoLens 文档中提及 dogfooding 的部分（`real-app.md`）、`README.md`、`AGENTS.md`、`stability.md` 与 `website/README.md` 快照；归档 Plan。

## 非目标

- 不做 `Tabs` 的 AXTab 子项或 AX 树嵌套（属于优先级 2，下阶段另做）；不给普通非列表 `Scroll` 新加键盘 PageUp/PageDown；不修改 Git 提交历史或分支状态（RepoLens dogfooding 只做选区与剪贴板复制）；不打 tag、不发版。

## 实施步骤（TDD）

1. 先写 `ui/list_page_test.go`、RepoLens `commit_multi_copy_test.go` 与 gallery 平滑滚动测试，确认 RED（`PageDown` 当前被忽略失败；RepoLens 因 `SelectedHashesSig` 不存在编译 RED；gallery 因按钮 key 不存在测试失败）。
2. 实现 `handleListKey` PageUp/PageDown → `ui` 测试转 GREEN。
3. 实现 RepoLens `SelectedHashesSig` + `TableMulti`/`CopyText` 视图 + WatchOn/Watch 双向收敛 + 多选 `copySelectedHash` → RepoLens `appui` 测试转 GREEN（同时跑既有 `TestCommitSelectionDetailDiffAndCopy`、表格拖拽测试与 `assertNoDiagnostics` 确保零诊断与 `ViewRuns()==1`）。
4. 实现 gallery 两组按钮与演示容器 → gallery 测试转 GREEN。
5. 去掉 4 个符号 `Experimental:` GoDoc 段，重生成 `api.mdx`，`check-docs.mjs --update-api-freeze` 更新到 **921** 并用 JSON diff 核对恰 +4、0 删除、既有 917 项签名 0 变更。
6. 同步全部相关文档页、锚点与验证快照；跑全量 Go 门禁与完整 `npm run doc:check`；归档 Plan 后复跑 `check:docs`；提交分支、开 PR、走必需 CI 合入 `main`（用户已授权走完整流程合入 `main`）。

## 证据映射

| 验收 | 证据类型 | 命令 | 通过判据 |
| --- | --- | --- | --- |
| PageUp/PageDown 翻页、边界夹取、Shift 扩选与 List/Table/Tree 覆盖 | unit | `CGO_ENABLED=0 go test ./ui -run 'ListPage\|Table\|Tree' -count=1` | 全部通过 |
| RepoLens TableMulti/CopyText 多选复制、Toast、单选兼容、零诊断 | unit/live 视图集成 | `CGO_ENABLED=0 go test ./apps/repolens/internal/appui -count=1` | 全部通过 |
| gallery ScrollToSmooth/ScrollToXSmooth 按钮驱动插值与 ReduceMotion | unit | `CGO_ENABLED=0 go test ./examples/gallery -count=1` | 全部通过 |
| G8 917 → 921（恰 +4）、0 Experimental、G5 921 缺失 0 | static | `cd website && npm run doc:check` 与 JSON diff | 退出 0，基线 921 与导出 921 相等 |
| PR 与合并后 main 必需 CI | live（CI） | GitHub Actions `go` 与 `docs` | `completed/success` |

## 风险与回滚

- `Table` → `TableMulti` 替换后外部程序化 `SelectedHashSig.Set` 必须同步选中高亮行：靠 `WatchOn(true, ...)` 初始同步与后续 `Watch` 双向 `slices.Contains` 守卫收敛；跑既有 `rl-commit-table` 点击与列宽拖拽测试确认布局/焦点不变。
- `ui.Watch` 泛型要求 `comparable`：多选 `[]string` 通过换行 join 的 `string` 作 `read` 投影，回调内再用 `strings.Split` 还原（hex hash 不含 `\n`）。
- G8 转正的 4 个符号此前已在 `main`（未打 tag）标过 `Experimental:`；除 `main` 工作树消费者外无 tag 级破坏，`v1.4.0` tag 不含这 4 个符号（其中 `TableMulti`/`CopyText`/`ScrollToSmooth` 在 `v1.4.0` 之后才出现）。回滚 revert PR 即可。
