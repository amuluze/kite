# DateInput、Monospace 与 UpdatePrompt 收敛转正

> 状态: done（2026-12-26 完成 DateInput、Monospace、UpdatePrompt 三族转正，G8 基线 866→901 与文档同步，本地全量 Go 门禁与完整 npm run doc:check 均退出 0；未提交/未推送/未打 tag）
> task-id: promote-dateinput-mono-updateprompt
> 基线: `main` `f72bd5dfb9e0f28601cbba3dc8df3a3db3b12a58`（`v1.3.0` 已发布，tag 对应合并提交 `2843e6d`，G8 基线 866）

## 目标与范围

把剩余三个业务面向的 `Experimental:` 家族转正纳入 G8 稳定承诺，导出签名零修改，不提交、不推送、不打 tag。

转正清单：

- DateInput：`DateInput`、`DateInputOptions`（含 5 个导出字段）。
- Monospace：`(*Node).Monospace`、`MonospaceMeasurer`（可选度量接口；冻结 `TextMeasurer` 不变），以及 `OpTextMono` 常量 GoDoc 的 `Experimental:` 尾注。
- UpdatePrompt：`update.UpdatePromptView`、`update.UpdatePrompt`、`update.UpdatePromptOptions`（含 10 个导出字段）、`update.UpdatePromptLabels`（含 12 个导出字段）。

继续保留 `Experimental:`（非业务组件原语，主要是白盒诊断/底层辅助/便捷包装）：`Tester` 诊断族（`Remake`/`Remakes`/`ViewRuns`/`Untracked`/`OwnedWrites`/`StaticEffects`/`FindAX`/`PressAX`）、`(*Engine).WriteClipboardText`、`(*Canvas).CachedPath`、`update.EncodeManifestJSON`、根包 `(*FormModalHandle).Engine`。

## 步骤

1. 移除上述声明与 `OpTextMono` 的 `Experimental:` 注释段；`node scripts/generate-api-reference.mjs` 与 `node scripts/check-docs.mjs --update-api-freeze` 更新 G8 与 `api.mdx`，diff 校验仅新增（预期 +35 项 → 901），既有 866 项 0 删除 0 变更。
2. 同步 `date-input.md`、`text.md`、`updating.md`、`components.mdx`、`architecture.md`、`real-app.md`、`stability.md`（新增 v1.3.0 之后 main 未发布增量小节与矩阵行）、`README.md`、`AGENTS.md`。
3. 全量 Go 门禁（build/vet/test/race/交叉构建/gofmt）与 `website` 完整 `npm run doc:check`；Plan 改 `done` 归档至 `.plans/archive/`，`website/README.md` 写验证记录后复跑 `check:docs`。

## 实施与验证结果（2026-12-26）

- GoDoc：移除 `ui/dateinput.go`（2）、`ui/style.go`（1）、`ui/text.go`（1）与 `update/prompt.go`（4）共 8 处符号 `Experimental:` 段，并删去 `ui/paint.go` 中 `OpTextMono` 常量的 `Experimental:` 尾注（`OpTextMono` 值仍为 14）；签名零修改。
- G8 基线：`api-freeze.json` 由 866 显式更新为 **901**（+35：4 类型 + 3 函数 + 1 方法 + 27 struct 字段），脚本 diff 确认既有 866 项 0 删除、0 签名变更；`api.mdx` 由生成脚本重生成。剩余 `Experimental:` 注释仅存在于 `ui/canvas.go`（`CachedPath`）、`ui/clipboard.go`（`WriteClipboardText`）、`ui/tester_diag.go`（8 处 Tester 诊断）与 `update/manifest.go`（`EncodeManifestJSON`）（另有根包 `FormModalHandle.Engine` 的白盒说明）。
- 文档同步：`date-input.md`（含 frontmatter description）、`text.md`、`updating.md`、`components.mdx`、`architecture.md`、`real-app.md`（含修正 dogfooding 旧缺口清单中已被补齐的语义色与等宽字体表述）、`stability.md`（新增 v1.3.0 之后未发布增量小节与矩阵行）、`README.md`、`AGENTS.md`。
- 验证（均 `通过`）：`CGO_ENABLED=0 go build/vet ./...`、`CGO_ENABLED=0 go test ./... -count=1` 全包 `ok`；`-race ./ui ./update ./apps/repolens/internal/appui -count=1` 通过；darwin/arm64、linux/amd64、windows/amd64 交叉构建与 `gofmt` 通过；归档前 `cd website && npm run doc:check` 退出 0（自测 23 pass / 0 fail，G8 901，代码块 124+1，astro check 0 errors，57 页构建、5754 链接 0 缺失、sitemap 通过）。
