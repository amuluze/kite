# v1.0.0 — 正式冻结、全证据矩阵与发布

> 状态: done（2026-12-24 完成本地版本/文档/迁移指南/稳定性承诺/边界与阻塞状态更新及全量 Go/文档门禁；项目负责人已签字豁免全部未验证/未执行非关键边界并授权发布正式版；PR #12 → squash 合并 `794845c` → `main` CI 双绿 → annotated tag `v1.0.0` 与公开源码正式 Release 已完成并回读核验，发布结果见文末补记。真实公证分发、人工实机矩阵与正式签名更新演练仍按四态保持 `不可验证`/`未执行` 且已签字豁免，未冒充通过）
> task-id: v1-0-0-final
> 基线: `main` `51d1123`（`v1.0.0-rc.1` 已作为预发布 Release 发布且 `release.yml` 防覆盖 preflight 按设计拒绝改写；最新正式版本为 `v0.8.0`；开工时工作树干净）
> 来源: `.plans/archive/roadmap-v0-2-v1.md` §3.8 `v1.0.0-rc.1 → v1.0.0` 退出条件与 §4.1–4.4；规范 `DOCUMENT.md`（§3.10）/`TEST.md`（§8.1）/`AGENTS.md`。Task Spec 未单独建文件，范围与验收以本 Plan 和路线图 §3.8 为准；本轮用户指令为「按照路线图开始实现 v1.0.0 最终计划」。
> 环境取证（2026-12-24）: `security find-identity -v -p codesigning` 现有 1 个有效身份 `Developer ID Application: wang jialong (4DWWF6YZRP)`（v1.0.0-rc.1 开工记录为 0 个）；`xcrun notarytool history --keychain-profile` 对 `kite`/`notary`/`release`/`kite-notary` 均报无 Keychain 条目，`~/.appstoreconnect/private_keys` 不存在，shell 环境无 `APPLE_*`/`NOTARY_*`/`UPDATE_ED25519_*` 变量，GitHub `release` Environment secrets 只读 API 返回 404；本机系统 bun 为 1.3.11（不识别 `bun.lock` 的 `lockfileVersion: 2`），本轮通过临时 `/tmp/bun142`（npm `bun@1.4.2`，仅临时目录不改仓库/全局工具）执行冻结安装与 `doc:check`。

## 目标、范围与非目标

**目标**：按路线图 §3.8 退出条件把 `v1.0.0-rc.1` 的 API 冻结候选收口为正式 `v1.0.0` 版本交付：正式冻结承诺、完整迁移指南、全证据四态矩阵、发布前人工检查清单与可审计的发布阻塞说明。

范围：

1. **WP1 版本与迁移/稳定性文档收口**：`README.md`、`AGENTS.md`、`website/src/content/docs/docs/getting-started.md`、`docs/updating.md`、`docs/stability.md`、`api.mdx`、`docs.mdx` 从发布候选更新为 `v1.0.0`；迁移表保留 v0.1.0–v1.0.0-rc.1 并追加 v1.0.0 行（相对 rc.1 无导出签名/行为变化）；`v1.0.0` API 正式冻结与 semver 规则转正。
2. **WP2 证据矩阵与阻塞刷新**：更新 `v1.0.0` 证据项、`Developer ID` 证书现状、公证凭据缺失、`v1.0.0-rc.1` 已发布事实；`rc.1 → v1.0.0` 正式更新与故障包注入演练标 `未执行`，干净 macOS/公证/Gatekeeper 标 `不可验证`，人工 IME/VoiceOver/多屏/2h soak 维持 `未执行`，无任何必需项为 `失败`。
3. **WP3 门禁与记录**：运行 gofmt、`CGO_ENABLED=0` build/vet/全量 test、`-race ./ui ./update`、darwin/arm64 + linux/amd64 + windows/amd64 交叉 build 与 `cd website && bun run doc:check`；结果写入本 Plan 证据表与 `website/README.md` 验证记录。
4. **WP4 发布治理（已授权，执行中）**：项目负责人 2026-12-24 签字豁免并授权发布正式版；提交版本收口与豁免声明、PR/分支保护 CI 双绿、squash 合并、main CI 双绿、annotated tag `v1.0.0`、非覆盖公开源码正式 Release 与 Release Notes（含逐条豁免声明）。

