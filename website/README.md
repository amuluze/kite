# Kite 文档站

Kite 的中文文档与组件目录，使用 **Astro 6 + Starlight 0.40 默认预设**构建。站点保留 Starlight 默认样式、颜色与布局，不添加 `customCss`、自定义主题或布局覆盖；组件目录与详情页参考 [Viva 组件文档](https://vivaui.dev/zh/components/) 的组织方式：按用途分组的侧边栏、组件目录卡片、示例代码、行为说明与 API 表格。

## 环境要求

- Node.js >= 22.12（Astro 6 要求；当前在 22.22.2 验证）。
- Go 工具链（与仓库根 `go.mod` 一致的 Go 1.25+）：`doc:check` 会通过 `CGO_ENABLED=0 go doc -all` 对账公开 API 签名与 struct 字段，并通过 `CGO_ENABLED=0 go run ./cmd/kite __flags-json` 读取 CLI 参数定义与 `packaging.md` 三张参数表对账；缺少 `go` 命令时门禁直接失败，不会静默跳过。
- TypeScript 6：`astro check` 依赖的编译器 API 在 TypeScript 7 中尚未提供，`package.json` 固定 `typescript@^6`。
- Bun 版本与 `site` 配置：`package.json` 声明 `"packageManager": "bun@1.4.2"`，`Dockerfile` 固定 `oven/bun:1.4.2`，CI 与 Docker 依赖阶段统一执行 `bun install --frozen-lockfile`（`package.json` 里的 `npm run ...` 仅调用同名脚本，不用于安装依赖，CI 禁止不带 lockfile 的 `npm install`）。`astro.config.mjs` 的 `site` 由环境变量 `KITE_SITE_URL` 注入（正式域名确定后在部署构建环境设置，`sitemap.xml`/`robots.txt` 即输出该域名绝对地址）；`base` 保持 `'/'`（容器 nginx 在根路径服务，站内 `LinkCard` 使用绝对 `/docs/...` 路径）。`website/package.json` `doc:check` 顺序为：门禁自测 → `check-docs.mjs` → `check-code-blocks.mjs` → `astro check` → `astro build` → `check-links.mjs` → `check-sitemap.mjs`。
- Starlight 固定 `0.40.0`（与 Astro `^6.4.8` 兼容；Starlight 0.43 要求 Astro 7 / 更新 Node）。MDX 由 Starlight 内部集成提供，无需单独配置。

## 命令

```sh
# 安装依赖（与 CI、Dockerfile 一致以 bun.lock 冻结安装）
bun install --frozen-lockfile

# 本地开发（默认 http://localhost:4321）
bun run dev

# 类型检查与构建
bun run check
bun run build

# 文档门禁：门禁自测 → 源级结构与 go doc 对账 → 类型检查 → 构建 → 产物链接与锚点扫描
bun run doc:check

# 只做源级快速对账（不构建）
bun run check:docs
bun run check:links    # 扫描已有 dist/ 产物（需先 build）

# 预览构建产物
bun run preview
```

`npm run check`、`npm run build`、`npm run doc:check` 与对应的 `bun run ...` 调用相同的 package.json 脚本。CI 固定 Bun `1.4.2` 并执行 `bun install --frozen-lockfile` 与 `bun run doc:check`，与 `website/Dockerfile` 的 lockfile 来源一致；不建议在 CI 使用不带 lockfile 的 `npm install`。

`doc:check` 的执行顺序（任一步失败即非零退出）：

1. `node --test scripts/*.test.mjs`：门禁反例自测，使用临时目录夹具与合成 `go doc` 文本，不修改真实仓库文件。
2. `node scripts/check-docs.mjs`：源级结构与 Go API 对账（详见下文「内容维护」与「自动门禁」）。
3. `astro check`：MDX / TypeScript 类型检查（TypeScript 6）。
4. `astro build`：生成静态产物与 Pagefind 搜索索引。
5. `node scripts/check-links.mjs`：扫描构建产物所有 `.html` 中的非外部 `href`/`src`，检查目标文件存在以及 `#fragment` 对应的 HTML `id` 存在（含中文百分号编码锚点与同页锚点）。

## 容器镜像与部署

`Dockerfile` 是多阶段构建：`oven/bun:1.4.2` 按 `bun.lock` 安装依赖，`node:22-bookworm-slim` 执行 `npm run build`，运行时只保留 `nginx:1.27-alpine` 与 `dist/` 静态文件。`nginx.conf` 提供目录路由、404 回退与 `/_astro/` 长缓存；`compose.yml` 默认将容器 80 端口映射到宿主机 4321，可用 `KITE_WEBSITE_PORT` 覆盖，并内置对首页的 `wget` 健康检查。

```sh
# 构建并在后台运行：http://localhost:4321
docker compose up --build -d
docker compose down

# 自定义宿主机端口
KITE_WEBSITE_PORT=8080 docker compose up --build -d

# 指定正式站点域名（构建期 build arg 传入，决定 sitemap.xml 与 robots.txt 的绝对 URL）
KITE_SITE_URL=https://docs.example.com docker compose up --build -d

# 不使用 Compose 时单独构建/运行镜像
docker build --build-arg KITE_SITE_URL=https://docs.example.com -t kite-website .
docker run --rm -p 4321:80 kite-website
```

`Dockerfile` 的 `build` 阶段声明 `ARG KITE_SITE_URL`（默认空串，此时回退到 `http://localhost:4321` 生成 `sitemap.xml`/`robots.txt` 并保持 `site` 未设置）并传给 `npm run build`；`compose.yml` 通过 `build.args` 从环境变量 `KITE_SITE_URL` 透传。部署到正式域名时务必在构建时传入该变量（仅运行时 `docker run -e` 不会改变已静态生成的 `dist/` 文件）。

## 目录

```text
website/
├── astro.config.mjs           Starlight 集成配置：标题、logo、favicon、locale、GitHub、侧边栏
├── Dockerfile               多阶段镜像：Bun 安装依赖、Node 构建、Nginx 托管
├── compose.yml              容器编排，默认映射 4321:80
├── nginx.conf               静态路由、404 回退与 /_astro/ 缓存
├── .dockerignore             构建上下文排除项
├── package.json
├── scripts/                  门禁脚本与 .test.mjs 自测：check-docs（含目录/计划布局）、check-code-blocks、check-links、check-sitemap 与 api-freeze.json、generate-api-reference.mjs
├── public/
│   ├── favicon.svg            强调色圆角方块 + 白色鸢（站点 icon）
│   └── apple-touch-icon.png   iOS/macOS 主屏幕图标
└── src/
    ├── content.config.ts      Starlight docsLoader / docsSchema
    ├── assets/
    │   ├── logo.svg           鸢（bird of prey）飞鸟标记，Starlight 页眉 logo
    │   └── counter.png        examples/counter 原生窗口截图
    └── content/docs/
        ├── index.mdx          Splash 首页（Starlight hero + CardGrid）
        ├── docs.mdx           文档总览（LinkCard）
        ├── docs/              主题指南 Markdown（开始、编程模型、布局、样式、输入、测试、打包、架构）
        ├── components.mdx     组件目录（按分类的 LinkCard 网格，与 components/ 文件集合双向一致）
        ├── components/        组件详情页（每个组件一篇：源码链接、示例、行为/键盘、## API、相关组件）
        ├── api.mdx            API 参考（分组表格）
        └── showcase.mdx       Kite Counter 案例
```

没有 `src/styles/`、`src/layouts/`、`src/components/` 或 `src/pages/` 下的自定义实现；主题、布局、搜索、代码高亮、目录、上一页/下一页均由 Starlight 默认预设提供。语法高亮使用 Starlight 内置 Expressive Code，搜索使用内置 Pagefind。

## 内容维护

### 指南

指南位于 `src/content/docs/docs/*.md`，frontmatter 只需 Starlight 字段：

```md
---
title: 布局
description: 列、行与叠层容器，尺寸、间距与对齐规则。
---

正文……
```

页面标题由 Starlight 渲染，不要重复写一级标题（`#`），frontmatter 必须同时写非空 `title` 和 `description`。右侧目录、代码高亮和上一页/下一页自动生成；顺序由 `astro.config.mjs` 的 `sidebar` 控制。

除首页 `index`（和 `404` 或 `draft: true` 草稿）外，每个内容文件都必须登记到 `sidebar`，且 sidebar 中的每个 slug 都必须有对应文件。指南页面还必须出现在 `docs.mdx` 的 `LinkCard` 总览中。以上由 `check-docs.mjs` 强制双向检查，杜绝孤立页面或悬空入口。

### 组件

组件详情页位于 `src/content/docs/components/<slug>.md`，结构参考 Viva 组件页（与门禁契约一致）：

- frontmatter 含非空 `title` 与 `description`，正文不写 `#` 一级标题
- 简介段落与 `[页面 API 源码（ui/xxx.go）](https://github.com/amuluze/kite/blob/main/...)` 链接（链接路径必须在本地仓库存在）
- `## 示例` 下的说明或 `### 标题` + `go` 代码块
- 键盘/行为/布局边界小节（如 `## 交互与键盘`、`## 布局与规则` 等）
- `## API` 下的函数与方法表格（门禁要求必须存在 `## API` 标题）
- `## 相关组件` 链接列表

组件目录 `components.mdx` 使用 Starlight 默认的 `CardGrid` / `LinkCard` 组件按分类展示，且其中的 `/components/<slug>/` 卡片集合必须与 `components/` 下组件页文件集合完全一致（不多不少）。新增组件时：

1. 新建 `src/content/docs/components/<slug>.md`（或 `.mdx`）。
2. 在 `astro.config.mjs` 的侧边栏“组件”分组中加入 `components/<slug>`。
3. 在 `components.mdx` 补充对应卡片；首页 `index.mdx` 只放精选组件卡片，按代表性选配。
4. 同步 `api.mdx` 的“组件入口”表与相关指南（如新增可聚焦控件时检查 `docs/input.md` 的焦点链说明）。
5. 运行 `bun run doc:check`。

### API 与首页

- `api.mdx` 按包与主题分组，使用 Markdown 表格；签名中的 `|` 需转义为 `\|`。
- **签名写法与自动对账**：表格签名列中的函数/方法写行内 `` `func ...` ``，多个签名用 `·` 分隔（同接收者后续项可写 `Width(v any) *Node` 简写，推荐每项写全 `func (n *Node) ...`）；struct 定义写 `` `type X struct { ... }` ``。`check-docs.mjs` 会提取所有非代码块内的这类行内签名，与 `CGO_ENABLED=0 go doc -all github.com/amuluze/kite` 和 `.../ui` 对比：忽略 receiver 变量名与空白差异，但参数名、参数/返回类型、泛型约束以及 struct 字段名与顺序必须一致，不一致会同时打印文档值和源码值。代码块内的示例代码不做逐字签名匹配，改签名时仍需人工同步检查示例。
- `index.mdx` 使用 Starlight `template: splash` + `hero.actions`，正文使用内置 `Card`、`CardGrid`、`LinkCard`、`Aside`。
- `docs.mdx` 使用内置 `CardGrid` / `LinkCard` 作为文档总览。

### 默认预设约束

- **不要**在 `astro.config.mjs` 添加 `customCss`、`components` 覆盖、Expressive Code 主题定制或主题/颜色 token 修改。
- **不要**新增自定义布局、页眉页脚、侧边栏或预览样式；需要卡片/提示/按钮时使用 `@astrojs/starlight/components` 提供的默认组件（`Card`、`CardGrid`、`LinkCard`、`Aside`、`Badge`、`Tabs` 等）。
- 内容中的原生组件示例用代码块展示，不引入 Web 版组件样式模拟。
- 修改内容只改 `src/content/docs/`、`astro.config.mjs` 的导航/站点信息，以及必要的静态资产。

### 自动门禁与其他文档的关系

- **G1 结构（`check-docs.mjs`）**：sidebar ↔ 文件双向覆盖、`docs.mdx` 指南卡片、`components.mdx` 组件卡片双向一致、frontmatter/一级标题/组件 `## API` 契约、GitHub `blob/tree` 链接本地路径存在、本地 Markdown 相对链接（含根 `README.md`、`AGENTS.md`、`DESIGN.md`、`DOCUMENT.md`、`TEST.md` 和本文件）目标存在。
- **G1 目录与计划布局（`check-docs.mjs` 的 `checkRepoLayout`）**：`AGENTS.md` `## 关键目录` 表列出的目录必须在 git 候选跟踪集（`git ls-files --cached --others --exclude-standard`）中存在并覆盖该集合里的全部非隐藏非 `node_modules` 顶层目录；`README.md` `## 目录` 树中每个文件/目录路径（含按缩进解析的嵌套子项）必须在同一候选集中存在（这样 `.omp/skills/` 这类被 `.gitignore` 忽略的本地目录即使在开发机存在也不会造成本地与 CI 判定分歧）；非 git 目录下的合成自测夹具回退到文件系统存在性判断；`.plans/` 顶层只能存放 `planned`/`in_progress` 状态的 Plan（必须有 `> 状态:`），`done`/`dropped` 或状态非法文件须移入 `.plans/archive/`，而 `.plans/archive/` 中文件必须为 `done` 或 `dropped`。正反例自测在 `scripts/check-docs.test.mjs`。
- **G2 签名对账（`check-docs.mjs`）**：`api.mdx` 与组件页中的行内 `func` / `type X struct` 签名对照 `go doc`。
- **G3 CLI 参数对账（`check-docs.mjs`）**：运行 `CGO_ENABLED=0 go run ./cmd/kite __flags-json`（与 CLI 解析共享同一 FlagSet 定义）导出 `build`/`dmg`/`notarize` 参数名与默认值，与 `packaging.md` 的 `### kite build 参数`、`### kite dmg 参数`、`### kite notarize 参数` 三张 Markdown 表逐项双向核对：漏参数、多余参数、重复行、默认值单元格不一致（空字符串写 `` `""` ``）或空说明列都会判失败；`check-docs.test.mjs` 有正反例自测。
- **G5 公开符号反向覆盖（`check-docs.mjs`）**：运行 `go run ./internal/tools/apidump`（纯 Go `go/parser`/`go/printer` AST 提取导出函数、方法、类型与导出 struct 字段，并由 `internal/tools/apidump/main_test.go` 与 `go doc -all` 交叉核对一致），要求每个公开导出符号都在 `api.mdx` 或组件页签名表中出现：方法与函数签名按接收者类型精确匹配（同名 `Close` 跨接收者不能互替），struct 类型与全部导出字段通过单行 `type X struct { ... }` 规范字段块精确核对。allowlist（`REVERSE_COVERAGE_ALLOWLIST`）初始为空；启用时必须给非空理由，过期或冗余 allowlist 条目同样判失败。`Experimental:` 符号在 `api.mdx` `## 实验区` 单列并由 `checkExperimentalSection` 检查。`api.mdx` 的「实验区」与「完整导出符号参考」生成区间由 `node scripts/generate-api-reference.mjs` 确定性重生成。
- **G6 代码块编译门禁（`check-code-blocks.mjs`）**：提取全站所有 ```` ```go ```` 代码块（含 `.mdx`），通过 `go run ./internal/tools/docblockwrap`（AST 剪枝未用 import、包裹片段并补齐 `_ =` 引用）生成临时 module 子包后一次 `go build ./blocks/...` 实编译（`CGO_ENABLED=0`）。标注 ```` ```go no-compile 非空原因 ```` 的片段免检编译，但必须带非空原因并在门禁输出中计数、逐条列出清单；`no-compile` 无原因或代码为空直接失败。反例自测在 `scripts/check-code-blocks.test.mjs`。
- **G7 sitemap 与 robots 产物校验（`check-sitemap.mjs`）**：`astro build` 后检查 `dist/sitemap.xml`（`urlset` 命名空间、`<loc>` 绝对 http(s) URL 数量 ≥40、包含 `/docs/getting-started/`）与 `dist/robots.txt`（含 `User-agent` 与绝对 `Sitemap:` 地址）。二者由 `src/pages/sitemap.xml.ts` 与 `src/pages/robots.txt.ts` 零新增依赖静态端点生成（不使用自定义布局或样式覆盖）。
- **G8 公开 API 冻结基线（`check-docs.mjs`）**：复用 `internal/tools/apidump` 的 AST 导出清单，对 `github.com/amuluze/kite`、`/ui`、`/update` 的非 `Experimental:` 导出函数/方法/类型/struct 字段生成规范化快照并与 `website/scripts/api-freeze.json` 比对：删除、接收者变更、签名/字段变更以及未记录的新增符号都判失败（文档文字与注释变化不影响）；有意新增 minor API 时用 `node scripts/check-docs.mjs --update-api-freeze` 显式更新基线。实验区符号不进入冻结基线，仍由 G5 覆盖。反例自测在 `scripts/check-docs.test.mjs`。
- **G1 产物链接（`check-links.mjs`）**：构建后 HTML 的 `href`/`src` 文件与 `#` 锚点 `id`。
- **G4 构建/类型/自测**：门禁反例自测、`astro check`、`astro build`（CI `docs` job 在 `ubuntu-latest` 执行），以及根目录 Go `build`/`vet`/`test`（CI `go` job 在 `macos-15-intel` 原生执行并交叉构建 arm64）。
- 非 `no-compile` 的 Go 代码块由 `check-code-blocks.mjs` 在临时 module 实编译；门禁仍不证明代码块业务逻辑正确、视觉无误或散文摘要无漂移，示例逻辑、散文边界与页面展示仍需人工/浏览器核对。门禁不校验外部链接的远端 HTTP 可达性；当前未配置 `astro.config.mjs` 的 `site`，构建时 sitemap 集成会打印跳过警告（非阻断），部署到固定域名或子路径时应在 `astro.config.mjs` 配置 `site`（子路径另配 `base`）并重新验证链接。
- 跨文档事实归属、更新同步矩阵、评审清单与通用规则见根 [`../DOCUMENT.md`](../DOCUMENT.md)；测试分层与验证结果四态（`通过` / `失败` / `未执行` / `不可验证`）见根 [`../TEST.md`](../TEST.md)。正文不手抄固定页面数、组件数或链接总数（下方验证记录中的数字属于带日期的历史快照）。

### 品牌资产

**Kite 指“鸢”（翱翔的猛禽），不是纸鸢。** 标记为展翅、叉尾的飞鸟：

- `src/assets/logo.svg`：Starlight 页眉 logo（配置项 `logo.src`），蓝色 `#007aff` 的鸢形——俯视展翅、细长身体、深叉尾，头部转向右侧并带猛禽钩喙。
- `public/favicon.svg`：强调色圆角方块 + 白色鸢，站点 favicon。
- `public/apple-touch-icon.png`：180×180 主屏幕图标（配置项 `head` 中链接）。
- 新增 logo/icon/og 图时沿用鸢的语义，不要使用菱形风筝图案；修改 `src/assets/logo.svg` 后重新构建即可。

## 验证记录

以下列表中的页面数、组件数与链接数为对应执行日期的**历史快照**，不代表当前固定预期值；当前对账数以门禁运行时输出为准。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 优先级 4 外部验证推进：跨进程系统 AX 客户端实测（`TestAXSystemClientIPC`）抓出并修复三处原生 AX 桥缺陷（通知名误传符号名而改为 AppKit C 全局 `NSString`、`KiteView.accessibilityFocusedUIElement` 桥接、`KiteAXElement.accessibilityAttributeValue:` 显式 `AXFocused` 与 `AXTab` 精确池槽位焦点）；2 小时纯空闲实机 soak 跑满并通过（`soakprobe` 7200.008s、240 个 30s 样本，footprint 首尾中位增长 `+0.094 MB`、CPU 中位 `25.9 ms/窗`、绘制与过渡全程 0、诊断计数稳定）；公证凭据复核仍缺（钥匙串 0 valid codesigning identities）并补 `packaging.md` 本机公证与签名更新闭环 Runbook（`api-freeze.json` 未改动，G8 保持 **921**、导出 **922**、`Experimental:` 1 个；归档计划 `.plans/archive/priority-4-soak-and-ax-ipc.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1095 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **922 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **921**；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5804 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）。本地 Go build/vet/test、`-race` 三包、三平台交叉构建、gofmt 全部通过；原生进程内 `TestNativeMainThreadWindowLifecycleSmoke` 通过；`TestAXSystemClientIPC` 在本机解锁且受信任会话多次 `通过` 且两项破坏性变异如期变红，锁屏会话（`CGSSessionScreenIsLocked=true`，WindowServer 对全机应用隐藏 AX 窗口）下如实 `t.Skip` 不冒充锁屏下通过。真人 VoiceOver 听读与 Apple 公证仍分别为 `未执行` / `不可验证`。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 键盘优先级 3 剩余项：`(*Node).Typeahead` 数据容器 opt-in 前缀跳转（`List`/`Table`/`Tree` 默认关闭的 700ms 前缀匹配与单字符循环，`Experimental:`；`api-freeze.json` 未改动，G8 保持 **921**，总导出 **921 → 922**、`Experimental:` **0 → 1**；RepoLens 分支树默认开启 dogfooding；归档计划 `.plans/archive/data-typeahead-optin.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1095 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **922 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **921**；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5795 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；3 项破坏性变异（去掉默认关闭门禁、不做多字符前缀拼接、忽略 700ms 超时）均如期失败并恢复通过。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 优先级 2 AX 集合层级与 `Tabs` 逐项 `AXTab`（`AXList`→`AXRow` 与 `AXTabGroup`→`AXTab` 原生嵌套、`Tabs` 组后 `AXRoleTab` 子项与 `AccessibilityAction` 分项 `press`/`focus`；`api-freeze.json` 未改动，G8 与总导出均 **921**、0 Experimental；归档计划 `.plans/archive/ax-tabs-items-container-hierarchy.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1093 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **921 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **921**；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5793 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；原生 `TestNativeMainThreadWindowLifecycleSmoke`（含新增 `runAXHierarchyBridgeSmoke` 与升级为嵌套父子断言的既有 List AX smoke、既有全部 AX smoke）通过；3 项破坏性变异（`AXTab` 退回组节点动作、`AXRow` 不嵌套、分项按下不改选中）均如期失败并恢复通过。真人 VoiceOver 听读仍为 `未执行`。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 剩余 4 个 Experimental dogfooding 转正与 PageUp/PageDown（RepoLens `TableMulti`/`CopyText` 多选复制、gallery `ScrollToSmooth`/`ScrollToXSmooth` 按钮，G8 **917 → 921** 恰 +4、0 删除 0 签名变更，**G8 921 与总导出 921 相等、0 个 Experimental**；归档计划 `.plans/archive/promote-last-experimental-pageupdown.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1093 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **921 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **921**；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5787 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 全部通过；RED→GREEN（PageDown 忽略、`SelectedHashesSig` 编译缺失、gallery 按钮缺失）与 Page 步进破坏性变异自检（去掉 `-1` 如期失败）验证完毕。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 滚动手感补漏与 `ScrollbarAutoHide` 转正 G8（G8 **916 → 917**，恰新增 `*Node.ScrollbarAutoHide` 1 项、0 删除 0 签名变更；键盘选中 reveal 与轨道悬停/驻留保持点亮滚动条；剩余 4 个 `Experimental:` 符号，导出总数仍 **921**；归档计划 `.plans/archive/scroll-feel-p1-g8-autohide.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1089 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **921 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **917**；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5787 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 全部通过；RED→GREEN（键盘 reveal 与悬停 reveal）与 3 项破坏性变异（关闭键盘 reveal 活跃、关闭悬停 reveal、关闭驻留顺延）均如期失败后恢复通过。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · AX 原生桥代码底座专项（`KiteAXElement` 池化身份稳定与旧引用原地实时同步、diff 通知、双向焦点与 `accessibilityHitTest:`，`AccessibilityNodeAction` 新增字符串 `"focus"`，无新增导出符号，G8 保持 **916**，归档计划 `.plans/archive/ax-accessibility-bridge-foundation.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1088 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **921 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **916**（不变，0 删除 0 变更）；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5784 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；原生 `TestNativeMainThreadWindowLifecycleSmoke`（含新增 `runAXFoundationBridgeSmoke` 与既有 `runCustomAXBridgeSmoke` CFRetainCount/stale-array 断言、一次真实 `NSAccessibilityPostNotification` C 符号调用）在本机通过；4 项破坏性变异（绕过池查找、关闭原地同步、去掉 `ValueChanged` 通知、禁用 `"focus"` 动作）均如期失败并恢复转绿。真人 VoiceOver 实机听读仍为 `未执行`。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 第二批数据/文本/滚动体验（`RichText` 经 `.Selectable()` 跨 Span 拖选复制且与链接点击/键盘共存；`Scroll` 叠加滚动条默认闲置约 800ms 自动隐藏与 `ScrollToSmooth`/`ScrollToXSmooth` 平滑滚动，后三个标 `Experimental:`，G8 保持 **916**、归档计划 `.plans/archive/richtext-select-scroll-chrome.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1088 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **921 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **916**（不变，0 删除 0 变更）；Go 代码块 127 段中 126 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5782 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 全部通过；破坏性变异自检（关闭滚动条隐藏、关闭 ReduceMotion 平滑对齐）均如期使测试失败并在恢复后转绿。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 第一批数据控件包（`TableMulti`/`CopyText` `Experimental:` 新增、五类数据容器行选区复制与多选 `Cmd/Ctrl+A`/`MenuActionSelectAll`、`ContextMenuAt` 浮层命中修复与 RepoLens dogfooding，G8 保持 **916**、归档计划 `.plans/archive/data-table-multi-copy.md`）— 完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1080 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **918 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **916**（不变，0 删除 0 变更）；Go 代码块 126 段中 125 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5772 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过）；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt`、破坏性分隔符变异自检及 RepoLens `TestCleanupBranchesMultiSelectConfirmAndDelete` 全部 `通过`。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · 剩余实验辅助接口全部收敛转正（`main` G8 901 → **916**、`main` 公开包 0 个 `Experimental:` 符号、Plan 归档 `.plans/archive/converge-remaining-experimental.md`）— 归档前完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1074 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **916 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **916**（由 901 显式新增 15 项，0 删除 0 变更，G8 与 `apidump` 总导出数 916 完全相等）；Go 代码块 125 段中 124 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接与锚点 5761 个 `href`/`src` 0 缺失（含保留的 `#实验区experimental-api` 深链）；`sitemap.xml` 56 URL 与 `robots.txt` 通过），生成器二次运行产物字节一致，Plan 归档后复跑 `npm run check:docs` 通过；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 及 `TestDiag*`/`CachedPath`/`WriteClipboardText`/`FormModal`/`Manifest` 定向契约测试全部 `通过`；未提交/未推送/未打 tag。

- 2026-12-26 · v1.4.0 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #31（分支 `chore/v1.4.0-release`，提交 `db631265f8eaab652b1390d7dc7daf2e2b052186`）CI run `51906630587` `docs`（pass 51s）/`go`（pass 4m49s）双绿；squash 合并提交 `b0f06434dc3ceeee66ba6bfeedc80a43e9b43eb8` 的 `main` CI run `51907176164`（`docs` job `160483854336` 44s、`go` job `160483854656` 5m06s，单轮无重跑）最新 `go`/`docs` check-runs 均 `completed/success` 后打 annotated tag `v1.4.0`（tag object `f409023eec9dab154ffb02454a2a209204ef9721`，API peel 至 `b0f0643`）与公开正式源码 Release `Kite v1.4.0`（https://github.com/amuluze/kite/releases/tag/v1.4.0 ，REST ID `498108061`：`publishedAt=2026-12-26T06:16:18Z`、`draft=false`、`prerelease=false`、`assets=0`，源码归档 HTTP 200，`/releases/latest` 为 `v1.4.0`）；tag 触发 Release workflow run `51907762886` 结论 `success`（`preflight` job `160485741434` 7s `success`、`dry-run` job `160485816693` 1m32s `success`、`build-signed` job `160486363019` `skipped` 因 `KITE_SIGNED_RELEASE` 未启用）；发布后收尾本地 `npm run doc:check` 退出 0 并随收尾 PR 合并（计划归档 `.plans/archive/v1-4-0-release.md`）。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · DateInput、Monospace 与 UpdatePrompt 转正（`main` G8 866 → 901、常规 UI 组件与更新提示组件全部脱离 `Experimental:`、Plan 归档 `.plans/archive/promote-dateinput-mono-updateprompt.md`）— 归档前完整 `npm run doc:check` 退出 0（自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1074 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **916 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **901**（由 866 显式新增 35 项，0 删除 0 变更）；Go 代码块 125 段中 124 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接 5754 个 `href`/`src` 0 缺失；`sitemap.xml` 56 URL 与 `robots.txt` 通过），Plan 归档后复跑 `npm run check:docs` 通过；本地 `CGO_ENABLED=0 go build/vet/test ./... -count=1`、`-race ./ui ./update ./apps/repolens/internal/appui -count=1`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 全部 `通过`；未提交/未推送/未打 tag。

- 2026-12-26 · v1.3.0 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #28（分支 `chore/v1.3.0-release`，提交 `6668cbc3edbd701bdc3f8eee9930289e259baf56`）CI run `51892723392` `docs`（pass 50s）/`go`（pass 3m10s）双绿；squash 合并提交 `2843e6d90209d721765a1c21cb75170c9eaa29e2` 的 `main` CI run `51893101599`（`docs` job `160438893181` 37s、`go` job `160438893086` 4m48s，单轮无重跑）最新 `go`/`docs` check-runs 均 `completed/success` 后打 annotated tag `v1.3.0`（tag object `ae35b657319dcc5aca8c5ad6f0ef1fc1c1f272a3`，API peel 至 `2843e6d`）与公开正式源码 Release `Kite v1.3.0`（https://github.com/amuluze/kite/releases/tag/v1.3.0 ，REST ID `498021025`：`publishedAt=2026-12-26T04:01:43Z`、`draft=false`、`prerelease=false`、`assets=0`，源码归档 HTTP 200，`/releases/latest` 为 `v1.3.0`）；tag 触发 Release workflow run `51893633052` 结论 `success`（`preflight` job `160440611569` 6s `success`、`dry-run` job `160440671859` 2m4s `success`、`build-signed` job `160441410821` `skipped` 因 `KITE_SIGNED_RELEASE` 未启用）；发布后收尾本地 `npm run doc:check` 退出 0 并随收尾 PR 合并（计划归档 `.plans/archive/v1-3-0-release.md`）。

- 2026-12-26 · macOS 27.2.0 arm64 · Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · Table/Tree/Combobox 与弹层体系转正（`main` G8 817 → 866、ToastSuccess/ToastWarning 对齐 `ThemeSuccess`/`ThemeWarning`、Plan 归档 `.plans/archive/promote-table-tree-overlays.md`）— 完整 `npm run doc:check` 退出 0（含 Plan 归档前活动 1/归档 23 与归档后复验）；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1074 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **916 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **866**（由 817 显式新增 49 个转正项，0 删除 0 变更）；`api.mdx` 由生成脚本重生成；本地 `CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui ./update ./apps/repolens/internal/appui`、darwin/arm64 与 linux/windows amd64 交叉构建、`gofmt` 全部 `通过`；未提交/未推送/未打 tag。

- 2026-12-26 · v1.2.0 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #23（分支 `chore/v1.2.0-release`，提交 `1a7879276d8c2646263e38957c272bac29d92b8f`）CI run `51886089413` `docs` job `160416490090`（pass 45s）/ `go` job `160416489806`（pass 2m54s）双绿；squash 合并提交 `25293fc5d3a51767a91aaefc84fff12cd2e21521` 的 `main` CI run `51886440355`（首轮 `go` 在既有概率停车测试 `TestNewAppRejectsBackgroundOSThread` 偶发失败后原地 `--failed` 重跑，`go` job `160418626934` pass 3m27s、`docs` job `160418628608` pass 41s，最新 check-runs 均 `success`）双绿。随后发布 annotated tag `v1.2.0`（tag object `50b261189ec0f3ea3e2f799423e3489ceb1e8269`，API peel 至 `25293fc`）与公开正式源码 Release `Kite v1.2.0`（https://github.com/amuluze/kite/releases/tag/v1.2.0 ，REST ID `497979304`：`publishedAt=2026-12-26T02:59:56Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.2.0`，源码归档 HTTP 200）；tag 触发的 Release workflow run `51887147373` 结论 `success`：`preflight` job `160419861260` `success`（7s）、`dry-run` job `160419934578` `success`（1m18s，无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验）、`build-signed` job `160420360802` `skipped`（`KITE_SIGNED_RELEASE` 未启用）。
- 2026-12-26 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · v1.2.0 发布收尾（`stability.md` 发布结果与证据矩阵回填 + Plan 归档 `.plans/archive/v1-2-0-release.md`）— 完整 `npm run doc:check` 退出 0：门禁自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1070 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **916 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **817**；53 个 GitHub 链接、251 个本地链接，目录地图 15 项/目录树 24 项（活动计划 0、归档计划 23）；Go 代码块 125 段中 124 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接 5741 个 `href`/`src`（含锚点）0 缺失；`sitemap.xml` 56 个绝对 URL 与 `robots.txt` 通过。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` 与仓库根 · 第二梯队（v1.2.0 准备：等宽字体/ThemeSuccess/ThemeWarning/DateInput/Table 列宽拖拽/TreeMulti/UpdatePromptView/Experimental 转正 809→817/RepoLens 集成）— 完整 `npm run doc:check` 退出 0：门禁自测 **23 pass / 0 fail**；56 内容页、55 侧边栏项、38 组件页、13 篇指南，1070 条函数签名、91 个结构体、30 个 CLI 参数；反向覆盖 **916 个导出符号（缺失 0、豁免 0）**，G8 冻结基线 **817**（由 809 显式新增 8 个转正符号，0 删除 0 变更）；53 个 GitHub 链接、250 个本地链接，目录地图 15 项/目录树 24 项（活动计划 0、归档计划 22）；Go 代码块 125 段中 124 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 57 页，站内链接 5737 个 `href`/`src`（含锚点）0 缺失；`sitemap.xml` 56 个绝对 URL 与 `robots.txt` 通过。本地全量 `CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui ./update` 与 darwin/arm64、darwin/amd64、linux/amd64、windows/amd64 交叉构建全部 `通过`；无头 WebKit 对 DateInput/Table/Tree/real-app/stability/Text/styling 7 页 × 桌面 1280×800 与移动 390×844 × 明/暗检查 h1、主题状态、无横向溢出、0 JS 错误，并附图目检 DateInput 明/暗。发布/PR 未执行（保留本地未提交工作树）。

- 2026-12-25 · v1.1.1 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #20（分支 `chore/v1.1.1-release`，提交 `e5b359b1ba4bdd2c0e3cee240b4888ae38d0254d`）的 CI run [`51746192000`](https://github.com/amuluze/kite/actions/runs/51746192000) `docs` job `159968305744`（`pass` 39s）/ `go` job `159968306071`（`pass` 1m22s）双绿；squash 合并提交 `36fdd2b4ed764124dd4d220c94c6fc2aec3af6cc` 的 `main` CI run [`51747107481`](https://github.com/amuluze/kite/actions/runs/51747107481) `docs` job `159971234008`（`pass` 46s）/ `go` job `159971234301`（`pass` 1m39s）双绿。随后发布 annotated tag `v1.1.1`（tag object `c2ebf3afed72b3c00632194edac859874eeec636`，API peel 至 `36fdd2b`）与公开正式源码 Release [Kite v1.1.1](https://github.com/amuluze/kite/releases/tag/v1.1.1)（REST ID `497061828`：`publishedAt=2026-12-25T07:30:18Z`、`draft=false`、`prerelease=false`、`assets=0`，`/releases/latest` 指向 `v1.1.1`，`archive/refs/tags/v1.1.1.tar.gz` HTTP 200）；tag 触发的 Release workflow run [`51747405802`](https://github.com/amuluze/kite/actions/runs/51747405802) 结论 `success`：`preflight` job `159972195055` `success`（6s）、`dry-run` job `159972280828` `success`（1m33s，无证书 universal2 `kite build`+`kite dmg`+lipo/codesign/hdiutil 校验）、`build-signed` job `159972987897` `skipped`（`KITE_SIGNED_RELEASE` 未启用；首次不再因旧 preflight 拒绝）。
- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12（本地）· Node 22.22.2 · 工作目录 `website/` 与仓库根 · v1.1.1 发布收尾（版本/迁移/证据矩阵/发布状态回填 + Plan 归档 `.plans/archive/v1-1-1-release.md`）— `npm run doc:check` 结果：`通过`（退出码 0）：门禁自测 **23 pass / 0 fail**；55 内容页、54 侧边栏项、37 组件页、13 篇指南，1062 签名、87 结构体、30 CLI 参数；反向覆盖 878 导出符号（缺失 0、豁免 0），G8 冻结基线 **809 不变**；52 个 GitHub 链接、242 个本地链接，目录地图 15 项、目录树 24 项全部通过（活动计划 0、归档计划 21）；Go 代码块 120 段中 119 段实编译 + 1 段既有 `no-compile`；`astro check` 0 errors；构建 56 页，站内链接 5574 个 `href`/`src`（含锚点）0 缺失；`sitemap.xml` 55 个绝对 URL 与 `robots.txt` 通过。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Docker client/server 29.8.2（OrbStack）· Go 1.25.12（本地）· 工作目录 `website/` 与仓库根 · CTLine `lineCache` LRU 修复、CI Go 补丁版本对齐与容器复验 — `doc:check` 结果：`通过`（退出码 0）：门禁自测 23 pass / 0 fail；55 内容页、54 侧边栏项、37 组件页、13 篇指南，1062 签名、87 结构体、30 CLI 参数；反向覆盖 878 导出符号（缺失 0、豁免 0），G8 冻结基线 **809 不变**；52 个 GitHub 链接、239 个本地链接，目录地图 15 项、目录树 24 项全部通过；代码块与 sitemap 链路全绿。本地全量 `CGO_ENABLED=0 go build/vet/test ./...`、`-race ./ui ./update` 与 LRU 并发 `-race` 测试、四平台交叉构建全部 `通过`。
  - **LRU 性能证据**：新增 `TestLineFor500DistinctStringsStaysWarm` 在旧 256 整表清空缓存上 **失败**（500/500 CTLine 指针第二轮重建），改 2048 容量 LRU 后 **通过**（0 重建）且 `-race` 并发无数据竞争；`BenchmarkLineCacheDistinctWorkingSet`（安静机器串行 `-count=5` 中位数）distinct=500 从 9.08 ms / 17,497 allocs 降到 19.8 µs / 0 allocs，distinct=1200 从 21.95 ms / 41,991 allocs 降到 47.0 µs / 0 allocs；`PaintSceneTreeScale` nodes=2000 从 10.31 ms / 46,161 allocs 降到 4.15 ms / 28,517 allocs（完整对比写入 `src/content/docs/docs/performance.md`）。
  - **CI 配置**：`ci.yml`（go/docs）与 `release.yml` 的 `setup-go` 改为 `go-version: '1.25'` + `check-latest: true`（`go.mod` 保持 `go 1.25.0`），YAML 解析通过；远端 GitHub Actions 验证因本轮未获提交推送授权标 `未执行`。
  - **容器验证（区分运行层与原版在线安装两态）**：
    - 容器内 `npm run build`、生产 `nginx:1.27-alpine` 运行层与 `compose` 健康检查/路由/缓存契约 — `通过`：使用经 lockfile 校验的 Linux arm64 依赖（宿主机 Bun `--offline` 缓存安装 + 唯一缺失的 `@esbuild/linux-arm64` 经 sha512 比对 `bun.lock` 后下载补齐）与镜像站 FROM 构建验证镜像（去除临时 Dockerfile 的 `# syntax` 外网拉取，跟踪的 `Dockerfile` 原文件保持官方 FROM 与 `RUN bun install --frozen-lockfile` 不变；另修复 `Dockerfile` 未声明 `ARG KITE_SITE_URL` 与 `compose.yml` 未传 `build.args` 的缺陷）。在容器内 `node:22` 实际执行 `npm run build` 成功后，两种模式分别经真实 `docker compose up -d --no-build --wait` 启动：均 `healthy`；`/`、`/docs/architecture/`、`/docs/stability/`、`/components/dialog/`、`/api/`、`/sitemap.xml`、`/robots.txt` 全部 200，不存在路由返回 404，`/_astro/*.css` 带 `max-age=31536000, immutable`；默认模式 sitemap 55 条 `http://localhost:4321` URL，显式 `KITE_SITE_URL=https://docs.example.com` 模式 55 条对应自定义域名 URL 且 `robots.txt` 的 `Sitemap:` 指向自定义域名。验证容器/网络/临时镜像/临时目录已全部清理，本机原有 `kite-website:local` 镜像及其他容器未受影响。
    - 未改原版 `RUN bun install --frozen-lockfile` 在本机网络下的纯在线容器构建 — `失败`：直连 `auth.docker.io` 超时，BuildKit 经镜像站拉取基础层后 `bun install` 在线请求落到 Cloudflare `SJC` 节点且响应 body 流停滞（240s 观察仍卡在约 188 个包）；使用宿主代理（`127.0.0.1:7897` 容器内不可达，改 `host.orb.internal` 亦被代理端拒连/断流）也未成功。归因为本机网络链路问题，非 `Dockerfile`/`bun.lock` 代码缺陷；已做 compose 配置解析与上述运行层实测，未把预装依赖构建冒充原版纯在线构建通过。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` 与仓库根 · 仓库目录结构调整与文档系统对齐（`internal/apidump`、`internal/docblockwrap` 迁入 `internal/tools/`，`p2perf` 改名 `perfprobe`，`updatetestapp` 迁至 `update/internal/testapp`，19 个已完成/历史路线图 Plan 全部归档至 `.plans/archive/`）— `doc:check` 结果：`通过`（退出码 0）：门禁自测 **23 pass / 0 fail**（新增 `checkRepoLayout` 正例、6 类反例、`runDocChecks` 集成反例与 `.gitignore` 本地忽略目录反例）；`check-docs.mjs` 55 内容页、54 侧边栏项、37 组件页、13 篇指南，1062 条函数签名、87 个结构体、30 个 CLI 参数；反向覆盖 878 个导出符号（缺失 0、豁免 0），G8 冻结基线 **809 不变**；新增 G1 目录与计划布局对账（基于 `git ls-files --cached --others --exclude-standard` 候选跟踪集，排除 `.omp/` 等本地 git-ignored 目录以保证本地与干净 CI checkout 判定一致；15 项目录地图、24 项 README 目录树路径、0 活动计划、19 归档计划）；代码块 120 段中 119 段经新路径 `internal/tools/docblockwrap` 实编译通过 + 1 段既有 `no-compile`；`astro check` 0 errors，构建 56 页，站内链接 5565 个 `href`/`src`（含锚点）0 缺失，`sitemap.xml` 55 个 URL 与 `robots.txt` 通过。根目录 `gofmt`、零 `import "C"`、`CGO_ENABLED=0 go build/vet/test ./...`、`go test -race ./ui ./update`（与 CI 一致）以及 darwin/arm64、darwin/amd64、linux/amd64、windows/amd64 交叉构建全部退出 0；`kite icon -check` 通过。Chromium 对 `/docs/architecture/`、`/docs/input/`、`/docs/performance/`、`/docs/stability/` 桌面/移动 × 明/暗共 16 组检查全部无横向溢出、0 JS 错误。本地验证完成时远端 CI 尚未执行；随后用户授权连同根目录 3 个 `v07` 测试文件名清理（`desktop_shell_test.go`/`menu_default_test.go`/`main_thread_smoke_test.go`）一起提交推送开 PR，远端 `go`/`docs` 结果以对应 PR 页为准（本行记录时为历史快照口径）。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` 与仓库根 · 优先级 3 非示例真实应用 RepoLens 与公开弹层 dogfooding — `doc:check` 结果：`通过`（退出码 0）：55 内容页、54 侧边栏项、37 组件页（新增 `dialog`、`popover`、`toast` 3 页）、13 篇指南（新增 `real-app`）；核对 1062 条函数签名、87 个结构体、30 个 CLI 参数；反向覆盖 878 个导出符号（缺失 0、豁免 0），G8 冻结基线保持 **809 不变**（所有新弹层组件、`WriteClipboardText` 均 `Experimental:`）；代码块 120 段中 119 段实编译通过 + 1 段既有 `no-compile`；构建 56 页，站内链接 5555 个 `href`/`src`（含锚点）0 缺失，`sitemap.xml` 55 个绝对 URL 与 `robots.txt` 通过。`apps/repolens` 非测试代码 5,539 行 + 测试 4,100 行共 62 个 Test 函数，由静态 AST import 门禁限制只使用公开 `kite`/`ui`/`update` 与标准库；`gofmt`、零 `import "C"`、`CGO_ENABLED=0 go build/vet/test ./...`、`go test -race ./ui ./apps/repolens/internal/appui ./update` 以及 darwin/amd64、darwin/arm64、linux/amd64、windows/amd64 交叉构建全部退出 0。本批修复了 9 个 dogfooding 框架问题（ad-hoc 下载强制 stapler 必败、叠层外部点击误关下层弹窗、失焦误关模态、Tab 进不了 overlay、Tester 弹层查找与旧坐标误点、缺公开写剪贴板、Tree 初始展开簿记豁免等）及 6 个像素级视觉目检问题（merge 提交 first-parent diff 等）；自动更新零 shim 真实 Ed25519 签名 ad-hoc E2E（换包重启与坏版本回滚）通过。Chromium 对 4 个新页面 × 桌面/移动 × 明/暗共 16 组检查无横向溢出、0 JS 错误。外部第三方采用与 Developer ID 公证更新仍如实标 `未执行`/`不可验证`（详见 `src/content/docs/docs/real-app.md`）。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` 与仓库根 · 优先级 2 生命周期一致性、Tester 诊断、`kite icon` 与性能基线收口 — 完整 `doc:check` 结果：`通过`（退出码 0，门禁自测、`check-docs`、`check-code-blocks`、`astro check`、构建、站内链接与 sitemap 全链执行）：51 内容页、50 sidebar 项、34 组件页、12 指南；1045 函数签名、80 结构体、30 CLI 参数；反向覆盖 845 导出符号（缺失 0、豁免 0）、G8 冻结基线 809 不变；代码块 113 段中 112 实编译通过 + 1 既有 `no-compile`；构建 52 页，站内链接 4934 个 0 缺失，`sitemap.xml` 51 URL 通过。新增并实跑通过的原生生命周期一致性测试 `internal/macos::TestLifecycleConformance`（主 OS 线程子进程自动随 `go test` 执行）修复了跨线程 `Invalidate` 洪泛不合并缺陷（修复前 400 次跨线程调用产生 400 次 `OnWake`；修复后 1 次唤醒、2 次绘制），并验证隐藏窗口执行投递但不绘制、Show 后补帧。Tester 8 个新诊断/AX 查询符号全部 `Experimental:`（G8 基线保持 809 不变），内建组件与 gallery 四个页签零误报基线通过，并顺手消除常量 `Textf` 死 Effect 分配。`kite icon` 构建期 SVG 编译器（`internal/iconc` + `cmd/kite`）通过单元/外部模块真实编译绘制测试，并在编译出的 CLI 二进制上实测 `-check`、纯描边拒绝（退出码 1）与用法错误（退出码 2）。性能基线在无并行编译负载下严格串行实测后写入 `docs/performance.md`（数据驱动的结论是：paint-only 全树 Scene 重建仅占组合帧耗时约 1.6–3.4%，不做 Scene 拼接缓存；真正重头是 CoreGraphics `PaintScene` 分配与 CPU 重放）。其余根目录 Go build/vet/test/race/交叉构建与 `doc:check` 具体计数见本轮 Plan 证据表。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 无头 Chromium（本机 preview `127.0.0.1:4322`）· 工作目录 `website/` 与仓库根 · 优先级 1 刚需组件批次（`Experimental:`） — `doc:check` 结果：`通过`（完整链退出 0）。`check-docs.mjs` 50 个内容页、49 个侧边栏项、34 个组件页（新增 splitter/radio-group/combobox/form-field/table/tree/tooltip 7 页）、11 篇指南；核对 1038 条函数签名与 79 个结构体、30 个 CLI 参数；反向覆盖 834 个导出符号（缺失 0、豁免 0），API 冻结基线保持 **809 个符号不变**（所有 22 个新增导出函数/类型/方法均进 `## 实验区`，`api-freeze.json` 未改动）。代码块 110 段中 109 段实编译通过、1 段既有 `no-compile` 带原因；`astro check` 通过，构建 51 页，站内链接 4764 个 `href`/`src`（含锚点）0 缺失，`sitemap.xml` 50 个绝对 URL 与 `robots.txt` 通过。根目录 `gofmt`、`CGO_ENABLED=0 go build/vet/test ./...`、`go test -race ./ui` 以及 darwin/arm64、darwin/amd64、linux/amd64、windows/amd64 交叉构建全部退出 0；`internal/macos` 新增原生光标与 CoreGraphics/CoreText 像素测试通过；另用 CoreGraphics 位图渲染明/暗两态组件拼盘并人工看图（发现并修复了 Tree 缩进 Spacer 默认 grow 导致的标签错位），`examples/gallery` 新增 `tools` 演示页签交互测试通过。浏览器实测（7 个新组件页 × 桌面 1280px/移动 390px × 明/暗，共 28 组）：H1/API 小节/侧边栏链接存在、无横向溢出（`scrollWidth <= innerWidth`）、代码高亮渲染、「数据」侧边栏分组显示正常、0 页面 JS 错误。

- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` 与仓库根 · Priority 0 发布/updater/文档修复收口验证 — `doc:check` 结果：`通过`（`npm run doc:check` 完整链跑通：门禁自测、`check-docs.mjs`、`check-code-blocks.mjs`、`astro check`、`astro build`、`check-links.mjs`、`check-sitemap.mjs`）。`check-docs.mjs` 43 个内容页、42 个侧边栏项、27 个组件页、11 篇指南，988 条函数签名与 79 个结构体、30 个 CLI 参数，反向覆盖 812 个导出符号（缺失 0、豁免 0），API 冻结基线保持 809 个符号不变（无公开 API 签名变更）；构建 44 页，站内链接扫描 3812 个 `href`/`src` 0 缺失，`sitemap.xml` 43 个绝对 URL 与 `robots.txt` 校验通过。根目录同轮 `gofmt` 无未格式化文件、`CGO_ENABLED=0 go build/vet ./...`、`CGO_ENABLED=0 go test`（`ui`、`update`、`internal/bundle`、`cmd/kite`、`internal/macos`、根包、`examples/counter`、`examples/gallery`）、`go test -race ./ui ./update` 以及 darwin/amd64、darwin/arm64、linux/amd64、windows/amd64 四组 `CGO_ENABLED=0 go build ./...` 均退出 0。
- 2026-12-25 · v1.1.0 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #13（分支 `feat/v1.1.0-grid-release`，提交 `6e874b00f7e7c81a075cb4925e2b324407adb5e5`）的 CI run [`51622020764`](https://github.com/amuluze/kite/actions/runs/51622020764) `go` job `159559957130` / `docs` job `159559957628` 双绿；squash 合并提交 `42904279acc57eecbcf13c8c419787defd4828d9` 的 `main` CI run [`51624374762`](https://github.com/amuluze/kite/actions/runs/51624374762) `docs` job `159567863555` / `go` job `159567864040` 双绿。随后发布 annotated tag `v1.1.0`（tag object `9732eadefdd8c07849725cc9616e600cae3fba0b`，API peel 至 `42904279`）与公开正式源码 Release [Kite v1.1.0](https://github.com/amuluze/kite/releases/tag/v1.1.0)（REST ID `496359347`，`prerelease=false`、`draft=false`、`assets=0`，`/releases/latest` 回读指向 `v1.1.0`，源码 `tar.gz` 实测 HTTP 200）。tag 触发的 Release workflow run [`51625790988`](https://github.com/amuluze/kite/actions/runs/51625790988) 结论 `failure`：`preflight` job `159572589108` 在「Verify tag ancestry CI and non-overwrite」以 `##[error]Release v1.1.0 already exists; refusing to overwrite published release assets` 退出（前序 semver/ancestry/README 当前版本/CI 检查通过），`dry-run` job `159572690406` 与 `build-signed` job `159572691011` 均 `skipped`，未触碰任何 secrets、未上传资产；该失败为防覆盖守卫按设计拒绝改写已发布 Release。Release Notes 写入 Grid/G8/硬化摘要并沿用项目负责人 2026-12-24 签字豁免声明。同日 `cd website && npm run doc:check`（v1.1.0 发布收口快照）退出 0：门禁自测 19 pass / 0 fail；43 内容页、42 侧边栏、27 组件页、11 指南；988 条签名、79 个结构体、30 个 CLI 参数；反向覆盖 812 导出符号（缺失 0、豁免 0）、API 冻结基线 809 符号、36 GitHub 源码链接、179 本地链接；Go 代码块 97 段中 96 编译 + 1 `no-compile`；构建 44 页；3809 个 `href`/`src` 0 缺失；sitemap 43 URL、robots 通过。
- 2026-12-25 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` · `npm run doc:check`（v1.1.0 Grid 开发快照）— 结果：`通过`（退出码 0）：门禁自测 **19 pass / 0 fail**；`check-docs.mjs` 43 个内容页、42 个侧边栏项、27 个组件页、11 篇指南，核对 988 条函数签名与 79 个结构体、30 个 CLI 参数；反向覆盖 **812 个公开导出符号（缺失 0、豁免 0）**、API 冻结基线 **809 个非 Experimental 导出符号（有意从 808 增加 `ui.Grid`）**、36 个 GitHub 源码链接、178 个本地链接；文档 Go 代码块 97 段中 96 段编译通过、1 段 `no-compile` 带原因；`astro check` 0 errors；构建 44 页（新增 `/components/grid/`）；站内链接 3805 个 `href`/`src` 0 缺失；`sitemap.xml` 43 个绝对 URL、`robots.txt` 通过。同日 `ui/grid_test.go` 7 个行为测试、全量 `CGO_ENABLED=0 go test ./ui`（0.819s）、Grid race（1.426s）、gofmt/build/vet 均通过。
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · 工作目录 `website/` · `npm run doc:check`（post-1.0 API 冻结基线 G8 硬化快照）— 结果：`通过`（退出码 0）：门禁自测 **19 pass / 0 fail**（新增 G8 基线漂移/Experimental 排除/接收者变更反例自测）；`check-docs.mjs` 42 个内容页、41 个侧边栏项、26 个组件页、11 篇指南，979 条函数签名、79 个结构体、30 个 CLI 参数；反向覆盖 **811 个公开导出符号（缺失 0、豁免 0）**、API 冻结基线 **808 个非 Experimental 导出符号**、35 个 GitHub 源码链接、168 个本地链接；文档 Go 代码块 94 段中 93 段编译通过、1 段 `no-compile` 带原因；`astro check` 0 errors；构建 43 页；站内链接 3666 个 `href`/`src` 0 缺失；`sitemap.xml` 42 个绝对 URL、`robots.txt` 通过。同日 `CGO_ENABLED=0 go test ./internal/macos -count=1` `ok`（8.601s，含扩展主线程 window smoke `KITE_WINDOW_SMOKE_OK` 5.18s）；本机真实 Developer ID 硬签 universal2 app / 签名 DMG 的 `codesign --verify --deep --strict`、`lipo` 双架构与 `hdiutil verify` 通过，`spctl` 为 `Unnotarized Developer ID`、`stapler` 无票据（公证凭据仍缺，见 `.plans/post-1-0-production-hardening.md`）。
- 2026-12-24 · v1.0.0 正式发布与回读记录（`gh` / REST API 只读核验）— 发布链路 `通过`：PR #12（分支 `feat/v1.0.0-final`，提交 `d853746626d4ae9d3bd1b88801b784bd47b7fc34`）的 CI run [`51611672452`](https://github.com/amuluze/kite/actions/runs/51611672452) `go` job `159525224820` / `docs` job `159525225371` 双绿；squash 合并提交 `794845cbddff7ac8567714dcf469e4ca47b76d53` 的 `main` CI run [`51613262928`](https://github.com/amuluze/kite/actions/runs/51613262928) `docs` job `159530560180` / `go` job `159530560612` 双绿。随后发布 annotated tag `v1.0.0`（tag object `37007956e1e43ad533e67a320b931d79e69b18a7`，API peel 至 `794845c`）与公开正式源码 Release [Kite v1.0.0](https://github.com/amuluze/kite/releases/tag/v1.0.0)（ID `496287886`，`prerelease=false`、`draft=false`、`assets=0`，`/releases/latest` 回读指向 `v1.0.0`，源码 `tar.gz` 实测 HTTP 200）。tag 触发的 Release workflow run [`51614823227`](https://github.com/amuluze/kite/actions/runs/51614823227) 结论 `failure`：`preflight` job `159535814904` 在「Verify tag ancestry CI and non-overwrite」以 `##[error]Release v1.0.0 already exists; refusing to overwrite published release assets` 退出（前序 semver/ancestry/README 当前版本/CI 检查通过），`dry-run` job `159535930610` 与 `build-signed` job `159535930495` 均 `skipped`，未触碰任何 secrets、未上传资产；该失败为防覆盖守卫按设计拒绝改写已发布 Release。Release Notes 已逐条写入项目负责人 2026-12-24 签字豁免的非关键边界。
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2（系统 bun 1.3.11 不识别 `lockfileVersion: 2`，经临时 `/tmp/bun142` 的 npm `bun@1.4.2` 执行冻结安装）· 工作目录 `website/` · `/tmp/bun142/node_modules/.bin/bun install --frozen-lockfile`（425 packages）与 `/tmp/bun142/node_modules/.bin/bun run doc:check`（v1.0.0 收口快照）— 结果：`通过`（退出码 0）：门禁自测 17 pass / 0 fail；`check-docs.mjs` 42 个内容页、41 个侧边栏项、26 个组件页、11 篇指南，核对 979 条函数签名与 79 个结构体、30 个 CLI 参数；反向覆盖 **811 个公开导出符号（缺失 0、豁免 0）**、35 个 GitHub 源码链接、168 个本地链接；文档 Go 代码块 94 段中 93 段编译通过、1 段 `no-compile` 带原因；`astro check` 0 errors；构建 43 页；站内链接与锚点扫描 3666 个 `href`/`src` 0 缺失；`sitemap.xml` 42 个绝对 URL、`robots.txt` 通过（未配置 `site` 时 Astro sitemap 集成跳过警告为既有非阻断项）
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check`（v1.0.0-rc.1 收口快照；另实测 `KITE_SITE_URL=https://docs.example.com bun run doc:check` 同绿）— 结果：`通过`（退出码均 0）：门禁自测 17 pass / 0 fail（含 G5 反向覆盖、精确接收者同名方法防碰撞、G6 代码块编译正反例、G7 sitemap/robots 校验自测）；`check-docs.mjs` 42 个内容页、41 个侧边栏项、26 个组件页、11 篇指南（新增 `/docs/updating/` 与 `/docs/stability/` 两指南页），核对 979 条精确到接收者的函数/方法签名、79 个结构体、30 个 CLI 参数；反向覆盖 **811 个公开导出符号（缺失 0、豁免 0）**（`Experimental:` 符号在 `## 实验区` 单列并通过检查）；`check-code-blocks.mjs` 共 94 段 Go 块，编译通过 **93 段**，`no-compile` **1 段**（带非空原因并在输出列清单）；`astro check` 0 errors / 0 warnings / 0 hints；构建 **43 页**，默认配置链接与锚点扫描 **3663 个 `href`/`src` 0 缺失**（设 `KITE_SITE_URL` 模式 **3706 个 0 缺失**）；`check-sitemap.mjs` 通过：`sitemap.xml` 含 42 个绝对 URL、`robots.txt` 声明 `Sitemap:` 绝对地址（设 `KITE_SITE_URL` 时输出 `https://docs.example.com/sitemap.xml`；默认未设 `site` 时 Starlight 内置 `@astrojs/sitemap` 的跳过提示为非阻断警告，我们的静态 `sitemap.xml` 独立生成不受影响）。真实 Chromium 预览冒烟 `通过`（本地 `astro preview` 127.0.0.1:4329，omp 托管 Chromium 实际操作页面控件）：首页与 `/docs/updating/`、`/api/`、`/docs/stability/` 正常渲染；原生主题 `<select>` 切 `dark` 后 `html[data-theme]` 变 `dark` 且跨页导航保持、再切回 `light`；`390×844` 移动视口汉堡菜单按钮可见；点击搜索按钮在 Pagefind 弹窗输入 `UpdaterModel` 返回 **2 条真实结果**（API 参考与自动更新页）。截图证据 `/tmp/v100rc1-desktop-home.png`、`/tmp/v100rc1-dark-stability.png`（已目检）、`/tmp/v100rc1-mobile-updating.png`（已目检）、`/tmp/v100rc1-search-pagefind.png`。

- 2026-12-24 · v1.0.0-rc.1 远端发布与回读记录（`gh` / REST API 只读核验）— 预发布源码 tag 与 Release 发布链路 `通过`：PR #11（分支 `feat/v1.0.0-rc.1-updater-api-freeze`）首轮 Ubuntu `docs` 因 Linux 桩 `type App struct{}` 单行形式被多行正则漏过而失败（job `159371598465`），修复 `collectGoDeclarations` 兼容单行 `struct{}` 并在推送前用 `GOOS=linux` 模拟 `go doc`/`apidump` 与 93 段代码块 Linux 交叉编译预检通过后，提交 `35249850` 的 CI run [`51566156896`](https://github.com/amuluze/kite/actions/runs/51566156896) `go`（job `159373194682`）/`docs`（job `159373194158`）双绿；squash 合并提交 `e49b68a22365544a4e24d6693e75ada3fdcb7f49` 的 `main` CI run [`51568538855`](https://github.com/amuluze/kite/actions/runs/51568538855) `go`（`159381209796`）/`docs`（`159381210286`）双绿后创建 annotated tag `v1.0.0-rc.1`（tag object `395d6a40cf43bf035dbdea62d71ce94ec0c56641`，peel 精确为 `e49b68a2`）并发布 `prerelease=true`、`make_latest=false` 的公开源码 GitHub Release（ID `495981298`，`draft=false`、`assets=0`，网页源码 `tar.gz` 下载实测最终 `HTTP/2 200`；`/releases/latest` 回读仍为正式 `v0.8.0` 未变）。按保留的 `release.yml` tag 触发配置，run [`51569436592`](https://github.com/amuluze/kite/actions/runs/51569436592) 的 `preflight`（job `159384185293`）在前面 semver/`main` 祖先/README 版本/CI 检查全过后命中防覆盖守卫（日志 `Release v1.0.0-rc.1 already exists; refusing to overwrite published release assets`）退出 `failure`（非阻断于已发布 Release），`dry-run` 与 `build-signed` 均 `skipped`，未触碰 secrets 或改写已发布 tag/Release；远端与本地特性分支均已清理，分支保护 `strict=true` 与 `['go', 'docs']` 未变。

- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check`（v0.8.0 收口快照）— 结果：`通过`（退出码 0）：门禁自测 11 pass / 0 fail（新增 G3 CLI 参数对账正反例自测）；`check-docs.mjs` 40 个内容页、39 个侧边栏项、26 个组件页、9 篇指南（按 Plan 不新增独立页，重写 `packaging.md` 覆盖 `kite build`/`kite dmg`/`kite notarize` 与 `release.yml`），核对 510 条函数签名、26 个结构体字段、30 个 CLI 参数（`__flags-json` 与三张参数表默认值逐项一致）、35 个 GitHub 源码链接、158 个本地链接；`astro check` 0 errors；构建 41 页，链接与锚点扫描 3386 个 `href`/`src` 0 缺失。同日根目录 Go CI 等价门禁（gofmt、零 `import "C"`、`CGO_ENABLED=0` build/vet/test 全量、`go test -race ./ui ./internal/bundle ./cmd/kite`、darwin/arm64 与 linux/windows amd64 交叉构建）均退出码 0，包含真实 `hdiutil` DMG 创建/校验/挂载并运行可执行文件与真实 `kite` CLI universal2 打包冒烟。本机 `security find-identity -p codesigning` 为 0 身份，真实 Developer ID 证书签名/云端公证/staple 票据/干净机 Gatekeeper 放行标 `不可验证`。（该快照生成时本地代码尚未提交；后续按用户选 3 完整流程并保留 `release.yml` tag 触发完成发布：PR #9 squash 合并提交 `0c519c1` 的 `main` CI run `51551423280` 双绿后发布 annotated tag `v0.8.0` 与公开源码 Release（Release ID `495867379`，无二进制资产）。tag 首次触发的 `release.yml`（run `51552090369`）暴露了 dry-run 脚本未传 `-name` 导致 `lipo` 路径不匹配的问题，已作为后续 PR #10 修复合入 `main`（合并提交 `f646d9e` CI run `51553651121` 双绿），且修复后 `main` 上手动触发的 `workflow_dispatch` dry-run（run `51554123865`）实测 `preflight`/`dry-run` 通过、`build-signed` 按设计跳过，未改动已发布的 `v0.8.0` tag。）
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check`（v0.7.0 收口快照）— 结果：`通过`（退出码 0）：门禁自测 9 pass / 0 fail；`check-docs.mjs` 40 个内容页、39 个侧边栏项、26 个组件页、9 篇指南（按 Plan 不新增独立页，桌面壳层/窗口/Sheet/托盘/通知更新进 `programming-model.md`，触控板/手势取消/惯性更新进 `input.md`，受控过渡更新进 `styling.md`），核对 508 条函数签名、26 个结构体字段、34 个 GitHub 源码链接、158 个本地链接；`astro check` 0 errors；构建 41 页，Pagefind 索引 41 个 HTML 文件；链接与锚点扫描 3371 个 `href`/`src` 0 缺失、0 无效锚点。唯一非阻断警告仍为未配置 `site` 时 sitemap 跳过。同日根目录 Go CI 等价门禁（gofmt、零 `import "C"`、`CGO_ENABLED=0` build/vet/test、darwin/arm64 与 linux/windows amd64 交叉构建、`go test -race ./ui`、`internal/macos` smoke/菜单/通知 `Icon` `-race` 专项）均退出码 0；`programming-model.md` 与 `styling.md` 新增 4 段示例代码在 `GOPROXY=off` 临时 module 实编译/实跑退出 0（3 段编译、1 段实跑）。本轮随后经用户授权走完整发布流程：PR #8 与合并提交 `ffad979d` 的 `main` CI（run `51543423638` 与 `51543987967`）`go`/`docs` 双绿后创建 annotated tag `v0.7.0` 并发布公开源码 GitHub Release（不含预编译二进制）。
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check`（v0.6.0 收口快照）— 结果：`通过`（退出码 0）：门禁自测 9 pass / 0 fail；`check-docs.mjs` 40 个内容页、39 个侧边栏项、26 个组件页（新增 Icon 与 ImageView 页，sidebar 新增「绘制与图像」分组），核对 460 条函数签名、20 个结构体字段、34 个 GitHub 源码链接、158 个本地链接；`astro check` 0 errors；构建 41 页，Pagefind 索引 41 个 HTML 文件；链接与锚点扫描 3356 个 `href`/`src` 0 缺失、0 无效锚点。唯一非阻断警告仍为未配置 `site` 时 sitemap 跳过。同日根目录 Go CI 等价门禁（gofmt、零 `import "C"`、`CGO_ENABLED=0` build/vet/test、darwin/arm64 与 linux/windows amd64 交叉构建、`go test -race ./ui`、`internal/macos` 原生像素与主线程冒烟 `-race` 专项）均退出码 0；`icon.md`、`image-view.md` 与 `custom-components.md` 新增自定义绘制代码块已在临时 module 编译并实跑退出 0。gallery 实机窗口短暂运行 4s 无异常退出、stderr 为 0 字节。（该快照生成时本地代码尚未提交；后续已按用户选 3 完整流程发布 v0.6.0，远端合并提交 `f9ceaec8` 的 `main` CI run `51533315044` 双绿。）
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check`（v0.5.0 收口快照）— 结果：`通过`（退出码 0）：门禁自测 9 pass / 0 fail；`check-docs.mjs` 38 个内容页、37 个侧边栏项、24 个组件页（新增 List 页）、9 篇指南，核对 393 条函数签名、13 个结构体字段、31 个 GitHub 源码链接、149 个本地链接；`astro check` 0 errors；构建 39 页，Pagefind 索引 39 个 HTML 文件；链接与锚点扫描 3111 个 `href`/`src` 0 缺失。唯一非阻断警告仍为未配置 `site` 时 sitemap 跳过。同日根目录 Go CI 等价门禁（gofmt、零 `import "C"`、`CGO_ENABLED=0` build/vet/test、darwin/arm64 与 linux/windows amd64 交叉构建、`go test -race ./ui` 与原生 smoke race）均退出码 0；`components/list.md` 与 `components/textarea.md` 示例代码块已在临时 module 编译并实跑通过。（该快照生成时本地代码尚未提交；后续已提交发布 v0.5.0，远端发布提交 `main` CI run `51524536121` 双绿。）
- 2026-12-24 · macOS 27.2.1 arm64（Apple M1 Pro）· Go 1.25.12 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun run doc:check` — 结果：`通过`（退出码 0）：门禁自测 9 pass / 0 fail；`check-docs.mjs` 37 个内容页、36 个侧边栏项、23 个组件页、9 篇指南，核对 354 条函数签名、13 个结构体字段、28 个 GitHub 源码链接、135 个本地链接；`astro check` 0 errors；构建 38 页，Pagefind 索引 38 个 HTML 文件；链接与锚点扫描 2966 个 `href`/`src` 0 缺失。唯一非阻断警告仍为未配置 `site` 时 sitemap 跳过。同日根目录 Go CI 等价门禁（gofmt、零 `import "C"`、`CGO_ENABLED=0` build/vet/test、darwin/arm64 与 linux/windows amd64 交叉构建、`go test -race ./ui` 与原生 smoke race）均退出码 0；`programming-model.md` 新增 5 段示例代码已在临时 module 编译并实跑通过。（该快照生成时本地代码尚未提交；后续已提交发布 v0.4.0，远端发布提交 `main` CI run `51516977956` 双绿。）
- 2026-12-23 · macOS 27.2.1 arm64 · Node 22.22.2 · Bun 1.4.2 · 工作目录 `website/` · `bun install --frozen-lockfile && bun run doc:check` — 结果：`通过`（退出码 0）：Bun 冻结安装检查 429 installs 无变更；门禁自测 9 pass / 0 fail；`check-docs.mjs` 35 个内容页、34 个侧边栏项、22 个组件页、8 篇指南，核对 225 条函数签名、11 个结构体字段、27 个 GitHub 源码链接、109 个本地链接；`astro check` 0 errors / 0 warnings / 0 hints；构建 36 页、Pagefind 索引 36 个 HTML 文件；链接与锚点扫描 2651 个 `href`/`src` 0 缺失。唯一非阻断警告仍为未配置 `site` 时 sitemap 跳过。CI `docs` job 对应在 `ubuntu-latest` 运行，远端结果待 PR CI 实测。
- 2026-12-23 · macOS 27.2.1 arm64 · Go 1.25.12 · 工作目录仓库根目录 · `CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test ./... -count=1`、`CGO_ENABLED=0 go test -race ./ui -count=1`、`GOOS=linux/GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` — 结果：全部 `通过`（退出码均 0，无 race 报告；含隐藏主线程原生窗口/AX 缓存失效冒烟、伪 `go`/`codesign`/`lipo` 失败注入旧 bundle 保全测试；真实 `go run ./cmd/kite build ... -sign -` 产出 ad-hoc 签名 `.app` 通过 `codesign --verify --strict` 与 `plutil -lint`，二进制 `CGO_ENABLED=0`）。可见窗口人工视觉冒烟本轮 `未执行`（避免打扰当前桌面会话，已有隐藏窗口与像素测试）；第三方 IME 与完整 VoiceOver 实机 `不可验证`（需人工交互及辅助功能权限）。
- 2026-12-23 · macOS 27.2 arm64 · Node 22.22.2 · 工作目录 `website/` · `npm run doc:check` — 结果：`通过`：门禁自测 9 项通过（0 失败）；`check-docs.mjs` 输出 35 个内容页、34 个侧边栏项、22 个组件页、8 篇指南，核对 219 条函数签名、11 个结构体字段、27 个 GitHub 源码链接、106 个本地链接；`astro check` 0 errors / 0 warnings；构建 36 个页面，Pagefind 索引 36 个 HTML 文件；链接与锚点扫描 2646 个 `href`/`src` 0 缺失。唯一非阻断构建警告为未配置 `site` 时 sitemap 跳过。
- 2026-12-23 · macOS 27.2 arm64 · Go 1.25+ · 工作目录仓库根目录 · `CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` — 结果：`通过`（全部测试包 `ok` 或无测试文件，退出码 0；其中单独确认 `CGO_ENABLED=0 go test ./cmd/kite ./internal/bundle` 退出码 0）。
- 2026-12-23 · Chromium（无头）· 工作目录 `website/`（`npm run preview`，`http://localhost:4321`）· 浏览器自动化冒烟 — 结果：`通过`：文档总览含「打包与代码签名」卡片且点击跳转 `/docs/packaging/`（H1 正确）；ColorPicker 页含源码链接、`示例`/`API`/`相关组件` 小节；`api.mdx` 新增符号（`URLLinkSpan`、`CanPerformMenuAction`、`SetURLOpener`、`AccessibilitySnapshot`、`FocusedIMERanges`）可见且页面仅 1 个 H1；24 个页内 `#` 链接目标全部存在且跳转锚点可滚动定位；暗色配色正常；390×844 视口无横向溢出、组件目录展示 22 个组件入口；0 页面 JS 错误。
- 2026-12-22 · macOS arm64 · Node 22.22.2 · `cd website && npm run doc:check` — 通过（历史记录）：`astro check` 0 errors / 0 warnings / 0 hints；24 个页面构建成功，Pagefind 索引 24 个 HTML 文件；907 个站内 `href`/`src`、0 缺失；链接扫描门禁自测 2 项通过。构建唯一非阻断警告为未配置 `site` 时 sitemap 跳过。
- 2026-12-22 · macOS arm64 · Docker 29.8.2 / Compose 5.3.0 · `cd website && docker compose build && docker compose up -d --wait` — 通过：镜像 `kite-website:local` 构建成功；容器 healthy；`/`、`/docs/getting-started/`、`/components/text-input/`、`/api/` 返回 200；缺失路径返回 404 并渲染站点内置 `404 | Kite` 页面；`/_astro/` 下资源返回 `Cache-Control: public, max-age=31536000, immutable`。
- 既有 Chromium 实机检查记录（执行日期未记录，本次未重跑）：Starlight 默认亮/暗主题与 1280px/390px 布局、组件目录卡片、Button/Show 等组件页（代码高亮、TOC、API 表格、相关组件、上一页/下一页）、指南图片与代码块、API 表格、Showcase 截图、Pagefind 搜索（“Button” 17 条结果）、默认主题选择器与移动端菜单。
