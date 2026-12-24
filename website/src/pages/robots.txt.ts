import type { APIRoute } from 'astro';

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL(process.env.KITE_SITE_URL || 'http://localhost:4321');
  const sitemapURL = new URL('/sitemap.xml', base).href;
  return new Response(`User-agent: *\nAllow: /\nSitemap: ${sitemapURL}\n`, {
    status: 200,
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
};
