#!/usr/bin/env node
// Scans the built Starlight site for broken internal href/src references and #fragments.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const DEFAULT_DIST = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const EXTERNAL = /^(?:[a-z][a-z0-9+.-]*:|\/\/)/i;

function walk(dir) {
  const out = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walk(p));
    else out.push(p);
  }
  return out;
}

function decodeHtmlEntities(value) {
  return value
    .replace(/&#x([0-9a-f]+);?/gi, (_, hex) => String.fromCodePoint(parseInt(hex, 16)))
    .replace(/&#(\d+);?/g, (_, dec) => String.fromCodePoint(Number(dec)))
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&amp;/g, '&');
}

function safeDecode(value) {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}

function collectIds(html) {
  const ids = new Set();
  for (const match of html.matchAll(/\bid="([^"]+)"/g)) {
    const id = decodeHtmlEntities(match[1]);
    ids.add(id);
    ids.add(safeDecode(id));
  }
  return ids;
}

export function checkLinks(distDir) {
  if (!fs.existsSync(distDir)) {
    throw new Error(`构建目录不存在：${distDir}（请先运行 build）`);
  }
  const pages = walk(distDir).filter((file) => file.endsWith('.html'));
  const missing = [];
  const missingAnchors = [];
  const idCache = new Map();
  let total = 0;

  for (const page of pages) {
    const source = fs.readFileSync(page, 'utf8');
    for (const match of source.matchAll(/\b(?:href|src)="([^"]*)"/g)) {
      const raw = match[1].trim();
      if (!raw || EXTERNAL.test(raw)) continue;
      total++;
      const hashIndex = raw.indexOf('#');
      const fragment = hashIndex >= 0 ? safeDecode(raw.slice(hashIndex + 1)) : '';
      const withoutHash = hashIndex >= 0 ? raw.slice(0, hashIndex) : raw;
      const url = withoutHash.replace(/\?.*$/, '');

      let target;
      if (!url) {
        target = page;
      } else {
        const decoded = safeDecode(url);
        target = decoded.startsWith('/')
          ? path.join(distDir, decoded)
          : path.resolve(path.dirname(page), decoded);
        if (fs.existsSync(target) && fs.statSync(target).isDirectory()) {
          target = path.join(target, 'index.html');
        }
      }

      if (!fs.existsSync(target)) {
        missing.push({ page: path.relative(distDir, page), url: raw });
        continue;
      }

      if (fragment && target.endsWith('.html')) {
        if (!idCache.has(target)) {
          idCache.set(target, collectIds(fs.readFileSync(target, 'utf8')));
        }
        if (!idCache.get(target).has(fragment)) {
          missingAnchors.push({ page: path.relative(distDir, page), url: raw });
        }
      }
    }
  }
  return { pages: pages.length, total, missing, missingAnchors };
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  const distDir = process.argv[2] ? path.resolve(process.argv[2]) : DEFAULT_DIST;
  try {
    const { pages, total, missing, missingAnchors } = checkLinks(distDir);
    if (missing.length > 0 || missingAnchors.length > 0) {
      console.error(
        `站内链接扫描失败：${missing.length} 个缺失路径、${missingAnchors.length} 个无效锚点（检查了 ${total} 个 href/src）`,
      );
      for (const item of missing) console.error(`  ${item.page}: ${item.url}`);
      for (const item of missingAnchors) console.error(`  ${item.page}: ${item.url}（锚点不存在）`);
      process.exitCode = 1;
    } else {
      console.log(`站内链接扫描通过：${pages} 个页面，${total} 个 href/src（含锚点校验），0 缺失`);
    }
  } catch (err) {
    console.error(err.message);
    process.exitCode = 1;
  }
}
