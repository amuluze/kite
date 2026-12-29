# Kite 文档系统规范

> **项目版规范**：规定 Kite 仓库「这类事实写在哪、怎么写、谁来维护、如何证明没写错」——文档分层、所有权、写作与引用、生命周期、门禁与评审。
>
> 本文件按项目约定落地为 Kite 项目实例：Kite 的用户文档与 API 参考以 `website/`（Astro 6 + Starlight 0.40）为主站，不维护通用文档模板中的 `.docs/modules`、OpenAPI 清单或 `CLAUDE.md` 逐字副本。为兼容已安装技能（`.omp/skills/`）的章节引用，保留 §0–§10 编号及 §0.2、§0.3、§0.6、§3.4、§3.10、§5、§6.1、§8.1、§9 锚点；未启用的可选机制（Domain Spec 等）按需启用。配套规范为项目根 `TEST.md`，设计意图实例见 `DESIGN.md`。

## 0. 规范定位

### 0.1 回答的问题

| 问题 | 对应章节 |
|------|----------|
| 这类事实写在哪、谁负责 | §1 事实模型、§2 所有权、§3 文档类型、§4 新增与迁移、§10 决策表 |
| 应该怎么写、怎么引用 | §6 写作与引用 |
| 如何证明没有写错 | §8 门禁与验收、§9 评审清单 |

本文不重复项目介绍、完整模块清单、设计 token 取值与门禁脚本实现；这些分别属于根 `README.md`、`ui/` 源码、`DESIGN.md` 与 `website/scripts/`。

### 0.2 规范性用语

根规范、技能内规则及其落地实例统一使用：

| 用语 | 含义 |
|------|------|
| **必须 / 禁止** | 违反即视为缺陷；需要例外时先修改规范，不得静默偏离 |
| **应 / 不应** | 默认遵守；偏离时必须在同一变更中说明理由 |
| **可以 / 可** | 允许的实现选择，不构成验收承诺 |

### 0.3 项目约定与默认值

目录名、命令名、状态枚举属于**项目约定**，在 Kite 全仓统一如下（不采用通用模板的其他同名默认项）：

| 约定项 | Kite 约定 | 承载内容 |
|--------|-----------|----------|
| 用户文档主站 | `website/src/content/docs/` | Starlight 内容集合：指南 `docs/*.md`、组件页 `components/*.md`、总览 `docs.mdx`、组件目录 `components.mdx`、首页 `index.mdx`、API `api.mdx`、案例 `showcase.mdx` |
| 站点导航配置 | `website/astro.config.mjs` | Starlight 集成与 `sidebar`（显式 slug 列表，顺序即侧边栏顺序） |
| 站点构建配置与预设 | Starlight 0.40 默认预设 | 禁止 `customCss`、主题/颜色 token 定制、布局/组件覆盖；详见 `website/README.md` |
| 用户快速入口 | `README.md` | 项目定位、快速开始、API 速览、打包命令、精简架构与目录索引 |
| 协作入口 | `AGENTS.md` | 协作命令、目录地图、约束与工作流；当前不维护 `CLAUDE.md` 副本（若日后新增副本则必须逐字一致） |
| 设计意图实例 | 根 `DESIGN.md` | 受众与核心任务、视觉语言、语气文案、禁用套路、唯一视觉主角（无分层模块 DESIGN.md） |
| 领域约束目录 | `.specs/domain/`（已启用；当前 `component-extension.md`） | Domain Spec 长期不变量：Kite 组件扩展、可选包分层/依赖边界、稳定化与文档/门禁同步；其他领域按需新增 |
| 任务规格目录 | `.specs/tasks/`（本地活动）与 `.specs/tasks/archive/`（归档入 git） | 活动 Task Spec 被 `.gitignore` 忽略、仅本地使用；完成后标 `done`/`dropped` 移入 `archive/` 并随 git 分发（归档状态由 `checkRepoLayout` 核对） |
| 实施计划目录 | `.plans/`（活动）与 `.plans/archive/`（归档） | `.plans/<task-id>.md` 只放 `planned`/`in_progress` 活动计划；`done`/`dropped` 计划移入 `.plans/archive/<task-id>.md`（由 `checkRepoLayout` 门禁核对） |
| 文档清单 | 不显式维护 `MANIFEST.yml` | 受管内容页集合 = `website/src/content/docs/` 下非草稿文件集合，与 `sidebar` 双向对账 |
| 文档门禁命令 | `cd website && npm run doc:check` | 门禁自测（`node --test scripts/*.test.mjs`）→ 源级结构/目录/API/CLI/清单对账（`check-docs.mjs`）→ Go 代码块实编译（`check-code-blocks.mjs`）→ `astro check` → `astro build` → 产物链接/锚点扫描（`check-links.mjs`）→ sitemap/robots 校验（`check-sitemap.mjs`） |
| 执行验证命令 | 根目录 `CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` | 对应通用规范的 `doc:verify` 执行子集 |
| 文档站维护说明 | `website/README.md` | 站点命令、内容契约、品牌资产、容器部署与带日期验证记录 |
| CI | `.github/workflows/ci.yml`（必需 `go` 在 macos-15-intel，非阻断 `go-arm64` 在 macos-latest，必需 `docs` 在 ubuntu-latest） | `go` job（原生 x86_64 测试、gofmt、无 `import "C"`、`CGO_ENABLED=0` build/vet/test、`go test -race ./ui/... ./update ./apps/repolens/internal/appui`、darwin/arm64 交叉 build 与 linux/windows 交叉 build/`app` 包交叉 `go vet ./app`）、非阻断 `go-arm64` job（`continue-on-error: true`：原生 arm64 `build`/`test` 与上述 `-race`）与 `docs` job（`bun install --frozen-lockfile` + `bun run doc:check`）；`main` 分支保护要求 PR 与 `go`/`docs` 必需检查通过 |
| 正文语言 | 简体中文；标识符、命令、配置键保留原样 | 与使用者一致 |
| Domain Spec 状态 | `draft` / `stable` / `deprecated` | 见 §7 |
| 任务状态 | `planned` / `in_progress` / `done` / `dropped` | 见 §7；元数据统一用引用块 `> 状态:` |
| 验证结果 | `通过` / `失败` / `未执行` / `不可验证` | 见 `TEST.md` §8.1 |

### 0.4 落地级别

Kite 采用「L1 规范主体 + G1–G8 自动化门禁（G0 人工清单复核；G4 的 Go 测试/构建由 CI `go` job 执行）」：

- **必备文档**：`README.md`、`AGENTS.md`、`DESIGN.md`、`DOCUMENT.md`、`TEST.md`、`website/README.md`、`website/src/content/docs/` 全套内容页。
- **核对手段**：分层门禁的唯一映射表见本文件 §8.2（G1 结构/布局/产物链接、G2 `go doc` 签名对账、G3 CLI 参数对账、G4 门禁自测/类型检查/构建/Go 测试、G5 反向符号覆盖、G6 文档代码块编译、G7 sitemap/robots、G8 API 冻结）；不在本节重复列举门禁子项以免漂移。
- 从其他仓库复制通用规范或技能文件时，禁止把原模板的项目背景、尖括号命令占位符或不适用的目录默认值留在正文中充当项目事实。

### 0.5 规范、规则与实例的分工

