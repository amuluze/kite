# 第二单：滚动手感补漏与 ScrollbarAutoHide 纳入 G8

> 状态: done
> task-id: scroll-feel-p1-g8-autohide
> 基线: `main` `583ce6a8c42881679e8e8bdb9001664bdfe43ccd`（G8 冻结基线 **916**，当前 `main` 有 5 个 `Experimental:` 符号；不打新 tag、不发布 v1.5.0）

## 范围（对应用户批准的「滚动手感补漏 + G8 收敛」）

1. **键盘选中 reveal 点亮滚动条**：`ui/list.go` 的 `applyPendingScroll` 中 `listPendingEnsure`（键盘 `Up`/`Down`/`Home`/`End` 选中 reveal）与 `listPendingScrollTo`（程序化索引跳转）在 `ls.n.scrollY` 实际发生变化时调用 `scrollbarActivity(ls.n, scrollbarIdleDelay)`——隐藏中的滚动条立即重新显示并重排 800ms 隐藏计时器。内容自然增长触发的 `scrollFollow` 贴底不触发滚动条点亮（避免后台日志追加闪烁滚动条）。因 `Table`/`TableMulti`/`Tree`/`TreeMulti` 的内层都是同一 `listState`，该路径一并覆盖。
2. **指针悬停 reveal 与驻留保持**：
   - `Engine` 增加最小指针坐标记录（`pointerX`/`pointerY float64`、`pointerInside bool`）：在 `HandleMouseMove` 更新坐标与 `pointerInside = true`，在 `HandleMouseLeave` 置 `pointerInside = false`。
   - `HandleMouseMove` 在 `ensureLayout()` 后调用 `revealScrollbarAtPoint(x, y)`：对指针下方启用的 `kindScroll` 容器（`scrollChainAt`）将视图点转局部坐标，若落在任一存在溢出的滚动条轨道矩形（`scrollbarGeometryFor` 的 `track`）内则 `scrollbarActivity(sc, scrollbarIdleDelay)` 立即显示（不改变滚动偏移）。嵌套容器各匹配各自轨道即可。
   - 悬停驻留保持：`onScrollHideTimerFired` 到点时除既有 `e.scrollDrag == n`（正在拖滑块）顺延外，新增若 `e.pointerInside && pointerOverScrollbarTrack(n)`（指针仍停在该容器轨道矩形内）也顺延 `scrollbarIdleDelay` 不隐藏；指针离开轨道或离开窗口（`HandleMouseLeave`）后不再顺延，按已排定计时器自然隐藏。
   - 未先悬停、直接对隐藏轨道按下鼠标仍穿透给下层内容（既有 `beginScrollbarDrag` 跳过 `scrollbarHidden` 的契约不变）。
3. **`ScrollbarAutoHide` 从 Experimental 转正纳入 G8**：
   - 去掉 `(*Node).ScrollbarAutoHide` GoDoc 的 `Experimental:` 首段（导出签名 `func (n *Node) ScrollbarAutoHide(on ...bool) *Node` 不变），重生成 `api.mdx`。
   - 用 `node scripts/check-docs.mjs --update-api-freeze` 有意更新 `website/scripts/api-freeze.json`：**916 → 917**（恰新增 1 个方法项，既有 916 项 0 删除 0 签名变更）。理由：默认闲置自动隐藏已经是 `main` `Scroll` 的默认行为，用户关闭该默认行为的开关必须享有与默认行为一致的 G8 稳定承诺。
   - 剩余 **4 个 `Experimental:` 符号**保持不变（`TableMulti`、`CopyText`、`ScrollToSmooth`、`ScrollToXSmooth`），`apidump` 导出总数仍为 **921**、G5 反向覆盖缺失 0。
4. **顺手修文档口径**：`website/src/content/docs/components/wrap.md` 第 35 行「`MaxLines` 截断后仅在可见行内选中和复制」改为准确契约「拖拽定位仅在可见行命中，`Cmd/Ctrl+A` 全选并复制全部源文本（与 `RichText` 一致）」。