非目标：修改任何稳定导出 API 或行为（`v1.0.0` 相对 `v1.0.0-rc.1` 仅版本/文档收口，`git diff --stat e49b68a..51d1123` 确认 rc.1 合并后仅有 `.plans`/`website/README.md` 收尾文档变更）；伪造 Apple 公证、Gatekeeper、VoiceOver、第三方输入法或 2 小时 soak 证据；在缺 App Store Connect 公证凭据时冒充正式签名产物或上传伪公证二进制；新增 Go/npm 直接依赖或自定义 Starlight 样式。

## 实施顺序

1. **S1 WP1 文档收口**：更新根 README/AGENTS 与文档站 6 处版本、迁移、稳定性与更新指南；在 `stability.md` 追加 v1.0.0 迁移行、发布前状态与阻塞/签字说明（原地增量，不新建平行页面，不改 sidebar）。
2. **S2 WP4 前置治理**：核对 `release.yml` preflight 所需的 README 精确字符串（`当前版本：\`v1.0.0\``）与 `v1.0.0-rc.1` 已发布记录，明确正式 Release 必须等待用户签字与发布授权。
3. **S3 WP3 门禁**：一次性跑完 Go 与文档门禁，把真实命令与数字回写本 Plan 和 `website/README.md`。
4. **S4 收尾（待办）**：发布人补齐外部证据/豁免签字后执行提交、PR、合并、tag、Release；任一必需项为 `失败` 时禁止发布。

## 实施摘要（本轮实际变更）

- `README.md`：当前版本改为 `v1.0.0`（明确 API 已冻结、相对 rc.1 无导出签名变化、最终证据与豁免待签字；当前已发布正式版仍为 `v0.8.0`、rc.1 为预发布）；快速开始 `go get ...@v1.0.0`；边界段更新为「本机现有 1 个 Developer ID 身份，但仍缺 App Store Connect 公证凭据、`release` Environment secrets 与干净测试机」，`rc.1 → v1.0.0`（或 `rc.2`）更新演练改标未执行。
- `AGENTS.md`：发布与版本段更新为当前源码版本 `v1.0.0`（正式 tag/Release 待全证据签字与授权）。
- `website/src/content/docs/docs/getting-started.md`：当前版本与 `go get` 示例改为 `v1.0.0`。
- `website/src/content/docs/docs/updating.md`：接入示例 `CurrentVersion`、`updatetool manifest` 版本/URL 示例改为 `1.0.0`/`v1.0.0`；固定 appcast URL 说明更新为发布后指向 `v1.0.0`，预发布演练钉住目标版本 Release URL。
- `website/src/content/docs/docs/stability.md`：API 冻结从「候选」转正为 `v1.0.0` 正式冻结；实验区改为可在后续 minor 调整；`update` 包正式签名链演练保持 `未执行`；标题与迁移说明改为「从 v0.1 到 v1.0.0 迁移一览」并追加 `v1.0.0` 行；矩阵阻塞原因更新（证书存在、公证凭据/环境 secrets/干净测试机缺失）；发布前人工 Checklist 第 1/7 项同步；新增「v1.0.0 发布前状态」；豁免段明确本轮未代签。
- `website/src/content/docs/api.mdx`、`website/src/content/docs/docs.mdx`：API 冻结说明与迁移范围改为 `v1.0.0`，指南卡片描述同步；未改任何生成区标记内内容（未改变导出符号）。
- `website/README.md`：验证记录追加本轮 `v1.0.0` 收口快照（含 bun 1.4.2 临时解释器与门禁数字）。