| 文件 | 位置 | 负责 | 不负责 |
|------|------|------|--------|
| `DOCUMENT.md` | 项目根 | Kite 文档分类、所有权、写作引用、同步触发与文档门禁目标 | 具体组件参数表、视觉 token 值 |
| `TEST.md` | 项目根 | Kite 测试分层、测试设计、运行命令与验证证据格式 | 文档结构契约细节 |
| `AGENTS.md` | 项目根 | 协作入口实例：命令、目录地图、关键约束与文档同步硬约束 | 长篇组件教程、通用规则正文 |
| `DESIGN.md` | 项目根 | Kite 设计意图实例 | 通用设计流程、Go API 签名 |
| `website/README.md` | `website/` | 文档站维护操作手册（命令、页面结构约定、部署与品牌资产） | 重复本规范的通用原则 |
| `website/scripts/*.mjs` | `website/scripts/` | 门禁逻辑实现与隔离反例自测 | 把具体页面数量或模块清单硬编码进脚本 |

### 0.6 技能如何引用规范

技能在「前置输入」的「规范依据」里按以下顺序解析，不得引用不存在的文件：

1. **根规则**：读项目根 `DOCUMENT.md`、`TEST.md`；项目未落地时，从技能目录向上查找最近的同名文件。
2. **技能内规则**：AGENTS/DESIGN 的通用规则读技能自己的 `references/`；需要跨技能规则时读已安装的相关技能目录，不读项目根实例正文充当通用规则。
3. **内嵌要求**：以上都读不到时按技能内嵌的最低要求执行；不停步，也不把模板占位符当项目事实。

Kite 的可选目录 `.specs/domain/`、`.specs/tasks/` 不存在时，技能按其「文件不存在时按仓库现有事实继续」规则跳过，不视为缺陷。

## 1. 文档体系与事实模型

文档按**事实类型**分层，不按文件数量分层。先判断「这是哪一种事实」，再决定落点。

| 事实类型 | Kite 权威来源 | 人读落点 | 不写什么 |
|----------|---------------|----------|----------|
| 公开 API 签名（包/函数/方法/struct 字段） | Go 源码导出声明（以 `CGO_ENABLED=0 go doc -all` 为准） | `website/src/content/docs/api.mdx` 与各组件页 `## API` 表 | 手抄后不再对账的旧签名、编造的参数名 |
| 组件行为、键盘、状态与交互细节 | `ui/*.go` 行为与 `ui/*_test.go` 测试 | 对应 `components/<slug>.md` | 与代码不符的键盘行为、未实现的「可交互 Web 预览」承诺 |
| 跨组件规则（信号、布局、样式、输入、测试、IME、打包、架构） | `ui/`、`app/`（壳层包）、`cmd/kite` 实现与测试 | `website/src/content/docs/docs/*.md` | 复制组件页整表造成两处漂移；跨组件规则在指南写一次，组件页摘要+链接 |
| 长期不变量（仅当建立 Domain Spec） | `.specs/domain/`（由业务/外部约束建立） | `.specs/domain/<domain>.md` | 临时实现步骤；未建立时不阻塞开发 |
| 快速开始、项目定位、特性概览 | 可执行示例与当前特性 | 根 `README.md`、`website/src/content/docs/index.mdx`、`docs.mdx` | 第二份完整 API 参考、未标来源的统计数字 |
| 设计意图与视觉约束 | `DESIGN.md` 与 `ui/theme.go` token | `DESIGN.md`、`docs/styling.md` | 把临时实现反推为不可变设计意图 |
| 打包参数、默认值与产物布局 | `cmd/kite` 源码与 `kite build -h` | `docs/packaging.md`、根 `README.md` | 未验证的签名/公证能力承诺 |
| 文档站命令、部署与品牌约定 | `website/package.json`、`Dockerfile`、`compose.yml`、`nginx.conf` | `website/README.md` | 手抄的页面数/组件数/链接总数 |
| 导航与协作约束 | 仓库脚本与 CI 配置 | `AGENTS.md` | 长篇业务事实正文 |
| 过程决策与计划 | 本次任务要求与实施记录 | `.plans/`（活动）、`.plans/archive/`（已完成/废弃归档）、可选 `.specs/tasks/` | 长期行为约束的唯一副本 |

源码、配置、测试与运行结果是「当前实现」的最终事实；文档负责可读索引与稳定约束，不替代源码。

### 1.1 冲突裁决

按**主张类型**裁决，不设单一全局「文档优先级」：

| 冲突类型 | 以谁为准 | 后续动作 |
|----------|----------|----------|
| 已声明领域不变量冲突（仅针对已存在的 Domain Spec） | Domain Spec | 先确认约束是否变更，再同步实现与文档站 |
| 当前实现是否已落地、公开签名是什么 | 源码、编译类型、`go doc`、测试结果与实际运行 | 修正文档站、`README.md` 等描述；发现测试与预期不符先查证而非抄现状 |
| 设计应然冲突 | `DESIGN.md` → 模块/页面设计意图 → 实现表现 | 需要例外先说明理由并改 `DESIGN.md` |
| 组件交互细节冲突 | 对应组件页与引擎测试共同指向的真实行为 | 组件页写细节；`input.md` 只保留跨组件规则并链接，消除多处列表不一致 |
| 仅叙述重复 | 该主张的唯一所有者（见 §2.1） | 删除副本，保留相对/站内链接与一句摘要 |

禁止用当前实现反推设计意图；禁止把通用模板的默认值当成 Kite 现状。

### 1.2 一条规则一个落点

同一主张只能有一份完整正文：

- **API 签名**：源码为源，`api.mdx` 与组件页 `## API` 表格提供查询入口，并由 `check-docs.mjs` 对账；正文散文中不重复粘贴大段签名。
- **组件行为细节**：组件页拥有细节（按键表、尺寸常量、边界）；`docs/input.md`、`docs/layout.md`、`docs/styling.md` 拥有跨组件规则，涉及单个组件细节时用链接指向组件页。
- **命令与路径**：根 `AGENTS.md` 与 `website/README.md` 各写本工作目录的命令；根 `README.md` 只给面向用户的快速命令与指向文档站的链接，不复制 `AGENTS.md` 约束表。
- **设计 token 默认值**：`ui/theme.go` 是源码事实，`DESIGN.md` 写视觉意图，`docs/styling.md` 写 token 使用方式；颜色数值若手抄必须核对源码。

需要跨文档协同时写「见 X」链接加一句摘要，不复制完整表格。

### 1.3 当前、历史与计划

所有文档必须明确**事实时态**：

- **当前事实**：用现在时，可追溯到当前源码、配置或运行结果。
- **历史快照**：必须带日期或明确标注「历史」（如 `website/README.md` 的「验证记录」列表），不得用现在时暗示今天仍得到同一数字。
- **计划 / 未实现**：必须写「计划 / 未实现 / 暂不支持」，不得用「已支持」；未验证的实机能力写清「已接入但未完整实机验证」等真实状态（见 `TEST.md` §8.1）。
- **不可复现数字**：只允许作为带日期和测量条件的历史记录；否则删除或交给门禁输出。

## 2. 权威与所有权

### 2.1 所有权表

