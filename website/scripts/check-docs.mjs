#!/usr/bin/env node
// Source-level documentation gates for Kite:
//  - sidebar <-> content file bidirectional coverage (no missing or orphan pages)
//  - overview/catalog coverage (docs.mdx guides, components.mdx component pages)
//  - page contracts (frontmatter title/description, single H1, component 示例/API/相关组件 + source link)
//  - GitHub blob/tree links and local Markdown links resolving to real repo files
//  - Go API fact reconciliation: inline `func ...` and `type X struct {...}` spans match `go doc`
//  - G8 public API freeze baseline: non-Experimental exported symbols/signatures must match website/scripts/api-freeze.json
//
// Pure helpers take fixture text/dirs so self-tests never mutate the real repository.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
export const DEFAULT_WEBSITE_DIR = path.resolve(SCRIPT_DIR, '..');
export const DEFAULT_REPO_ROOT = path.resolve(DEFAULT_WEBSITE_DIR, '..');
export const GO_PACKAGES = [
  'github.com/amuluze/kite/app',
  'github.com/amuluze/kite/ui',
  'github.com/amuluze/kite/ui/display',
  'github.com/amuluze/kite/ui/feedback',
  'github.com/amuluze/kite/ui/overlay',
  'github.com/amuluze/kite/ui/inputs',
  'github.com/amuluze/kite/ui/navigation',
  'github.com/amuluze/kite/ui/media',
  'github.com/amuluze/kite/ui/data',
  'github.com/amuluze/kite/ui/calendar',
  'github.com/amuluze/kite/ui/chart',
  'github.com/amuluze/kite/ui/command',
  'github.com/amuluze/kite/ui/markdown',
  'github.com/amuluze/kite/ui/code',
  'github.com/amuluze/kite/ui/terminal',
  'github.com/amuluze/kite/update',
];
export const REVERSE_COVERAGE_ALLOWLIST = {};
export const API_FREEZE_SCHEMA = 1;
export const API_FREEZE_BASELINE_REL = path.join('scripts', 'api-freeze.json');

const SLUG_RE = /^[a-z0-9][a-z0-9/_-]*$/;

function walkFiles(dir) {
  if (!fs.existsSync(dir)) return [];
  const out = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walkFiles(p));
    else out.push(p);
  }
  return out.sort();
}

