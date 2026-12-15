#!/usr/bin/env node
// Checks every page of the built website for clipped or overflowing text at phone, tablet and
// desktop widths, in dark and light themes. Writes site/assets/gallery/clipping.json, which the
// feature list and status pages can read, and prints a summary. It never fails the build: it
// reports what it finds so the next change can fix it.
//
// Needs Playwright with Chromium:  npm i --no-save playwright && npx playwright install chromium
// Run from the repository root:     python3 site/tools/build.py && node site/tools/check_clipping.mjs
import { createServer } from 'node:http';
import { readFile, mkdir, writeFile, readdir } from 'node:fs/promises';
import { extname, join, resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..');
const SITE = join(ROOT, 'site');
const OUT = join(SITE, 'assets', 'gallery');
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
const base = `http://127.0.0.1:${srv.address().port}`;
const pages = (await readdir(SITE)).filter((f) => f.endsWith('.html') && f !== '404.html').sort();
const sizes = [[360, 780], [768, 1024], [1440, 900]];
const browser = await chromium.launch();
const results = []; const errors = [];
try {
  for (const theme of ['dark', 'light']) for (const [width, height] of sizes) {
    const ctx = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce' });
    await ctx.addInitScript((t) => { try { localStorage.setItem('man-site', JSON.stringify({ theme: t, toured: { all: true } })); } catch {} }, theme);
    for (const file of pages) {
      const p = await ctx.newPage();
      p.on('pageerror', (e) => errors.push({ page: file, width, theme, error: String(e.message || e).slice(0, 300) }));
      await p.goto(`${base}/${file}`, { waitUntil: 'networkidle' }).catch(() => {});
      await p.waitForTimeout(400);
      const found = await p.evaluate(() => {
        const out = [];
        const doc = document.documentElement;
        if (doc.scrollWidth > window.innerWidth + 1) {
          // Name the element that reaches furthest right, so the report says what to fix.
          let worst = null, far = window.innerWidth;
          for (const el of document.body.querySelectorAll('*')) {
            if (!el.offsetParent) continue;
            const r = el.getBoundingClientRect(); if (r.right <= far + 0.5) continue;
            const pos = getComputedStyle(el).position; if (pos === 'fixed') continue;
            let clipped = false; // something that a parent box clips cannot widen the page
            for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) { const c = getComputedStyle(a); if (c.overflowX !== 'visible' || /paint|strict|content/.test(c.contain)) { clipped = true; break; } }
            if (clipped) continue;
            far = r.right; worst = el;
          }
          if (!worst) { // nothing unclipped sticks out: list the furthest-right boxes so the report still points somewhere
            const all = [...document.body.querySelectorAll('*')].filter((el) => el.offsetParent || getComputedStyle(el).position === 'fixed').map((el) => [el, el.getBoundingClientRect().right]).filter(([, r]) => r > window.innerWidth + 0.5).sort((a, b) => b[1] - a[1]).slice(0, 4);
            for (const [el, r] of all) out.push({ kind: 'reaches past the right edge', by: Math.round(r - window.innerWidth), where: `${el.tagName.toLowerCase()}${typeof el.className === 'string' && el.className.trim() ? '.' + el.className.trim().split(/\s+/).slice(0, 3).join('.') : ''} in ${el.parentElement ? el.parentElement.tagName.toLowerCase() + (typeof el.parentElement.className === 'string' && el.parentElement.className.trim() ? '.' + el.parentElement.className.trim().split(/\s+/)[0] : '') : '?'} (${getComputedStyle(el).position})`, text: el.textContent.trim().slice(0, 40) });
          }
          const name = worst ? ((worst.id ? `#${worst.id}` : '') + (typeof worst.className === 'string' && worst.className.trim() ? `.${worst.className.trim().split(/\s+/).slice(0, 2).join('.')}` : '') || worst.tagName.toLowerCase()) : 'page';
          out.push({ kind: 'page wider than the screen', by: doc.scrollWidth - window.innerWidth, where: `page (widest: ${name}${worst && worst.parentElement ? ` in ${worst.parentElement.tagName.toLowerCase()}${typeof worst.parentElement.className === 'string' && worst.parentElement.className.trim() ? '.' + worst.parentElement.className.trim().split(/\s+/)[0] : ''}` : ''})`, text: worst ? worst.textContent.trim().slice(0, 40) : '' });
        }
        const scrolls = (el) => { for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) { const o = getComputedStyle(a).overflowX; if ((o === 'auto' || o === 'scroll') && a.scrollWidth > a.clientWidth) return true; } return false; };
        const label = (el) => (el.id ? `#${el.id}` : '') + (el.className && typeof el.className === 'string' ? `.${el.className.trim().split(/\s+/).slice(0, 2).join('.')}` : '') || el.tagName.toLowerCase();
        for (const el of document.querySelectorAll('main *, .top *, footer *')) {
          if (!el.offsetParent || el.closest('[hidden],.sr,.sr-only,.ticker,.fx,svg,canvas,pre,code,textarea,.mono,[data-scroll]')) continue;
          if (scrolls(el)) continue; // inside a box that scrolls sideways: the reader can reach it
          const cs = getComputedStyle(el);
          const hasText = [...el.childNodes].some((n) => n.nodeType === 3 && n.nodeValue.trim());
          if (!hasText) continue;
          const clipsX = /hidden|clip/.test(cs.overflowX) || cs.textOverflow === 'ellipsis';
          if (clipsX && el.scrollWidth > el.clientWidth + 2) out.push({ kind: 'text cut off', by: el.scrollWidth - el.clientWidth, where: label(el), text: el.textContent.trim().slice(0, 60) });
          const r = el.getBoundingClientRect();
          if (r.right > window.innerWidth + 2 && cs.position !== 'fixed') out.push({ kind: 'text past the right edge', by: Math.round(r.right - window.innerWidth), where: label(el), text: el.textContent.trim().slice(0, 60) });
        }
        return out.slice(0, 40);
      });
      results.push({ page: file, width, height, theme, problems: found });
      await p.close();
    }
    await ctx.close();
  }
} finally { await browser.close(); srv.close(); }
const total = results.reduce((n, r) => n + r.problems.length, 0);
await mkdir(OUT, { recursive: true });
await writeFile(join(OUT, 'clipping.json'), `${JSON.stringify({ checked: new Date().toISOString(), pages: pages.length, sizes, total, errors, results: results.filter((r) => r.problems.length) }, null, 1)}\n`);
for (const r of results) for (const x of r.problems) console.log(`::warning title=${x.kind}::${r.page} at ${r.width}px ${r.theme}: ${x.where} ${x.text ? `"${x.text}"` : ''} (${x.by}px)`);
for (const e of errors) console.log(`::warning title=script error::${e.page} at ${e.width}px ${e.theme}: ${e.error}`);
console.log(`checked ${pages.length} pages at ${sizes.length} widths in 2 themes: ${total} clipping problems, ${errors.length} script errors`);
