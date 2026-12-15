'use strict';
const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const crypto = require('crypto');
const { validate, composeYaml, suggestPort, LABEL } = require('../src/engine/instances');
const { BundledSource } = require('../src/engine/source');
const { Docker } = require('../src/engine/docker');
const { createServer } = require('../src/server/server');

const tmp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'deploy-test-'));

// A fake Docker that records every command and answers like a healthy engine.
function fakeExec(calls, overrides = {}) {
  return async (cmd, args) => {
    calls.push([cmd, ...args].join(' '));
    for (const [re, res] of Object.entries(overrides)) if (new RegExp(re).test([cmd, ...args].join(' '))) return Object.assign({ code: 0, stdout: '', stderr: '' }, res);
    if (args[0] === 'version') return { code: 0, stdout: '27.3.1\n', stderr: '' };
    if (args[0] === 'info') return { code: 0, stdout: '27.3.1\n', stderr: '' };
    if (args[0] === 'compose' && args[1] === 'version') return { code: 0, stdout: '2.29.7\n', stderr: '' };
    if (cmd === 'ssh' && args[0] === '-V') return { code: 0, stdout: '', stderr: 'OpenSSH_9.6p1\n' };
    if (args.includes('ps')) return { code: 0, stdout: JSON.stringify({ State: 'running', Health: 'healthy' }) + '\n', stderr: '' };
    return { code: 0, stdout: '', stderr: '' };
  };
}

function makeDocker(calls, overrides, healthy = true) {
  return new Docker({ exec: fakeExec(calls, overrides), pipe: async () => ({ code: 0 }), fetch: async () => healthy, sleep: (ms) => new Promise((r) => setTimeout(r, 5)), healthLimitMs: 300 });
}

async function serve(t, extra = {}) {
  const dataDir = tmp();
  const calls = [];
  const srv = createServer(Object.assign({ dataDir, sourceDir: path.join(dataDir, 'nosource'), version: '0.1.0', docker: makeDocker(calls), portFree: async () => true, appToken: 'a'.repeat(48) }, extra));
  await new Promise((r) => srv.server.listen(0, '127.0.0.1', r));
  t.after(() => srv.server.close());
  const base = `http://127.0.0.1:${srv.server.address().port}`;
  const call = async (p, body, token = 'a'.repeat(48)) => {
    const r = await fetch(base + p, body === undefined ? { headers: { 'x-app-token': token } } : { method: 'POST', headers: { 'x-app-token': token, 'content-type': 'application/json' }, body: JSON.stringify(body) });
    return Object.assign({ status: r.status }, await r.json());
  };
  return { srv, call, calls, dataDir, base };
}

async function finish(call, job) {
  for (let k = 0; k < 100; k++) { const j = await call(`/api/jobs/${job.id}`); if (j.status !== 'running') return j; await new Promise((r) => setTimeout(r, 20)); }
  throw new Error('job did not finish');
}

test('names, ports and SSH details are checked', () => {
  const existing = [{ name: 'nuke-web', port: 8740, target: 'local' }];
  assert.deepStrictEqual(validate({ name: 'nuke-lab', target: 'local', port: 8741, source: 'registry' }, existing), {});
  const e = validate({ name: 'nuke-web', target: 'local', port: 8740, source: 'registry' }, existing);
  assert.ok(e.name && e.port);
  assert.ok(validate({ name: 'Bad Name', target: 'local', port: 80, source: 'x' }, []).name);
  assert.ok(validate({ name: 'ok-name', target: 'usb', port: 8740, source: 'registry' }, []).target);
  const s = validate({ name: 'remote-one', target: 'ssh', port: 8740, source: 'registry', ssh: { host: '-oProxyCommand=x', user: 'root;rm', port: 99999 } }, []);
  assert.ok(s.host && s.user && s.sshPort);
});

test('the compose file keeps instances apart and binds to this computer unless asked', () => {
  const y = composeYaml({ id: 'abc123abc123', name: 'nuke-lab', port: 8741, lan: false, image: 'img:1' });
  assert.match(y, /name: material-aws-nuke-nuke-lab/);
  assert.match(y, /"127\.0\.0\.1:8741:8740"/);
  assert.ok(y.includes(`${LABEL}: "abc123abc123"`));
  assert.match(composeYaml({ id: 'x', name: 'nuke-lan', port: 8742, lan: true, image: 'img:1' }), /"0\.0\.0\.0:8742:8740"/);
});

test('a suggested port skips ports in use', async () => {
  const p = await suggestPort([{ port: 8740 }], async (port) => port !== 8741);
  assert.strictEqual(p, 8742);
});

test('the bundled source is verified by size and checksum', async () => {
  const dir = tmp();
  const data = crypto.randomBytes(5000);
  fs.writeFileSync(path.join(dir, 'material-aws-nuke-src-abcdef1.tar.gz'), data);
  const info = { commit: 'abcdef1'.padEnd(40, '0'), file: 'material-aws-nuke-src-abcdef1.tar.gz', sha256: crypto.createHash('sha256').update(data).digest('hex'), size: data.length, version: '0.1.0' };
  fs.writeFileSync(path.join(dir, 'source.json'), JSON.stringify(info));
  const s = new BundledSource(dir);
  assert.ok(s.present);
  assert.strictEqual(s.tag(), 'material-aws-nuke-server:local-abcdef1');
  assert.ok((await s.verify()).ok);
  fs.appendFileSync(path.join(dir, info.file), 'x');
  assert.strictEqual((await s.verify()).ok, false);
  fs.writeFileSync(path.join(dir, 'source.json'), JSON.stringify(Object.assign({}, info, { file: '../escape.tar.gz' })));
  assert.strictEqual(new BundledSource(dir).present, false);
});