export function extractSidebarSlugs(configText) {
  const match = /\bsidebar\s*:\s*\[/.exec(configText);
  if (!match) throw new Error('astro.config.mjs 中未找到 sidebar 数组');
  const start = match.index + match[0].length - 1;
  let depth = 0;
  let end = -1;
  for (let i = start; i < configText.length; i++) {
    const ch = configText[i];
    if (ch === "'" || ch === '"' || ch === '`') {
      i++;
      while (i < configText.length && configText[i] !== ch) {
        if (configText[i] === '\\') i++;
        i++;
      }
      continue;
    }
    if (ch === '[') depth++;
    else if (ch === ']') {
      depth--;
      if (depth === 0) {
        end = i;
        break;
      }
    }
  }
  if (end < 0) throw new Error('sidebar 数组括号未闭合');
  const block = configText
    .slice(start, end + 1)
    .replace(/\blabel\s*:\s*('(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*")/g, '')
    .replace(/'https?:\/\/[^']*'|"https?:\/\/[^"]*"/g, '');
  const slugs = [];
  for (const item of block.matchAll(/'([^'\\]+)'|"([^"\\]+)"/g)) {
    const value = item[1] ?? item[2];
    if (SLUG_RE.test(value)) slugs.push(value);
  }
  return slugs;
}

export function parseFrontmatter(text) {
  if (!text.startsWith('---\n') && !text.startsWith('---\r\n')) return { data: {}, body: text };
  const lines = text.split(/\r?\n/);
  let close = -1;
  for (let i = 1; i < lines.length; i++) {
    if (lines[i].trim() === '---') {
      close = i;
      break;
    }
  }
  if (close < 0) return { data: {}, body: text };
  const data = {};
  for (const line of lines.slice(1, close)) {
    const m = line.match(/^([A-Za-z_][A-Za-z0-9_]*)\s*:\s*(.*)$/);
    if (!m) continue;
    let value = m[2].trim();
    if (
      (value.startsWith('"') && value.endsWith('"')) ||
      (value.startsWith("'") && value.endsWith("'"))
    ) {
      value = value.slice(1, -1);
    }
    data[m[1]] = value;
  }
  return { data, body: lines.slice(close + 1).join('\n') };
}

function stripFencedCode(body) {
  const out = [];
  let fence = null;
  for (const line of body.split(/\r?\n/)) {
    const marker = line.match(/^\s*(`{3,}|~{3,})/)?.[1];
    if (marker) {
      if (!fence) fence = marker[0] === '`' ? 'backtick' : 'tilde';
      else if ((fence === 'backtick' && marker[0] === '`') || (fence === 'tilde' && marker[0] === '~')) fence = null;
      continue;
    }
    if (!fence) out.push(line);
  }
  return out.join('\n');
}

function slugForRelativeFile(relFile) {
  const noExt = relFile.replace(/\.mdx?$/, '');
  if (noExt === 'index') return 'index';
  if (noExt.endsWith('/index')) return noExt.slice(0, -'/index'.length);
  return noExt;
}

function contentFileExists(contentDir, slug) {
  return ['.md', '.mdx', '/index.md', '/index.mdx'].some((suffix) =>
    fs.existsSync(path.join(contentDir, slug + suffix)),
  );
}

function extractMarkdownLinks(text) {
  const links = [];
  for (const match of text.matchAll(/\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g)) {
    links.push(match[1]);
  }
  return links;
}

function checkLocalMarkdownLinks(filePath, text, repoRoot, errors, stats) {
  const withoutInlineCode = text.replace(/`[^`\n]*`/g, '');
  for (const rawTarget of extractMarkdownLinks(withoutInlineCode)) {
    if (/^(?:[a-z][a-z0-9+.-]*:|\/\/|#)/i.test(rawTarget)) continue;
    const clean = decodeURIComponent(rawTarget.replace(/[?#].*$/, ''));
    if (!clean) continue;
    stats.localLinks++;
    // Site-root routes (/docs/...) are validated against built HTML by check-links.mjs.
    if (clean.startsWith('/')) continue;
    const base = filePath.endsWith('.md') || filePath.endsWith('.mdx')
      ? path.dirname(filePath)
      : repoRoot;
    const resolved = path.resolve(base, clean);
    if (!fs.existsSync(resolved)) {
      errors.push(`${path.relative(repoRoot, filePath)}: 本地链接目标不存在：${rawTarget}`);
    }
  }
}

// optionalCatalogSummary is the single source for the generated catalog intro so
// stable/experimental wording cannot drift from optional-components.json.
export function optionalCatalogSummary(packages) {
  const fmt = (list) => list.map((p) => `\`ui/${p.name}\``).join('、');
  const stable = packages.filter((p) => p.stable);
  const unstable = packages.filter((p) => !p.stable);
  let statusText = '';
  if (stable.length > 0 && unstable.length === 0) {
    statusText = `本清单全部可选组件包（${fmt(stable)}）均已纳入 G8 稳定面，无 \`Experimental:\` 导出符号`;
  } else if (stable.length === 0 && unstable.length > 0) {
    statusText = `本清单可选组件包（${fmt(unstable)}）的导出符号在稳定化前均标 \`Experimental:\``;
  } else if (stable.length > 0 && unstable.length > 0) {
    statusText = `${fmt(stable)} 已纳入 G8 稳定面，${fmt(unstable)} 的导出符号在稳定化前标 \`Experimental:\``;
  } else {
    statusText = '当前可选组件包清单为空';
  }
  return `以下组件位于按需引入的 \`ui/<domain>\` 子包，只 import 核心 \`ui\` 的应用不会链接它们；${statusText}。每个组件有独立页面，包概览页汇总该域的组件入口、主题语义 token 约定与可编译示例。`;
}

export function checkOptionalComponentManifest({ repoRoot, websiteDir }) {
  const errors = [];
  const stats = { optionalPackages: 0, optionalComponents: 0 };
  const manifestPath = path.join(websiteDir, 'scripts', 'optional-components.json');
  if (!fs.existsSync(manifestPath)) return { errors, stats };
  let manifest;
  try {
    manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  } catch (err) {
    errors.push(`website/scripts/optional-components.json 无法解析：${err.message}`);
    return { errors, stats };
  }
  if (!manifest || !Array.isArray(manifest.packages) || manifest.packages.length === 0) {
    errors.push('website/scripts/optional-components.json 缺少非空 packages 数组');
    return { errors, stats };
  }

  const contentDir = path.join(websiteDir, 'src', 'content', 'docs');
  const componentsDir = path.join(contentDir, 'components');
  const configPath = path.join(websiteDir, 'astro.config.mjs');
  let sidebarSet = null;
  if (fs.existsSync(configPath)) {
    try {
      sidebarSet = new Set(extractSidebarSlugs(fs.readFileSync(configPath, 'utf8')));
    } catch (err) {
      errors.push(`${configPath}: ${err.message}`);
    }
  }
  const catalogPath = path.join(contentDir, 'components.mdx');
  const cardSlugs = new Set();
  let catalogText = '';
  if (fs.existsSync(catalogPath)) {
    catalogText = fs.readFileSync(catalogPath, 'utf8');
    for (const m of catalogText.matchAll(/href="\/components\/([^/"]+)\/"/g)) {
      cardSlugs.add(`components/${m[1]}`);
    }
  }

  const seenPackages = new Set();
  const seenSlugs = new Set();
  for (const pkg of manifest.packages) {
    if (!pkg || typeof pkg.name !== 'string' || !pkg.name) {
      errors.push('optional-components.json: 包条目缺少 name');
      continue;
    }
    if (seenPackages.has(pkg.name)) {
      errors.push(`optional-components.json: 重复包 ${pkg.name}`);
      continue;
    }
    seenPackages.add(pkg.name);
    stats.optionalPackages++;
    if (typeof pkg.overview !== 'string' || !pkg.overview || typeof pkg.title !== 'string' || !pkg.title || typeof pkg.description !== 'string' || !pkg.description) {
      errors.push(`optional-components.json: 包 ${pkg.name} 缺少 overview/title/description`);
      continue;
    }
    if (!Array.isArray(pkg.components) || pkg.components.length === 0) {
      errors.push(`optional-components.json: 包 ${pkg.name} 缺少 components`);
      continue;
    }
    const overviewSlug = `components/${pkg.overview}`;
    if (!fs.existsSync(path.join(componentsDir, `${pkg.overview}.md`))) {
      errors.push(`optional-components.json: 包概览页缺少 ${overviewSlug}.md`);
    }
    if (sidebarSet && !sidebarSet.has(overviewSlug)) {
      errors.push(`optional-components.json: 包概览页 ${overviewSlug} 未登记到 sidebar`);
    }
    if (!cardSlugs.has(overviewSlug)) {
      errors.push(`optional-components.json: 包概览页 ${overviewSlug} 缺少 components.mdx 卡片`);
    }
    for (const comp of pkg.components) {
      if (!comp || typeof comp.slug !== 'string' || !comp.slug || typeof comp.zh !== 'string' || !comp.zh.trim() || !Array.isArray(comp.constructors) || comp.constructors.length === 0 || typeof comp.source !== 'string' || !comp.source) {
        errors.push(`optional-components.json: 包 ${pkg.name} 存在缺少 slug/zh/constructors/source 的组件`);
        continue;
      }
      if (comp.example !== undefined && (typeof comp.example !== 'string' || !comp.example.trim())) {
        errors.push(`optional-components.json: 组件 ${comp.slug} 的 example 必须为非空 Go 代码字符串`);
        continue;
      }
      stats.optionalComponents++;
      if (seenSlugs.has(comp.slug)) {
        errors.push(`optional-components.json: 重复组件 slug ${comp.slug}`);
        continue;
      }
      seenSlugs.add(comp.slug);
      const slug = `components/${comp.slug}`;
      const pagePath = path.join(componentsDir, `${comp.slug}.md`);
      if (!fs.existsSync(pagePath)) {
        errors.push(`optional-components.json: 组件页缺失 ${slug}.md`);
        continue;
      }
      if (sidebarSet && !sidebarSet.has(slug)) {
        errors.push(`optional-components.json: 组件页 ${slug} 未登记到 sidebar`);
      }
      if (!cardSlugs.has(slug)) {
        errors.push(`optional-components.json: 组件页 ${slug} 缺少 components.mdx 卡片`);
      }
      const sourcePath = path.join(repoRoot, comp.source);
      if (!fs.existsSync(sourcePath)) {
        errors.push(`optional-components.json: 组件 ${comp.slug} 源码不存在 ${comp.source}`);
      } else {
        const sourceText = fs.readFileSync(sourcePath, 'utf8');
        for (const name of comp.constructors) {
          if (typeof name !== 'string' || !/^[A-Z][A-Za-z0-9_]*$/.test(name)) {
            errors.push(`optional-components.json: ${comp.slug} 构造器名无效 ${name}`);
            continue;
          }
          if (!new RegExp(`^func\\s+${name}\\s*(?:\\[|\\()`, 'm').test(sourceText)) {
            errors.push(`optional-components.json: 组件 ${comp.slug} 的构造器 ${name} 未在 ${comp.source} 中导出`);
          }
        }
      }
      const pageText = fs.readFileSync(pagePath, 'utf8');
      if (!/^##\s+API\s*$/m.test(pageText)) {
        errors.push(`optional-components.json: 组件页 ${slug} 缺少 "## API"`);
      }
      const sourceLink = `https://github.com/amuluze/kite/blob/main/${comp.source}`;
      if (!pageText.includes(sourceLink)) {
        errors.push(`optional-components.json: 组件页 ${slug} 缺少源码链接 ${sourceLink}`);
      }
      for (const name of comp.constructors) {
        if (!pageText.includes(`\`${name}\``)) {
          errors.push(`optional-components.json: 组件页 ${slug} API 未覆盖构造器 ${name}`);
        }
      }
    }
  }
  const catalogHeading = '## 可选组件包 · Optional Packages';
  const catalogStart = catalogText.indexOf(catalogHeading);
  if (catalogStart < 0) {
    errors.push(`components.mdx 缺少 "${catalogHeading}" 分组标题`);
  } else {
    const endIdx = catalogText.indexOf('查看跨组件的节点方法', catalogStart);
    const sectionText = catalogText.slice(catalogStart, endIdx > catalogStart ? endIdx : undefined);
    if (!sectionText.includes(optionalCatalogSummary(manifest.packages))) {
      errors.push('components.mdx 可选组件包汇总说明与 optional-components.json 的 stable 状态不一致（请运行 node scripts/generate-optional-component-pages.mjs）');
    }
  }
  return { errors, stats };
}

export function checkStructure({ repoRoot, websiteDir }) {
  const errors = [];
  const stats = {
    pages: 0,
    sidebarSlugs: 0,
    components: 0,
    guides: 0,
    githubLinks: 0,
    localLinks: 0,
  };
  const configPath = path.join(websiteDir, 'astro.config.mjs');
  const contentDir = path.join(websiteDir, 'src', 'content', 'docs');
  const configText = fs.readFileSync(configPath, 'utf8');

  let sidebarSlugs;
  try {
    sidebarSlugs = extractSidebarSlugs(configText);
  } catch (err) {
    errors.push(`${configPath}: ${err.message}`);
    sidebarSlugs = [];
  }
  const sidebarSet = new Set(sidebarSlugs);
  stats.sidebarSlugs = sidebarSet.size;
  for (const slug of sidebarSet) {
    if (!contentFileExists(contentDir, slug)) {
      errors.push(`astro.config.mjs: 侧边栏 slug "${slug}" 没有对应的 src/content/docs/${slug}.md(x)`);
    }
  }

  const files = walkFiles(contentDir).filter((f) => /\.mdx?$/.test(f));
  const slugToFile = new Map();
  for (const file of files) {
    const rel = path.relative(contentDir, file).split(path.sep).join('/');
    const slug = slugForRelativeFile(rel);
    slugToFile.set(slug, file);
    const { data, body } = parseFrontmatter(fs.readFileSync(file, 'utf8'));
    if (slug !== 'index' && slug !== '404' && data.draft !== 'true' && !sidebarSet.has(slug)) {
      errors.push(`src/content/docs/${rel}: 页面未登记到 astro.config.mjs 的 sidebar（孤立页面）`);
    }
    if (!data.title) errors.push(`src/content/docs/${rel}: frontmatter 缺少非空 title`);
    if (!data.description) errors.push(`src/content/docs/${rel}: frontmatter 缺少非空 description`);
    if (/^#\s+\S/m.test(stripFencedCode(body))) {
      errors.push(`src/content/docs/${rel}: 正文包含一级标题 #，页面标题应由 Starlight frontmatter 渲染`);
    }

    const fullText = fs.readFileSync(file, 'utf8');
    for (const m of fullText.matchAll(/https:\/\/github\.com\/amuluze\/kite\/(?:blob|tree)\/[^/\s)]+\/([^)\s#]+)/g)) {
      stats.githubLinks++;
      if (!fs.existsSync(path.join(repoRoot, m[1]))) {
        errors.push(`src/content/docs/${rel}: GitHub 源码链接指向不存在的仓库路径：${m[1]}`);
      }
    }
    checkLocalMarkdownLinks(file, fullText, repoRoot, errors, stats);
  }
  stats.pages = files.length;

  const overviewFile = slugToFile.get('docs');
  if (!overviewFile) {
    errors.push('缺少文档总览页 src/content/docs/docs.mdx');
  } else {
    const text = fs.readFileSync(overviewFile, 'utf8');
    for (const slug of slugToFile.keys()) {
      const m = slug.match(/^docs\/([^/]+)$/);
      if (!m) continue;
      stats.guides++;
      if (!text.includes(`href="/docs/${m[1]}/"`) && !text.includes(`](/docs/${m[1]}/)`)) {
        errors.push(`src/content/docs/docs.mdx: 文档总览缺少指南入口 /docs/${m[1]}/`);
      }
    }
  }

  const catalogFile = slugToFile.get('components');
  const catalogText = catalogFile ? fs.readFileSync(catalogFile, 'utf8') : '';
  if (!catalogFile) errors.push('缺少组件目录页 src/content/docs/components.mdx');
  const cardSlugs = new Set();
  for (const m of catalogText.matchAll(/href="\/components\/([^/"]+)\/"/g)) {
    cardSlugs.add(`components/${m[1]}`);
  }
  for (const slug of slugToFile.keys()) {
    if (!slug.startsWith('components/')) continue;
    stats.components++;
    if (!cardSlugs.has(slug)) {
      errors.push(`src/content/docs/components.mdx: 组件目录缺少卡片入口 /${slug}/`);
    }
  }
  for (const slug of cardSlugs) {
    if (!slugToFile.has(slug)) {
      errors.push(`src/content/docs/components.mdx: 目录卡片指向不存在的组件页 /${slug}/`);
    }
  }

  for (const slug of slugToFile.keys()) {
    if (!slug.startsWith('components/')) continue;
    const file = slugToFile.get(slug);
    const text = fs.readFileSync(file, 'utf8');
    const { body } = parseFrontmatter(text);
    if (!/^##\s+API\s*$/m.test(body)) {
      errors.push(`src/content/docs/${path.relative(contentDir, file)}: 组件页缺少 "## API" 小节`);
    }
    if (!/^##\s+示例\s*$/m.test(body)) {
      errors.push(`src/content/docs/${path.relative(contentDir, file)}: 组件页缺少 "## 示例" 小节`);
    }
    if (!/^##\s+相关组件\s*$/m.test(body)) {
      errors.push(`src/content/docs/${path.relative(contentDir, file)}: 组件页缺少 "## 相关组件" 小节`);
    }
    if (!/https:\/\/github\.com\/amuluze\/kite\/blob\/[^/]+\//.test(text)) {
      errors.push(`src/content/docs/${path.relative(contentDir, file)}: 组件页缺少页面 API 源码 GitHub 链接`);
    }
  }

  for (const rel of ['README.md', 'AGENTS.md', 'DESIGN.md', 'DOCUMENT.md', 'TEST.md', 'website/README.md']) {
    const file = path.join(repoRoot, rel);
    if (fs.existsSync(file)) {
      checkLocalMarkdownLinks(file, fs.readFileSync(file, 'utf8'), repoRoot, errors, stats);
    }
  }

  return { errors, stats };
}

// checkRepoLayout reconciles repository directory structure and plan lifecycle
// layout with the documented maps in AGENTS.md and README.md. Optional sections
// absent from minimal synthetic fixtures are skipped cleanly.
function sectionBody(text, title) {
  const lines = text.split('\n');
  const start = lines.findIndex((l) => new RegExp(`^##\\s+${title}\\s*$`).test(l));
  if (start < 0) return null;
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i++) {
    if (/^##\s+/.test(lines[i])) {
      end = i;
      break;
    }
  }
  return lines.slice(start + 1, end).join('\n');
}

