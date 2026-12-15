'use strict';
// Talks to Docker on this computer or, over SSH, on another one. Every command is a fixed argument list.
const os = require('os');
const fs = require('fs');
const path = require('path');
const http = require('http');
const proc = require('./proc');
const { project } = require('./instances');

function sshArgs(ssh) {
  return ['-o', 'BatchMode=yes', '-o', 'ConnectTimeout=15', '-p', String(ssh.port || 22), `${ssh.user}@${ssh.host}`];
}

class Docker {
  constructor(opts = {}) {
    this.exec = opts.exec || proc.run;
    this.pipe = opts.pipe || proc.pipe;
    this.fetch = opts.fetch || httpOk;
    this.sleep = opts.sleep || ((ms) => new Promise((r) => setTimeout(r, ms)));
    this.platform = opts.platform || process.platform;
    this.healthLimitMs = opts.healthLimitMs || 120000;
  }

  async detect() {
    const out = {};
    const v = await this.exec('docker', ['version', '--format', '{{.Client.Version}}'], { timeout: 15000 });
    out.docker = v.code === 0 ? v.stdout.trim() : null;
    const d = out.docker ? await this.exec('docker', ['info', '--format', '{{.ServerVersion}}'], { timeout: 20000 }) : { code: 1 };
    out.daemon = d.code === 0 ? d.stdout.trim() : null;
    const c = out.docker ? await this.exec('docker', ['compose', 'version', '--short'], { timeout: 15000 }) : { code: 1 };
    out.compose = c.code === 0 ? c.stdout.trim() : null;
    const s = await this.exec('ssh', ['-V'], { timeout: 10000 });
    out.ssh = s.code === 0 ? (s.stderr || s.stdout).trim().split('\n')[0] : null;
    const t = await this.exec('tar', ['--version'], { timeout: 10000 });
    out.tar = t.code === 0;
    return out;
  }

  installPlan() {
    if (this.platform === 'win32') return { how: 'winget', cmd: ['winget', 'install', '-e', '--id', 'Docker.DockerDesktop', '--accept-package-agreements', '--accept-source-agreements'], text: 'Installs Docker Desktop with Windows Package Manager. Windows asks for administrator approval.' };
    if (this.platform === 'darwin') return { how: 'brew', cmd: ['brew', 'install', '--cask', 'docker'], text: 'Installs Docker Desktop with Homebrew.' };
    return { how: 'manual', url: 'https://docs.docker.com/engine/install/', text: 'Install Docker Engine with your distribution packages, then press Check again.' };
  }

  // Runs docker compose for an instance, here or on the SSH host.
  async compose(inst, file, args, job) {
    const onLine = job ? (l) => job.log(l) : undefined;
    if (inst.target === 'ssh') {
      const remote = `material-aws-nuke/${inst.name}/compose.yaml`;
      return this.exec('ssh', [...sshArgs(inst.ssh), 'docker', 'compose', '-p', project(inst.name), '-f', remote, ...args], { onLine, timeout: 15 * 60000, signal: job && job.controller.signal });
    }
    return this.exec('docker', ['compose', '-p', project(inst.name), '-f', file, ...args], { onLine, timeout: 15 * 60000, signal: job && job.controller.signal });
  }

  async copyCompose(inst, file, job) {
    const mk = await this.exec('ssh', [...sshArgs(inst.ssh), 'mkdir', '-p', `material-aws-nuke/${inst.name}`], { onLine: (l) => job.log(l), timeout: 60000 });
    if (mk.code !== 0) throw new Error(`Could not reach ${inst.ssh.user}@${inst.ssh.host} over SSH. ${firstLine(mk.stderr)} Set up key sign-in first; this app never asks for SSH passwords.`);
    const cp = await this.exec('scp', ['-o', 'BatchMode=yes', '-P', String(inst.ssh.port || 22), file, `${inst.ssh.user}@${inst.ssh.host}:material-aws-nuke/${inst.name}/compose.yaml`], { onLine: (l) => job.log(l), timeout: 120000 });
    if (cp.code !== 0) throw new Error(`Copying the compose file failed. ${firstLine(cp.stderr)}`);
  }

  async sendImage(inst, tag, job) {
    const r = await this.pipe(['docker', 'save', tag], ['ssh', ...sshArgs(inst.ssh), 'docker', 'load'], { onLine: (l) => l && job.log(l) });
    if (r.code !== 0) throw new Error(`Sending the image to ${inst.ssh.host} failed. ${firstLine(r.stderr)}`);
  }

  async waitHealthy(inst, address, job, limitMs = this.healthLimitMs) {
    const until = Date.now() + limitMs;
    while (Date.now() < until) {
      if (job && job.controller.signal.aborted) throw new Error('Cancelled.');
      if (await this.fetch(address)) return true;
      await this.sleep(2000);
    }
    return false;
  }

  async build(dir, tag, version, job) {
    const r = await this.exec('docker', ['build', '-f', 'server/Dockerfile', '--build-arg', `APP_VERSION=${version}`, '-t', tag, '.'], { cwd: dir, onLine: (l) => job.log(l), timeout: 60 * 60000, signal: job.controller.signal });
    if (r.code !== 0) throw new Error(`docker build failed. ${lastLine(r.stderr)}`);
  }

  async extract(archive, job) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'material-aws-nuke-src-'));
    const r = await this.exec('tar', ['-xzf', archive, '-C', dir], { onLine: (l) => job.log(l), timeout: 10 * 60000 });
    if (r.code !== 0) throw new Error(`Unpacking the source failed. ${firstLine(r.stderr)}`);
    return dir;
  }
}

function firstLine(s) { return String(s || '').trim().split('\n')[0] || ''; }
function lastLine(s) { const l = String(s || '').trim().split('\n'); return l[l.length - 1] || ''; }

function httpOk(url) {
  return new Promise((resolve) => {
    const req = http.get(url, { timeout: 4000 }, (res) => { res.resume(); resolve(res.statusCode >= 200 && res.statusCode < 500); });
    req.on('error', () => resolve(false));
    req.on('timeout', () => { req.destroy(); resolve(false); });
  });
}

module.exports = { Docker, sshArgs, httpOk };
