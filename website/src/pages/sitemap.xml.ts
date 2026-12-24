import fs from 'node:fs';
import path from 'node:path';
import type { APIRoute } from 'astro';

function escapeXml(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function collectRoutes(contentDir: string): string[] {
  const routes: string[] = [];
  function walk(dir: string) {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        walk(full);
        continue;
      }
      if (!entry.name.endsWith('.md') && !entry.name.endsWith('.mdx')) continue;
      const raw = fs.readFileSync(full, 'utf8');
      if (/^draft:\s*true\s*$/m.test(raw.split('---').slice(0, 2).join('---'))) continue;
      const rel = path.relative(contentDir, full).replace(/\\/g, '/');
      let slug = rel.replace(/\.mdx?$/, '');
      if (slug === '404') continue;
      if (slug === 'index' || slug.endsWith('/index')) {
        slug = slug === 'index' ? '' : slug.slice(0, -'/index'.length);
      }
      routes.push(slug === '' ? '/' : `/${slug}/`);
    }
  }
  walk(contentDir);
  routes.sort();
  return routes;
}

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL(process.env.KITE_SITE_URL || 'http://localhost:4321');
  const contentDir = path.join(process.cwd(), 'src', 'content', 'docs');
  const routes = collectRoutes(contentDir);
  const urls = routes
    .map((r) => `  <url><loc>${escapeXml(new URL(r, base).href)}</loc></url>`)
    .join('\n');
  const xml = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`;
  return new Response(xml, {
    status: 200,
    headers: { 'Content-Type': 'application/xml; charset=utf-8' },
  });
};