test('the API needs the window token', async (t) => {
  const { call } = await serve(t);
  assert.strictEqual((await call('/api/state', undefined, 'wrong')).status, 401);
  const s = await call('/api/state');
  assert.strictEqual(s.status, 200);
  assert.strictEqual(s.env.daemon, '27.3.1');
  assert.strictEqual(s.suggestedPort, 8740);
  assert.ok(s.targets.find((x) => x.id === 'local').ready);
  assert.strictEqual(s.targets.find((x) => x.id === 'usb').ready, false);
});

test('deploying to this computer pulls, writes compose, starts and waits for health', async (t) => {
  const { call, calls, dataDir } = await serve(t);
  const bad = await call('/api/instances', { name: 'x', target: 'local', port: 8740, source: 'registry' });
  assert.strictEqual(bad.status, 400);
  const r = await call('/api/instances', { name: 'nuke-web', target: 'local', port: 8740, source: 'registry', lan: false });
  assert.strictEqual(r.status, 200);
  const j = await finish(call, r.job);
  assert.strictEqual(j.status, 'done', j.error);
  assert.strictEqual(j.result.address, 'http://127.0.0.1:8740');
  assert.ok(calls.some((c) => /^docker compose -p material-aws-nuke-nuke-web -f .*compose\.yaml pull$/.test(c)));
  assert.ok(calls.some((c) => /compose -p material-aws-nuke-nuke-web .* up -d$/.test(c)));
  assert.ok(fs.existsSync(path.join(dataDir, 'instances', 'nuke-web', 'compose.yaml')));
  const again = await call('/api/instances', { name: 'nuke-web', target: 'local', port: 8740, source: 'registry' });
  assert.ok(again.errors.name && again.errors.port);
  const s = await call('/api/state');
  assert.strictEqual(s.instances[0].state, 'running');
  assert.strictEqual(s.suggestedPort, 8741);
});

test('removing needs the typed name and keeps data unless asked', async (t) => {
  const { call, calls } = await serve(t);
  const r = await call('/api/instances', { name: 'nuke-web', target: 'local', port: 8740, source: 'registry' });
  await finish(call, r.job);
  const id = r.instance.id;
  assert.strictEqual((await call(`/api/instances/${id}/remove`, { confirm: 'nope' })).status, 400);
  const rm = await call(`/api/instances/${id}/remove`, { confirm: 'nuke-web', deleteData: false });
  const j = await finish(call, rm.job);
  assert.strictEqual(j.status, 'done', j.error);
  assert.ok(calls.some((c) => /nuke-web .* down$/.test(c)));
  assert.ok(!calls.some((c) => /down -v/.test(c)));
  assert.strictEqual((await call('/api/state')).instances.length, 0);
  assert.strictEqual((await call(`/api/instances/${id}/stop`, {})).status, 404);
});

test('a deploy that never turns healthy fails with the address', async (t) => {
  const calls = [];
  const { call } = await serve(t, { docker: makeDocker(calls, {}, false) });
  const r = await call('/api/instances', { name: 'slow-one', target: 'local', port: 8740, source: 'registry' });
  const j = await finish(call, r.job);
  assert.strictEqual(j.status, 'failed');
  assert.match(j.error, /did not answer at http:\/\/127\.0\.0\.1:8740/);
});

test('SSH deploys copy the compose file and never prompt for passwords', async (t) => {
  const { call, calls } = await serve(t);
  const r = await call('/api/instances', { name: 'garage', target: 'ssh', port: 8740, source: 'registry', ssh: { host: 'nuke-box.local', user: 'pi', port: 2222 } });
  const j = await finish(call, r.job);
  assert.strictEqual(j.status, 'done', j.error);
  assert.ok(calls.some((c) => c.startsWith('scp -o BatchMode=yes -P 2222 ') && c.endsWith('pi@nuke-box.local:material-aws-nuke/garage/compose.yaml')));
  assert.ok(calls.filter((c) => c.startsWith('ssh -o')).every((c) => c.includes('BatchMode=yes')));
  assert.strictEqual(j.result.address, 'http://nuke-box.local:8740');
});

test('building from bundled source checks the archive before docker build', async (t) => {
  const dir = tmp();
  const data = Buffer.from('not really a tarball');
  fs.writeFileSync(path.join(dir, 'material-aws-nuke-src-1234567.tar.gz'), data);
  fs.writeFileSync(path.join(dir, 'source.json'), JSON.stringify({ commit: '1234567'.padEnd(40, 'a'), file: 'material-aws-nuke-src-1234567.tar.gz', sha256: 'f'.repeat(64), size: data.length }));
  const { call, calls } = await serve(t, { source: new BundledSource(dir) });
  const r = await call('/api/source/build', {});
  const j = await finish(call, r.job);
  assert.strictEqual(j.status, 'failed');
  assert.match(j.error, /failed its check/);
  assert.ok(!calls.some((c) => c.startsWith('docker build')));
});