// loadCandidatePaths returns git's candidate tracked tree (index entries plus
// untracked non-ignored files) so layout checks behave identically on developer
// machines with git-ignored local dirs (e.g. .omp/) and on clean CI checkouts.
// Returns null when repoRoot is not a git repository (synthetic test fixtures).
function loadCandidatePaths(repoRoot) {
  try {
    const raw = execFileSync('git', ['ls-files', '-z', '--cached', '--others', '--exclude-standard'], {
      cwd: repoRoot,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    });
    const files = new Set();
    const dirs = new Set();
    for (const rel of raw.split('\0')) {
      if (!rel) continue;
      const norm = rel.split(path.sep).join('/');
      files.add(norm);
      const parts = norm.split('/');
      for (let i = 1; i < parts.length; i++) {
        dirs.add(parts.slice(0, i).join('/') + '/');
      }
    }
    return { files, dirs };
  } catch {
    return null;
  }
}

export function checkRepoLayout({ repoRoot }) {
  const errors = [];
  const stats = { layoutDirs: 0, readmeTreePaths: 0, activePlans: 0, archivedPlans: 0, activeTaskSpecs: 0, archivedTaskSpecs: 0 };
  const cand = loadCandidatePaths(repoRoot);
  const isTrackedDir = (cleanWithSlash) => {
    if (cand) return cand.dirs.has(cleanWithSlash);
    const abs = path.join(repoRoot, cleanWithSlash);
    return fs.existsSync(abs) && fs.statSync(abs).isDirectory();
  };

  const agentsPath = path.join(repoRoot, 'AGENTS.md');
  if (fs.existsSync(agentsPath)) {
    const body = sectionBody(fs.readFileSync(agentsPath, 'utf8'), '关键目录');
    if (body !== null) {
      const listedPaths = [];
      const coveredTopDirs = new Set();
      for (const line of body.split('\n')) {
        if (!line.startsWith('|')) continue;
        const cells = line.split('|');
        const firstCell = cells[1] || '';
        if (/^\s*:?-{2,}/.test(firstCell)) continue;
        const tokens = [...firstCell.matchAll(/`([^`]+)`/g)].map((x) => x[1]);
        for (const raw of tokens) {
          if (!raw.endsWith('/')) {
            errors.push(`AGENTS.md 关键目录表第一列须使用以 / 结尾的仓库相对目录路径：${raw}`);
            continue;
          }
          const clean = raw.replace(/\\/g, '/');
          listedPaths.push(clean);
          if (clean.startsWith('/') || clean.split('/').includes('..')) {
            errors.push(`AGENTS.md 关键目录表包含非法相对路径：${raw}`);
            continue;
          }
          if (!isTrackedDir(clean)) {
            errors.push(`AGENTS.md 关键目录表登记的目录不存在或不在 git 跟踪集内（被 .gitignore 忽略的本地目录不应写入）：${clean}`);
          } else {
            coveredTopDirs.add(clean.split('/')[0]);
          }
        }
      }
      if (listedPaths.length > 0) {
        stats.layoutDirs = listedPaths.length;
        const topNames = new Set();
        if (cand) {
          for (const d of cand.dirs) topNames.add(d.split('/')[0]);
          for (const top of topNames) {
            // cand only contains git-tracked/non-ignored dirs, so hidden tracked
            // roots such as .specs/ and .github/ must also be documented.
            if (top === 'node_modules') continue;
            if (!coveredTopDirs.has(top)) {
              errors.push(`AGENTS.md 关键目录表未覆盖顶层目录 ${top}/（新增或移动目录必须同步目录地图）`);
            }
          }
        } else {
          for (const entry of fs.readdirSync(repoRoot, { withFileTypes: true })) {
            if (!entry.isDirectory() || entry.name.startsWith('.') || entry.name === 'node_modules') continue;
            if (!coveredTopDirs.has(entry.name)) {
              errors.push(`AGENTS.md 关键目录表未覆盖顶层目录 ${entry.name}/（新增或移动目录必须同步目录地图）`);
            }
          }
        }
      }
    }
  }

  const readmePath = path.join(repoRoot, 'README.md');
  if (fs.existsSync(readmePath)) {
    const sec = sectionBody(fs.readFileSync(readmePath, 'utf8'), '目录');
    if (sec !== null) {
      const fence = sec.match(/```[^\n]*\n([\s\S]*?)```/);
      if (fence) {
        const dirStack = [repoRoot];
        const coveredTopDirs = new Set();
        for (const line of fence[1].split('\n')) {
          const branch = line.match(/^(?:[\s│]*)(├──|└──)\s+(.*)$/);
          if (!branch) continue;
          const prefixLen = line.indexOf(branch[1]);
          const depth = Math.floor(prefixLen / 4);
          const entry = branch[2].trimEnd().split(/\s{2,}/)[0];
          const parentDir = depth > 0 ? dirStack[depth - 1] || repoRoot : repoRoot;
          const tokens = entry.split(/\s+\/\s+/).map((t) => t.trim()).filter(Boolean);
          for (const t of tokens) {
            if (t.includes('<') || t.includes('*')) continue;
            if (depth === 0 && t.endsWith('/')) coveredTopDirs.add(t.split('/')[0]);
            stats.readmeTreePaths++;
            const parentRel = path.relative(repoRoot, parentDir).split(path.sep).join('/');
            const relPosix = (parentRel ? parentRel + '/' : '') + t;
            const exists = cand
              ? cand.files.has(relPosix.replace(/\/$/, '')) || cand.dirs.has(relPosix.replace(/\/?$/, '/'))
              : fs.existsSync(path.join(repoRoot, relPosix));
            if (!exists) {
              errors.push(`README.md 目录树包含不存在或不在 git 跟踪集内的路径：${t}`);
            }
          }
          if (tokens.length === 1 && tokens[0].endsWith('/')) {
            dirStack[depth] = path.join(parentDir, tokens[0]);
            dirStack.length = depth + 1;
          }
        }
        const topNames = new Set();
        if (cand) {
          for (const d of cand.dirs) topNames.add(d.split('/')[0]);
        } else {
          for (const entry of fs.readdirSync(repoRoot, { withFileTypes: true })) {
            if (entry.isDirectory() && !entry.name.startsWith('.') && entry.name !== 'node_modules') topNames.add(entry.name);
          }
        }
        for (const top of topNames) {
          if (top === 'node_modules') continue;
          if (!coveredTopDirs.has(top)) {
            errors.push(`README.md 目录树未覆盖顶层目录 ${top}/（目录地图须与 git 候选跟踪集同步）`);
          }
        }
      }
    }
  }

  const statusOf = (text) => {
    const m = text.match(/^>\s*状态:\s*(planned|in_progress|done|dropped)(?![a-z_])/m);
    return m ? m[1] : null;
  };
  const plansDir = path.join(repoRoot, '.plans');
  if (fs.existsSync(plansDir) && fs.statSync(plansDir).isDirectory()) {
    for (const entry of fs.readdirSync(plansDir, { withFileTypes: true })) {
      if (!entry.isFile() || !entry.name.endsWith('.md')) continue;
      const rel = `.plans/${entry.name}`;
      const status = statusOf(fs.readFileSync(path.join(plansDir, entry.name), 'utf8'));
      if (!status) {
        errors.push(`${rel}: 缺少有效的 "> 状态: planned|in_progress|done|dropped" 元数据`);
      } else if (status === 'done' || status === 'dropped') {
        errors.push(`${rel}: 状态为 ${status} 的已完成/废弃 Plan 应移入 .plans/archive/`);
      } else {
        stats.activePlans++;
      }
    }
    const archiveDir = path.join(plansDir, 'archive');
    if (fs.existsSync(archiveDir) && fs.statSync(archiveDir).isDirectory()) {
      for (const entry of fs.readdirSync(archiveDir, { withFileTypes: true })) {
        if (!entry.isFile() || !entry.name.endsWith('.md')) continue;
        const status = statusOf(fs.readFileSync(path.join(archiveDir, entry.name), 'utf8'));
        if (status !== 'done' && status !== 'dropped') {
          errors.push(`.plans/archive/${entry.name}: 归档 Plan 的 "> 状态:" 必须为 done 或 dropped（当前为 ${status || '缺失'}）`);
        } else {
          stats.archivedPlans++;
        }
      }
    }
  }

  // .specs/tasks/*.md is git-ignored for local active drafts; only candidate
  // tracked files (and non-git fixture files) are checked so local ignored drafts
  // never change CI outcomes. Archived Task Specs are tracked and must be closed.
  const specsTasksDir = path.join(repoRoot, '.specs', 'tasks');
  if (fs.existsSync(specsTasksDir) && fs.statSync(specsTasksDir).isDirectory()) {
    for (const entry of fs.readdirSync(specsTasksDir, { withFileTypes: true })) {
      if (!entry.isFile() || !entry.name.endsWith('.md')) continue;
      const rel = `.specs/tasks/${entry.name}`;
      if (cand && !cand.files.has(rel)) continue;
      const status = statusOf(fs.readFileSync(path.join(specsTasksDir, entry.name), 'utf8'));
      if (!status) {
        errors.push(`${rel}: 缺少有效的 "> 状态: planned|in_progress|done|dropped" 元数据`);
      } else if (status === 'done' || status === 'dropped') {
        errors.push(`${rel}: 状态为 ${status} 的已完成/废弃 Task Spec 应移入 .specs/tasks/archive/`);
      } else {
        stats.activeTaskSpecs++;
      }
    }
    const tasksArchiveDir = path.join(specsTasksDir, 'archive');
    if (fs.existsSync(tasksArchiveDir) && fs.statSync(tasksArchiveDir).isDirectory()) {
      for (const entry of fs.readdirSync(tasksArchiveDir, { withFileTypes: true })) {
        if (!entry.isFile() || !entry.name.endsWith('.md')) continue;
        const rel = `.specs/tasks/archive/${entry.name}`;
        if (cand && !cand.files.has(rel)) continue;
        const status = statusOf(fs.readFileSync(path.join(tasksArchiveDir, entry.name), 'utf8'));
        if (status !== 'done' && status !== 'dropped') {
          errors.push(`${rel}: 归档 Task Spec 的 "> 状态:" 必须为 done 或 dropped（当前为 ${status || '缺失'}）`);
        } else {
          stats.archivedTaskSpecs++;
        }
      }
    }
  }

  return { errors, stats };
}

function normalizeSignature(sig) {
  const withoutReceiver = sig.trim().replace(/^func\s*\([^)]*\)\s*/, 'func ');
  return withoutReceiver
    .replace(/\s+/g, ' ')
    .replace(/\s*([()\[\],])\s*/g, '$1')
    .trim();
}

export function canonicalStructFields(body) {
  const clean = body.replace(/\/\/[^\n]*/g, ' ').replace(/`[^`\n]*`/g, ' ');
  const parts = [];
  let depth = 0;
  let cur = '';
  for (const ch of clean) {
    if ('([{'.includes(ch)) depth++;
    if (')]}'.includes(ch)) depth--;
    if ((ch === ';' || ch === '\n') && depth === 0) {
      if (cur.trim()) parts.push(cur.trim());
      cur = '';
    } else {
      cur += ch;
    }
  }
  if (cur.trim()) parts.push(cur.trim());
  const out = [];
  for (const part of parts) {
    const m = part.match(/^([A-Za-z_][A-Za-z0-9_]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_]*)*)\s+([\s\S]+)$/);
    if (m) {
      for (const name of m[1].split(',')) {
        out.push(
          `${name.trim()} ${m[2].replace(/\s+/g, ' ').replace(/\s*([()\[\],{}])\s*/g, '$1').trim()}`,
        );
      }
    } else {
      out.push(part.replace(/\s+/g, ' ').replace(/\s*([()\[\],{}])\s*/g, '$1').trim());
    }
  }
  return out.join(';');
}

export function parseRecvType(inner) {
  const parts = (inner || '').trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return '';
  const typePart = parts.length >= 2 ? parts.slice(1).join(' ') : parts[0];
  return typePart.replace(/\s+/g, '');
}

function addToMapSet(map, key, value) {
  if (!map.has(key)) map.set(key, new Set());
  map.get(key).add(value);
}

export function collectGoDeclarations(godocTexts) {
  const funcs = new Map();
  const methods = new Map();
  const structs = new Map();
  for (const text of godocTexts) {
    for (const m of text.matchAll(/^\s*func (?:\(([^)]*)\)\s*)?([A-Z][A-Za-z0-9_]*)[^\n]*/gm)) {
      const name = m[2];
      const norm = normalizeSignature(m[0]);
      if (m[1] !== undefined) {
        addToMapSet(methods, `${parseRecvType(m[1])}.${name}`, norm);
      } else {
        addToMapSet(funcs, name, norm);
      }
    }
    for (const m of text.matchAll(/^[ \t]*type ([A-Z][A-Za-z0-9_]*)(?:\[[^\]]*\])? struct(?:\s*\{([^\n]*)\}|\s*\{\n([\s\S]*?)^\})/gm)) {
      const body = m[2] !== undefined ? m[2] : (m[3] || '');
      addToMapSet(structs, m[1], canonicalStructFields(body));
    }
  }
  return { funcs, methods, structs };
}