| 文档 / 目录 | 所有者 | 可以写 | 不应写 |
|-------------|--------|--------|--------|
| `DOCUMENT.md` | 文档治理维护者 | 文档分类、所有权、写作引用、同步矩阵、门禁规则 | 组件级参数表、视觉 token 值 |
| `TEST.md` | 测试治理维护者 | 测试分层、断言/隔离规则、命令与证据格式 | 具体测试用例清单正文 |
| `AGENTS.md` | 协作入口维护者 | 摘要、文档地图、关键目录、开发与门禁命令、硬约束 | 长篇实现说明、重复组件页规则 |
| `README.md` | 用户入口维护者 | 定位、特性、快速开始、常用 API 示例、打包与精简架构、文档索引 | 作为 API 签名的唯一来源、易漂移手工统计 |
| `DESIGN.md` | 设计意图维护者 | 受众、视觉语言、文案语气、禁用套路、视觉主角 | 源码字段链路、组件 API 表 |
| `website/README.md` | 文档站维护者 | 环境要求、脚本命令、目录说明、内容维护步骤、默认预设约束、品牌资产、容器部署、带日期验证记录 | 无门禁来源的手抄计数 |
| `website/src/content/docs/api.mdx` | API 文档维护者 | 按包/主题分组的公开 API 签名与摘要表 | 未经 `go doc` 核对的签名 |
| `website/src/content/docs/components/<slug>.md` | 组件维护者 | 简介、源码链接、Go 示例、行为/键盘/布局规则、`## API`、`## 相关组件` | Web 模拟预览代码、与其他组件页混抄的规则 |
| `website/src/content/docs/components.mdx` | 组件目录维护者 | 按用途分组的 `CardGrid`/`LinkCard` 入口与指向示例的命令 | 与 `components/` 文件集合不一致的卡片集合 |
| `website/src/content/docs/docs.mdx` | 文档总览维护者 | 全部指南与参考入口卡片 | 漏掉某篇非草稿指南的卡片集 |
| `website/src/content/docs/docs/*.md` | 对应主题负责人 | 编程模型、布局、样式、输入、测试、架构、打包指南 | 组件页已有大表的逐字副本 |
| `website/astro.config.mjs` | 站点导航维护者 | 站点元数据、locale、sidebar slug 与分组标签 | 自定义样式与主题覆盖 |
| `website/scripts/*.mjs` | 门禁维护者 | 可复用检查逻辑、CLI 入口、基于临时目录/合成输入的反例自测与确定性生成器 | 写死的页面数量或组件 slug 白名单（组件清单写在 JSON 数据文件） |
| `website/scripts/optional-components.json`、`generate-optional-component-pages.mjs` | 可选包文档维护者 | 可选包/组件条目、slug、构造器与 `source` 映射、`stable` 状态及生成模板 | 手改生成产物后不运行生成器同步 |
| `.plans/`（本地活动）、`.plans/archive/`（归档）、`.specs/tasks/`（本地活动）与 `.specs/tasks/archive/`（归档） | 任务执行者 | 目标、范围、计划、进度、证据映射；归档时保持原样并同步所有引用路径 | 长期约束的唯一副本 |
| `.specs/domain/`（可选） | 领域负责人 | 长期不变量、规则、状态、失败语义、验收 | 临时实现路径、视觉取值 |

### 2.2 入口文件约束

- 根 `AGENTS.md` 的「文档地图」必须覆盖根级受管文档与 `website/` 文档站入口；新增根级文档或交付单元（如新增 CLI）必须补目录/文档地图与验证命令。
- `AGENTS.md` 中的命令必须写明执行目录，且在该目录真实可执行（非交互）。
- Kite 当前不维护 `CLAUDE.md` 副本；若未来创建工具副本，必须逐字同步并在门禁或人工核对中保持一致。
- 入口只做导航与约束，不复制组件页或 Domain Spec 正文。
- **目录地图与目录树同步**：`AGENTS.md` 的 `## 关键目录` 表第一列必须用反引号给出以 `/` 结尾的仓库相对目录路径，且列出的每个目录必须在 git 候选跟踪集中存在，并覆盖该集合里的全部顶层目录（包含 `.github`、`.plans`、`.specs` 等被 git 跟踪的隐藏顶层目录；仅排除本地忽略目录与 `node_modules`）；`README.md` 的 `## 目录` 代码树中每一项首字段（多文件用 ` / ` 分隔）必须是仓库根下真实存在的文件或目录路径（含按缩进解析的嵌套子项）。目录、`.plans/` 或 `.specs/tasks/` 布局调整后由 `check-docs.mjs` 的 `checkRepoLayout` 自动核对。存在性判断在 git 仓库内基于 `git ls-files --cached --others --exclude-standard`（git 跟踪索引 + 未被 `.gitignore` 忽略的新文件），**禁止使用 `fs.existsSync` 判断被忽略的本地目录（如 `.omp/skills/`）是否存在**——本地有而干净 CI checkout 没有的路径必须明确拒绝，保证本地与 CI 判定一致；同理 `.specs/tasks/*.md` 的本地被忽略草稿也不参与 CI 状态判定。

### 2.3 生成与人工维护

- 门禁与 `go doc` 负责核对签名、结构体字段、文件集合与链接；人工负责示例可读性、边界解释与结论。
- 禁止用通用模板整体覆盖已有正文；修订必须基于当前内容增量完成（保留技能引用的章节锚点）。
- 自动对账的计数由脚本运行时输出（如 `check-docs.mjs` 的汇总行），不在文档正文手抄维护。
- 可选组件条目页、`astro.config.mjs` 的 `optional-components` 区间、`components.mdx` 的「可选组件包 · Optional Packages」区间以及 `api.mdx` 的生成区间均由对应生成脚本确定性重生成；生成脚本使用 `invoked` 守卫（仅直接执行时写文件），纯构造函数导出供 `*.test.mjs` 直接断言。
- 示例代码中的 API 调用必须来自真实导出符号；修改组件签名时必须同步检查示例代码块（即使示例块没有参与逐字签名匹配）。

## 3. 文档类型与最低结构

### 3.1 协作入口文件

`AGENTS.md` 必须包含：项目定位摘要、文档地图、关键目录、开发/验证命令（含工作目录）、协作工作流与关键约束。命令中的路径与工具版本前提与 `go.mod`、`website/package.json` 一致；若日后增加 `CLAUDE.md` 副本，入口与副本逐字一致。

### 3.2 `README` 与文档站首页/总览

- `README.md` 必须包含：项目是什么、核心能力/特性、快速开始（含 `CGO_ENABLED=0` 要求与 macOS/Go 版本前提）、API 速览、打包入口、架构概览、当前边界、文档站索引。
- `website/src/content/docs/index.mdx`（splash 首页）使用 Starlight 默认 `hero` 与内置卡片组件；`docs.mdx`（文档总览）用 `LinkCard` 覆盖全部指南与主要参考页。
- 二者不是组件 API 的完整实现源；与实现冲突时修正文档或链接到组件页/API 参考。

### 3.3 设计文档

根 `DESIGN.md` 声明项目设计意图五区：受众与核心任务、视觉语言、语气与文案规则、本项目禁用的默认套路、唯一视觉主角。设计 token 的实现真值在 `ui/theme.go`；`DESIGN.md` 不写 Go 源码字段链路或组件签名，也不写未验证的「已落地」视觉断言。

### 3.4 Domain Spec

> 适用范围：Kite 按需使用（`.specs/domain/` 存在对应领域文件时必须遵守本节；目录不存在时不强制新建）。

每份必须包含：

- **元数据**（非占位符，统一引用块形式）：`> 状态:`、`> 最后更新:`、`> 来源:`。来源写明约束来自业务意图、外部约束、事故，还是对既有实现的反推；反推时列出反推了哪些实现面。
- **设计意图与边界**：本领域管什么、不管什么。
- **核心概念与术语**（适用时）：关键概念的判定口径与命名，只写领域语义。
- **约束空间**：不变量（始终成立）与规则（允许 / 禁止），每条带稳定编号与可执行或可审查的验收方式。
- **对外可观测行为**（适用时）：场景 → 输入 → 可观测结果（可对应到 `ui.NewTester` 或窗口事件的可观测结果）。
- **状态模型与迁移**（适用时）：迁移表标明允许 / 禁止。
- **错误条件与失败语义**：可观测表现、是否可恢复、是否幂等。
- **结果约束**（非功能）：可追踪、确定性、一致性等。
- **与其他领域概念的关系**：双向对称的链接（仅当存在其他领域文件时）。

