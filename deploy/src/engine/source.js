'use strict';
// The exact source this app was built from travels inside it, so the server image can be built locally.
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

function sha256File(file) {
  return new Promise((resolve, reject) => {
    const h = crypto.createHash('sha256');
    fs.createReadStream(file).on('data', (d) => h.update(d)).on('error', reject).on('end', () => resolve(h.digest('hex')));
  });
}

class BundledSource {
  constructor(dir) {
    this.dir = dir;
    this.info = null;
    try { this.info = JSON.parse(fs.readFileSync(path.join(dir, 'source.json'), 'utf8')); } catch { this.info = null; }
    if (this.info && (!/^[0-9a-f]{40}$/.test(this.info.commit || '') || !/^[0-9a-f]{64}$/.test(this.info.sha256 || '') || !/^[\w.-]+\.tar\.gz$/.test(this.info.file || ''))) this.info = null;
  }
  get present() { return !!this.info && fs.existsSync(this.archive()); }
  archive() { return this.info ? path.join(this.dir, this.info.file) : null; }
  tag() { return this.info ? `material-aws-nuke-server:local-${this.info.commit.slice(0, 7)}` : null; }
  view() {
    if (!this.info) return { present: false };
    return { present: this.present, commit: this.info.commit, short: this.info.commit.slice(0, 7), file: this.info.file, sha256: this.info.sha256, size: this.info.size, version: this.info.version, created: this.info.created, tag: this.tag() };
  }
  async verify() {
    if (!this.present) return { ok: false, reason: 'The source archive is not in this copy of the app.' };
    const stat = fs.statSync(this.archive());
    if (stat.size !== this.info.size) return { ok: false, reason: `Size is ${stat.size} bytes, expected ${this.info.size}.` };
    const got = await sha256File(this.archive());
    return got === this.info.sha256 ? { ok: true, sha256: got } : { ok: false, reason: `Checksum is ${got}, expected ${this.info.sha256}.` };
  }
}

module.exports = { BundledSource, sha256File };
