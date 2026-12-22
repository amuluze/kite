# Kite 文档站

Kite 的中文文档与组件目录，使用 **Astro 6 + Starlight 0.40 默认预设**构建。站点保留 Starlight 默认样式、颜色与布局，不添加 `customCss`、自定义主题或布局覆盖；组件目录与详情页参考 [Viva 组件文档](https://vivaui.dev/zh/components/) 的组织方式：按用途分组的侧边栏、组件目录卡片、示例代码、行为说明与 API 表格。

## 环境要求

- Node.js >= 22.12（Astro 6 要求；当前在 22.22.2 验证）。
- TypeScript 6：`astro check` 依赖的编译器 API 在 TypeScript 7 中尚未提供，`package.json` 固定 `typescript@^6`。
- Starlight 固定 `0.40.0`（与 Astro `^6.4.8` 兼容；Starlight 0.43 要求 Astro 7 / 更新 Node）。MDX 由 Starlight 内部集成提供，无需单独配置。

## 命令

```sh
# 安装依赖（仓库含 bun.lock；npm install 同样可用）
bun install

# 本地开发（默认 http://localhost:4321）
bun run dev

# 类型检查与构建
bun run check
bun run build

# 文档门禁：类型检查、构建、门禁自测与站内链接扫描
bun run doc:check

# 预览构建产物
bun run preview
```

`npm run check`、`npm run build`、`npm run doc:check` 与对应的 `bun run ...` 调用相同的 npm 脚本。

## 容器镜像与部署

`Dockerfile` 是多阶段构建：`oven/bun:1` 按 `bun.lock` 安装依赖，`node:22-bookworm-slim` 执行 `npm run build`，运行时只保留 `nginx:1.27-alpine` 与 `dist/` 静态文件。`nginx.conf` 提供目录路由、404 回退与 `/_astro/` 长缓存；`compose.yml` 默认将容器 80 端口映射到宿主机 4321，可用 `KITE_WEBSITE_PORT` 覆盖，并内置对首页的 `wget` 健康检查。

```sh
# 构建并在后台运行：http://localhost:4321
docker compose up --build -d
docker compose down

# 自定义宿主机端口
KITE_WEBSITE_PORT=8080 docker compose up --build -d

# 不使用 Compose 时单独构建/运行镜像
docker build -t kite-website .
docker run --rm -p 4321:80 kite-website
```

## 目录

```text
website/
├── astro.config.mjs           Starlight 集成配置：标题、logo、favicon、locale、GitHub、侧边栏
├── Dockerfile               多阶段镜像：Bun 安装依赖、Node 构建、Nginx 托管
├── compose.yml              容器编排，默认映射 4321:80
├── nginx.conf               静态路由、404 回退与 /_astro/ 缓存
├── .dockerignore             构建上下文排除项
├── package.json
├── scripts/
│   ├── check-links.mjs       构建产物站内 href/src 链接扫描
│   └── check-links.test.mjs  链接扫描门禁自测（临时目录夹具）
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
        ├── docs/              7 篇指南 Markdown
        ├── components.mdx     组件目录（按分类的 LinkCard 网格）
        ├── components/        11 个组件页（示例、行为/键盘、API 表格）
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

页面标题由 Starlight 渲染，不要重复写一级标题（`#`）。右侧目录、代码高亮和上一页/下一页自动生成；顺序由 `astro.config.mjs` 的 `sidebar` 控制。

### 组件

组件详情页位于 `src/content/docs/components/<slug>.md`，结构参考 Viva 组件页：

- 简介段落与 `[页面 API 源码（ui/widgets.go）](...)` 链接
- `## 示例` 下的 `### 标题` + 说明 + `go` 代码块
- `## 键盘与状态`（交互组件）或 `## 布局与规则`（布局/文本组件）列表
- `## API` 下的函数与方法表格
- 可选 `## 相关组件` 链接

组件目录 `components.mdx` 使用 Starlight 默认的 `CardGrid` / `LinkCard` 组件按分类展示。新增组件时：

1. 新建 `src/content/docs/components/<slug>.md`（或 `.mdx`）。
2. 在 `astro.config.mjs` 的侧边栏“组件”分组中加入 `components/<slug>`。
3. 在 `components.mdx` 与首页 `index.mdx` 的组件卡片中补充入口。
4. 运行 `bun run doc:check`（类型检查、构建、门禁自测与站内链接扫描）。

### API 与首页

- `api.mdx` 按包与主题分组，使用 Markdown 表格；签名中的 `|` 需转义为 `\|`。
- `index.mdx` 使用 Starlight `template: splash` + `hero.actions`，正文使用内置 `Card`、`CardGrid`、`LinkCard`、`Aside`。
- `docs.mdx` 使用内置 `CardGrid` / `LinkCard` 作为文档总览。

### 默认预设约束

- **不要**在 `astro.config.mjs` 添加 `customCss`、`components` 覆盖、Expressive Code 主题定制或主题/颜色 token 修改。
- **不要**新增自定义布局、页眉页脚、侧边栏或预览样式；需要卡片/提示/按钮时使用 `@astrojs/starlight/components` 提供的默认组件（`Card`、`CardGrid`、`LinkCard`、`Aside`、`Badge`、`Tabs` 等）。
- 内容中的原生组件示例用代码块展示，不引入 Web 版组件样式模拟。
- 修改内容只改 `src/content/docs/`、`astro.config.mjs` 的导航/站点信息，以及必要的静态资产。

### 品牌资产

**Kite 指“鸢”（翱翔的猛禽），不是纸鸢。** 标记为展翅、叉尾的飞鸟：

- `src/assets/logo.svg`：Starlight 页眉 logo（配置项 `logo.src`），蓝色 `#007aff` 的鸢形——俯视展翅、细长身体、深叉尾，头部转向右侧并带猛禽钩喙。
- `public/favicon.svg`：强调色圆角方块 + 白色鸢，站点 favicon。
- `public/apple-touch-icon.png`：180×180 主屏幕图标（配置项 `head` 中链接）。
- 新增 logo/icon/og 图时沿用鸢的语义，不要使用菱形风筝图案；修改 `src/assets/logo.svg` 后重新构建即可。

## 验证记录

- 2026-12-22 · macOS arm64 · Node 22.22.2 · `cd website && npm run doc:check` — 通过：`astro check` 0 errors / 0 warnings / 0 hints；24 个页面构建成功，Pagefind 索引 24 个 HTML 文件；907 个站内 `href`/`src`、0 缺失；链接扫描门禁自测 2 项通过。构建唯一非阻断警告为未配置 `site` 时 sitemap 跳过。
- 2026-12-22 · macOS arm64 · Docker 29.8.2 / Compose 5.3.0 · `cd website && docker compose build && docker compose up -d --wait` — 通过：镜像 `kite-website:local` 构建成功；容器 healthy；`/`、`/docs/getting-started/`、`/components/text-input/`、`/api/` 返回 200；缺失路径返回 404 并渲染站点内置 `404 | Kite` 页面；`/_astro/` 下资源返回 `Cache-Control: public, max-age=31536000, immutable`。
- 既有 Chromium 实机检查记录（执行日期未记录，本次未重跑）：Starlight 默认亮/暗主题与 1280px/390px 布局、组件目录卡片、Button/Show 等组件页（代码高亮、TOC、API 表格、相关组件、上一页/下一页）、指南图片与代码块、API 表格、Showcase 截图、Pagefind 搜索（“Button” 17 条结果）、默认主题选择器与移动端菜单。