写作规则：

- 编号格式为「前缀 + 序号」（如 `UI001`）；前缀全仓唯一，类型字母（不变量 / 规则）是否编入前缀由项目决定。
- 编号一经发布不得复用；废弃约束保留可追踪的废弃 / 替代说明。
- 只写长期成立的语义，不写实现步骤、临时路径、技术选型、视觉取值或未决方案。
- 阈值必须写清测量方法与适用范围；无法解释的阈值标为待验证假设。
- 当前实现的偶然不升格为领域不变量；确需记录时标为实现事实。

### 3.5 组件页、可选包概览页与指南页

`components/` 下的页面分三类，三类页面均须满足门禁强制的最低章节契约（`checkStructure` 核对非空 `title`/`description`、正文无一级标题 `#`、GitHub `blob/...` 源码链接本地存在、`## 示例`、`## API`、`## 相关组件` 三个二级标题以及 `components.mdx`/sidebar 卡片覆盖）：

1. **核心手写组件页**（如 `components/button.md`）：
   - 简介段落 + 至少一个指向本仓库真实源码文件的 GitHub `blob/main/...` 链接。
   - `## 示例`：一个或多个 `###` 小标题 + 说明 + `go` 代码块（非 `no-compile` 块由 `check-code-blocks.mjs` 实编译）。
   - 行为/状态章节：交互组件写键盘与焦点（如 `## 键盘与状态` 或明确的键盘表），布局/文本组件写布局与边界规则（`Sheet`/`Drawer` 等简短页可将行为写入示例说明小节，标题名不强制统一）。
   - `## API` 表格：首列标题用 `名称`，签名列放 `` `func ...` `` 或 `` `type X struct { ... }` ``；同一行多个签名用 `·` 分隔以便 `go doc` 门禁核对。
   - `## 相关组件`：链接到相关组件页。
2. **可选组件包概览页**（手写维护，12 个可选域各一篇）：`optional-components.json` 的 `overview` 指定 slug；与组件条目 slug 冲突的 4 个域使用 `package-calendar`、`package-chart`、`package-command`、`package-markdown` 文件名（例如 `package-calendar.md` 是 `ui/calendar` 包概览，`calendar.md` 是 `Calendar` 组件条目页）。正文含包定位与源码链接、可编译的 `## 示例` 组合代码块、简短的 `## 使用边界` 说明、索引本包构造器/类型的 `## API` 表（首列可用 `组件`）和指向本包代表组件页的 `## 相关组件`。生成器要求概览页预先存在，不会覆盖它。
3. **可选包组件条目页**（生成文件，当前由清单生成紧凑参考页）：由 `node scripts/generate-optional-component-pages.mjs` 从 `optional-components.json` 生成，正文含符号来源与 `stable`/`Experimental:` 说明、源码链接、`## 示例`（导入与构造器引用代码块，并链接到包概览的组合示例）、`## API`（首列 `符号`，签名来自 `apidump`）以及链接回包概览与同包条目的 `## 相关组件`。具体组件的键盘/状态细节不在各生成条目页重复手抄，统一由包概览的「使用边界」与源码测试承载。

指南页 `website/src/content/docs/docs/<slug>.md` 约定：frontmatter 含 `title`/`description`，正文不含一级标题，顺序由 `astro.config.mjs` sidebar 控制，并在 `docs.mdx` 有入口卡片（门禁强制）。指南必须写清适用前提、边界与未实现项，跨组件规则不在多个指南里各写一套。

### 3.6 架构与数据流

`docs/architecture.md` 维护平台分层（`app` / `ui` / `internal/macos`）、依赖方向（`ui` 不依赖 macOS）、渲染与事件链路、无 cgo 边界及「已实现 / 当前边界」对照；`docs/programming-model.md` 维护视图只运行一次、Signal/Memo/Effect/Bind 生命周期、`Show`/`Each` 结构变化与 `Post` 跨线程模型。具体 API 签名引用 `api.mdx` 或写可经 `go doc` 核对的行内签名，不复制整份函数表。

### 3.7 API 参考与签名契约

- `api.mdx` 按分组列出公开 API，表格列为 `名称 | 签名 | 说明`；表格内 Markdown `|` 需转义为 `\|`。
- 函数/方法签名写 `` `func ...` ``，同一行多个签名用 `·` 分隔；struct 定义写 `` `type X struct { ... }` ``。
- `check-docs.mjs` 对 `GO_PACKAGES` 列出的全部公开包（`app` 包 `github.com/amuluze/kite/app`、`/ui`、`/update` 与 12 个 `ui/<domain>` 可选包）运行 `CGO_ENABLED=0 go doc -all` 核对签名与字段（忽略 receiver 变量名与空白差异，参数名、参数/返回类型、泛型约束、字段顺序须一致；同名类型 struct 集合按精确字段块匹配）。
- 源码链接优先给文件或符号链接（`https://github.com/amuluze/kite/blob/main/<path>`），避免写易漂移的 `#L` 行号；链接路径必须在当前仓库存在（门禁检查）。
- 组件签名或行为变更时，必须同步更新 `api.mdx`、对应组件页 `## API` 与相关示例代码块。

### 3.8 打包、代码签名与部署文档

- `docs/packaging.md` 的 `build`/`dmg`/`notarize` 参数名、默认值与约束必须与 `go run ./cmd/kite __flags-json`（与 `kite build -h`、`dmg -h`、`notarize -h` 共享 FlagSet）及 `cmd/kite` 校验逻辑一致（G3 三表门禁自动核对，标题固定为 `### kite build 参数` 等）；写清 `-dir` 与相对路径解析规则、`CGO_ENABLED=0` 行为、`universal2` 合并顺序与签名时机、临时 staging 目录构建验签后的同卷严格原子替换（`internal/bundle` `replaceBundleAtomically`：已有目标先 rename 到同级 `.kite-backup-*` 备份目录，再 rename staging 就位；发布失败时备份 rename 回滚，回滚本身失败时保留备份并在错误中返回备份路径）与不覆盖非 `.app` 目录（缺 `Contents/Info.plist`）的安全边界。
- `kite dmg`、`kite notarize`、`.github/workflows/release.yml` 与 `update/` 自动更新包均已实现：文档必须按 `TEST.md` §8.1 四态区分“已实现且有自动化测试”与“真实凭据/干净机结果”——曾于 2026-12-25 在本机用 1 个 Developer ID 身份实测硬签 app/DMG 的 `codesign`/`lipo`/`hdiutil` 检查通过（当前钥匙串已复核为 0 个有效身份）；Apple 云端公证票据（stapler 真实票据）、带 quarantine 的干净 Mac Gatekeeper 放行与正式签名更新链路在缺 App Store Connect 公证凭据或 `release` Environment secrets 时标 `不可验证` 或 `未执行`（沿用 `docs/stability.md` 已记录的签字豁免），**禁止把伪工具契约测试或 ad-hoc 测试写成真实 Apple 公证/正式分发通过**。`kite icon` 参数不写进 `packaging.md` G3 三表，而在 `components/icon.md` 的 `### 参数一览` 表维护（改动 `icon` 参数时同步核对 `kite icon -h` 与该表）。自动更新的 `update/` 细节归 `docs/updating.md`，跨包规则引用时不整段复制参数链。
- `website/README.md` 容器章节与 `Dockerfile`、`compose.yml`、`nginx.conf` 保持一致（基础镜像、构建命令、端口映射与环境变量 `KITE_WEBSITE_PORT`、缓存策略）；未执行过的部署验证不得写成通过。

