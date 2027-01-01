#!/usr/bin/env node
// Deterministically generates the complete exported-symbol reference section and
// Experimental section in website/src/content/docs/api.mdx from internal/tools/apidump
// AST inventory (cross-checked with `go doc`). Run after changing public symbols:
//   node website/scripts/generate-api-reference.mjs

import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { DEFAULT_REPO_ROOT, DEFAULT_WEBSITE_DIR, loadAPISymbolInventory } from './check-docs.mjs';

export const BEGIN_API = '{/* BEGIN GENERATED API REFERENCE */}';
export const END_API = '{/* END GENERATED API REFERENCE */}';
export const BEGIN_EXP = '{/* BEGIN EXPERIMENTAL API */}';
export const END_EXP = '{/* END EXPERIMENTAL API */}';

function cleanDoc(s) {
  return (s || '').replace(/\|/g, '\\|').replace(/`/g, '').replace(/\s+/g, ' ').trim().replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/\{/g, '&#123;').replace(/\}/g, '&#125;');
}

function singleLineStructBody(body) {
  const lines = body.split('\n').map((l) => l.trim()).filter(Boolean);
  const header = lines[0]; // "type X struct {"
  const fields = lines.slice(1).filter((l) => l !== '}');
  return fields.length > 0 ? `${header} ${fields.join('; ')} }` : `${header} }`;
}

function buildReferenceMarkdown(inventory) {
  const out = [];
  for (const p of inventory.packages) {
    out.push(`### 包 \`${p.import_path}\``);
    out.push('');
    const plainTypes = p.types.filter((t) => t.kind !== 'struct' && !t.experimental);
    const structs = p.types.filter((t) => t.kind === 'struct' && !t.experimental);
    const funcs = p.funcs.filter((f) => !f.experimental);
    const methods = p.methods.filter((m) => !m.experimental);
    if (plainTypes.length + structs.length + funcs.length + methods.length === 0) {
      out.push('本包当前全部导出符号均在 GoDoc 首行标 `Experimental:`，单列于上方「实验区」，不进入 G8 稳定基线。');
      out.push('');
      continue;
    }
    if (plainTypes.length > 0) {
      out.push('#### 非 struct 类型');
      out.push('');
      out.push('| 符号 | 精确类型声明 | 说明 |');
      out.push('| --- | --- | --- |');
      for (const t of plainTypes) {
        out.push(`| \`${t.name}\` | \`${t.signature.replace(/\|/g, '\\|')}\` | ${cleanDoc(t.doc)} |`);
      }
      out.push('');
    }

    if (structs.length > 0) {
      out.push('#### struct 类型与全部导出字段（精确字段定义）');
      out.push('');
      for (const t of structs) {
        const span = singleLineStructBody(t.struct_body).replace(/\|/g, '\\|');
        const doc = cleanDoc(t.doc);
        out.push(`- **\`${t.name}\`**${doc ? ` — ${doc}` : ''}：\`${span}\``);
      }
      out.push('');
    }

    if (funcs.length > 0) {
      out.push('#### 顶层函数');
      out.push('');
      out.push('| 符号 | 精确签名 | 说明 |');
      out.push('| --- | --- | --- |');
      for (const f of funcs) {
        out.push(`| \`${f.name}\` | \`${f.signature.replace(/\|/g, '\\|')}\` | ${cleanDoc(f.doc)} |`);
      }
      out.push('');
    }

    if (methods.length > 0) {
      out.push('#### 方法（按接收者类型分组）');
      out.push('');
      let lastRecv = null;
      out.push('| 方法 | 精确签名 | 说明 |');
      out.push('| --- | --- | --- |');
      for (const m of methods) {
        if (m.recv_base !== lastRecv) {
          lastRecv = m.recv_base;
        }
        out.push(`| \`${m.recv_base}.${m.name}\` | \`${m.signature.replace(/\|/g, '\\|')}\` | ${cleanDoc(m.doc)} |`);
      }
      out.push('');
    }
  }
  return out.join('\n');
}

function buildExperimentalMarkdown(inventory) {
  const out = [];
  const expTypes = inventory.packages.flatMap((p) => p.types.filter((x) => x.experimental));
  const expFuncs = inventory.packages.flatMap((p) => p.funcs.filter((x) => x.experimental));
  const expMethods = inventory.packages.flatMap((p) => p.methods.filter((x) => x.experimental));
  if (expTypes.length + expFuncs.length + expMethods.length === 0) {
    out.push('当前版本**没有**在 GoDoc 首行以 `Experimental:` 标注的导出符号：全部公开导出符号均已纳入 G8 稳定冻结基线（规则见 [稳定性承诺与迁移](/docs/stability/)）。');
    out.push('');
    out.push('未来新增的实验性能力仍会在 GoDoc 首行标注 `Experimental:` 并由本页自动单列于此，不纳入 1.x 稳定签名承诺。');
    return out.join('\n');
  }
  out.push('以下导出符号在 GoDoc 首行以 `Experimental:` 标注，属于较低层或仍在演进的能力，**不纳入 1.0 稳定签名承诺**（冻结规则见 [稳定性承诺与迁移](/docs/stability/)）：');
  out.push('');
  out.push('| 包 | 符号 | 精确签名 | 说明 |');
  out.push('| --- | --- | --- | --- |');
  for (const p of inventory.packages) {
    for (const t of p.types.filter((x) => x.experimental)) {
      const sig = t.kind === 'struct' ? `\`${singleLineStructBody(t.struct_body)}\`` : `\`${t.signature}\``;
      out.push(`| \`${p.import_path}\` | \`${t.name}\` | ${sig} | ${cleanDoc(t.doc)} |`);
    }
    for (const f of p.funcs.filter((x) => x.experimental)) {
      out.push(`| \`${p.import_path}\` | \`${f.name}\` | \`${f.signature}\` | ${cleanDoc(f.doc)} |`);
    }
    for (const m of p.methods.filter((x) => x.experimental)) {
      out.push(`| \`${p.import_path}\` | \`${m.recv_base}.${m.name}\` | \`${m.signature}\` | ${cleanDoc(m.doc)} |`);
    }
  }
  return out.join('\n');
}

function replaceBetween(text, begin, end, body) {
  const i = text.indexOf(begin);
  const j = text.indexOf(end);
  if (i < 0 || j < 0 || j < i) {
    throw new Error(`api.mdx 缺少生成标记对：${begin} ... ${end}`);
  }
  return text.slice(0, i + begin.length) + '\n' + body.trim() + '\n' + text.slice(j);
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  const repoRoot = DEFAULT_REPO_ROOT;
  const apiPath = path.join(DEFAULT_WEBSITE_DIR, 'src', 'content', 'docs', 'api.mdx');
  const inv = loadAPISymbolInventory(repoRoot);
  let text = fs.readFileSync(apiPath, 'utf8');
  text = replaceBetween(text, BEGIN_API, END_API, buildReferenceMarkdown(inv));
  text = replaceBetween(text, BEGIN_EXP, END_EXP, buildExperimentalMarkdown(inv));
  fs.writeFileSync(apiPath, text, 'utf8');
  console.log('已生成 api.mdx 完整参考区与实验区。');
}
