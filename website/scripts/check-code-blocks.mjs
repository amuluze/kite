#!/usr/bin/env node
// G6: compile every non-no-compile ```go code block in the documentation site
// inside a temporary module via internal/tools/docblockwrap (AST wrapper) and a single
// `go build ./...`. Blocks marked ```go no-compile <reason> must carry a non-empty
// reason and are counted and listed in the gate summary.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
export const DEFAULT_WEBSITE_DIR = path.resolve(SCRIPT_DIR, '..');
export const DEFAULT_REPO_ROOT = path.resolve(DEFAULT_WEBSITE_DIR, '..');

function walkDocs(dir) {
  if (!fs.existsSync(dir)) return [];
  const out = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walkDocs(p));
    else if (/\.mdx?$/.test(entry.name)) out.push(p);
  }
  return out.sort();
}

export function extractGoBlocksFromFiles(files) {
  const compilable = [];
  const noCompile = [];
  const errors = [];
  for (const { path: label, text } of files) {
    const lines = text.split(/\r?\n/);
    let i = 0;
    while (i < lines.length) {
      const m = lines[i].match(/^```go(?:\s+(.*))?\s*$/);
      if (!m) {
        i++;
        continue;
      }
      const startLine = i + 1; // 1-based fence line
      const info = (m[1] ?? '').trim();
      i++;
      const body = [];
      let closed = false;
      while (i < lines.length) {
        if (/^```\s*$/.test(lines[i])) {
          closed = true;
          i++;
          break;
        }
        body.push(lines[i]);
        i++;
      }
      const code = body.join('\n');
      if (!closed) {
        errors.push(`${label}:${startLine}: go 代码块围栏未闭合`);
        break;
      }
      const tokens = info ? info.split(/\s+/) : [];
      if (tokens.includes('no-compile')) {
        const ncIndex = tokens.indexOf('no-compile');
        const reason = tokens.slice(ncIndex + 1).join(' ').trim();
        if (!reason) {
          errors.push(`${label}:${startLine}: 标注 no-compile 的代码块必须在围栏信息串中给出非空原因（如 \`\`\`go no-compile 原因说明）`);
        }
        if (!code.trim()) {
          errors.push(`${label}:${startLine}: no-compile 代码块内容不能为空`);
        }
        noCompile.push({ file: label, line: startLine, reason, code });
      } else {
        compilable.push({ id: `blk_${compilable.length + 1}`, file: label, line: startLine, code });
      }
    }
  }
  return { compilable, noCompile, errors };
}

export function loadDocFilesForBlocks(websiteDir) {
  const contentDir = path.join(websiteDir, 'src', 'content', 'docs');
  return walkDocs(contentDir).map((file) => ({
    path: path.relative(path.resolve(websiteDir, '..'), file),
    text: fs.readFileSync(file, 'utf8'),
  }));
}

export function runGoCodeBlockGate({
  repoRoot = DEFAULT_REPO_ROOT,
  websiteDir = DEFAULT_WEBSITE_DIR,
} = {}) {
  const files = loadDocFilesForBlocks(websiteDir);
  const extracted = extractGoBlocksFromFiles(files);
  const errors = [...extracted.errors];
  const stats = {
    total: extracted.compilable.length + extracted.noCompile.length,
    compiled: 0,
    noCompile: extracted.noCompile.length,
    noCompileList: extracted.noCompile.map((b) => `${b.file}:${b.line}（${b.reason || '缺少原因'}）`),
  };
  if (errors.length > 0 || extracted.compilable.length === 0) {
    return { errors, stats };
  }

  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-doc-blocks-'));
  try {
    const blocksDir = path.join(tmp, 'blocks');
    fs.mkdirSync(blocksDir, { recursive: true });
    const goMod = [
      'module example.com/kite-doc-blocks',
      '',
      'go 1.25',
      '',
      'require github.com/amuluze/kite v0.0.0',
      '',
      `replace github.com/amuluze/kite => ${repoRoot}`,
      '',
    ].join('\n');
    fs.writeFileSync(path.join(tmp, 'go.mod'), goMod, 'utf8');

    const env = {
      ...process.env,
      CGO_ENABLED: '0',
      GOFLAGS: '-mod=mod',
      GOWORK: 'off',
    };

    let wrapStdout;
    try {
      wrapStdout = execFileSync('go', ['run', './internal/tools/docblockwrap', '-out', blocksDir], {
        cwd: repoRoot,
        env,
        input: JSON.stringify(extracted.compilable),
        encoding: 'utf8',
        maxBuffer: 32 * 1024 * 1024,
      });
    } catch (err) {
      errors.push(`代码块 AST 包装工具执行失败：${err.message}\n${err.stderr || ''}`);
      return { errors, stats };
    }

    let mapping;
    try {
      mapping = JSON.parse(wrapStdout);
    } catch (err) {
      errors.push(`docblockwrap 输出不是有效 JSON：${err.message}`);
      return { errors, stats };
    }

    const dirToBlock = new Map();
    for (const m of mapping) {
      if (m.error || !m.dir) {
        errors.push(`${m.file}:${m.line}: 代码块包装失败：${m.error || '未生成文件'}`);
      } else {
        dirToBlock.set(m.dir, m);
      }
    }

    let buildStderr = '';
    let buildFailed = false;
    try {
      execFileSync('go', ['build', './blocks/...'], {
        cwd: tmp,
        env,
        encoding: 'utf8',
        stdio: ['ignore', 'pipe', 'pipe'],
        maxBuffer: 32 * 1024 * 1024,
      });
    } catch (err) {
      buildFailed = true;
      buildStderr = `${err.stdout || ''}\n${err.stderr || ''}`;
    }

    const errorById = new Map();
    for (const rawLine of buildStderr.split('\n')) {
      const mm = rawLine.match(/^([^:]+\.go):(\d+):(\d+):\s+(.+)$/);
      if (!mm) continue;
      const parts = mm[1].split(/[\\/]/);
      const id = parts.find((p) => dirToBlock.has(p));
      if (!id) continue;
      if (!errorById.has(id)) errorById.set(id, []);
      errorById.get(id).push(mm[4]);
    }

    for (const [dir, b] of dirToBlock) {
      const errs = errorById.get(dir);
      if (errs && errs.length > 0) {
        errors.push(`${b.file}:${b.line}: Go 代码块编译失败：\n    ${errs.slice(0, 6).join('\n    ')}`);
      } else {
        stats.compiled++;
      }
    }
    if (buildFailed && errorById.size === 0 && stats.compiled !== extracted.compilable.length) {
      errors.push(`文档代码块 go build 失败但未解析到具体块位置：\n${buildStderr.slice(0, 2000)}`);
    }
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
  return { errors, stats };
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  const { errors, stats } = runGoCodeBlockGate();
  if (errors.length > 0) {
    console.error(`文档 Go 代码块编译门禁失败：${errors.length} 个问题`);
    for (const e of errors) console.error(`  - ${e}`);
    process.exitCode = 1;
  } else {
    console.log(
      `文档 Go 代码块编译通过：共 ${stats.total} 段，编译通过 ${stats.compiled} 段，` +
        `no-compile ${stats.noCompile} 段（均已注明原因）：`,
    );
    for (const item of stats.noCompileList) console.log(`  - ${item}`);
  }
}
