import assert from 'node:assert/strict';
import test from 'node:test';
import { validateSitemapArtifacts } from './check-sitemap.mjs';

const okXml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${Array.from({ length: 41 }, (_, i) => `<url><loc>https://docs.example.com/p${i}/</loc></url>`).join('\n')}
<url><loc>https://docs.example.com/docs/getting-started/</loc></url>
</urlset>`;
const okRobots = 'User-agent: *\nAllow: /\nSitemap: https://docs.example.com/sitemap.xml\n';

test('sitemap/robots validator accepts valid sitemap and rejects bad artifacts', () => {
  assert.deepEqual(validateSitemapArtifacts(okXml, okRobots).errors, []);
  assert.ok(validateSitemapArtifacts('<urlset></urlset>', okRobots).errors.length > 0);
  assert.ok(validateSitemapArtifacts(okXml.replace(/<loc>https:\/\//g, '<loc>relative/'), okRobots).errors.length > 0);
  assert.ok(validateSitemapArtifacts(okXml, 'User-agent: *\n').errors.length > 0);
});
