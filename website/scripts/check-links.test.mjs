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

test('resolves internal routes, directory indexes, anchors and assets', () => {
  const dir = fixture({
    'index.html':
      '<a href="/guide/">g</a><a href="https://example.com">e</a><img src="/img/a.png"><a href="#top">t</a>' +
      '<h2 id="top">Top</h2><a href="/guide/#%E5%B8%83%E5%B1%80">布局</a><a href="/guide/?x=1#api">api</a>',
    'guide/index.html': '<h1 id="api">API</h1><h2 id="布局">布局</h2><a href="/">home</a>',
    'img/a.png': '',
  });
  try {
    const result = checkLinks(dir);
    assert.equal(result.pages, 2);
    assert.equal(result.total, 6);
    assert.deepEqual(result.missing, []);
    assert.deepEqual(result.missingAnchors, []);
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
    assert.deepEqual(result.missingAnchors, []);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test('reports broken same-page, cross-page and directory-index anchors', () => {
  const dir = fixture({
    'index.html':
      '<a href="#missing">a</a><a href="/guide/#nope">b</a><a href="/guide/">ok</a><a href="missing-anchor.html#x">c</a>',
    'guide/index.html': '<h2 id="real">Real</h2>',
  });
  try {
    const result = checkLinks(dir);
    assert.deepEqual(result.missing, [{ page: 'index.html', url: 'missing-anchor.html#x' }]);
    assert.deepEqual(result.missingAnchors, [
      { page: 'index.html', url: '#missing' },
      { page: 'index.html', url: '/guide/#nope' },
    ]);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
