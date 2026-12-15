'use strict';
// Local HTTP server for the deployment app: serves the UI and a small JSON API on 127.0.0.1 with a per-launch token.
const http = require('http');
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { InstanceStore, suggestPort, portFree } = require('../engine/instances');
const { BundledSource } = require('../engine/source');
const { Docker } = require('../engine/docker');
const { Jobs } = require('../engine/jobs');
const { Deployer, TARGETS } = require('../engine/deployer');
const proc = require('../engine/proc');

const UI_DIR = path.join(__dirname, '..', 'ui');
const MIME = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.svg': 'image/svg+xml', '.json': 'application/json' };
const PREFS_DEFAULT = { theme: 'dark', motion: 'full', density: 'comfortable', tourSeen: false, onboarded: false };

function createServer(opts) {
  const store = new InstanceStore(opts.dataDir);
  const source = opts.source || new BundledSource(opts.sourceDir);
  const docker = opts.docker || new Docker();
  const jobs = new Jobs();
  const deployer = new Deployer({ store, docker, source, jobs, version: opts.version });
  const appToken = opts.appToken || crypto.randomBytes(24).toString('hex');
  const prefsFile = path.join(opts.dataDir, 'preferences.json');
  let prefs = Object.assign({}, PREFS_DEFAULT);
  try { prefs = Object.assign(prefs, JSON.parse(fs.readFileSync(prefsFile, 'utf8'))); } catch { /* first run */ }
  let detected = null;
  let detectedAt = 0;

  async function env(force) {
    if (force || !detected || Date.now() - detectedAt > 30000) { detected = await docker.detect(); detectedAt = Date.now(); }
    return detected;
  }

  function authed(req) {
    const t = String(req.headers['x-app-token'] || '');
    const a = Buffer.from(t.padEnd(64).slice(0, 64));
    const b = Buffer.from(appToken.padEnd(64).slice(0, 64));
    return t.length === appToken.length && crypto.timingSafeEqual(a, b);
  }

  function send(res, code, body) {
    res.writeHead(code, { 'content-type': 'application/json', 'cache-control': 'no-store' });
    res.end(JSON.stringify(body));
  }

  function readBody(req) {
    return new Promise((resolve, reject) => {
      let data = '';
      req.on('data', (d) => { data += d; if (data.length > 1e5) { reject(new Error('Too large')); req.destroy(); } });
      req.on('end', () => { try { resolve(data ? JSON.parse(data) : {}); } catch { reject(new Error('Bad JSON')); } });
    });
  }

  async function handle(req, res) {
    const url = new URL(req.url, 'http://127.0.0.1');
    const p = url.pathname;
    if (!p.startsWith('/api/')) {
      const rel = p === '/' ? 'index.html' : p.slice(1);
      const file = path.join(UI_DIR, path.normalize(rel));
      if (!file.startsWith(UI_DIR + path.sep) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) { res.writeHead(404); res.end('Not found'); return; }
      res.writeHead(200, { 'content-type': MIME[path.extname(file)] || 'application/octet-stream', 'content-security-policy': "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'", 'x-content-type-options': 'nosniff' });
      fs.createReadStream(file).pipe(res);
      return;
    }
    if (!authed(req)) return send(res, 401, { error: 'Not signed in to this window.' });
    if (req.method === 'POST' && req.headers['content-type'] !== 'application/json') return send(res, 415, { error: 'JSON only.' });
    const m = (re) => p.match(re);
    try {
      if (req.method === 'GET' && p === '/api/state') {
        const e = await env(url.searchParams.get('fresh') === '1');
        const statuses = await Promise.all(store.list.map(async (i) => Object.assign({}, i, { address: store.address(i) }, e.daemon || i.target === 'ssh' ? await deployer.status(i) : { state: 'unknown' })));
        return send(res, 200, { version: opts.version, platform: process.platform, env: e, install: docker.installPlan(), source: source.view(), targets: TARGETS, instances: statuses, prefs, suggestedPort: await suggestPort(store.list, opts.portFree || portFree) });
      }
      if (req.method === 'POST' && p === '/api/prefs') {
        const b = await readBody(req);
        for (const k of Object.keys(PREFS_DEFAULT)) if (k in b && typeof b[k] === typeof PREFS_DEFAULT[k]) prefs[k] = b[k];
        fs.writeFileSync(prefsFile, JSON.stringify(prefs, null, 2));
        return send(res, 200, { prefs });
      }
      if (req.method === 'POST' && p === '/api/instances') {
        const b = await readBody(req);
        const r = deployer.create(b);
        return send(res, r.errors ? 400 : 200, r);
      }
      let x = m(/^\/api\/instances\/([0-9a-f]{12})\/(start|stop|restart|update|remove)$/);
      if (req.method === 'POST' && x) {
        const b = await readBody(req);
        if (x[2] === 'remove' && b.confirm !== (store.get(x[1]) || {}).name) return send(res, 400, { error: 'Type the instance name to remove it.' });
        const r = deployer.action(x[1], x[2], { deleteData: !!b.deleteData });
        return send(res, r.error ? 404 : 200, r);
      }
      x = m(/^\/api\/instances\/([0-9a-f]{12})\/logs$/);
      if (req.method === 'GET' && x) return send(res, 200, await deployer.logs(x[1]));
      x = m(/^\/api\/jobs\/([0-9a-f]{16})$/);
      if (req.method === 'GET' && x) {
        const j = jobs.get(x[1]);
        return j ? send(res, 200, j.view(Number(url.searchParams.get('from')) || 0)) : send(res, 404, { error: 'No such job.' });
      }
      x = m(/^\/api\/jobs\/([0-9a-f]{16})\/cancel$/);
      if (req.method === 'POST' && x) { const j = jobs.get(x[1]); if (j) j.controller.abort(); return send(res, 200, { ok: !!j }); }
      if (req.method === 'POST' && p === '/api/source/verify') return send(res, 200, await source.verify());
      if (req.method === 'POST' && p === '/api/source/build') { const r = deployer.buildOnly(); return send(res, r.error ? 400 : 200, r); }
      if (req.method === 'POST' && p === '/api/source/save') {
        if (!source.present || !opts.saveDir) return send(res, 400, { error: 'Nothing to save.' });
        const dest = path.join(opts.saveDir, source.info.file);
        fs.copyFileSync(source.archive(), dest);
        return send(res, 200, { path: dest });
      }
      if (req.method === 'POST' && p === '/api/docker/install') {
        const plan = docker.installPlan();
        if (!plan.cmd) return send(res, 200, { url: plan.url, text: plan.text });
        const job = jobs.start('Install Docker', ['Run the installer'], async (j) => {
          j.step(0, 'running');
          const r = await (opts.exec || proc.run)(plan.cmd[0], plan.cmd.slice(1), { onLine: (l) => j.log(l), timeout: 30 * 60000 });
          if (r.code !== 0) throw new Error(`The installer stopped with code ${r.code}.`);
          j.step(0, 'done'); detected = null;
        });
        return send(res, 200, { job: job.view() });
      }
      return send(res, 404, { error: 'Not found.' });
    } catch (err) {
      return send(res, 500, { error: err.message });
    }
  }

  const server = http.createServer((req, res) => { handle(req, res); });
  return { server, appToken, store, deployer, jobs };
}

module.exports = { createServer };
