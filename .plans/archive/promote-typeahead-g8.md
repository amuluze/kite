# 数据容器 Typeahead 转正纳入 G8（921 → 922）

> 状态: done
> task-id: promote-typeahead-g8
> 基线: `main` `8395f4eff5aefb2b032578b4d3688c6adfda013f`（最新正式 tag 仍为 `v1.4.0`；G8 = 921，公开导出 = 922，`Experimental:` = 1）

## 目标与范围

`(*Node).Typeahead` 于 2026-12-26 作为 `Experimental:` 引入（PR #40），已在 RepoLens 分支树（`Key("rl-refs-tree")`）默认开启 dogfooding，并在 `ui/list_typeahead_test.go` 与 `apps/repolens/internal/appui/typeahead_test.go` 覆盖默认关闭、700ms 多字符前缀/单字符循环/超时/失配、修饰键与 `Cmd+C` 共存、虚拟滚动露出、多选收拢、`Table`/`Tree` 转发、Tree 折叠可见性等契约。

本批只做这一件事：按仓库既有 Experimental → Stable 转正流程将 `(*Node).Typeahead` 转正纳入 G8，**不打新 tag、不发 v1.5.0**。

## 契约确认（签名与行为零变化）

- 签名保持 `func (n *Node) Typeahead(on ...bool) *Node` 不变；仅移除 GoDoc 首行 `Experimental:` 前缀。
- 转正前补充 `examples/gallery` tools 页 `Table` 与 `Tree` 的 `.Typeahead(true)` dogfooding（用户侧参考应用第二个真实消费点，与 RepoLens 并列），并用 `Tester` 验证表选中 `pkgSel` 与树选中 `nodeSel` 真实随前缀跳转更新、视图函数仍只运行一次。
- 保持默认关闭、显式 `.Typeahead(true)` 或 `.Typeahead()` 开启、`.Typeahead(false)` 关闭的语义；G8 基线从 **921 → 922**（恰新增 `ui.Node.Typeahead` 一项，0 删除 0 签名变更），公开导出总数保持 **922**（= G8），`Experimental:` 符号从 **1 → 0**。

## 验证与发布边界

1. TDD：gallery typeahead 测试先 RED（未开启 Typeahead 时按 `"ma"` 不跳转），开启后 GREEN。
2. `node scripts/generate-api-reference.mjs` 重生成 `api.mdx`（`Node.Typeahead` 移出实验区，实验区为 0 时保留标题锚点）；`node scripts/check-docs.mjs --update-api-freeze` 显式更新基线到 **922**，并用脚本 diff 验证旧 921 项 0 删除 0 签名变更、仅新增 `ui.Node.Typeahead`。
3. 同步 `README.md`、`AGENTS.md`、`stability.md`（含增量小节、0 Experimental 表述与证据矩阵行）、`list.md`/`table.md`/`tree.md`/`input.md` 中 `Typeahead` 的 `Experimental:` 标签；`website/README.md` 记录完整 `doc:check` 快照。
4. 全量 `CGO_ENABLED=0` build/vet/test、`-race` 三包、三平台交叉构建、`gofmt`、完整 `npm run doc:check` 通过后走分支 PR → 必需 CI 绿 → squash merge `main` → 确认合并提交 `go`/`docs` `completed/success`。Plan 归档至 `.plans/archive/`（归档数 36 → 37）。