### 3.9 台账与证据记录

Kite 不维护独立的 `project-analysis.md` 盘点台账；盘点与验证证据按以下方式记录：

- **自动库存**：由 `check-docs.mjs`（含 `checkRepoLayout` 输出的目录地图/目录树项数与计划/Task Spec 计数）与 `check-links.mjs` 在运行时统计并打印页面数、组件数、指南数、签名数与链接数，正文只引用统计来源；目录清单本身用 `git ls-files` 盘点，不在正文手抄固定目录总数。
- **验证记录**：写在 `website/README.md` 的「验证记录」节或对应任务 `.plans/<task-id>.md` 的证据表中，每条带执行日期、环境、工作目录、完整命令与结果（格式按 `TEST.md` §8.1 四态：`通过`/`失败`/`未执行`/`不可验证`）。历史记录保留日期，不改写成当前承诺；但若某专项验收（如手工 soak 探针）已有当前仍有效的 `失败` 记录，正文不得写「所有测试/验收全部通过」而必须限定范围并紧邻披露该 `失败`（完整纪律见 `TEST.md` §5.5：豁免只覆盖 `未执行`/`不可验证`，绝不覆盖 `失败`）。

### 3.10 任务与计划

Kite 过程产物使用 `.plans/<task-id>.md`（Plan）与 `.specs/tasks/<task-id>.md`（Task Spec）；同一任务的 Task Spec 与 Plan 复用同一 `task-id`（小写短横线主题词），元数据统一使用引用块 `> 状态:`。`.plans/*.md` 与 `.specs/tasks/*.md` 顶层活动文件均被根 `.gitignore` 忽略（只保留本地）；完成或废弃后将状态改为 `done`/`dropped` 并分别移入 `.plans/archive/<task-id>.md` 与 `.specs/tasks/archive/<task-id>.md`（两者通过 `.gitignore` 白名单规则纳入 git，是仓库中唯一受版本管理的计划/任务规格快照）。

- **Task Spec**：目标、来源、状态、范围（3–6 项，每项含根因与可客观判定的验收）、非目标（3–5 项，记录原因）、Domain Spec 同步说明（无 Domain Spec 时说明约束落点）、验证。
- **Plan**：状态、实施顺序、证据映射（每条验收 → 证据类型与通过判据）、风险与回滚 / 幂等语义；多写入者时增加吞吐检查点（阻塞步骤、可并行工作、共享可变状态）。
- 状态使用 §0.3 约定的枚举（`planned` / `in_progress` / `done` / `dropped`），必须与产物一致。
- 任务文档不得成为长期约束的唯一副本；稳定结论回写 `README.md`、`DESIGN.md` 或 `website/src/content/docs/` 对应页面。
- **归档生命周期**：`.plans/` 顶层只允许 `planned` 或 `in_progress` 状态；当 Plan 标为 `done`/`dropped` 且稳定结论已回写后，移入 `.plans/archive/`（未跟踪文件用普通 `mv` 即可进入候选跟踪集，已跟踪文件用 `git mv`）。归档 Task Spec 同理移入 `.specs/tasks/archive/` 并保留 `> task-id:` 与 `done`/`dropped` 状态。移入归档时必须同步更新头部最终状态（若涉及 PR/提交结果，写明实际合并 PR 与提交号，不把中间阶段的“未提交/未推送”留在最终摘要里）以及全仓指向旧 `.plans/<file>` 路径的 Markdown 链接和反引号路径引用；历史带日期的 diff/验证输出正文保留原样。`.plans/` 全量顶层/归档状态与 `.specs/tasks/` 候选跟踪文件、归档状态均由 `checkRepoLayout` 强制；`.specs/tasks/*.md` 中被 `.gitignore` 忽略的本地草稿不检查，以保证本地与 CI 一致。

## 4. 新增与迁移文档

新增文档前依次确认：

1. 该事实是否已有唯一所有者（组件页、某篇指南、`api.mdx`、`AGENTS.md`）？有则更新原文档。
2. 是否只是现有文档的一节？优先补章节，避免碎片化。
3. 是否已加入 `astro.config.mjs` 的 `sidebar`（除首页 `index` 与 `draft: true` 外必须登记，否则门禁判为孤立页面）？
4. 是否属于指南或组件？指南必须补 `docs.mdx` 入口卡片，组件必须补 `components.mdx` 卡片（双向门禁强制）；必要时在 `index.mdx` 卡片中补充精选入口（首页只放精选组件，不要求全量）。
5. 是否新增了公开 API 签名说明？确认行内 `` `func ...` `` 或 `` `type X struct { ... }` `` 写法能被 `check-docs.mjs` 与 `go doc` 对账通过。
6. 是否在 `AGENTS.md` 或 `README.md` 引用了新路径？运行 `check-docs.mjs` 核对本地链接。

命名与位置：

| 内容 | 位置 | 命名 |
|------|------|------|
| 新指南 | `website/src/content/docs/docs/<topic>.md` | 小写短横线主题词（如 `accessibility`） |
| 新组件页 | `website/src/content/docs/components/<slug>.md` | 与组件语义一致的小写短横线 slug（如 `color-picker`） |
| 组件目录/API/总览入口 | 同目录的 `components.mdx`、`api.mdx`、`docs.mdx` | 更新既有文件，不新建平行入口 |
| 长期约束（可选） | `.specs/domain/<domain>.md` | 小写短横线主题词，编号前缀全仓唯一 |
| 过程产物 | `.plans/<task-id>.md`、可选 `.specs/tasks/<task-id>.md` | 同一任务同一 `task-id` |

移动或重命名页面时：必须同步 `astro.config.mjs` sidebar、所有站内链接（`href="/..."` 与 Markdown `](/...)`）、`docs.mdx`/`components.mdx` 卡片、GitHub 源码链接与根 `README.md`/`AGENTS.md` 中的文件路径引用，并跑完整 `doc:check`。

## 5. 更新与同步

