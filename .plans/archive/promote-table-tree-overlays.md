# 实验组件收敛：Table/Tree/Combobox 与弹层体系转正

> 状态: done（2026-12-26 完成转正、Toast 语义色对齐、G8 基线 817→866 与文档同步，本地全量 Go 门禁与 `npm run doc:check` 均退出 0；未提交/未推送/未打 tag）
> task-id: promote-table-tree-overlays
> 基线: `main` `07b770845d17d785c1d6de57abd782d4692da1b8`（`v1.2.0` 之后 3 个非 API 提交，G8 基线 817）

## 目标与范围

把已在 RepoLens 与示例中充分 dogfood 的 `Table`/`Tree`/`Combobox` 家族与窗口内弹层体系从 `Experimental:` 转为稳定导出符号，纳入 G8 冻结基线；保持全部导出签名不变，不发布新 tag（当前正式 tag 仍为 `v1.2.0`）。

转正清单：

- Table：`Table`、`TableColumn`（含全部导出字段，含 `Resizable`/`MinWidth`）、`(*Node).TableSort`。
- Tree：`Tree`、`TreeMulti`、`(*Node).ExpandAll`、`(*Node).CollapseAll`。
- Combobox：`Combobox`。
- 弹层体系：
  - Dialog：`(*Node).Dialog`、`DialogOptions`（含字段）、`DialogCloseReason`（及 `DialogClosed*` 常量组注释）。
  - Popover：`(*Node).Popover`、`PopoverOptions`（含字段）、`PopoverPlacement`（及 `Popover*` 常量组注释）、`PopoverCloseReason`（及 `PopoverClosed*` 常量组注释）。
  - Toast：`NewToaster`、`Toaster`（`Push`/`Dismiss`/`Clear`/`Count`/`Close`）、`ToastOptions`（含字段）、`ToastKind`（及 `Toast*` 常量注释）。转正前把 `ToastSuccess`/`ToastWarning` 左侧色条对齐到 v1.2.0 已引入的 `ThemeSuccess`/`ThemeWarning` 语义令牌（原为 `ThemeAccent`/`ThemeText`），同步组件页配色表。
  - Tooltip：`(*Node).Tooltip`、`(*Node).TooltipDelay`。

保留 `Experimental:` 的范围：`DateInput`/`DateInputOptions`、`Monospace`/`MonospaceMeasurer`、`Tester` 诊断族与 `Remake`、`Engine.WriteClipboardText`、`Canvas.CachedPath`、`update.UpdatePrompt*`、`FormModalHandle.Engine`、`EncodeManifestJSON`。

## 步骤

1. 备份当前 G8 快照；在 `ui/toast_test.go` 写语义 token 映射测试并确认 RED → 修改 `toastKindToken` 转 GREEN；移除目标声明（及关联常量组）GoDoc 的 `Experimental:` 段。
2. 运行 `node scripts/check-docs.mjs --update-api-freeze` 与 `node scripts/generate-api-reference.mjs`；脚本 diff 校验仅新增转正 key，既有 817 项零删除零签名变更。
3. 同步 7 张组件页（去掉 Experimental 标注与措辞、Toast 配色表）、`components.mdx`、`api.mdx` 手写速查表（含清理既有 Splitter/RadioGroup/FormField/Title 残留 Experimental 标注）、`input.md`、`layout.md`（修 Splitter 残留标注）、`architecture.md`、`real-app.md`、`stability.md`（新增 v1.2.0 之后 main 未发布增量小节、迁移表下一 minor 说明与证据矩阵行）、`README.md`（控件集与未发布 main 基线说明）、`AGENTS.md`（G8 main 基线说明）。
4. 验证：`CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui ./update ./apps/repolens/internal/appui`、交叉构建、`cd website && npm run doc:check`；把 Plan 状态改为 `done` 移入 `.plans/archive/`，并在 `website/README.md` 记录验证快照后复跑 `check:docs`。

## 实施与验证结果（2026-12-26）

- GoDoc：7 个源文件（`table/tree/combobox/dialog/popover/toast/tooltip.go`）共移除 30 处 `Experimental:` 注释段（覆盖 9 类型、5 函数、12 方法及 4 个关联常量组），签名零修改；其余实验区符号保持不变。
- Toast 色条：`toastKindToken` 将 `ToastSuccess`→`ThemeSuccess`、`ToastWarning`→`ThemeWarning`；`TestToastKindSemanticTokens` 先 RED（`toastKindToken(1)=6` ThemeAccent，want 17 ThemeSuccess）后 GREEN。
- G8：`api-freeze.json` 由 817 显式更新为 **866**（+49：9 type + 5 func + 12 method + 23 field），脚本 diff 确认既有 817 项 0 删除、0 签名变更；`api.mdx` 由 `generate-api-reference.mjs` 重生成。
- 文档：7 张组件页、`components.mdx`、`api.mdx` 手写速查表（并清理 Splitter/RadioGroup/FormField/Title 残留 Experimental 标注）、`input.md`、`layout.md`（修 Splitter 残留标注）、`architecture.md`、`real-app.md`、`stability.md`、`README.md`、`AGENTS.md` 已同步；顺手修正 `toast.md` 中 `Tester.FindKey` 不含浮层的过时描述。
- 验证（均 `通过`）：`CGO_ENABLED=0 go build/vet/test ./...` 全绿；`CGO_ENABLED=0 go test -race ./ui ./update ./apps/repolens/internal/appui` 通过；darwin/arm64、linux/amd64、windows/amd64 交叉构建与 `gofmt` 通过；`cd website && npm run doc:check` 退出 0。

## 验收与风险

- 导出签名零修改；G8 仅纯增量增加转正类型/函数/方法及非 Experimental struct 导出字段。
- `ToastSuccess`/`ToastWarning` 色条 token 变化仅限本次转正前对齐，写入稳定性文档与组件页，不影响布局/关闭/计时契约。
- 不提交、不推送、不打 tag（未经用户要求）。
