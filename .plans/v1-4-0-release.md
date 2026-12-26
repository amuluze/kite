# v1.4.0 发布（minor：DateInput、Monospace 与 UpdatePrompt 转正）

> 状态: in_progress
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