## 验证证据与四态矩阵（2026-12-24，macOS 27.2.1 arm64 M1 Pro / Go 1.25.12 / Node 22.22.2 / Bun 1.4.2（临时 `/tmp/bun142`））

| 验收项 | 四态 | 实际命令与结果证据 |
| --- | --- | --- |
| gofmt 与静态/无 cgo 构建/交叉编译 | `通过` | `gofmt -l .` 无输出；`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...` 退出 0；`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...`、`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`、`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` 全部退出 0 |
| 全量 Go 测试 | `通过` | `CGO_ENABLED=0 go test ./... -count=1 -timeout 300s` 所有包 `ok`（`internal/bundle` 49.409s、`internal/macos` 8.737s、`update` 6.647s、根包 3.461s；`internal/tools/gen_grapheme` 与 `internal/updatetestapp` 无测试文件） |
| 竞态测试 | `通过` | `CGO_ENABLED=0 go test -race ./ui ./update -count=1 -timeout 240s`：`ui` 2.177s、`update` 6.746s 均 `ok`，无 race 报告 |
| 文档冻结/反向覆盖/代码块编译/构建/链接与 sitemap | `通过`（本地检查；正式部署域名仍 `不可验证`） | `cd website`：临时 bun 1.4.2 `bun install --frozen-lockfile` 425 packages；`bun run doc:check` 退出 0：门禁自测 17 pass / 0 fail；`check-docs.mjs` 42 内容页、41 侧边栏、26 组件页、11 指南，979 函数签名、79 结构体、30 CLI 参数，反向覆盖 811 导出符号（缺失 0、豁免 0）、35 GitHub 源链接、168 本地链接；94 段代码块编译 93 段、1 段 `no-compile` 带原因；`astro check` 通过；构建 43 页；站内链接 3666 个 0 缺失；`sitemap.xml` 42 URL、`robots.txt` 通过（未配置 `site` 时 Astro sitemap 集成跳过警告为预期非阻断） |
| 版本收口与 API 冻结一致性 | `通过` | `README.md` 含 `当前版本：\`v1.0.0\``（满足 `release.yml` preflight 精确匹配）；`git diff --stat e49b68a..51d1123` 仅有 `.plans/v1-0-0-rc-1-updater-api-freeze.md` 与 `website/README.md`（rc.1 合并后无 Go 源文件/公开 API 变更）；本轮无 Go 代码变更，`stability.md` 迁移表与 `api.mdx` 冻结说明同步 |
| 本机凭证复核（Developer ID/公证凭据） | `通过`（现状核对）；真实公证分发 `不可验证` | `security find-identity -v -p codesigning` 返回 1 个有效 `Developer ID Application: wang jialong (4DWWF6YZRP)`（有效期 2026-09-11 至 2031-09-12，issuer Apple Developer ID CA G2）；但 `xcrun notarytool history --keychain-profile` 对 4 个常见 profile 均无条目，`~/.appstoreconnect/private_keys` 不存在，无相关环境变量，GitHub `release` Environment secrets 只读 API 404；未执行真实签名/公证/stapler/Gatekeeper，保持 `不可验证` |
| 干净 macOS 12 与最新 macOS 带 quarantine DMG Gatekeeper 放行、离线公证 staple、Developer ID Team ID 不变更新 | `不可验证` | 缺 App Store Connect 公证凭据、GitHub `release` Environment secrets 与干净 macOS 12/Intel 测试机；本机 ad-hoc codesign 与跨编译已有 rc.1 证据，不等于正式公证分发通过 |
| Intel 真机/Rosetta 2 运行正式 universal2 签名包 | `不可验证`（正式包）；`通过`（交叉编译） | 本轮 `GOOS=darwin GOARCH=arm64` 及既有 `macos-15-intel` x86_64 CI 交叉/原生构建通过；无正式 Developer ID 签名 universal2 DMG 在 Rosetta 2 实跑证据 |
| 正式签名旧版更新到 `v1.0.0`（或 `rc.2`）与故障包注入演练 | `未执行` | `v1.0.0-rc.1` Release 已发布；仍需公证凭据产出正式签名公证包后执行端到端更新与损坏包拒绝/自动回滚演练；本机 ad-hoc 更新成功/退出回滚/SIGKILL 崩溃回滚/PID 超时保护在 rc.1 已 `通过` |
| 人工输入法/Emoji/密码框矩阵、VoiceOver 朗读、多屏拔插/睡眠唤醒/跨应用剪贴板、2 小时 soak | `未执行` | 需人工桌面会话、辅助功能权限、物理硬件或长时运行；逐项发布前 Checklist 见 `stability.md`，未冒充通过 |
| 非关键边界豁免与 Release Notes签字 | `通过` | 项目负责人于 2026-12-24 明确签字豁免全部未验证/未执行非关键边界并授权发布正式版；`README.md`、`stability.md` 与 `v1.0.0` Release Notes 逐条记录豁免项，四态保持 `不可验证`/`未执行` 不冒充通过 |
| 提交/PR/合并/打 `v1.0.0` tag/公开 Release | `通过` | PR #12 CI run `51611672452` 双绿 → squash 合并 `794845cbddff7ac8567714dcf469e4ca47b76d53` → main CI run `51613262928` 双绿 → annotated tag `v1.0.0`（object `37007956e1e43ad533e67a320b931d79e69b18a7`）→ 公开源码 Release ID `496287886`（`prerelease=false`、`assets=0`、latest 指向 `v1.0.0`）；release.yml run `51614823227` preflight 防覆盖守卫按设计拒绝改写（dry-run/build-signed skipped） |

