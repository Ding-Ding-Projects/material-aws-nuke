'use strict';
// Runs a program without a shell and streams its output line by line.
const { spawn } = require('child_process');

function run(cmd, args, opts = {}) {
  return new Promise((resolve) => {
    let child;
    try {
      child = spawn(cmd, args, { cwd: opts.cwd, env: opts.env || process.env, windowsHide: true, stdio: [opts.stdin ? 'pipe' : 'ignore', 'pipe', 'pipe'] });
    } catch (err) {
      resolve({ code: -1, stdout: '', stderr: String(err.message) });
      return;
    }
    let stdout = '';
    let stderr = '';
    let timer = null;
    const feed = (buf, which) => {
      const text = buf.toString();
      if (which === 'out') stdout += text; else stderr += text;
      if (stdout.length > 4e6) stdout = stdout.slice(-2e6);
      if (stderr.length > 4e6) stderr = stderr.slice(-2e6);
      if (opts.onLine) for (const line of text.split(/\r?\n/)) if (line.trim()) opts.onLine(line);
    };
    child.stdout.on('data', (b) => feed(b, 'out'));
    child.stderr.on('data', (b) => feed(b, 'err'));
    if (opts.stdin) opts.stdin(child.stdin);
    if (opts.timeout) timer = setTimeout(() => { child.kill(); stderr += '\nTimed out'; }, opts.timeout);
    if (opts.signal) opts.signal.addEventListener('abort', () => child.kill(), { once: true });
    child.on('error', (err) => { stderr += String(err.message); });
    child.on('close', (code) => { if (timer) clearTimeout(timer); resolve({ code: code === null ? -1 : code, stdout, stderr }); });
  });
}

// Pipes the output of one program into another, for docker save | ssh docker load.
function pipe(a, b, opts = {}) {
  return new Promise((resolve) => {
    const left = spawn(a[0], a.slice(1), { windowsHide: true, stdio: ['ignore', 'pipe', 'pipe'] });
    const right = spawn(b[0], b.slice(1), { windowsHide: true, stdio: ['pipe', 'pipe', 'pipe'] });
    let err = '';
    left.stdout.pipe(right.stdin);
    for (const s of [left.stderr, right.stderr, right.stdout]) s.on('data', (d) => { err += d; if (opts.onLine) opts.onLine(String(d).trim()); });
    let leftCode = null;
    left.on('error', (e) => { err += e.message; right.kill(); });
    right.on('error', (e) => { err += e.message; left.kill(); });
    left.on('close', (c) => { leftCode = c; });
    right.on('close', (c) => resolve({ code: leftCode === 0 && c === 0 ? 0 : (c || leftCode || -1), stderr: err }));
  });
}

module.exports = { run, pipe };