| 变更 | 必须检查 | 不应做的事 |
|------|----------|------------|
| 公开函数/方法/struct 字段签名、泛型约束 | `api.mdx`、对应 `components/*.md` 的 `## API` 与示例代码块、相关指南；跑 `check-docs.mjs`（`go doc` 对账） | 只改代码不改 API 表；只改其中一页留下两页不一致 |
| 组件行为、键盘、焦点链、禁用或边界变化 | 对应组件页；跨组件列表同步检查 `docs/input.md`（焦点链列表等）与 `README.md` 特性摘要 | 在多份页面复制同一张完整按键表后只改一处 |
| 新增/删除/重命名组件 | 组件页文件、`ui` 导出、`astro.config.mjs` sidebar、`components.mdx` 卡片；按需补首页精选卡片、`api.mdx` 组件入口表与 `website/README.md` 目录说明 | 只加组件页不加 sidebar（会成孤立页）或只加侧边栏不加目录卡片 |
| 新增/删除/重命名指南页 | 指南文件、`astro.config.mjs` sidebar、`docs.mdx` 卡片、其他指南中的站内链接 | 留下不在 sidebar 的孤立指南 |
| 菜单、`Action` 可用性、URL 打开、拖放、窗口钩子等行为 | `docs/programming-model.md`、`docs/input.md`（按主题）、`api.mdx` 对应行、根 `README.md` | 把旧的「暂不支持」留在指南里（如 IME 范围替换） |
| 打包 CLI 参数、默认值、bundle 行为 | `cmd/kite` 帮助与测试、`docs/packaging.md`、根 `README.md` | 手抄 `-h` 后忘记同步默认值 |
| 主题 token、样式属性、布局规则 | `ui/theme.go`/`ui/style.go`、`docs/styling.md`、`docs/layout.md`、`api.mdx`、`DESIGN.md` | 引入第二套 token 命名或绕过 `ui.Theme` |
| 文档站脚本、门禁规则、目录约定、命令 | `website/package.json`、`AGENTS.md`（开发命令/约束）、`website/README.md`、本文件 §0.3/§5/§8、`.github/workflows/ci.yml` | 改了 npm script 名但入口或 CI 仍跑旧命令 |
| 组件库品牌资产或 logo 语义 | `website/README.md` 品牌资产节、根 `README.md`、`AGENTS.md` | 误用菱形纸鸢图案 |

同步顺序：源码 / 测试事实 → `DESIGN.md`（仅设计意图变化）→ 组件页 / 指南 / `api.mdx` → 总览卡片与 `sidebar` → 根 `README.md` / `AGENTS.md` / `website/README.md` → 门禁自测与 `doc:check`。

跨文件引用必须同步更新目标路径；删除文件前先搜索 Markdown 链接与源码路径字符串（`check-docs.mjs` 会检查 GitHub blob 链接与本地 Markdown 链接目标是否存在）。

## 6. 写作与引用规范

### 6.1 事实与证据

- **事实**必须有当前源码、配置、测试或运行证据；没有证据的判断写 `INCONCLUSIVE`，不写成结论。
- **聚焦 Kite 自身表述**：描述 Kite 的编程模型、组件 API、链式样式、主题 token、绘制与测试能力时直接陈述 Kite 自身的设计与实现落点，不写“吸收/借鉴自某外部框架”“与某外部路线不同”或“参考外部组件库文档组织”等描述；仓库文档站卡片/概览也直接按 Kite 的分组与能力命名。已归档的历史 Plan（`.plans/archive/`）与 `website/README.md` 中带日期的历史验证记录作为快照保留原样，不回改历史。
- 门禁通过只证明门禁覆盖的规则（结构、链接/锚点、签名对账、构建），不证明业务行为正确、示例代码运行无误或视觉一致。
- 命令结论必须带执行日期、工作目录与结果（四态格式见 `TEST.md` §8.1）；「应当可以」不是验证。
- 禁止写真实密钥、Token、私钥或不可公开的环境值；Apple 证书 identity 示例使用占位写法（如 `"Developer ID Application: ..."`）或公开的 `-`（ad-hoc）。

### 6.2 路径、行号与符号

- 文件与符号用行内代码标注（如 `` `ui.ColorPicker` ``、`` `website/src/content/docs/api.mdx` ``）。
- 行号是易漂移信息：不在文档正文中写死 `path:line` 或 GitHub `#L123` 行号作为引用依据；优先写「文件路径 + 符号名」。
- API 名称、字段名、参数名、常量名、配置键、环境变量与命令参数必须与代码逐字一致（例如 `WindowDrag(enable ...bool)`），不自造同义参数名。

### 6.3 数字与计数

- 由门禁计算的页面数、组件数、链接数、签名数必须引用门禁运行输出，不在 `website/README.md`、`AGENTS.md` 或页面正文手抄维护固定计数。
- 历史验证记录中的页面数/链接数是**带日期的历史快照**，写明执行日期与环境，不作为当前固定预期值（`website/README.md` 的验证记录列表遵循此规则）。
- 技能数量、组件数量等若写入文档容易随增删漂移，优先写事实清单或指向目录/配置来源，不硬编码总数（例如 `.omp/skills/` 的实际目录数）。

### 6.4 链接与章节引用

- 文档站内页面链接使用站点绝对路径（如 `/components/text/`、`/docs/packaging/`），与 Starlight 路由一致；构建后由 `check-links.mjs` 校验 `href`/`src` 目标文件与 `#` 片段对应的 HTML `id` 存在。
- 仓库内 Markdown 文档之间的相对链接（如 `README.md` 中的 `website/README.md`）必须指向真实存在的文件或目录（`check-docs.mjs` 校验非站点路由的相对链接目标；纯 `#hash` 链接不在此项校验内）。
- 跨文件章节引用必须带文件限定（如 `TEST.md` §8.1）；裸 `§X` 只允许在当前文档内部使用。
- 本规范的 `§x` 引用技能规则时，必须确认目标章节真实存在；`DESIGN.md` 使用中文标题（如 `视觉语言`），不引用不存在的数字小节。
- 不复制其他文档的完整表格；用链接加一句摘要。

### 6.5 语言与格式

- 正文用简体中文；接口、类型、命令、参数键、token 与代码标识保留原样。
- 每个文档页面只有一个渲染的一级标题：Starlight 页面在 frontmatter 写 `title`、正文不写 `#`（门禁检查）；根级 `.md` 文件使用一个一级标题（Markdown `#` 或 `<h1>`）；`README.md` 顶部若使用包含完整字标的居中品牌 lockup（`alt` 含项目名），由该 lockup 承担标题，不再重复放置 `h1`。
- 枚举、状态、参数与对比优先使用表格；Markdown 表格单元格内的 `|` 必须转义为 `\|`（包括反引号内的签名）。
- 命令块标注语言（`sh` 或 `bash`），多命令保持可复制并写清工作目录（如 `cd website` 注释或上下文说明）。
- 不使用营销性绝对化表述；平台限制（macOS 版本、主线程要求）、未实现项和环境前提必须显式写出。
- 组件页示例使用真实 Go 代码块展示；不为文档站引入模拟 Web 组件预览或自定义预览样式。

### 6.6 反模式

- 「代码是什么」与「应该是什么」混在一段，或用代码现状反推设计意图。
- 同一规则在 `README.md`、`AGENTS.md`、指南、组件页各写一份完整副本，改一处忘三处。
- 组件页写了正确行为（如 `RichText` 链接 Tab 焦点、`URL` 字段），`api.mdx` 或 `input.md` 仍留旧的相反说法。
- 门禁自测只测「当前仓库恰好通过」，没有用临时目录或合成输入构造可复现反例。
- 手抄页面数、组件数、技能数或链接总数后不再核对。
- 把历史验证记录里的构建页数或旧日期快照当成当前状态。
- 「已实机验证」没有对应命令、环境或记录，或把未执行项写成通过。

## 7. 状态、历史与生命周期

| 对象 | 状态 | 规则 |
|------|------|------|
| Domain Spec（可选启用） | `draft` → `stable` → `deprecated` | 变更语义时更新 `> 最后更新:`；`deprecated` 必须链接替代文档 |
| 任务 / 计划（`.plans/`、`.plans/archive/`、`.specs/tasks/`） | `planned` / `in_progress` / `done` / `dropped` | 状态写在 `> 状态:`，必须与产物一致；`planned`/`in_progress` 在 `.plans/` 顶层，`done`/`dropped` 在 `.plans/archive/`；归档后不再作为长期事实来源 |
| 文档站页面草稿 | frontmatter `draft: true` | 草稿可不登记 sidebar（门禁豁免）；转正时必须去掉草稿标记并加入 sidebar 与相应卡片 |
| 被替代页面或文件 | 删除或迁移（不靠保留旧副本并存） | 迁移时同步全部站内/相对链接与 sidebar，禁止留两个同名主题的事实副本 |
| 历史快照 / 验证记录 | 带日期 | 保留执行日期、平台与当时结果，不得悄悄改成当前口径或新日期 |
| 文档健康 | 门禁退出码（当前检出） | 以本次检出的 `npm run doc:check` 与 Go 命令结果为准；未执行的检查标 `未执行` 或 `不可验证` |

