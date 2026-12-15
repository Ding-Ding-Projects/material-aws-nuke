#!/usr/bin/env node
// Makes the PDF edition of the website from the printable edition page (site/print.html):
// phone-size pages, a clickable table of contents and working links inside the document.
// Meant for the release build, which attaches the PDF to the release.
//
// Needs Playwright with Chromium:  npm i -D playwright && npx playwright install chromium
// Run from the repository root:     python3 site/tools/build.py && node site/tools/print_pdf.mjs [out.pdf] [phone|paper]
import { createServer } from 'node:http';
import { readFile, stat } from 'node:fs/promises';
import { extname, join, resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..');
const SITE = join(ROOT, 'site');
const out = resolve(process.argv[2] || 'material-aws-nuke-website.pdf');
const size = process.argv[3] === 'paper' ? 'paper' : 'phone';
const { chromium } = await import('playwright');

const TYPES = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
const srv = await new Promise((ok) => {
  const s = createServer(async (req, res) => {
    const path = decodeURIComponent(new URL(req.url, 'http://x').pathname).replace(/^\/+/, '') || 'index.html';
    if (path.includes('..')) { res.writeHead(400).end(); return; }
    try { res.writeHead(200, { 'content-type': TYPES[extname(path)] || 'application/octet-stream' }).end(await readFile(join(SITE, path))); }
    catch { res.writeHead(404).end(); }
  }).listen(0, '127.0.0.1', () => ok(s));
});
const browser = await chromium.launch();
try {
  const ctx = await browser.newContext({ reducedMotion: 'reduce' });
  await ctx.addInitScript((sz) => { localStorage.setItem('man-site', JSON.stringify({ printSize: sz, toured: { print: true } })); }, size);
  const page = await ctx.newPage();
  await page.goto(`http://127.0.0.1:${srv.address().port}/print.html`, { waitUntil: 'networkidle' });
  await page.waitForSelector('[data-printtypes] .typegrp', { timeout: 15000 });
  await page.evaluate(() => document.fonts.ready);
  const fonts = await page.evaluate(() => document.documentElement.dataset.fonts || 'unchecked');
  await page.emulateMedia({ media: 'print' });
  await page.pdf({ path: out, preferCSSPageSize: true, printBackground: true, outline: true, tagged: true });
  console.log(`wrote ${out} (${(await stat(out)).size} bytes, ${size} pages, fonts ${fonts})`);
} finally { await browser.close(); srv.close(); }
