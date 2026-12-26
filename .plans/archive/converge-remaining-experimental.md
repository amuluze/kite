# 剩余 Experimental 辅助接口评估与收敛转正

> 状态: done（2026-12-26 完成剩余 15 个实验辅助项契约收敛与 G8 转正，G8 基线 901→916、公开导出 100% 入基线，本地全量 Go 门禁与完整 npm run doc:check 均退出 0；未提交/未推送/未打 tag）
> task-id: converge-remaining-experimental
> 基线: `main` `92cc24590c09f673ab3bab0c6b1f8826684ca588`（`v1.4.0` 已发布，tag 对应合并提交 `b0f0643`，G8 基线 901）

## 评估结论

当前 `apidump` 共 916 个公开导出项，其中 G8 冻结 **901** 项、实验区 **15 项**（涉及 5 个声明族）。逐项评估后全部适合收敛纳入 G8（无需要删除的冗余导出）：

1. `Tester` 诊断族（11 个 G8 项：`Remake` struct + 3 字段 + `Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX` 7 方法）：用户无窗口测试断言直接使用（RepoLens 与文档已在用），nil 接收者行为、切片副本独立性均已测试；收敛点：明确诊断字符串为人类可读（调用方断言条数/子串，不解析行号文本），nil `*Tester` 的 `Untracked`/`OwnedWrites`/`StaticEffects` 返回 `nil`、`FindAX` 返回非 nil 空切片。
2. `(*Engine).WriteClipboardText`（1 项）：应用级复制动作公开入口（RepoLens 使用），签名与返回值契约清晰，已有三路径测试。
3. `(*Canvas).CachedPath`（1 项）：原 Experimental 原因是缓存键与淘汰边界未约定。收敛契约：按所属节点隔离缓存、按 `key` 复用（仅 `key` 首次出现或内容 `Rect` 原点/尺寸变化时重调 `build`，同 key 重算覆盖旧项）；不承诺内部淘汰策略/未使用键数量上限（调用方须用有界语义 key）；`build == nil` 返回 `Path{}`；未挂节点的独立 Canvas 不缓存直接调用 `build()`。签名不变、实现不变。
4. `update.EncodeManifestJSON`（1 项）：序列化为缩进 JSON + 换行（含 `Signature` 字段），用于落盘/分发 `appcast.json`；明确它不是签名输入（签名输入由 `CanonicalBytes`/`SignManifest` 生成）。
5. `(*FormModalHandle).Engine`（1 项）：返回子窗口子引擎（nil/零值句柄返回 `nil`，弹窗结束时子引擎自动 `Close()`），说明常规状态绑定优先走 `FormModalOptions.View`。

## 步骤

1. 清理上述全部 `Experimental:` 注释（`tester_diag.go` 8 处 + `clipboard.go`/`canvas.go`/`manifest.go`/`form_modal.go` 各 1 处 = 12 个注释块，覆盖 15 个冻结项）并按上述收敛结论补充 GoDoc；签名零修改。
2. `generate-api-reference.mjs` 支持 0 Experimental 时输出说明段落而不渲染空表（保留 `## 实验区（Experimental API）` 标题锚点以兼容 `/api/#实验区experimental-api` 既有深链与门禁）；`api.mdx` 清理重复静态导语；重生成 `api.mdx` 并 `--update-api-freeze` 更新为 **916**（+15，0 删除 0 变更）。
3. 同步 `README.md`、`AGENTS.md`、`testing.md`、`custom-components.md`、`real-app.md`、`stability.md`；跑全量 Go 门禁、GoDoc 契约边缘验证测试与完整 `npm run doc:check`，归档 Plan。

## 实施与验证结果（2026-12-26）

- GoDoc：在 `ui/tester_diag.go`（8）、`ui/clipboard.go`（1）、`ui/canvas.go`（1）、`update/manifest.go`（1）、`form_modal.go`（1）共 **12 处** `Experimental:` 注释块移除标记并补充收敛契约（覆盖 **15 个 G8 项**：`Remake` struct + 3 字段 + 7 Tester 方法 = 11，`WriteClipboardText` 1，`CachedPath` 1，`EncodeManifestJSON` 1，`FormModalHandle.Engine` 1）。公开包（`kite`/`ui`/`update`）Go 代码已无任何 `Experimental:` 注释（仅 `internal/macos/text.go` 内部包注释与 `apidump` 自身前缀匹配逻辑保留该词）。导出签名零修改、运行时代码零改动。
- 生成器与 G8：`generate-api-reference.mjs` 在 0 Experimental 时输出说明段（不渲染空表），保留 `## 实验区（Experimental API）` 标题与锚点；`api.mdx` 去掉重复静态导语并更新稳定承诺句。`api-freeze.json` 由 901 显式更新为 **916**（+15：1 类型 + 3 字段 + 1 函数 + 10 方法），脚本 diff 确认 0 删除、0 签名变更；连续两次运行生成器产物字节一致。
- 定向契约测试：`ui/tester_diag_test.go` `TestDiag*`（含 `TestDiagFindAXPressAXAndNil` 对 nil Tester 各方法的断言）、`TestCanvasCachedPathAndRepaint`、`TestEngineWriteClipboardText` 与根包 `FormModal*`、`update` Manifest 签名/序列化测试全部通过；`window_shell_darwin.go` 确认弹窗关闭路径调用 `childEng.Close()`。
- 全量门禁（均 `通过`）：`CGO_ENABLED=0 go build/vet ./...`、`CGO_ENABLED=0 go test ./... -count=1` 全包 `ok`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1` 通过；darwin/arm64、linux/amd64、windows/amd64 交叉构建与 `gofmt` 通过；归档前完整 `npm run doc:check` 退出 0（自测 23 pass / 0 fail；G5 916 缺失 0、G8 **916**；代码块 124 实编译 + 1 既有 `no-compile`；`astro check` 0 errors；57 页构建、5761 链接与锚点 0 缺失、sitemap 通过）。