过程产物在任务收口前稳定结论必须先回写 `README.md`、`DESIGN.md` 或 `website/src/content/docs/`，随后按 §3.10 规则将 `done`/`dropped` Plan 归档到 `.plans/archive/` 并清理指向旧路径的悬空引用（`.plans/` 归档门禁在 `doc:check` 中强制）。

## 8. 门禁、证据与验收

### 8.1 变更类型与必跑验证

| 变更 | 必跑验证 | 工作目录 |
|------|----------|----------|
| 文档站内容、frontmatter、API 表、sidebar、卡片、文档站脚本 | `npm run doc:check` | `website/` |
| 根 `README.md`、`AGENTS.md`、`DOCUMENT.md`、`TEST.md`、`DESIGN.md`、`website/README.md` | `node scripts/check-docs.mjs`（含目录/计划布局与本地相对链接检查）与完整 `npm run doc:check` | 前者在 `website/`，完整门禁同左 |
| 公开 Go API（导出符号、签名、struct 字段、行为） | `CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` 与 `npm run doc:check`（核对 `go doc` 签名同步） | 仓库根目录 / `website/` |
| 打包 CLI `cmd/kite` | `CGO_ENABLED=0 go test ./cmd/kite`（及全量 `go test ./...`）+ 受影响参数文档核对（`go run ./cmd/kite build -h`） | 仓库根目录 |
| 文档站默认预设合规（无 `customCss`/自定义布局） | `npm run doc:check` + 检查 `astro.config.mjs` 与 `src/` 无自定义覆盖文件 | `website/` |
| 视觉 / 布局 / 主题选择器 / 导航外观相关展示 | `npm run doc:check` + 真实浏览器打开站点检查（Starlight 亮/暗主题、桌面与移动视口、关键组件页） | `website/` |

### 8.2 门禁分层与 Kite 实现映射

| 层级 | 检查内容 | Kite 实现位置 | 是否随 `doc:check` 执行 |
|------|----------|----------------|-------------------------|
| G0 人工清单 | §9 评审清单、示例代码逻辑审查、浏览器目视检查 | 评审流程 | 人工 |
| G1 源级结构检查 | sidebar ↔ 内容页双向覆盖（豁免 `index`/`404`/草稿）、`docs.mdx` 指南卡片覆盖、`components.mdx` 组件卡片双向覆盖、frontmatter `title`/`description`、正文无重复 `#`、组件页（含可选包概览与生成条目页）`## 示例`/`## API`/`## 相关组件` 与 GitHub 源码链接存在、GitHub `blob/tree` 路径在本地存在、本地 Markdown 相对链接目标存在；可选清单校验包概览/条目页/卡片/sidebar/构造器源码/链接一致且 `components.mdx` 可选分组汇总说明与 `pkg.stable` 一致 | `website/scripts/check-docs.mjs`（自测 `check-docs.test.mjs`） | 是（构建前运行，快速失败） |
| G1 目录与计划布局检查（`checkRepoLayout`） | `AGENTS.md` `## 关键目录` 表第一列须为以 `/` 结尾的目录路径，路径在 git 候选跟踪集存在并覆盖其中全部顶层目录（含受跟踪的隐藏顶层目录）、`README.md` `## 目录` 树路径（含嵌套）存在且顶层目录覆盖同一候选跟踪集；`.plans/` 顶层只含 `planned`/`in_progress` 且具 `> 状态:`，`.plans/archive/` 只含 `done`/`dropped`；`.specs/tasks/` 候选跟踪活动文件具合法状态且未归档，`.specs/tasks/archive/` 候选跟踪文件只含 `done`/`dropped` | `website/scripts/check-docs.mjs`（自测 `check-docs.test.mjs` 正反例） | 是（随 `runDocChecks` 执行） |
| G1 产物链接检查 | 构建产物全部 `.html` 的非外部 `href`/`src` 目标文件存在（含目录 `index.html`、相对路径、URL 解码），以及 `#fragment` 对应 HTML `id` 存在（含同页 `#x` 与跨页 `/x/#y`） | `website/scripts/check-links.mjs`（自测 `check-links.test.mjs`） | 是（`astro build` 后运行） |
| G2 事实对账（Kite 范围） | `api.mdx` 与组件页中行内 `` `func ...` `` 函数/方法签名（含 `·` 串联的同接收者方法简写）与 `` `type X struct { ... }` `` 字段，对照 `CGO_ENABLED=0 go doc -all`（`GO_PACKAGES` 全部公开包：`app`（`github.com/amuluze/kite/app`）、`ui`、`update` 与 12 个 `ui/<domain>`）逐字规范化比对 | `website/scripts/check-docs.mjs` | 是（缺 `go` 工具链或 `go doc` 失败即非零退出） |
| G3 CLI 参数对账 | `kite __flags-json` 导出的参数名与默认值与 `packaging.md` 参数表逐项一致 | `website/scripts/check-docs.mjs`（自测 `check-docs.test.mjs`） | 是（需本机 Go 构建/运行 `cmd/kite`） |
| G4 执行验证 | 门禁自测（`node:test` 临时目录夹具）、`astro check` 类型检查、`astro build` 与 Pagefind 索引构建；Go 侧 `build`/`vet`/`test`（`CGO_ENABLED=0`）由 CI `go` job 执行 | `package.json` `doc:check`、`.github/workflows/ci.yml` | `doc:check` 含门禁自测/类型检查/构建；Go 命令在根目录/CI 运行 |
| G5 公开符号反向覆盖与 `Experimental:` 分区 | AST（`apidump`）与 `go doc` 导出的函数/方法（精确到接收者）/类型/导出字段必须在 `api.mdx` 或组件页出现；`Experimental:` 符号单列在 `api.mdx` 实验区，allowlist 必须显式非空理由 | `website/scripts/check-docs.mjs`（自测 `check-docs.test.mjs`） | 是 |
| G6 文档 Go 代码块编译 | 文档站全部非 `no-compile` 的 Go 代码块经 `internal/tools/docblockwrap` 包装在临时 module 实编译；`no-compile` 片段必须带非空理由并逐条列出 | `website/scripts/check-code-blocks.mjs`（自测 `check-code-blocks.test.mjs`） | 是（`astro build` 前） |
| G7 sitemap/robots 校验 | 构建产物 `sitemap.xml` 的合法 `urlset`/绝对 URL 下限与 `/docs/getting-started/` 收录、`robots.txt` 的 `User-agent` 与绝对 `Sitemap:` 地址 | `website/scripts/check-sitemap.mjs`（自测 `check-sitemap.test.mjs`） | 是（`astro build` 后） |
| G8 公开 API 冻结基线 | 非 `Experimental:` 导出函数/方法/类型/struct 字段的规范化快照对照 `website/scripts/api-freeze.json`：删除、接收者或签名/字段变更、未记录的新增符号都判失败；有意 minor 增量用 `--update-api-freeze` 显式更新基线 | `website/scripts/check-docs.mjs`（自测 `check-docs.test.mjs`） | 是（复用 G5 同一 `apidump` 清单） |

