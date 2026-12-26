# v1.3.0 发布（minor：Table/Tree/Combobox 与弹层体系转正）

> 状态: in_progress
> task-id: v1-3-0-release
> 基线: `main` `5214a06b7d2d36bdd44ffa62613d42d526dad573`（PR #27 squash 合并；合并提交 `main` 必需 `go`/`docs` check-runs 均 `completed/success`；工作树干净）
> 授权: 用户指令「准备并发布 v1.3.0 正式版，走完整发布流程」。

## 版本定位与范围

- **SemVer**：minor 版本 `v1.3.0`（`v1.2.0` 之后的第三个 minor）。相对 `v1.2.0` 既有非 `Experimental:` 导出签名零删除、零修改；`Table`/`Tree`（含 `TreeMulti`）/`Combobox`/`Tooltip` 与 `Dialog`/`Popover`/`Toaster` 弹层体系从 `Experimental:` 转正，G8 非 Experimental 冻结基线由 **817** 纯增量增至 **866**（新增 49 项：9 类型 + 5 函数 + 12 方法 + 23 导出字段，0 删除 0 变更）。
- **转正前视觉对齐**：`ToastSuccess`/`ToastWarning` 左侧色条由 `ThemeAccent`/`ThemeText` 对齐为 v1.2.0 已引入的 `ThemeSuccess`/`ThemeWarning`；计时/5 条上限/关闭契约不变。
- **沿用豁免**：项目负责人 2026-12-24 签字豁免的 `不可验证`/`未执行` 非关键边界继续适用于 `v1.3.0`，写入 Release Notes；正式分发为源码与 Go module（GitHub Release 0 二进制资产，`KITE_SIGNED_RELEASE` 保持未启用）。

## 实施步骤

1. 版本与文档收口（分支 `chore/v1.3.0-release`）：`README.md`（保留 preflight 必需的 ``当前版本：`v1.3.0` ``、G8 866、`go get`、边界豁免）、`AGENTS.md`、`getting-started.md`、`architecture.md`、`real-app.md`、`stability.md`（description/intro/迁移表 `v1.3.0` 行/未发布增量改为「`v1.3.0` 版本内容（2026-12-26 发布）」/新增「v1.3.0 发布状态与豁免」）、7 张转正组件页补「随 `v1.3.0` 正式生效」；本地完整 `doc:check`。
2. PR → `go`/`docs` 必需 CI 双绿 → squash 合并删分支 → 同步本地 `main` 并等待合并提交 `main` CI 最新 `go`/`docs` check-runs 为 `completed/success`。
3. 在合并提交打 annotated tag `v1.3.0` 并推送 `origin`；观察 tag 触发 `release.yml`：`preflight` 与 `dry-run` `success`，`build-signed` `skipped`。
4. `gh release create v1.3.0`（0 资产、`--verify-tag`、notes 含完整豁免说明）；回读 `draft=false`/`prerelease=false`/`assets=0`、`/releases/latest` 指向 `v1.3.0`、tag object peel 至合并提交、源码 tar.gz HTTP 200。
5. 发布后收尾 PR（`chore/v1.3.0-release-record`）：把真实 PR/CI/合并/tag/Release/`release.yml` 事实写入本 Plan（改 `done` 归档至 `.plans/archive/v1-3-0-release.md`）、`stability.md` 发布结果与证据矩阵、`website/README.md` 验证记录；本地 `doc:check` → PR CI 双绿 → squash 合并。

## 风险与边界

- preflight 要求 tag commit 在 `origin/main` 上、最新 `go`/`docs` check-runs `success` 且 `README.md` 含精确 ``当前版本：`v1.3.0` ``；全部满足后才推 tag。
- 不开启 `KITE_SIGNED_RELEASE`（缺 Apple 公证凭据）；不覆盖任何已有 Release 资产；不打预发布标记。