## 非目标

- 不给普通非列表 `Scroll` 新加 PageUp/PageDown 键盘滚动；不改 `TableMulti`/`CopyText`/`ScrollToSmooth`/`ScrollToXSmooth` 的 Experimental 状态；不做 RepoLens 提交列表多选 dogfooding（留后续单独项）；不打 tag、不发布版本。

## 实施步骤（TDD）

1. 在 `ui/scroll_motion_test.go` 新增 `TestScrollbarKeyboardRevealOnList`（含内层 List 共享机制覆盖 Table 的断言）与 `TestScrollbarHoverRevealHoldAndLeaveHide`（虚拟时钟，覆盖悬停 reveal 不动偏移、驻留超时保持、移出轨道后隐藏、`HandleMouseLeave` 后隐藏、隐藏轨道未悬停直点穿透）。先跑确认 RED。
2. 实现 `ui/list.go` `applyPendingScroll` 偏移变化时触发 `scrollbarActivity`、`Engine` 指针位置记录与 `revealScrollbarAtPoint`/`pointerOverScrollbarTrack`、隐藏定时器悬停顺延（代码在 `ui/scroll_motion.go` 与 `ui/engine.go`）。
3. `ScrollbarAutoHide` 去 `Experimental:` GoDoc；`generate-api-reference.mjs` 重生成 `api.mdx`，`check-docs.mjs --update-api-freeze` 更新基线到 **917** 并用脚本 diff 核对恰 +1、既有 916 项签名零改动。
4. 同步 `scroll.md`（含 `## API` 表去 Experimental 与键盘/悬停 reveal 说明）、`wrap.md`、`README.md`、`AGENTS.md`、`stability.md`（新增 G8 916 → 917 小节并明确剩余 4 个 Experimental，保持历史批次小节为当时记录）与 `website/README.md` 快照。
5. 跑全量 Go 门禁（build/vet/test、`-race` 三包、三平台交叉构建、`gofmt`）与完整 `npm run doc:check`（Plan 归档后复跑 `check:docs`）；提交分支、开 PR、走必需 CI squash 合入 `main`（用户已明确授权走完整流程合入 `main`）。

## 证据映射

| 验收 | 证据类型 | 命令 | 通过判据 |
| --- | --- | --- | --- |
| 键盘 reveal 点亮并重排隐藏计时 | unit | `CGO_ENABLED=0 go test ./ui -run 'Scrollbar' -count=1` | 全部通过（含 RED→GREEN 证据） |
| 悬停 reveal、驻留保持、移出/离开隐藏、隐藏轨道直点穿透 | unit | `CGO_ENABLED=0 go test ./ui -run 'Scrollbar' -count=1` | 全部通过 |
| 既有 `ui` 滚动/列表/表格/树测试无回归 | unit | `CGO_ENABLED=0 go test ./... -count=1` 与 `-race` 三包 | 全包 `ok` |
| G8 917（恰 +1 `ScrollbarAutoHide`）与 G5 921 覆盖 | static | `cd website && npm run doc:check` 及基线 JSON diff 脚本 | 退出 0，恰 +1 无删除 |
| PR 与合并后 main 必需 CI | live（CI） | GitHub Actions `go` 与 `docs` | `completed/success` |

## 风险与回滚

- 悬停跟踪扩展 `Engine` 字段只服务滚动条显示，不影响命中测试、焦点或事件分发；`HandleMouseLeave` 同步清 `pointerInside` 避免离窗后定时器误以为指针仍悬停而永远不隐藏。
- `applyPendingScroll` 仅在 `scrollY` 实际改变时触发 `scrollbarActivity`，避免选中变化但未滚动的按键多建定时器。
- `api-freeze.json` 属有意 G8 扩容（新增项而非修改旧项），文档与代码生成器同步提交；回滚 revert PR 即可（对 `main` 的 Experimental 使用方仅一处方法位置移动，但本批未打 tag，无 tag 用户受影响）。