export function loadGoDocDeclarations(repoRoot, runGoDoc) {
  const runner =
    runGoDoc ||
    ((pkg) =>
      execFileSync('go', ['doc', '-all', pkg], {
        cwd: repoRoot,
        env: { ...process.env, CGO_ENABLED: '0' },
        encoding: 'utf8',
        maxBuffer: 32 * 1024 * 1024,
      }));
  const outputs = GO_PACKAGES.map((pkg) => {
    try {
      return runner(pkg);
    } catch (err) {
      throw new Error(`运行 go doc -all ${pkg} 失败（需要本机 Go 工具链）：${err.message}`);
    }
  });
  return collectGoDeclarations(outputs);
}

export function checkGoApiSpans(docFiles, decls) {
  const errors = [];
  let checkedFuncs = 0;
  let checkedStructs = 0;
  for (const { path: label, text } of docFiles) {
    const prose = stripFencedCode(text);
    for (const span of prose.matchAll(/(?<!`)`([^`\n]+)`(?!`)/g)) {
      const raw = span[1].replace(/\\\|/g, '|').trim();
      if (!raw.includes('func ') && !/\btype [A-Z][A-Za-z0-9_]* struct \{/.test(raw)) continue;
      const parts = raw
        .split('·')
        .map((s) => s.trim())
        .filter(Boolean);
      const recv = parts[0].match(/^func (\([^)]*\))\s*/)?.[1];
      for (const part of parts) {
        const structMatch = part.match(/^type ([A-Z][A-Za-z0-9_]*)(?:\[[^\]]*\])? struct \{([\s\S]*)\}$/);
        if (structMatch) {
          checkedStructs++;
          const rawActual = decls.structs.get(structMatch[1]);
          const actualSet = rawActual instanceof Set ? rawActual : (typeof rawActual === 'string' ? new Set([rawActual]) : null);
          if (!actualSet || actualSet.size === 0) {
            errors.push(`${label}: 文档中的 struct 类型 ${structMatch[1]} 在 go doc 中不存在`);
          } else {
            const docFields = canonicalStructFields(structMatch[2]);
            if (!actualSet.has(docFields)) {
              const shownActual = [...actualSet].slice(0, 2).join(' 或 ');
              errors.push(
                `${label}: ${structMatch[1]} 字段与源码不一致\n    文档: ${docFields}\n    源码: ${shownActual}`,
              );
            }
          }
          continue;
        }

        let sig = null;
        if (part.startsWith('func ')) {
          sig = part;
        } else if (recv && /^[A-Z][A-Za-z0-9_]*\(/.test(part)) {
          sig = `func ${recv} ${part}`;
        }
        if (!sig) continue;
        const name = sig.match(/^func (?:\([^)]*\)\s*)?([A-Za-z0-9_]+)/)?.[1];
        if (!name || !/^[A-Z]/.test(name)) continue;
        checkedFuncs++;
        const sigRecv = sig.match(/^func\s*\(([^)]*)\)/);
        let candidates;
        if (sigRecv && decls.methods instanceof Map) {
          const rkey = `${parseRecvType(sigRecv[1])}.${name}`;
          candidates = decls.methods.get(rkey);
          if (!candidates && decls.methods.size > 0) {
            errors.push(`${label}: 文档方法接收者与名称在 go doc 中不存在：\`${sig}\``);
            continue;
          }
        }
        if (!candidates) candidates = decls.funcs.get(name);
        if (!candidates) {
          errors.push(`${label}: 文档函数/方法 ${name} 在 go doc 中不存在（\`${sig}\`）`);
        } else if (!candidates.has(normalizeSignature(sig))) {
          const shown = [...candidates].slice(0, 3).join(' 或 ');
          errors.push(`${label}: 签名与 go doc 不一致：\n    文档: ${sig}\n    源码: ${shown}`);
        }
      }
    }
  }
  return { errors, checkedFuncs, checkedStructs };
}

export function parseCLIFlagSpecs(jsonText) {
  let parsed;
  try {
    parsed = JSON.parse(jsonText);
  } catch (err) {
    throw new Error(`kite __flags-json 输出不是合法 JSON：${err.message}`);
  }
  if (!Array.isArray(parsed) || parsed.length === 0) {
    throw new Error('kite __flags-json 必须输出非空 JSON 数组');
  }
  for (const item of parsed) {
    if (
      !item ||
      typeof item !== 'object' ||
      typeof item.command !== 'string' ||
      !item.command ||
      typeof item.name !== 'string' ||
      !item.name ||
      typeof item.default !== 'string' ||
      typeof item.usage !== 'string'
    ) {
      throw new Error(`CLI flag 条目结构不完整：${JSON.stringify(item)}`);
    }
  }
  return parsed;
}

export function canonicalFlagDefaultCell(defaultValue) {
  return '`' + (defaultValue === '' ? '""' : defaultValue) + '`';
}

export function checkCLIFlagTables(packagingText, specs) {
  const errors = [];
  const byCommand = new Map();
  for (const s of specs) {
    if (!byCommand.has(s.command)) byCommand.set(s.command, []);
    byCommand.get(s.command).push(s);
  }
  for (const required of ['build', 'dmg', 'notarize']) {
    if (!byCommand.has(required)) errors.push(`CLI 参数规格缺少子命令 ${required}`);
  }

  let checkedFlags = 0;
  for (const command of byCommand.keys()) {
    const label = `packaging.md(kite ${command})`;
    const headingRe = new RegExp(`^###\\s+kite\\s+${command}\\s+参数\\s*$`, 'm');
    const m = headingRe.exec(packagingText);
    if (!m) {
      errors.push(`${label}: 缺少 "### kite ${command} 参数" 小节`);
      continue;
    }
    const rest = packagingText.slice(m.index + m[0].length);
    const nextHeading = /^#{1,6}\s+/m.exec(rest);
    const section = nextHeading ? rest.slice(0, nextHeading.index) : rest;
    const tableLines = section.split(/\r?\n/).filter((l) => l.trim().startsWith('|'));

    const expected = new Map();
    for (const s of byCommand.get(command)) {
      if (expected.has(s.name)) errors.push(`${label}: CLI 规格中重复参数 -${s.name}`);
      expected.set(s.name, s);
    }

    const found = new Set();
    for (const line of tableLines) {
      const cells = line
        .trim()
        .slice(1, line.trim().endsWith('|') ? -1 : undefined)
        .split('|')
        .map((c) => c.trim());
      if (cells.length === 1 && cells[0] === '') continue;
      if (cells.every((c) => /^:?-{2,}:?$/.test(c))) continue; // separator row
      if (cells[0] === '参数' && cells[1] === '默认值') continue; // header row
      const flagMatch = cells[0].match(/^`(-[A-Za-z0-9][A-Za-z0-9-]*)`$/);
      if (!flagMatch) continue; // positional argument documentation row
      const flagName = flagMatch[1].slice(1);
      if (found.has(flagName)) {
        errors.push(`${label}: 参数表重复列出 -${flagName}`);
      }
      found.add(flagName);
      const spec = expected.get(flagName);
      if (!spec) {
        errors.push(`${label}: 参数表中 -${flagName} 在 CLI 中不存在（未知参数）`);
        continue;
      }
      checkedFlags++;
      const wantCell = canonicalFlagDefaultCell(spec.default);
      if (cells[1] !== wantCell) {
        errors.push(`${label}: -${flagName} 默认值不一致\n    文档: ${cells[1] ?? '(缺失)'}\n    CLI: ${wantCell}`);
      }
      if (!cells.slice(2).join(' ').trim()) {
        errors.push(`${label}: -${flagName} 缺少非空说明列`);
      }
    }
    for (const name of expected.keys()) {
      if (!found.has(name)) errors.push(`${label}: 参数表缺少 CLI 参数 -${name}`);
    }
  }
  return { errors, checkedFlags };
}

export function loadCLIFlagSpecs(repoRoot, runFlagSpecs) {
  const runner =
    runFlagSpecs ||
    (() =>
      execFileSync('go', ['run', './cmd/kite', '__flags-json'], {
        cwd: repoRoot,
        env: { ...process.env, CGO_ENABLED: '0' },
        encoding: 'utf8',
        maxBuffer: 8 * 1024 * 1024,
      }));
  try {
    return parseCLIFlagSpecs(runner());
  } catch (err) {
    throw new Error(`读取 kite __flags-json 失败（需要本机 Go 工具链）：${err.message}`);
  }
}

export function loadAPISymbolInventory(repoRoot, runInventory) {
  const raw = runInventory
    ? runInventory()
    : execFileSync('go', ['run', './internal/tools/apidump', ...GO_PACKAGES], {
        cwd: repoRoot,
        env: { ...process.env, CGO_ENABLED: '0' },
        encoding: 'utf8',
        maxBuffer: 32 * 1024 * 1024,
      });
  return typeof raw === 'string' ? JSON.parse(raw) : raw;
}

function normalizeSpace(s) {
  return (s || '').replace(/\s+/g, ' ').trim();
}

function structInnerBody(structBody) {
  return structBody.replace(/^\s*type\s+[A-Z][A-Za-z0-9_]*(?:\[[^\]]*\])?\s*struct\s*\{/, '').replace(/\}\s*$/, '');
}

