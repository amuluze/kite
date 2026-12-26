# v1.4.0 发布（minor：DateInput、Monospace 与 UpdatePrompt 转正）

> 状态: done（2026-12-26 完成版本/文档收口、PR #31 CI 双绿合并、合并提交 main CI 必需 go/docs 双绿、annotated tag v1.4.0、release.yml preflight/dry-run 成功且 build-signed skipped、公开源码 Release 创建与回读；发布后收尾 PR 见文末补记）
> task-id: v1-4-0-release
> 基线: `main` `6fbc78f3ae0876affc42ce0e22331ebf3944eed0`（PR #30 squash 合并；合并提交 `main` 必需 `go`/`docs` check-runs 均 `completed/success`；工作树干净）
> 授权: 用户指令「准备并发布 v1.4.0 正式版，走完整发布流程」。

## 版本定位与范围

- **SemVer**：minor 版本 `v1.4.0`（`v1.3.0` 之后的第四个 minor）。相对 `v1.3.0`（G8 基线 **866**）既有非 `Experimental:` 导出签名零删除、零修改；`DateInput`、`(*Node).Monospace`/`MonospaceMeasurer`（`OpTextMono` 常量去 `Experimental:` 尾注，值保持 14）与 `update.UpdatePromptView`/`UpdatePrompt`/`UpdatePromptOptions`/`UpdatePromptLabels` 从 `Experimental:` 转正，G8 冻结基线由 **866** 纯增量增至 **901**（新增 **35** 项：4 类型 + 3 函数 + 1 方法 + 27 字段）。
- 常规 UI 组件构造器与更新提示组件至此全部纳入 G8；剩余 `Experimental:` 仅为 `Tester` 诊断族、`WriteClipboardText`、`Canvas.CachedPath`、`update.EncodeManifestJSON` 与 `FormModalHandle.Engine`。
- **沿用豁免**：2026-12-24 签字豁免的非关键边界继续适用于 `v1.4.0` 并写入 Release Notes；正式分发为源码与 Go module（0 二进制资产，`KITE_SIGNED_RELEASE` 保持未启用）。

## 实施步骤

1. 版本与文档收口（分支 `chore/v1.4.0-release`）：`README.md`（精确 ``当前版本：`v1.4.0` ``、G8 901、`go get`、豁免与升级演练列表）、`AGENTS.md`、`getting-started.md`、`architecture.md`、`date-input.md`、`text.md`、`updating.md`、`stability.md`（description/intro/迁移表 `v1.4.0` 行/「`v1.3.0` 之后未发布增量」改为「v1.4.0 版本内容（2026-12-26 发布）」/新增「v1.4.0 发布状态与豁免」）；本地完整 `npm run doc:check`。
2. PR → `go`/`docs` 必需 CI 双绿 → squash 合并删分支 → 本地 `main` 同步并确认合并提交最新 `go`/`docs` check-runs 均 `completed/success`。
3. 在合并提交打 annotated tag `v1.4.0` 推送 `origin`，观察 `release.yml`：`preflight` 与 `dry-run` `success`、`build-signed` `skipped`。
4. `gh release create v1.4.0 --verify-tag`（0 资产，notes 含豁免全文）；回读 `draft=false`/`prerelease=false`/`assets=0`、`/releases/latest` 为 `v1.4.0`、tag peel 至合并提交、源码 tar.gz HTTP 200。
5. 发布后收尾 PR（`chore/v1.4.0-release-record`）：本 Plan 改 `done` 移入 `.plans/archive/v1-4-0-release.md` 并补发布结果表，`stability.md` 与 `website/README.md` 回填真实事实 → 本地 `doc:check` → PR CI 双绿 → squash 合并。

## 发布结果补记（2026-12-26）

| 环节 | 状态与回读证据 |
| --- | --- |
| PR #31 与 PR CI | 分支 `chore/v1.4.0-release` 提交 `db631265f8eaab652b1390d7dc7daf2e2b052186`（9 文件）；PR #31 CI run [`51906630587`](https://github.com/amuluze/kite/actions/runs/51906630587)：`docs` job `160482098853`（`pass` 51s）与 `go` job `160482099099`（`pass` 4m49s）双绿 |
| Squash 合并与 main CI | squash 合入 `main` 为 `b0f06434dc3ceeee66ba6bfeedc80a43e9b43eb8`（mergedAt `2026-12-26T06:08:30Z`）；`main` CI run [`51907176164`](https://github.com/amuluze/kite/actions/runs/51907176164) 的 `docs` job `160483854336`（`success` 44s）与 `go` job `160483854656`（`success` 5m06s，单轮无重跑）均 `completed/success` 后才打 tag；远端与本地特性分支已删除 |
| Annotated tag `v1.4.0` | tag object `f409023eec9dab154ffb02454a2a209204ef9721`；GitHub ref/tag API 回读 peel 为 `b0f06434dc3ceeee66ba6bfeedc80a43e9b43eb8`（合并提交） |
| tag 触发 `release.yml` 实跑 | workflow run [`51907762886`](https://github.com/amuluze/kite/actions/runs/51907762886)（`event=push` tag `v1.4.0`）结论 `success`：`preflight` job `160485741434` `success`（7s），`dry-run` job `160485816693` `success`（1m32s，无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验），`build-signed` job `160486363019` `skipped`（`KITE_SIGNED_RELEASE` 未启用） |
| 公开正式源码 Release | [Kite v1.4.0](https://github.com/amuluze/kite/releases/tag/v1.4.0)（REST ID `498108061`）：`publishedAt=2026-12-26T06:16:18Z`、`draft=false`、`prerelease=false`、`assets=0`（`archive/refs/tags/v1.4.0.tar.gz` 实测 HTTP 200）；`/releases/latest` 回读为 `v1.4.0`；Release Notes 写入转正符号、G8 901 构成、验证摘要与 2026-12-24 签字豁免全文 |
| 发布后收尾记录 | 本补记、`stability.md`（发布结果段、证据矩阵行与豁免段版本清单）与 `website/README.md` 验证记录更新后复跑本地 `npm run doc:check` 退出 0，并随发布后收尾 PR 合并 |