## 风险与回滚 / 幂等语义

- **提前把未发布版本写成已发布**：发布前 `README.md` 保留「当前已发布正式版：`v0.8.0`」并标注 `v1.0.0` 最终证据与豁免待签字；`AGENTS.md` 写明正式 tag/Release 待授权；发布结果补记后已回写为正式发布状态，避免文档与实际状态漂移。
- **豁免被默认代签**：所有 `不可验证`/`未执行` 项原样保留在 README 边界、`stability.md` 与发布前 Checklist；豁免由项目负责人在 2026-12-24 明确签字确认并授权发布，未由实现过程代签，四态不因豁免而改变。
- **缺公证凭据导致伪造通过**：只更新阻塞事实（有 Developer ID 证书、缺 App Store Connect 凭据/环境 secrets/干净测试机），不把伪工具契约测试或 ad-hoc 签名写成真实公证通过；`release.yml` 的 `build-signed` 只在 `release` Environment secrets 非空且 `dry-run` 通过后运行。
- **API 冻结漂移**：本轮仅文档/版本；无 Go 源码与公开签名变化，`doc:check` 979 条签名/79 struct/811 导出符号对账通过；若后续为证据补齐需要代码变更，只能缺陷修复/性能改进/纯增量且需重新跑全门禁。
- **回滚**：本轮为纯文档/计划变更，文档收尾提交可 revert；已发布 `v1.0.0-rc.1` 与正式 `v1.0.0` tag/Release 保持不变，不删除重写、不覆盖资产；后续补测或修复通过新版本 tag/Release 发布。

## Release Notes（2026-12-24 已发布，[GitHub Release](https://github.com/amuluze/kite/releases/tag/v1.0.0)）

