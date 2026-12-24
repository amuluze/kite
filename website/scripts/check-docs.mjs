#!/usr/bin/env node
// Source-level documentation gates for Kite:
//  - sidebar <-> content file bidirectional coverage (no missing or orphan pages)
//  - overview/catalog coverage (docs.mdx guides, components.mdx component pages)
//  - page contracts (frontmatter title/description, single H1, component API + source link)
//  - GitHub blob/tree links and local Markdown links resolving to real repo files
//  - Go API fact reconciliation: inline `func ...` and `type X struct {...}` spans match `go doc`
//
// Pure helpers take fixture text/dirs so self-tests never mutate the real repository.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
export const DEFAULT_WEBSITE_DIR = path.resolve(SCRIPT_DIR, '..');
export const DEFAULT_REPO_ROOT = path.resolve(DEFAULT_WEBSITE_DIR, '..');
export const GO_PACKAGES = ['github.com/amuluze/kite', 'github.com/amuluze/kite/ui'];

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

function normalizeSignature(sig) {
  const withoutReceiver = sig.trim().replace(/^func\s*\([^)]*\)\s*/, 'func ');
  return withoutReceiver
    .replace(/\s+/g, ' ')
    .replace(/\s*([()\[\],])\s*/g, '$1')
    .trim();
}

export function canonicalStructFields(body) {
  const clean = body.replace(/\/\/[^\n]*/g, ' ');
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

export function collectGoDeclarations(godocTexts) {
  const funcs = new Map();
  const structs = new Map();
  for (const text of godocTexts) {
    for (const m of text.matchAll(/^\s*func (?:\([^)]*\)\s*)?([A-Z][A-Za-z0-9_]*)[^\n]*/gm)) {
      const name = m[1];
      if (!funcs.has(name)) funcs.set(name, new Set());
      funcs.get(name).add(normalizeSignature(m[0]));
    }
    for (const m of text.matchAll(/^type ([A-Z][A-Za-z0-9_]*) struct \{\n([\s\S]*?)^\}/gm)) {
      structs.set(m[1], canonicalStructFields(m[2]));
    }
  }
  return { funcs, structs };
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
        const structMatch = part.match(/^type ([A-Z][A-Za-z0-9_]*) struct \{([\s\S]*)\}$/);
        if (structMatch) {
          checkedStructs++;
          const actual = decls.structs.get(structMatch[1]);
          if (!actual) {
            errors.push(`${label}: 文档中的 struct 类型 ${structMatch[1]} 在 go doc 中不存在`);
          } else {
            const docFields = canonicalStructFields(structMatch[2]);
            if (docFields !== actual) {
              errors.push(
                `${label}: ${structMatch[1]} 字段与源码不一致\n    文档: ${docFields}\n    源码: ${actual}`,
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
        const candidates = decls.funcs.get(name);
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

export function runDocChecks({
  repoRoot = DEFAULT_REPO_ROOT,
  websiteDir = DEFAULT_WEBSITE_DIR,
  runGoDoc,
  runFlagSpecs,
} = {}) {
  const structure = checkStructure({ repoRoot, websiteDir });
  const errors = [...structure.errors];
  let apiStats = { checkedFuncs: 0, checkedStructs: 0, cliFlags: 0 };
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
  return { errors, stats: { ...structure.stats, ...apiStats } };
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  const { errors, stats } = runDocChecks();
  if (errors.length > 0) {
    console.error(`文档结构与 API 对账失败：${errors.length} 个问题`);
    for (const err of errors) console.error(`  - ${err}`);
    process.exitCode = 1;
  } else {
    console.log(
      `文档结构与 API 对账通过：${stats.pages} 个内容页、${stats.sidebarSlugs} 个侧边栏项、` +
        `${stats.components} 个组件页、${stats.guides} 篇指南；核对 ${stats.checkedFuncs} 条函数签名与 ` +
        `${stats.checkedStructs} 个结构体字段、${stats.cliFlags} 个 CLI 参数、` +
        `${stats.githubLinks} 个 GitHub 源码链接、${stats.localLinks} 个本地链接`,
    );
  }
}