// G5: every exported symbol in AST/go doc inventory must appear in api.mdx or
// component pages (apiFiles), unless explicitly listed in allowlist with a
// non-empty reason string. Stale or redundant allowlist entries also fail.
export function checkReverseSymbolCoverage(inventory, docFiles, allowlist = {}) {
  const errors = [];
  const coveredFuncSigs = new Set();
  const coveredStructFields = new Map();
  const coveredTypeNames = new Set();
  const coveredNonStructSigs = new Set();
  const bareTypeMentions = new Set();

  for (const { text } of docFiles) {
    const prose = stripFencedCode(text);
    for (const span of prose.matchAll(/(?<!`)`([^`\n]+)`(?!`)/g)) {
      const raw = span[1].replace(/\\\|/g, '|').trim();
      const parts = raw.split('·').map((s) => s.trim()).filter(Boolean);
      let recv = parts[0].match(/^func (\([^)]*\))\s*/)?.[1];
      for (const part of parts) {
        const sm = part.match(/^type ([A-Z][A-Za-z0-9_]*)(?:\[[^\]]*\])? struct \{([\s\S]*)\}$/);
        if (sm) {
          const fstr = canonicalStructFields(sm[2]);
          if (!coveredStructFields.has(sm[1])) coveredStructFields.set(sm[1], new Set());
          coveredStructFields.get(sm[1]).add(fstr);
          coveredTypeNames.add(sm[1]);
          continue;
        }
        if (/^type [A-Z][A-Za-z0-9_]*$/.test(part)) {
          bareTypeMentions.add(part.slice(5));
          continue;
        }
        if (part.startsWith('type ')) {
          coveredNonStructSigs.add(normalizeSpace(part));
          continue;
        }
        let sig = null;
        if (part.startsWith('func ')) {
          sig = part;
          const rm = part.match(/^func (\([^)]*\))/);
          if (rm) recv = rm[1];
        } else if (recv && /^[A-Z][A-Za-z0-9_]*\(/.test(part)) {
          sig = `func ${recv} ${part}`;
        }
        if (sig) {
          const rm = sig.match(/^func\s*\(([^)]*)\)/);
          const nm = sig.match(/^func (?:\([^)]*\)\s*)?([A-Za-z0-9_]+)/)?.[1];
          if (nm) {
            const key = rm ? `${parseRecvType(rm[1])}.${nm}` : `.${nm}`;
            coveredFuncSigs.add(`${key}||${normalizeSignature(sig)}`);
          }
        }
      }
    }
  }

  const allSymbols = new Map();
  const record = (id, covered, desc) => {
    allSymbols.set(id, { covered, desc });
  };

  for (const p of inventory.packages || []) {
    const pkgShort = p.import_path.split('/').pop();
    for (const t of p.types || []) {
      if (t.kind === 'struct') {
        const expectedFields = canonicalStructFields(structInnerBody(t.struct_body || ''));
        const covered = (coveredStructFields.get(t.name)?.has(expectedFields) ?? false) || coveredTypeNames.has(t.name);
        record(`type:${p.import_path}.${t.name}`, covered, `struct 类型 ${pkgShort}.${t.name}（精确字段定义）`);
      } else {
        const covered =
          coveredNonStructSigs.has(normalizeSpace(t.signature)) ||
          bareTypeMentions.has(t.name);
        record(`type:${p.import_path}.${t.name}`, covered, `类型 ${pkgShort}.${t.name}`);
      }
    }
    for (const f of p.funcs || []) {
      record(`func:${p.import_path}.${f.name}`, coveredFuncSigs.has(`.${f.name}||${normalizeSignature(f.signature)}`), `函数 ${pkgShort}.${f.name}`);
    }
    for (const m of p.methods || []) {
      const key = `${m.recv_base}.${m.name}`;
      const rm = m.signature.match(/^func\s*\(([^)]*)\)/);
      const covKey = `${rm ? parseRecvType(rm[1]) : ''}.${m.name}`;
      record(`method:${p.import_path}.${key}`, coveredFuncSigs.has(`${covKey}||${normalizeSignature(m.signature)}`), `方法 ${pkgShort}.${key}`);
    }
    for (const fld of p.fields || []) {
      // Field is covered when its owning struct's exact canonical field block is documented.
      const t = (p.types || []).find((x) => x.name === fld.type_name && x.kind === 'struct');
      const expectedFields = t ? canonicalStructFields(structInnerBody(t.struct_body || '')) : null;
      const covered = expectedFields !== null && (coveredStructFields.get(t.name)?.has(expectedFields) ?? false);
      record(`field:${p.import_path}.${fld.type_name}.${fld.field_name}`, covered, `字段 ${pkgShort}.${fld.type_name}.${fld.field_name}`);
    }
  }

  let missingCount = 0;
  let allowlisted = 0;
  const appliedAllowlist = new Set();
  for (const [key, reason] of Object.entries(allowlist || {})) {
    if (typeof reason !== 'string' || reason.trim() === '') {
      errors.push(`反向覆盖 allowlist 条目 ${key} 必须提供非空理由`);
      continue;
    }
    if (!allSymbols.has(key)) {
      errors.push(`反向覆盖 allowlist 引用了清单中不存在的符号 ${key}（请清理过期条目）`);
      continue;
    }
    if (allSymbols.get(key).covered) {
      errors.push(`反向覆盖 allowlist 条目 ${key} 的符号已在文档覆盖，属于冗余豁免（请移除）`);
      continue;
    }
    appliedAllowlist.add(key);
    allowlisted++;
  }

  for (const [id, info] of allSymbols) {
    if (info.covered) continue;
    if (appliedAllowlist.has(id)) continue;
    missingCount++;
    errors.push(`导出符号未在 api.mdx 或组件页中出现：${info.desc}（allowlist id: ${id}）`);
  }

  let experimentalCount = 0;
  for (const p of inventory.packages || []) {
    for (const list of [p.types, p.funcs, p.methods]) {
      for (const it of list || []) {
        if (it.experimental) experimentalCount++;
      }
    }
  }

  return {
    errors,
    stats: {
      checkedSymbols: allSymbols.size,
      missingSymbols: missingCount,
      allowlistedSymbols: allowlisted,
      experimentalSymbols: experimentalCount,
    },
  };
}

export function checkExperimentalSection(inventory, apiText) {
  const errors = [];
  const expNames = new Set();
  for (const p of inventory.packages || []) {
    for (const it of [...(p.types || []), ...(p.funcs || []), ...(p.methods || [])]) {
      if (it.experimental) {
        const label = it.recv_base ? `${it.recv_base}.${it.name}` : it.name;
        expNames.add(label);
      }
    }
  }
  if (expNames.size === 0) return { errors };
  const m = apiText.match(/^## 实验区[^\n]*$/m);
  if (!m) {
    errors.push('api.mdx 缺少 "## 实验区" 二级标题（用于单列 Experimental API）');
    return { errors };
  }
  const start = m.index + m[0].length;
  const next = apiText.slice(start).search(/^## /m);
  const section = next >= 0 ? apiText.slice(start, start + next) : apiText.slice(start);
  for (const name of expNames) {
    if (!section.includes(name)) {
      errors.push(`Experimental 符号 ${name} 未列在 api.mdx 的 ## 实验区 小节内`);
    }
  }
  return { errors };
}

function canonicalFreezeSignature(sig) {
  return normalizeSpace(sig).replace(/\s*([()\[\],{}])\s*/g, '$1');
}

function canonicalFreezeTypeSignature(t) {
  if (t.kind === 'struct' && t.struct_body) {
    return `${canonicalFreezeSignature(t.signature)} { ${canonicalStructFields(structInnerBody(t.struct_body))} }`;
  }
  return canonicalFreezeSignature(t.signature);
}

// G8 snapshot: non-Experimental exported types/funcs/methods/fields with
// documentation stripped, deterministic keys and signatures.
export function buildAPIFreezeSnapshot(inventory) {
  const symbols = [];
  for (const pkg of inventory.packages || []) {
    const importPath = pkg.import_path || '';
    const experimentalTypes = new Set(
      (pkg.types || []).filter((t) => t.experimental).map((t) => t.name),
    );
    for (const t of pkg.types || []) {
      if (t.experimental) continue;
      symbols.push({
        key: `${importPath}|type|${t.name}`,
        signature: canonicalFreezeTypeSignature(t),
      });
    }
    for (const f of pkg.funcs || []) {
      if (f.experimental) continue;
      symbols.push({
        key: `${importPath}|func|${f.name}`,
        signature: canonicalFreezeSignature(f.signature),
      });
    }
    for (const m of pkg.methods || []) {
      if (m.experimental) continue;
      const raw = m.signature || '';
      const rm = raw.match(/^func\s*\(([^)]*)\)\s*/);
      const recvType = rm ? parseRecvType(rm[1]) : m.recv_base || '';
      symbols.push({
        key: `${importPath}|method|${recvType}.${m.name}`,
        signature: canonicalFreezeSignature(raw.replace(/^func\s*\([^)]*\)\s*/, 'func ')),
      });
    }
    for (const f of pkg.fields || []) {
      if (experimentalTypes.has(f.type_name)) continue;
      symbols.push({
        key: `${importPath}|field|${f.type_name}.${f.field_name}`,
        signature: canonicalFreezeSignature(f.decl),
      });
    }
  }
  symbols.sort((a, b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0));
  return {
    schema: API_FREEZE_SCHEMA,
    note: 'Kite v1.x public API freeze baseline (non-Experimental only). Record intentional minor additions here; removals or signature changes are breaking.',
    symbols,
  };
}

export function loadAPIFreezeBaseline(websiteDir, override) {
  if (override !== undefined) return typeof override === 'string' ? JSON.parse(override) : override;
  const file = path.join(websiteDir, API_FREEZE_BASELINE_REL);
  if (!fs.existsSync(file)) {
    throw new Error(`缺少 API 冻结基线 ${file}；首次生成运行 node scripts/check-docs.mjs --update-api-freeze`);
  }
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

export function checkAPIFreeze(inventory, baseline) {
  const errors = [];
  const current = buildAPIFreezeSnapshot(inventory);
  if (!baseline || baseline.schema !== API_FREEZE_SCHEMA || !Array.isArray(baseline.symbols)) {
    return {
      errors: [`API 冻结基线格式错误：需要 schema=${API_FREEZE_SCHEMA} 与 symbols 数组`],
      stats: { baselineSymbols: 0, currentSymbols: current.symbols.length, removed: 0, changed: 0, added: 0 },
    };
  }
  const currentMap = new Map();
  for (const s of current.symbols) {
    if (!s.key || !s.signature) {
      errors.push(`API 冻结快照包含无效条目：${JSON.stringify(s)}`);
      continue;
    }
    if (currentMap.has(s.key)) errors.push(`API 冻结快照键重复：${s.key}`);
    currentMap.set(s.key, s.signature);
  }
  const baselineMap = new Map();
  for (const s of baseline.symbols) {
    if (!s || !s.key || !s.signature) {
      errors.push(`API 冻结基线包含无效条目：${JSON.stringify(s)}`);
      continue;
    }
    if (baselineMap.has(s.key)) errors.push(`API 冻结基线键重复：${s.key}`);
    baselineMap.set(s.key, s.signature);
  }
  let removed = 0;
  let changed = 0;
  let added = 0;
  for (const [key, sig] of baselineMap) {
    if (!currentMap.has(key)) {
      removed++;
      errors.push(`API 冻结基线：公开符号被删除或接收者/类型名变更：${key}（基线签名：${sig}）`);
    } else if (currentMap.get(key) !== sig) {
      changed++;
      errors.push(`API 冻结基线：公开签名变更：${key}（基线：${sig} → 当前：${currentMap.get(key)}）`);
    }
  }
  for (const [key, sig] of currentMap) {
    if (!baselineMap.has(key)) {
      added++;
      errors.push(`API 冻结基线：新增公开符号未记录：${key}（${sig}）；若为有意 minor 增量，请更新 baseline（node scripts/check-docs.mjs --update-api-freeze）`);
    }
  }
  return {
    errors,
    stats: { baselineSymbols: baselineMap.size, currentSymbols: currentMap.size, removed, changed, added },
  };
}

export function runDocChecks({
  repoRoot = DEFAULT_REPO_ROOT,
  websiteDir = DEFAULT_WEBSITE_DIR,
  runGoDoc,
  runFlagSpecs,
  runInventory,
  freezeBaseline,
  allowlist = REVERSE_COVERAGE_ALLOWLIST,
} = {}) {
  const structure = checkStructure({ repoRoot, websiteDir });
  const errors = [...structure.errors];
  let manifestStats = { optionalPackages: 0, optionalComponents: 0 };
  try {
    const manifest = checkOptionalComponentManifest({ repoRoot, websiteDir });
    errors.push(...manifest.errors);
    manifestStats = manifest.stats;
  } catch (err) {
    errors.push(`可选组件清单门禁执行失败：${err.message}`);
  }
  let layoutStats = { layoutDirs: 0, readmeTreePaths: 0, activePlans: 0, archivedPlans: 0 };
  try {
    const layout = checkRepoLayout({ repoRoot });
    errors.push(...layout.errors);
    layoutStats = layout.stats;
  } catch (err) {
    errors.push(`目录/计划布局门禁执行失败：${err.message}`);
  }
  let apiStats = {
    checkedFuncs: 0,
    checkedStructs: 0,
    cliFlags: 0,
    checkedSymbols: 0,
    missingSymbols: 0,
    allowlistedSymbols: 0,
    frozenSymbols: 0,
  };
  try {
    const decls = loadGoDocDeclarations(repoRoot, runGoDoc);
    const contentDir = path.join(websiteDir, 'src', 'content', 'docs');
    const docFiles = walkFiles(contentDir)
      .filter((f) => /\.mdx?$/.test(f))
      .map((file) => ({ path: path.relative(repoRoot, file), text: fs.readFileSync(file, 'utf8') }));
    const api = checkGoApiSpans(docFiles, decls);
    errors.push(...api.errors);
    apiStats.checkedFuncs = api.checkedFuncs;
    apiStats.checkedStructs = api.checkedStructs;

    const refFiles = docFiles.filter((f) => f.path.endsWith('/api.mdx') || f.path.includes('/components/'));
    const inventory = loadAPISymbolInventory(repoRoot, runInventory);
    const rev = checkReverseSymbolCoverage(inventory, refFiles, allowlist);
    errors.push(...rev.errors);
    apiStats.checkedSymbols = rev.stats.checkedSymbols;
    apiStats.missingSymbols = rev.stats.missingSymbols;
    apiStats.allowlistedSymbols = rev.stats.allowlistedSymbols;

    const apiFile = docFiles.find((f) => f.path.endsWith('/api.mdx'));
    if (apiFile) {
      errors.push(...checkExperimentalSection(inventory, apiFile.text).errors);
    }

    const freeze = checkAPIFreeze(inventory, loadAPIFreezeBaseline(websiteDir, freezeBaseline));
    errors.push(...freeze.errors);
    apiStats.frozenSymbols = freeze.stats.baselineSymbols;
  } catch (err) {
    errors.push(err.message);
  }
  try {
    const packagingPath = path.join(websiteDir, 'src', 'content', 'docs', 'docs', 'packaging.md');
    if (!fs.existsSync(packagingPath)) {
      errors.push('缺少 website/src/content/docs/docs/packaging.md，无法对账 CLI 参数');
    } else {
      const specs = loadCLIFlagSpecs(repoRoot, runFlagSpecs);
      const cli = checkCLIFlagTables(fs.readFileSync(packagingPath, 'utf8'), specs);
      errors.push(...cli.errors);
      apiStats.cliFlags = cli.checkedFlags;
    }
  } catch (err) {
    errors.push(err.message);
  }
  return { errors, stats: { ...structure.stats, ...apiStats, ...layoutStats, ...manifestStats } };
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  if (process.argv.includes('--update-api-freeze')) {
    try {
      const inventory = loadAPISymbolInventory(DEFAULT_REPO_ROOT);
      const snapshot = buildAPIFreezeSnapshot(inventory);
      const outFile = path.join(DEFAULT_WEBSITE_DIR, API_FREEZE_BASELINE_REL);
      fs.mkdirSync(path.dirname(outFile), { recursive: true });
      fs.writeFileSync(outFile, `${JSON.stringify(snapshot, null, 2)}\n`);
      console.log(
        `已更新 API 冻结基线：${snapshot.symbols.length} 个非 Experimental 导出符号 → ${path.relative(DEFAULT_REPO_ROOT, outFile)}`,
      );
    } catch (err) {
      console.error(`更新 API 冻结基线失败：${err.message}`);
      process.exitCode = 1;
    }
  } else {
    const { errors, stats } = runDocChecks();
    if (errors.length > 0) {
      console.error(`文档结构与 API 对账失败：${errors.length} 个问题`);
      for (const err of errors.slice(0, 80)) console.error(`  - ${err}`);
      if (errors.length > 80) console.error(`  ... 其余 ${errors.length - 80} 条省略`);
      process.exitCode = 1;
    } else {
      console.log(
        `文档结构与 API 对账通过：${stats.pages} 个内容页、${stats.sidebarSlugs} 个侧边栏项、` +
          `${stats.components} 个组件页、${stats.guides} 篇指南；核对 ${stats.checkedFuncs} 条函数签名与 ` +
          `${stats.checkedStructs} 个结构体、${stats.cliFlags} 个 CLI 参数；` +
          `反向覆盖 ${stats.checkedSymbols} 个导出符号（缺失 ${stats.missingSymbols}、豁免 ${stats.allowlistedSymbols}）、` +
          `API 冻结基线 ${stats.frozenSymbols} 个符号、` +
          `${stats.githubLinks} 个 GitHub 源码链接、${stats.localLinks} 个本地链接、` +
          `目录地图 ${stats.layoutDirs} 项/目录树 ${stats.readmeTreePaths} 项（活动计划 ${stats.activePlans}、归档计划 ${stats.archivedPlans}；任务规格 活动 ${stats.activeTaskSpecs}/归档 ${stats.archivedTaskSpecs}）`,
      );
    }
  }
}