- `v1.0.0`：Kite 1.0 正式版，API 正式冻结；相对 `v1.0.0-rc.1` 无导出签名/行为变化，升级只需 `go get github.com/amuluze/kite@v1.0.0`。
- 核心内容承接 rc.1：纯 Go `update` 包（Ed25519 appcast、防降级、下载 hash/签名/Team ID/票据校验、纯 Go helper 同卷原子替换与崩溃/非零退出回滚）、文档反向覆盖与代码块编译门禁、诊断基线；v0.1–v0.8 迁移见 `website/src/content/docs/docs/stability.md`。
- 已知边界与豁免项（项目负责人 2026-12-24 签字豁免，与 README「当前边界」一致）：正式签名公证商用分发（`不可验证`，缺 App Store Connect 凭据/干净 macOS 12/Intel 与 Rosetta 2 实机）、人工 IME/Emoji 矩阵与 VoiceOver（`未执行`）、多屏拔插/睡眠唤醒/跨应用剪贴板（`未执行`）、2 小时 soak（`未执行`）、正式签名包 `rc.1 → v1.0.0` 更新与故障注入演练（`未执行`）。本版本正式分发以源码与 Go module 为主（GitHub Release 无二进制资产）；没有任何必需项为 `失败`。

## 发布结果补记（2026-12-24）

| 环节 | 状态与回读证据 |
| --- | --- |
| PR #12 与 PR CI | 分支 `feat/v1.0.0-final` 提交 `d853746626d4ae9d3bd1b88801b784bd47b7fc34`（9 文件）；PR #12 CI run [`51611672452`](https://github.com/amuluze/kite/actions/runs/51611672452)：`go` job `159525224820`（`macos-15-intel`，`pass` 3m49s）与 `docs` job `159525225371`（`ubuntu-latest`，`pass` 1m3s）双绿 |
| Squash 合并与 main CI | 2026-12-24 squash 合入 `main` 为 `794845cbddff7ac8567714dcf469e4ca47b76d53`；合并提交 `main` CI run [`51613262928`](https://github.com/amuluze/kite/actions/runs/51613262928)：`docs` job `159530560180`（`pass` 45s）、`go` job `159530560612`（`pass` 3m42s）双绿后才打 tag；特性分支远端已由合并命令删除 |
| Annotated tag `v1.0.0` | 本地 tag object `37007956e1e43ad533e67a320b931d79e69b18a7`；GitHub ref API 回读 `object.type=tag`、tag object API 回读 `object.type=commit` 且 peel 为 `794845cbddff7ac8567714dcf469e4ca47b76d53`，与合并提交一致 |
| 公开正式源码 Release | [Kite v1.0.0](https://github.com/amuluze/kite/releases/tag/v1.0.0)（REST ID `496287886`）：`publishedAt=2026-12-24T15:28:03Z`、`prerelease=false`、`draft=false`、`assets=0`（仅源码归档；`archive/refs/tags/v1.0.0.tar.gz` 实测 HTTP 200）；`/releases/latest` 回读已从 `v0.8.0` 切换到 `v1.0.0`；Release Notes 逐条写入项目负责人 2026-12-24 签字豁免的非关键边界 |
| 保留触发的 `release.yml` 实跑结果 | workflow run [`51614823227`](https://github.com/amuluze/kite/actions/runs/51614823227)（`event=push` tag `v1.0.0`）结论 `failure`：`preflight` job `159535814904` 在「Verify tag ancestry CI and non-overwrite」步骤 `失败`，日志为 `##[error]Release v1.0.0 already exists; refusing to overwrite published release assets`（semver、`origin/main` 祖先、README `当前版本` 匹配与 `go`/`docs` 检查均通过后命中防覆盖守卫）；`dry-run` job `159535930610` 与 `build-signed` job `159535930495` 均 `skipped`，未触碰 secrets、未上传资产、未改动 tag 与 Release |
| 收尾提交与收尾 CI | 本补记与 `website/README.md` 快照更新后复跑 `cd website && npm run doc:check`（退出 0）并在 `main` 提交收尾文档、推送；收尾提交哈希、推送与 `main` 收尾 CI 结果记录于最终回复与 GitHub Actions 回读（收尾提交不改变任何行为/版本内容） |
