import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import { checkLinks } from './check-links.mjs';

function fixture(files) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kite-links-'));
  for (const [name, content] of Object.entries(files)) {
    const file = path.join(dir, name);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, content);
  }
  return dir;
}

test('resolves internal routes, directory indexes and assets', () => {
  const dir = fixture({
    'index.html': '<a href="/guide/">g</a><a href="https://example.com">e</a><img src="/img/a.png"><a href="#top">t</a>',
    'guide/index.html': '<a href="/">home</a>',
    'img/a.png': '',
  });
  try {
    const result = checkLinks(dir);
    assert.equal(result.pages, 2);
    assert.equal(result.total, 3);
    assert.deepEqual(result.missing, []);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test('reports missing internal routes and relative assets', () => {
  const dir = fixture({
    'index.html': '<a href="/missing/">x</a><img src="./gone.png"><a href="https://example.com">e</a>',
  });
  try {
    const result = checkLinks(dir);
    assert.equal(result.total, 2);
    assert.deepEqual(result.missing, [
      { page: 'index.html', url: '/missing/' },
      { page: 'index.html', url: './gone.png' },
    ]);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
