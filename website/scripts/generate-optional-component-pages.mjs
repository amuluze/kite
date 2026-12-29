#!/usr/bin/env node
// Generates the 87 independent optional-component pages and their sidebar/catalog
// entries from website/scripts/optional-components.json. Run whenever the
// optional component manifest changes; check-docs validates the manifest and
// generated coverage.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

import { optionalCatalogSummary } from './check-docs.mjs';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
const WEBSITE_DIR = path.resolve(SCRIPT_DIR, '..');
const REPO_ROOT = path.resolve(WEBSITE_DIR, '..');
const MANIFEST_FILE = path.join(SCRIPT_DIR, 'optional-components.json');
const DOCS_DIR = path.join(WEBSITE_DIR, 'src', 'content', 'docs');
const COMPONENTS_DIR = path.join(DOCS_DIR, 'components');
const ASTRO_CONFIG = path.join(WEBSITE_DIR, 'astro.config.mjs');
const CATALOG_FILE = path.join(DOCS_DIR, 'components.mdx');
const SIDEBAR_START = '// optional-components-start';
const SIDEBAR_END = '// optional-components-end';
const CATALOG_START = '## 可选组件包 · Optional Packages';
const CATALOG_END = '查看跨组件的节点方法、事件与样式属性';

function fail(msg) {
  console.error(`generate-optional-component-pages: ${msg}`);
  process.exit(1);
}

function loadInventory(manifest) {
  const packages = manifest.packages.map((pkg) => `github.com/amuluze/kite/ui/${pkg.name}`);
  let raw;
  try {
    raw = execFileSync('go', ['run', './internal/tools/apidump', ...packages], {
      cwd: REPO_ROOT,
      env: { ...process.env, CGO_ENABLED: '0' },
      encoding: 'utf8',
      maxBuffer: 16 * 1024 * 1024,
    });
  } catch (err) {
    fail(`apidump failed: ${err.message}`);
  }
  const inventory = JSON.parse(raw);
  return new Map(inventory.packages.map((pkg) => [pkg.import_path, pkg]));
}

function mdCell(text) {
  return String(text ?? '').replace(/\|/g, '\\|').replace(/\r?\n/g, ' ').trim();
}

function frontmatterString(text) {
  return JSON.stringify(text);
}

function exampleRef(pkgName, fn) {
  const generic = fn.signature.match(/^func\s+[A-Za-z0-9_]+\[([^\]]+)\]/);
  if (!generic) return `${pkgName}.${fn.name}`;
  const params = generic[1].split(',').map((part) => part.trim());
  const args = params.map((part) => {
    if (part.includes('StringValue')) return 'string';
    if (part.includes('NumberValue')) return 'float64';
    if (part.includes('~int') && part.includes('~float64')) return 'int';
    if (part.includes('~int')) return 'int';
    if (part.includes('~float64')) return 'float64';
    return 'int';
  });
  return `${pkgName}.${fn.name}[${args.join(', ')}]`;
}

export function buildComponentPage(pkg, comp, pkgInventory) {
  const funcs = new Map((pkgInventory?.funcs ?? []).map((fn) => [fn.name, fn]));
  const rows = [];
  for (const name of comp.constructors) {
    const fn = funcs.get(name);
    if (!fn) fail(`constructor ${pkg.name}.${name} not found in apidump inventory (${comp.slug})`);
    rows.push({ name, fn });
  }
  const names = rows.map((row) => row.name);
  const title = names[0];
  const description = `${pkg.title}可选组件 ${title}。`;
  const out = [];
  out.push('---');
  out.push(`title: ${frontmatterString(title)}`);
  out.push(`description: ${frontmatterString(description)}`);
  out.push('---', '');
  out.push(
    `\`${names.join('` / `')}\` 来自可选组件包 \`github.com/amuluze/kite/ui/${pkg.name}\`，需显式 import 后才参与构建；${pkg.stable ? '导出符号已纳入 G8 稳定面。' : '导出符号在稳定化前标 `Experimental:`。'}`,
    '',
  );
  out.push(`源码：[${comp.source}](https://github.com/amuluze/kite/blob/main/${comp.source})`, '');
  out.push('## 示例', '');
  out.push('### 导入与构造器引用', '');
  out.push(
    `以下片段核对包导入路径与构造器符号；可编译的包内组合示例见 [${pkg.title}概览](/components/${pkg.overview}/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。`,
    '',
  );
  out.push('```go');
  out.push(`import "github.com/amuluze/kite/ui/${pkg.name}"`);
  out.push('');
  for (const { fn } of rows) out.push(`_ = ${exampleRef(pkg.name, fn)}`);
  out.push('```', '');
  out.push('## API', '');
  out.push('| 符号 | 签名 | 说明 |');
  out.push('| --- | --- | --- |');
  for (const { name, fn } of rows) {
    const doc = fn.doc ? mdCell(fn.doc) : '';
    out.push(`| \`${name}\` | \`${mdCell(fn.signature)}\` | ${doc} |`);
  }
  out.push('', '## 相关组件', '');
  out.push(`- [${pkg.title}概览](/components/${pkg.overview}/)`);
  for (const sibling of pkg.components) {
    if (sibling.slug === comp.slug) continue;
    out.push(`- [${sibling.constructors.join(' / ')}](/components/${sibling.slug}/)`);
  }
  out.push('');
  return out.join('\n');
}

