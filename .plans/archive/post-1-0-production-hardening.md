# post-1.0 生产硬化 — API 冻结门禁、原生 smoke 与真实签名验证

> 状态: done（2026-12-25 随 `v1.1.0` PR #13 提交并发布：本地完成 G8 公开 API 冻结基线门禁、原生主线程 smoke 扩展、本机真实 Developer ID 硬签/验签与签名 DMG 证据、文档与证据矩阵同步；Apple 公证凭据 / `release` Environment secrets / 干净 macOS 12 与 Intel 测试机仍缺，真实公证分发、Gatekeeper 与正式签名更新演练按 2026-12-24 签字豁免继续 `不可验证`/`未执行`，未冒充通过）
> task-id: post-1-0-production-hardening
> 基线: `main` `75641c37b6489205d2e9d1cac541c215129b59c7`（`v1.0.0` 正式源码 Release 已发布；工作树干净）
> 来源: 对 `v1.0.0` 实现进度的深入分析结论（优先级 1 分发闭环、2 原生验证、3 1.0 API 治理、5 性能/可维护性度量）；规范 `DOCUMENT.md`/`TEST.md`/`AGENTS.md`。

## 目标、范围与非目标

**目标**：在 `v1.0.0` 之后继续推进生产化硬化，把“API 已冻结但缺机器强制”“Developer ID 签名未实跑”“原生 smoke 仍需扩大验证面”三项转化为可复现门禁/测试/四态证据。

范围：

1. **WP1 API 冻结基线门禁 G8**：复用 `internal/apidump` 的 AST 导出清单，对 `kite`/`ui`/`update` 的非 `Experimental:` 导出函数、方法、类型（含 struct 字段顺序与类型）生成规范化快照并提交 `website/scripts/api-freeze.json`；删除、接收者变更、签名/字段变更、未记录的新增符号均在 `doc:check` 失败；`--update-api-freeze` 仅用于有意变更；补齐正反例自测与门禁文档同步。
2. **WP2 原生后端验证扩展**：在 `internal/macos` 主线程隐藏窗口 smoke 中补充 `SetTitle`/`SetBackground`/`IsDark`/`ReduceMotionEnabled`/`SetTerminateAfterLastWindowClosed`（含 getter 回读）/`SetDisableAutomaticWindowTabbing`（含全局状态回读与恢复）验证，确认 purego 调用与 AppKit 状态一致。
3. **WP3 真实 Developer ID 签名链本机验证**：利用本机 2026-12-24 出现的有效 `Developer ID Application: wang jialong (4DWWF6YZRP)` 身份，实跑 `kite build -universal -sign ... -hardened-runtime -timestamp` 与 `kite dmg -sign ...`，验证 hardened runtime、timestamp、TeamIdentifier、universal2 双架构、app/DMG `codesign` 与 `hdiutil`；同时记录 `spctl`（Unnotarized Developer ID）与 `stapler`（无票据）的预期阻塞。
4. **WP4 文档/证据同步**：更新 `README.md` 当前边界、`stability.md` 证据矩阵（新增本机硬签/DMG 行）、`AGENTS.md`/`DOCUMENT.md`/`TEST.md`/`website/README.md` 的 G8 门禁说明与验证记录。

非目标：修改任何已冻结的导出 API/行为（本阶段无生产 Go 变更；仅测试与门禁/文档）；伪造 Apple 公证、Gatekeeper、VoiceOver、输入法或正式签名更新演练；在缺少 App Store Connect 凭据与 `release` Environment secrets 时上传伪公证二进制或 appcast；未经用户明确要求提交/推送/开 PR。

## 实施摘要

- **G8 门禁**（`website/scripts/check-docs.mjs`、`website/scripts/check-docs.test.mjs`、`website/scripts/api-freeze.json`）：
  - 新增 `buildAPIFreezeSnapshot` / `checkAPIFreeze` / `loadAPIFreezeBaseline`；符号 key 带包路径、kind、接收者类型与名称；签名去掉注释/接收者变量名，保留参数名与接收者 pointer/value 形态；struct 类型签名包含导出字段顺序与类型；`Experimental:` 符号与其 struct 字段全部排除出冻结基线（仍受 G5/实验区门禁约束）。
  - 基线 808 个非 Experimental 导出符号（当前 G5 全量 811 个导出符号含 3 个实验区符号，缺失 0、豁免 0）；基线外新增、删除或任何签名/字段变化均报错；`node scripts/check-docs.mjs --update-api-freeze` 生成/更新基线。
  - 新增 2 个门禁自测（基线漂移/Experimental 排除/接收者变更/字段删除/格式错误、`runDocChecks` 注入 inventory 漂移），门禁自测由 17 增至 19 条全部通过；`AGENTS.md`、`DOCUMENT.md`、`TEST.md`、`website/README.md` 同步 G8 说明。
- **原生 smoke**（`internal/macos/main_thread_smoke_test.go`）：扩展 4c2 段验证窗口标题/背景/外观/应用级退出策略/自动 tabbing 与 Reduce Motion 查询；子进程主线程 smoke 通过。修正分析口径：`go test -cover` 的父进程统计不包含子进程 smoke 执行的方法，因此 `app.go` 部分方法 0% 行覆盖不代表未测试。
- **真实签名链证据**：`kite build` 产出 Developer ID 硬签 universal2 `KiteCounter.app`（hardened runtime + timestamp，TeamIdentifier `4DWWF6YZRP`），`kite dmg -sign` 产出签名 `KiteCounter-1.0.0-universal2.dmg`（5.9 MB）；`codesign --verify --deep --strict`、`lipo -verify_arch arm64/x86_64`、DMG `codesign --verify --strict`、`hdiutil verify` 全部通过；`spctl -a -t exec` 明确 `rejected source=Unnotarized Developer ID`、`stapler validate` 无票据，证明公证凭据仍是唯一阻塞。
- **文档边界同步**：`README.md` 与 `stability.md` 记录本机硬签/DMG 验签通过，同时保留 Apple 公证/干净 macOS 12/Intel Rosetta 2 实跑 `不可验证` 与 `rc.1 → v1.0.0` 更新演练 `未执行` 的四态和已签字豁免声明。