门禁实现约束（沿用通用规范并已在 Kite 落地）：

- 新增检查规则前必须在 `*.test.mjs` 中提供可复现反例（正例 + 反例都测）；错误信息带文件相对路径、问题值与期望值/源码值，可定位。
- 门禁数据来自文件集合、`astro.config.mjs` 与 `go doc`，不在脚本里写死组件 slug 表或页面总数（豁免规则如 `index` 首页属于框架结构约定，需在代码中清晰标注）。
- 缺少 `go` 或 `dist/` 等必需依赖时必须非零退出失败，不得静默跳过视为通过。
- 门禁自测使用 `fs.mkdtempSync` 临时目录或注入的合成 `go doc` 文本作为夹具，清理钩子释放临时目录，绝不修改真实仓库文件。
- 内容契约只断言稳定的结构标题（如 `## API`）与字段，不断言易变的散文措辞。

### 8.3 门禁不证明什么

- 不证明文档描述的业务语义、键盘边界、跨包事实摘要或性能结论正确；只证明覆盖的签名/字段/CLI 参数/文件/链接一致（因此架构页与边界表仍需随源码变更人工同步）。
- 文档代码块中标注 `no-compile` 的片段不在批量编译范围内（须在清单登记理由），代码块能编译也不证明运行时行为或实机交互正确；行内反引号签名与 struct 由 `go doc` 对账。
- 不证明视觉与 `DESIGN.md` 一致；视觉验收必须使用真实浏览器检查。
- 不校验外部 URL（如 `https://github.com/...` 在线可访问性或外部页面锚点）的远端可达性；也不校验纯 `#hash` Markdown 链接在 GitHub 网页渲染后的 slug 是否存在。
- 不证明未执行的实机 IME、VoiceOver 或代码签名公证流程通过；历史失败与未执行项如实保留，不得改写成通过。

### 8.4 失败处理

- 门禁失败先定位事实所有者：源码签名变了就改文档，文档写错就修文档；禁止通过删除规则、放宽正则、跳过测试或伪造 `go doc` 夹具来让真实仓库通过。
- 若新增检查误伤合理写法，先判断是写法应规范化（推荐，如统一写全 `func (e *Engine)` 前缀）还是检查规则确有缺陷（为规则补更精确的反例测试后再修正）。
- 新增页面或结构时同步更新 sidebar、`docs.mdx`/`components.mdx` 卡片、`website/README.md` 结构说明与 `AGENTS.md`（若涉及入口约束）。
- 历史失败与未执行记录可以保留在带日期的验证记录中，但必须写明原因与处置，不得删除真实失败痕迹冒充全绿。

## 9. 评审清单

- [ ] 事实有当前源码、测试、配置或运行证据；无证据项已标 `INCONCLUSIVE` 或明确写未验证。
- [ ] 没有把当前实现事实、设计意图（`DESIGN.md`）与未实现计划混写成同一句「已支持」。
- [ ] 一条规则只有一个完整正文落点；组件细节在组件页，跨组件规则在指南，其他位置是摘要 + 链接。
- [ ] 公开 API 签名、struct 字段、参数名与 `go doc` 一致（`check-docs.mjs` 已通过），示例代码块中的新 API 名也已同步。
- [ ] 新增/移动/删除内容页已同步 `astro.config.mjs` sidebar、`docs.mdx`/`components.mdx` 卡片与相关站内链接。
- [ ] 若启用 Domain Spec 或 `.plans/`：元数据状态使用 §0.3 约定值，`> 状态:` 与实际进度一致，`done`/`dropped` Plan 已归档到 `.plans/archive/` 且无悬空路径引用；目录变更已同步 `AGENTS.md` 关键目录表与 `README.md` 目录树。
- [ ] 命令写清工作目录并真实可执行；版本要求（Go 1.25+、macOS 12+、Node 22.12+、TypeScript 6）与配置一致。
- [ ] 没有在正文手抄新的固定页面/组件/技能/链接计数（历史带日期验证记录除外）。
- [ ] 没有 `#L` 行号锚点或不存在的 `#` 片段；站内链接与相对文件链接通过门禁扫描。
- [ ] 没有 `customCss`、自定义主题/布局覆盖或 Web 模拟组件预览；品牌语义仍为 Squircle Cut（圆角方形 + 45° 圆角负空间槽），不依赖具象鸟形、羽毛或字母 K。
- [ ] 没有密钥、私钥、证书凭据或不可公开的环境值。
- [ ] 需要运行的 `doc:check`、Go 测试/构建与必要的浏览器验收已实际执行，并按 `TEST.md` §8.1 如实记录结果与日期。

## 10. 快速决策表

| 你要写的内容 | 放在哪里 | 最低验证 |
|--------------|----------|----------|
| 某组件的用法、键盘、尺寸/绘制边界与 API | `website/src/content/docs/components/<slug>.md`（并同步 `components.mdx`、sidebar、按需 `api.mdx`） | `cd website && npm run doc:check` |
| 跨组件的输入/焦点/IME/拖放规则 | `website/src/content/docs/docs/input.md`（链接组件页看细节） | `cd website && npm run doc:check` |
| 信号、Memo、Effect、Show/Each、Post 模型 | `website/src/content/docs/docs/programming-model.md` | `cd website && npm run doc:check` + 行为变更的 Go 测试 |
| 布局规则与尺寸分配 | `website/src/content/docs/docs/layout.md` | `cd website && npm run doc:check` |
| 样式、链式属性与主题 token 用法 | `website/src/content/docs/docs/styling.md`（token 源 `ui/theme.go`） | `cd website && npm run doc:check` |
| 无窗口测试与断言写法 | `website/src/content/docs/docs/testing.md`（`ui.NewTester` API 同步 `api.mdx`） | `cd website && npm run doc:check` + 对应 Go 测试 |
| 打包参数、签名与 `.app` 产物 | `website/src/content/docs/docs/packaging.md`（同步根 `README.md` 概述） | `go run ./cmd/kite build -h` 核对 + `npm run doc:check` + `go test ./cmd/kite` |
| 平台分层、渲染/事件链路与能力边界 | `website/src/content/docs/docs/architecture.md`（同步根 `README.md` 当前边界） | `npm run doc:check` + `CGO_ENABLED=0 go build ./...` |
| 新公开 API 或签名变更的速查表 | `website/src/content/docs/api.mdx` + 对应组件页 `## API` | `npm run doc:check`（自动对账 `go doc`） |
| 命令、目录、协作硬约束与文档地图 | `AGENTS.md`（面向用户快速命令同步 `README.md`） | `check-docs.mjs` 本地链接检查 + 按所述目录执行命令验证 |
| 设计受众、视觉语言、文案与禁用套路 | `DESIGN.md`（token 值以 `ui/theme.go` 为准） | 人工核对源码 token + `check-docs.mjs` |
| 打包/站点容器/本地部署手册 | `website/README.md` 与 `website/src/content/docs/docs/packaging.md` | 隔离构建/容器验证（未跑则如实标 `未执行`） |
| 长期领域不变量（按需） | `.specs/domain/<domain>.md`（遵循 §3.4） | 约束编号与可执行/可审查验收方式 |
| 任务计划与过程决策 | 活动时 `.plans/<task-id>.md`，完成后归档 `.plans/archive/<task-id>.md`（可选 `.specs/tasks/`） | 遵循 §3.10 结构与 `> 状态:` 约定 + `checkRepoLayout` 门禁 |
