#!/usr/bin/env node
// Validates built sitemap.xml and robots.txt artifacts produced by astro build.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
const DEFAULT_DIST = path.resolve(SCRIPT_DIR, '..', 'dist');

export function validateSitemapArtifacts(sitemapXml, robotsTxt, minUrls = 40) {
  const errors = [];
  if (typeof sitemapXml !== 'string' || !sitemapXml.includes('<urlset') || !sitemapXml.includes('sitemaps.org/schemas/sitemap/0.9')) {
    errors.push('sitemap.xml 缺少合法 <urlset> 根与 sitemap 命名空间');
  }
  const locs = [...(sitemapXml || '').matchAll(/<loc>([^<]+)<\/loc>/g)].map((m) => m[1]);
  if (locs.length < minUrls) {
    errors.push(`sitemap.xml URL 数量过少：${locs.length} < ${minUrls}`);
  }
  for (const loc of locs) {
    if (!/^https?:\/\//.test(loc)) {
      errors.push(`sitemap.xml 含非绝对 http(s) URL：${loc}`);
    }
  }
  if (!locs.some((u) => u.endsWith('/docs/getting-started/'))) {
    errors.push('sitemap.xml 缺少 /docs/getting-started/ 页面');
  }
  if (typeof robotsTxt !== 'string' || !robotsTxt.includes('User-agent: *') || !robotsTxt.includes('Sitemap:')) {
    errors.push('robots.txt 缺少 User-agent 或 Sitemap 指令');
  } else {
    const m = robotsTxt.match(/^Sitemap:\s*(\S+)$/m);
    if (!m || !/^https?:\/\//.test(m[1])) {
      errors.push('robots.txt Sitemap 地址不是绝对 URL');
    }
  }
  return { errors, count: locs.length };
}

const invoked = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invoked) {
  const sitemapPath = path.join(DEFAULT_DIST, 'sitemap.xml');
  const robotsPath = path.join(DEFAULT_DIST, 'robots.txt');
  if (!fs.existsSync(sitemapPath) || !fs.existsSync(robotsPath)) {
    console.error('缺少构建产物 sitemap.xml 或 robots.txt（需先 astro build）');
    process.exitCode = 1;
  } else {
    const { errors, count } = validateSitemapArtifacts(
      fs.readFileSync(sitemapPath, 'utf8'),
      fs.readFileSync(robotsPath, 'utf8'),
    );
    if (errors.length > 0) {
      console.error(`sitemap/robots 校验失败：${errors.length} 个问题`);
      for (const e of errors) console.error(`  - ${e}`);
      process.exitCode = 1;
    } else {
      console.log(`sitemap/robots 校验通过：sitemap.xml 含 ${count} 个绝对 URL，robots.txt 声明 Sitemap 地址`);
    }
  }
}
