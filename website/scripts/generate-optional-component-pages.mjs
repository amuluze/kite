#!/usr/bin/env node
// Generates the independent optional-component pages and their sidebar/catalog
// entries from website/scripts/optional-components.json. Each page carries a
// compile-checked minimal constructor example plus the full API surface reached
// through the constructors: struct field tables with GoDoc comments, referenced
// package types and their methods. Run whenever the optional component manifest
// changes; check-docs validates the manifest and generated coverage.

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

function docCell(text) {
  return mdCell(text)
    .replace(/`/g, '')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/\{/g, '&#123;')
    .replace(/\}/g, '&#125;');
}

function frontmatterString(text) {
  return JSON.stringify(text);
}

// splitParams splits a Go parameter list on top-level commas and expands the
// grouped form `width, ratio float64` into two typed parameters.
function splitParams(paramText) {
  const parts = [];
  let depth = 0;
  let cur = '';
  for (const ch of paramText) {
    if ('([{'.includes(ch)) depth++;
    if (')]}'.includes(ch)) depth--;
    if (ch === ',' && depth === 0) {
      if (cur.trim()) parts.push(cur.trim());
      cur = '';
    } else {
      cur += ch;
    }
  }
  if (cur.trim()) parts.push(cur.trim());

  const params = [];
  let pending = [];
  for (const part of parts) {
    const sp = part.search(/\s/);
    if (sp < 0) {
      pending.push(part);
      continue;
    }
    const name = part.slice(0, sp).trim();
    const type = part.slice(sp + 1).trim();
    for (const pn of pending) params.push({ name: pn, type });
    pending = [];
    params.push({ name, type });
  }
  for (const pn of pending) params.push({ name: pn, type: '' });
  return params;
}

// parseSignature extracts the generic constraint clause, typed parameters and
// return type text from an apidump function signature.
function parseSignature(signature) {
  const s = String(signature ?? '').trim();
  const head = s.match(/^func\s+(?:\([^)]*\)\s*)?([A-Za-z0-9_]+)/);
  if (!head) return null;
  let i = head[0].length;
  while (i < s.length && s[i] === ' ') i++;
  let generic = '';
  if (s[i] === '[') {
    let depth = 0;
    const start = i + 1;
    for (; i < s.length; i++) {
      if (s[i] === '[') depth++;
      else if (s[i] === ']') {
        depth--;
        if (depth === 0) {
          generic = s.slice(start, i);
          i++;
          break;
        }
      }
    }
  }
  while (i < s.length && s[i] === ' ') i++;
  if (s[i] !== '(') return null;
  let depth = 0;
  const start = i + 1;
  let end = -1;
  for (; i < s.length; i++) {
    if (s[i] === '(') depth++;
    else if (s[i] === ')') {
      depth--;
      if (depth === 0) {
        end = i;
        break;
      }
    }
  }
  if (end < 0) return null;
  return {
    name: head[1],
    generic,
    params: splitParams(s.slice(start, end)),
    returns: s.slice(end + 1).trim(),
  };
}

const RESERVED_IDENTS = new Set(['ui', 'time', 'func', 'type', 'var', 'map', 'chan', 'range', 'select', 'go', 'defer', 'return']);

function uniqueIdent(base, used, fallback) {
  let name = /^[a-z][A-Za-z0-9_]*$/.test(base || '') && !RESERVED_IDENTS.has(base) ? base : fallback;
  if (!used.has(name)) {
    used.add(name);
    return name;
  }
  let n = 2;
  while (used.has(`${name}${n}`)) n++;
  const next = `${name}${n}`;
  used.add(next);
  return next;
}

// buildConstructorExample renders one compile-checked Go block. Parameters are
// synthesized from their declared types; variadic option parameters are omitted
// so the snippet exercises the zero-value constructor call.
function buildConstructorExample(pkg, fn, typesByName) {
  const parsed = parseSignature(fn.signature);
  if (!parsed) return null;
  const pkgPath = `github.com/amuluze/kite/ui/${pkg.name}`;
  const alias = pkg.name;
  const imports = new Set([pkgPath]);
  const pre = [];
  const used = new Set();
  const args = [];

  const addUi = () => imports.add('github.com/amuluze/kite/ui');

  const signalExpr = (typeText) => {
    addUi();
    const inner = typeText.slice(typeText.indexOf('[') + 1, typeText.lastIndexOf(']')).trim();
    if (inner === 'string') return 'ui.NewSignal("")';
    if (inner === 'bool') return 'ui.NewSignal(false)';
    if (inner === 'float64') return 'ui.NewSignal(0.0)';
    if (inner === 'int' || inner === 'V') return 'ui.NewSignal(0)';
    if (inner === 'time.Time') {
      imports.add('time');
      return 'ui.NewSignal(time.Time{})';
    }
    if (inner === 'ui.Color') return 'ui.NewSignal(ui.RGB(0, 0, 0))';
    if (inner.startsWith('[]')) return `ui.NewSignalFunc(${inner}{}, nil)`;
    return null;
  };

  const argFor = (param) => {
    const type = (param.type || '').trim();
    if (type.startsWith('...')) return { omit: true };
    if (type.startsWith('*ui.Signal[')) {
      const expr = signalExpr(type);
      if (!expr) return { error: `unsupported signal type ${type}` };
      const name = uniqueIdent(param.name, used, 'value');
      pre.push(`${name} := ${expr}`);
      return { arg: name };
    }
    if (type === 'string') return { arg: '""' };
    if (type === 'bool') return { arg: 'false' };
    if (type === 'int') return { arg: '0' };
    if (type === 'float64') return { arg: '0' };
    if (type === 'V') {
      if (parsed.generic.includes('StringValue')) return { arg: '""' };
      if (parsed.generic.includes('NumberValue') || parsed.generic.includes('~int')) return { arg: '0' };
      return { arg: '""' };
    }
    if (type === 'ui.Color') {
      addUi();
      return { arg: 'ui.RGB(0, 0, 0)' };
    }
    if (type === 'time.Time') {
      imports.add('time');
      return { arg: 'time.Time{}' };
    }
    if (type === 'func()') return { arg: 'func() {}' };
    if (type === 'func() *ui.Node') {
      addUi();
      return { arg: 'func() *ui.Node { return ui.Text("") }' };
    }
    if (type === '*ui.Node') {
      addUi();
      return { arg: 'ui.Text("")' };
    }
    if (type.startsWith('[]')) {
      const elem = type.slice(2).trim();
      if (elem === 'string') return { arg: '[]string{}' };
      if (elem === 'float64') return { arg: '[]float64{}' };
      if (elem === 'int') return { arg: '[]int{}' };
      if (typesByName.has(elem)) return { arg: `[]${alias}.${elem}{}` };
      if (elem.startsWith('ui.')) {
        addUi();
        return { arg: `[]${elem}{}` };
      }
      return { arg: 'nil' };
    }
    const local = typesByName.get(type);
    if (local) {
      if (local.kind === 'struct') return { arg: `${alias}.${type}{}` };
      if (local.kind === 'interface') return { arg: 'nil' };
      return { arg: `${alias}.${type}(0)` };
    }
    return { error: `unsupported parameter type ${type}` };
  };

  for (const param of parsed.params) {
    const result = argFor(param);
    if (result.omit) continue;
    if (result.error) {
      throw new Error(`${alias}.${fn.name}: ${result.error} (signature: ${fn.signature})`);
    }
    args.push(result.arg);
  }

  const nodeReturn = /^\*ui\.Node\b/.test(parsed.returns);
  if (nodeReturn) addUi();

  const lines = ['```go'];
  const importPaths = [...imports].sort((a, b) => {
    const as = a.includes('.') ? 1 : 0;
    const bs = b.includes('.') ? 1 : 0;
    return as - bs || a.localeCompare(b);
  });
  if (importPaths.length === 1) {
    lines.push(`import "${importPaths[0]}"`);
  } else {
    lines.push('import (');
    for (const p of importPaths) lines.push(`\t"${p}"`);
    lines.push(')');
  }
  lines.push('');
  if (pre.length > 0) {
    lines.push(...pre, '');
  }
  const call = `${alias}.${fn.name}(${args.join(', ')})`;
  if (nodeReturn) {
    lines.push('ui.Column().Children(func() {');
    lines.push(`\t${call}`);
    lines.push('})');
  } else {
    lines.push(`_ = ${call}`);
  }
  lines.push('```');
  return lines;
}

function fieldsForType(pkgInventory, typeName) {
  const fields = (pkgInventory?.fields || []).filter((f) => f.type_name === typeName);
  if (fields.some((f) => typeof f.order === 'number' && f.order > 0)) {
    fields.sort((a, b) => (a.order || 0) - (b.order || 0) || String(a.field_name).localeCompare(String(b.field_name)));
  }
  return fields;
}

function fieldTypeText(field) {
  const name = String(field.field_name || '');
  const decl = String(field.decl || '').trim();
  if (decl === name) return name;
  if (decl.startsWith(name)) return decl.slice(name.length).trim();
  return decl;
}

// collectReferencedTypes walks constructor signatures and then the fields and
// methods of every local package type they mention, preserving discovery order.
function collectReferencedTypes(functions, pkgInventory) {
  const typesByName = new Map((pkgInventory?.types || []).map((t) => [t.name, t]));
  const methodsByType = new Map();
  for (const m of pkgInventory?.methods || []) {
    if (!methodsByType.has(m.recv_base)) methodsByType.set(m.recv_base, []);
    methodsByType.get(m.recv_base).push(m);
  }
  const ordered = [];
  const seen = new Set();
  const visitText = (text) => {
    const found = [];
    for (const m of String(text || '').matchAll(/\b([A-Z][A-Za-z0-9_]*)\b/g)) {
      const name = m[1];
      if (!typesByName.has(name) || seen.has(name)) continue;
      seen.add(name);
      found.push(name);
      ordered.push(name);
    }
    return found;
  };
  const queue = [];
  for (const fn of functions) queue.push(...visitText(fn.signature));
  while (queue.length > 0) {
    const name = queue.shift();
    const info = typesByName.get(name);
    if (!info) continue;
    if (info.kind === 'struct') queue.push(...visitText(info.struct_body || ''));
    for (const m of methodsByType.get(name) || []) queue.push(...visitText(m.signature));
  }
  return { ordered, typesByName, methodsByType };
}

function appendMethodTable(out, methods) {
  if (methods.length === 0) return;
  out.push('#### 方法', '', '| 方法 | 签名 | 说明 |', '| --- | --- | --- |');
  for (const m of methods) {
    out.push(`| \`${m.name}\` | \`${mdCell(m.signature)}\` | ${m.doc ? docCell(m.doc) : '—'} |`);
  }
  out.push('');
}

function buildAPISection(constructors, pkgInventory) {
  const out = ['## API', ''];
  out.push('### 构造器', '', '| 符号 | 签名 | 说明 |', '| --- | --- | --- |');
  for (const { name, fn } of constructors) {
    out.push(`| \`${name}\` | \`${mdCell(fn.signature)}\` | ${fn.doc ? docCell(fn.doc) : '—'} |`);
  }
  out.push('');

  const { ordered, typesByName, methodsByType } = collectReferencedTypes(
    constructors.map((row) => row.fn),
    pkgInventory,
  );
  for (const typeName of ordered) {
    const info = typesByName.get(typeName);
    out.push(`### \`${typeName}\``, '');
    if (info.doc) out.push(docCell(info.doc), '');
    const methods = methodsByType.get(typeName) || [];
    if (info.kind === 'struct') {
      const fields = fieldsForType(pkgInventory, typeName);
      if (fields.length > 0) {
        out.push('#### 字段', '', '| 字段 | 类型 | 说明 |', '| --- | --- | --- |');
        for (const f of fields) {
          out.push(`| \`${f.field_name}\` | \`${mdCell(fieldTypeText(f))}\` | ${f.doc ? docCell(f.doc) : '—'} |`);
        }
        out.push('');
      }
      appendMethodTable(out, methods);
    } else {
      out.push('| 符号 | 类型声明 | 说明 |', '| --- | --- | --- |');
      out.push(`| \`${info.name}\` | \`${mdCell(info.signature)}\` | ${info.doc ? docCell(info.doc) : '—'} |`, '');
      appendMethodTable(out, methods);
    }
  }
  return out;
}

function componentTitle(comp) {
  return `${comp.constructors[0]}${comp.zh ? ` ${comp.zh}` : ''}`;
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
  const title = componentTitle(comp);
  const description = `${pkg.title}可选组件 ${title}。`;
  const typesByName = new Map((pkgInventory?.types ?? []).map((t) => [t.name, t]));
  const out = [];
  out.push('---');
  out.push(`title: ${frontmatterString(title)}`);
  out.push(`description: ${frontmatterString(description)}`);
  out.push('---', '');
  out.push(
    `\`${names.join('` / `')}\` 来自可选组件包 \`github.com/amuluze/kite/ui/${pkg.name}\`，需显式 import 后才参与构建；${pkg.stable ? '导出符号已纳入 G8 稳定面。' : '导出符号在稳定化前标 `Experimental:`。'}`,
    '',
  );
  out.push(`[页面 API 源码（${comp.source}）](https://github.com/amuluze/kite/blob/main/${comp.source})`, '');
  out.push('## 示例', '');
  const customExample = typeof comp.example === 'string' && comp.example.trim() ? comp.example.trim() : '';
  if (customExample) {
    out.push(
      `以下为可编译的使用示例；完整组件组合与交互边界以 [${pkg.title}概览](/components/${pkg.overview}/) 与源码测试为准。`,
      '',
      '```go',
      ...customExample.split('\n'),
      '```',
      '',
    );
  } else {
    out.push(
      `以下为可直接编译的最小构造示例（选项取零值，仅用于核对导入路径、构造器调用与选项类型）；完整组合与交互示例见 [${pkg.title}概览](/components/${pkg.overview}/) 的「示例」一节，行为与键盘边界以包概览和源码测试为准。`,
      '',
    );
    for (const row of rows) {
      if (rows.length > 1) out.push(`### \`${row.name}\``, '');
      const example = buildConstructorExample(pkg, row.fn, typesByName);
      if (example) {
        out.push(...example, '');
      } else {
        out.push('```go', `import "github.com/amuluze/kite/ui/${pkg.name}"`, '', `_ = ${pkg.name}.${row.name}`, '```', '');
      }
    }
  }
  out.push(...buildAPISection(rows, pkgInventory));
  out.push('## 相关组件', '');
  out.push(`- [${pkg.title}概览](/components/${pkg.overview}/)`);
  for (const sibling of pkg.components) {
    if (sibling.slug === comp.slug) continue;
    const label = `${sibling.constructors.join(' / ')}${sibling.zh ? ` ${sibling.zh}` : ''}`;
    out.push(`- [${label}](/components/${sibling.slug}/)`);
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
      const title = componentTitle(comp).replace(/"/g, '&quot;');
      const desc = `${pkg.title}可选组件：${comp.constructors.join(' / ')}。`;
      lines.push(
        `  <LinkCard title="${title}" href="/components/${comp.slug}/" description={${JSON.stringify(desc)}} />`,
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
