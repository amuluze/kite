import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { extractGoBlocksFromFiles, runGoCodeBlockGate } from './check-code-blocks.mjs';

test('extractGoBlocksFromFiles separates compilable and no-compile with required reasons', () => {
  const files = [
    {
      path: 'docs/a.md',
      text: '---\ntitle: A\ndescription: A\n---\n\n```go\nui.Text("hi")\n```\n\n```go no-compile 省略外部上下文变量\nw.foo()\n```\n',
    },
    {
      path: 'docs/b.md',
      text: '```go no-compile\nx := 1\n```\n',
    },
  ];
  const r = extractGoBlocksFromFiles(files);
  assert.equal(r.compilable.length, 1);
  assert.equal(r.compilable[0].line, 6);
  assert.equal(r.noCompile.length, 2);
  assert.ok(r.errors.some((e) => e.includes('非空原因')));
});

test('check-code-blocks gate compiles valid blocks and rejects broken code blocks with source location', () => {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-cb-fixture-'));
  try {
    const docsDir = path.join(tmp, 'src', 'content', 'docs');
    fs.mkdirSync(docsDir, { recursive: true });
    fs.writeFileSync(
      path.join(docsDir, 'ok.md'),
      '```go\ncount := ui.NewSignal(0)\nui.Textf("%d", count)\n```\n\n```go no-compile 纯示意外部句柄\nhandle.DoThing()\n```\n',
    );
    const okRun = runGoCodeBlockGate({ repoRoot: path.resolve(import.meta.dirname, '../..'), websiteDir: tmp });
    assert.deepEqual(okRun.errors, []);
    assert.equal(okRun.stats.compiled, 1);
    assert.equal(okRun.stats.noCompile, 1);

    fs.writeFileSync(path.join(docsDir, 'bad.md'), '```go\nthisDoesNotExist(1, 2, 3)\n```\n');
    const badRun = runGoCodeBlockGate({ repoRoot: path.resolve(import.meta.dirname, '../..'), websiteDir: tmp });
    assert.ok(badRun.errors.some((e) => e.includes('bad.md:1') && e.includes('thisDoesNotExist')));
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
});