function buildSidebarBlock(manifest) {
  const lines = [];
  lines.push(SIDEBAR_START);
  lines.push('        {');
  lines.push("          label: '可选组件包',");
  lines.push('          items: [');
  for (const pkg of manifest.packages) {
    lines.push(`            'components/${pkg.overview}',`);
  }
  for (const pkg of manifest.packages) {
    lines.push('            {');
    lines.push(`              label: '${pkg.title.replace(/'/g, "\\'")}',`);
    lines.push('              items: [');
    for (const comp of pkg.components) {
      lines.push(`                'components/${comp.slug}',`);
    }
    lines.push('              ],');
    lines.push('            },');
  }
  lines.push('          ],');
  lines.push('        },');
  lines.push(`        ${SIDEBAR_END}`);
  return lines.join('\n');
}

function updateSidebar(manifest) {
  const config = fs.readFileSync(ASTRO_CONFIG, 'utf8');
  const start = config.indexOf(SIDEBAR_START);
  const endMarker = config.indexOf(SIDEBAR_END, start);
  if (start < 0 || endMarker < 0) fail(`sidebar markers missing in ${ASTRO_CONFIG}`);
  const end = endMarker + SIDEBAR_END.length;
  const next = `${config.slice(0, start)}${buildSidebarBlock(manifest)}${config.slice(end)}`;
  fs.writeFileSync(ASTRO_CONFIG, next);
}

export function buildCatalogBlock(manifest) {
  const lines = [];
  lines.push(CATALOG_START, '');
  lines.push(optionalCatalogSummary(manifest.packages), '');
  for (const pkg of manifest.packages) {
    lines.push(`### ${pkg.title}`, '');
    lines.push(
      `<LinkCard title="${pkg.title.replace(/"/g, '&quot;')}概览" href="/components/${pkg.overview}/" description={${JSON.stringify(pkg.description)}} />`,
      '',
      '<CardGrid>',
    );
    for (const comp of pkg.components) {
      const title = `${comp.constructors[0]}（${pkg.name}）`;
      const desc = `${pkg.title}可选组件：${comp.constructors.join(' / ')}。`;
      lines.push(
        `  <LinkCard title="${title.replace(/"/g, '&quot;')}" href="/components/${comp.slug}/" description={${JSON.stringify(desc)}} />`,
      );
    }
    lines.push('</CardGrid>', '');
  }
  return lines.join('\n');
}

function updateCatalog(manifest) {
  const catalog = fs.readFileSync(CATALOG_FILE, 'utf8');
  const start = catalog.indexOf(CATALOG_START);
  const end = catalog.indexOf(CATALOG_END, start);
  if (start < 0 || end < 0) fail(`catalog markers missing in ${CATALOG_FILE}`);
  const next = `${catalog.slice(0, start)}${buildCatalogBlock(manifest)}${catalog.slice(end)}`;
  fs.writeFileSync(CATALOG_FILE, next);
}

function main() {
  const manifest = JSON.parse(fs.readFileSync(MANIFEST_FILE, 'utf8'));
  const inventory = loadInventory(manifest);
  const seenPackages = new Set();
  const seenSlugs = new Set();
  let count = 0;
  for (const pkg of manifest.packages) {
    if (seenPackages.has(pkg.name)) fail(`duplicate package ${pkg.name}`);
    seenPackages.add(pkg.name);
    const overviewFile = path.join(COMPONENTS_DIR, `${pkg.overview}.md`);
    if (!fs.existsSync(overviewFile)) fail(`overview page missing: ${pkg.overview}.md`);
    const pkgInventory = inventory.get(`github.com/amuluze/kite/ui/${pkg.name}`);
    if (!pkgInventory) fail(`package not in apidump inventory: ${pkg.name}`);
    if (!Array.isArray(pkg.description) && !pkg.description) fail(`package description missing: ${pkg.name}`);
    for (const comp of pkg.components) {
      if (seenSlugs.has(comp.slug)) fail(`duplicate component slug ${comp.slug}`);
      seenSlugs.add(comp.slug);
      if (!fs.existsSync(path.join(REPO_ROOT, comp.source))) fail(`source file missing: ${comp.source}`);
      const file = path.join(COMPONENTS_DIR, `${comp.slug}.md`);
      fs.writeFileSync(file, buildComponentPage(pkg, comp, pkgInventory));
      count++;
    }
  }
  updateSidebar(manifest);
  updateCatalog(manifest);
  console.log(`已生成 ${count} 个可选组件页并同步 sidebar/components.mdx`);
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) main();
