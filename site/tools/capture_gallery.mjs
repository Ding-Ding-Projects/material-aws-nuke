#!/usr/bin/env node
// Takes real screenshots for the website gallery: every page of the built website, and every
// screen of the real app served by desktop/scripts/demo-server.js (a fake engine with made-up
// data, no AWS involved). Writes site/assets/gallery/*.png and site/assets/gallery/gallery.json,
// which the gallery page reads. Nothing is drawn by hand; review the pictures before publishing.
//
// Needs Playwright with Chromium:  npm i -D playwright && npx playwright install chromium
// Run from the repository root:     python3 site/tools/build.py && node site/tools/capture_gallery.mjs
import { createServer } from 'node:http';
import { spawn, execFileSync } from 'node:child_process';
import { readFile, mkdir, writeFile, readdir, rm } from 'node:fs/promises';
import { extname, join, resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..');
const SITE = join(ROOT, 'site');
const OUT = join(SITE, 'assets', 'gallery');
const { chromium } = await import('playwright');

const TYPES = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
function serve(dir) {
  return new Promise((ok) => {
    const srv = createServer(async (req, res) => {
      const path = decodeURIComponent(new URL(req.url, 'http://x').pathname).replace(/^\/+/, '') || 'index.html';
      if (path.includes('..')) { res.writeHead(400).end(); return; }
      try { const body = await readFile(join(dir, path)); res.writeHead(200, { 'content-type': TYPES[extname(path)] || 'application/octet-stream' }).end(body); }
      catch { res.writeHead(404).end('not found'); }
    }).listen(0, '127.0.0.1', () => ok(srv));
  });
}
const sha = (() => { try { return execFileSync('git', ['rev-parse', '--short', 'HEAD'], { cwd: ROOT }).toString().trim(); } catch { return ''; } })();
const items = [];
await mkdir(OUT, { recursive: true });
for (const f of await readdir(OUT)) if (f.endsWith('.png')) await rm(join(OUT, f));

const browser = await chromium.launch();
async function shot(url, file, { width, height, dark = true, still = true, wait = 600 } = {}) {
  const ctx = await browser.newContext({ viewport: { width, height }, deviceScaleFactor: 1, colorScheme: dark ? 'dark' : 'light', reducedMotion: still ? 'reduce' : 'no-preference' });
  await ctx.addInitScript(([d]) => { try { localStorage.setItem('man-site', JSON.stringify({ theme: d ? 'dark' : 'light', toured: { all: true } })); } catch {} }, [dark]);
  const p = await ctx.newPage();
  await p.goto(url, { waitUntil: 'networkidle' });
  await p.waitForTimeout(wait);
  await p.screenshot({ path: join(OUT, file) });
  await ctx.close();
}

// 1. The website, at desktop and phone widths.
const srv = await serve(SITE);
const base = `http://127.0.0.1:${srv.address().port}`;
const pages = [['index.html', 'Home'], ['features.html', 'Features'], ['demo.html', 'Live demo'], ['types.html', 'Resource types'], ['download.html', 'Download'], ['safety.html', 'Safety'], ['docs.html', 'Docs'], ['toolbox.html', 'Toolbox'], ['articles.html', 'Feature articles'], ['changelog.html', 'Changelog'], ['status.html', 'Status'], ['completeness.html', 'Feature list'], ['support.html', 'Support desk'], ['pricing.html', 'Pricing']];
for (const [file, title] of pages) {
  const name = file.replace('.html', '');
  await shot(`${base}/${file}`, `website-${name}-desktop.png`, { width: 1440, height: 900 });
  items.push({ file: `website-${name}-desktop.png`, kind: 'website', title: `${title} page`, caption: `The ${title.toLowerCase()} page of this website at desktop width, dark theme`, alt: `Screenshot of the ${title.toLowerCase()} page of the Material aws-nuke website.`, width: 1440, height: 900 });
  await shot(`${base}/${file}`, `website-${name}-phone.png`, { width: 390, height: 844 });
  items.push({ file: `website-${name}-phone.png`, kind: 'website', title: `${title} page on a phone`, caption: `The ${title.toLowerCase()} page of this website at phone width`, alt: `Screenshot of the ${title.toLowerCase()} page on a phone-sized screen.`, width: 390, height: 844 });
}
srv.close();

// 2. The real app, served by the demo server with made-up data.
const port = 8799;
const app = spawn(process.execPath, [join(ROOT, 'desktop', 'scripts', 'demo-server.js'), String(port), process.env.APP_MODE || 'desktop'], { cwd: join(ROOT, 'desktop'), stdio: 'inherit' });
try {
  const appUrl = `http://127.0.0.1:${port}/`;
  for (let i = 0; i < 60; i++) { try { if ((await fetch(appUrl)).ok) break; } catch {} await new Promise((r) => setTimeout(r, 500)); }
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: 'dark', reducedMotion: 'reduce' });
  const p = await ctx.newPage();
  await p.goto(appUrl, { waitUntil: 'networkidle' });
  await p.waitForTimeout(1200);
  const routes = await p.$$eval('[data-route]', (els) => els.map((e) => [e.dataset.route, (e.textContent || '').trim()]));
  for (const [route, label] of routes) {
    await p.click(`[data-route="${route}"]`).catch(() => {});
    await p.waitForTimeout(900);
    const file = `app-${route}.png`;
    await p.screenshot({ path: join(OUT, file) });
    items.push({ file, kind: 'app', title: `${label} screen`, caption: `The ${label} screen of the real app, running on the demo server with made-up data`, alt: `Screenshot of the ${label} screen of the Material aws-nuke app.`, width: 1440, height: 900 });
  }
  await ctx.close();
} finally { app.kill(); }
await browser.close();

const captured = new Date().toISOString();
for (const x of items) Object.assign(x, { captured, build: sha ? `commit ${sha}` : '' });
await writeFile(join(OUT, 'gallery.json'), `${JSON.stringify({ captured, build: sha, items }, null, 1)}\n`);
console.log(`captured ${items.length} screenshots into site/assets/gallery`);