## 验证证据与四态（2026-12-24，macOS 27.2.1 arm64 M1 Pro / Go 1.25.12 / Node 22.22.2）

| 验收项 | 四态 | 实际命令与结果证据 |
| --- | --- | --- |
| G8 门禁正反例自测 | `通过` | `cd website && node --test scripts/check-docs.test.mjs`：13 pass / 0 fail（含新增基线漂移与 `runDocChecks` 注入测试）；`node --test scripts/*.test.mjs`：19 pass / 0 fail |
| G8 基线生成与真实仓库对账 | `通过` | `node scripts/check-docs.mjs --update-api-freeze`：生成 `website/scripts/api-freeze.json`（808 个非 Experimental 符号，105K）；随后 `node scripts/check-docs.mjs`：42 内容页、41 侧边栏、26 组件页、11 指南，979 函数签名、79 结构体、30 CLI 参数，反向覆盖 811 导出符号（缺失 0、豁免 0）、API 冻结基线 808 符号、35 GitHub 链接、168 本地链接 |
| 完整文档门禁 | `通过` | `cd website && npm run doc:check` 退出 0：门禁自测 19 pass / 0 fail（`check-docs` 新增 G8 自测）、全站代码块 94 段 93 编译 + 1 `no-compile`、`astro check` 0 errors、构建 43 页、3666 个 `href`/`src` 0 缺失、sitemap 42 URL、robots 通过 |
| 原生 smoke 扩展 | `通过` | `CGO_ENABLED=0 go test ./internal/macos -run '^TestNativeMainThreadWindowLifecycleSmoke$' -count=1 -v`：child `KITE_WINDOW_SMOKE_OK`、PASS 5.18s；`CGO_ENABLED=0 go test ./internal/macos -count=1` 全包 `ok` 8.601s |
| 本机真实 Developer ID 硬签 universal2 app | `通过` | `CGO_ENABLED=0 go run ./cmd/kite build -universal -sign "Developer ID Application: wang jialong (4DWWF6YZRP)" -hardened-runtime -timestamp -name KiteCounter -id com.amuluze.kite.counter.hardening -version 1.0.0 -build-version 1 -o /tmp/kite-signing-check/KiteCounter.app ./examples/counter`；`codesign --verify --deep --strict` 返回 valid on disk / satisfies Designated Requirement；`codesign -dv` 显示 Authority=Developer ID Application: wang jialong (4DWWF6YZRP)、Timestamp、TeamIdentifier=4DWWF6YZRP、Runtime Version 12.0.0；`lipo -verify_arch arm64` 与 `x86_64` 均通过 |
| 本机真实 Developer ID 签名 DMG | `通过` | `go run ./cmd/kite dmg -o /tmp/kite-signing-check/KiteCounter-1.0.0-universal2.dmg -volname "Kite Counter" -sign "Developer ID Application: wang jialong (4DWWF6YZRP)" .../KiteCounter.app`；DMG 5.9 MB，`codesign --verify --strict` 通过，`codesign -dv` 显示同一 Authority/TeamIdentifier/Timestamp，`hdiutil verify` CRC32 VALID |
| Apple 公证 / Gatekeeper / 干净机与更新渠道 | `不可验证` / `未执行` | `spctl -a -t exec -vv`：`rejected source=Unnotarized Developer ID`；`xcrun stapler validate`：`does not have a ticket stapled`；无 App Store Connect API Key/notarytool profile/`release` Environment secrets、无干净 macOS 12/Intel 测试机；`rc.1 → v1.0.0` 正式签名更新与故障注入演练仍 `未执行`（已签字豁免） |
| 提交/PR/推送 | `未执行`（未授权） | 按 `AGENTS.md` 提交仅在用户明确要求时进行；本轮改动留在本地工作树，待用户确认后再走 PR/CI 流程 |

## 风险与回滚 / 幂等语义

- **API 冻结基线误伤维护**：基线只覆盖非 `Experimental:` 符号；文档注释/参数名之外的注释与空白不会触发；有意新增导出符号必须显式运行 `--update-api-freeze` 更新基线并补 `api.mdx`/组件页覆盖，避免静默漂移。`--update-api-freeze` 不影响 `doc:check` 流程，只在命令行显式调用时写文件。
- **快照路径/平台差异**：apidump 基于 Go AST 且在 `CGO_ENABLED=0` 下运行，macOS/Linux 输出一致；`api-freeze.json` 是 JSON 文本，PR 中可直接 diff 审查新增/变更签名。
- **原生 smoke 修改风险**：新增断言位于已有子进程主线程隐藏窗口流程，调用均为既有公开方法；若 AppKit 某版本不响应 `allowsAutomaticWindowTabbing` 会在 smoke 明确失败（可定位），不在普通无窗口 CI 主测试中触发窗口弹窗。
- **真实签名证据边界**：本机硬签通过不代表公证通过；证据只写入文档四态矩阵，不把 `不可验证` 改成 `通过`；已发布 `v1.0.0` tag/Release 不变。
- **回滚**：本阶段无生产 Go 逻辑变更，可 revert 本轮文档/门禁/测试改动；`website/scripts/api-freeze.json` 可由 `--update-api-freeze` 幂等重建。
