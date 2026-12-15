'use strict';
// Instances this app created: their names, ports, compose files and the Docker commands that run them.
// Only instances recorded here are ever changed or removed.
const fs = require('fs');
const path = require('path');
const net = require('net');
const crypto = require('crypto');

const LABEL = 'io.github.ding-ding-projects.material-aws-nuke.deploy';
const REGISTRY_IMAGE = 'ghcr.io/ding-ding-projects/material-aws-nuke-server:latest';
const FIRST_PORT = 8740;
const NAME_RE = /^[a-z][a-z0-9-]{1,30}[a-z0-9]$/;
const HOST_RE = /^[A-Za-z0-9.-]{1,253}$/;
const USER_RE = /^[a-z_][a-z0-9_.-]{0,31}$/i;

function project(name) { return `material-aws-nuke-${name}`; }

function validate(input, existing) {
  const errors = {};
  if (!NAME_RE.test(input.name || '')) errors.name = 'Use 3 to 32 lower-case letters, digits or dashes, starting with a letter.';
  else if (existing.some((i) => i.name === input.name)) errors.name = 'An instance with this name already exists.';
  if (!['local', 'ssh'].includes(input.target)) errors.target = 'Pick a target this version can deploy to.';
  const port = Number(input.port);
  if (!Number.isInteger(port) || port < 1024 || port > 65535) errors.port = 'Use a port from 1024 to 65535.';
  else if (existing.some((i) => i.port === port && i.target === input.target && (i.target === 'local' || (i.ssh && input.ssh && i.ssh.host === input.ssh.host)))) errors.port = 'Another instance already uses this port.';
  if (!['registry', 'bundled'].includes(input.source)) errors.source = 'Pick where the image comes from.';
  if (input.target === 'ssh') {
    const s = input.ssh || {};
    if (!HOST_RE.test(s.host || '') || /^-/.test(s.host)) errors.host = 'Enter a host name or address.';
    if (!USER_RE.test(s.user || '')) errors.user = 'Enter the user name on that computer.';
    const sp = Number(s.port || 22);
    if (!Number.isInteger(sp) || sp < 1 || sp > 65535) errors.sshPort = 'Use an SSH port from 1 to 65535.';
  }
  return errors;
}

function composeYaml(inst) {
  const bind = inst.lan ? '0.0.0.0' : '127.0.0.1';
  return [
    `# Written by Material AWS Nuke Deploy for instance ${inst.name}. Changes here are replaced on update.`,
    `name: ${project(inst.name)}`,
    'services:',
    '  material-aws-nuke:',
    `    image: ${inst.image}`,
    '    ports:',
    `      - "${bind}:${inst.port}:8740"`,
    '    volumes:',
    '      - data:/data',
    '    environment:',
    '      SECURE_COOKIES: "0"',
    '    labels:',
    `      ${LABEL}: "${inst.id}"`,
    '    restart: unless-stopped',
    'volumes:',
    '  data: {}',
    '',
  ].join('\n');
}

function portFree(port, host = '127.0.0.1') {
  return new Promise((resolve) => {
    const s = net.createServer();
    s.once('error', () => resolve(false));
    s.listen(port, host, () => s.close(() => resolve(true)));
  });
}

async function suggestPort(existing, isFree = portFree) {
  for (let p = FIRST_PORT; p < FIRST_PORT + 200; p++) {
    if (existing.some((i) => i.port === p)) continue;
    if (await isFree(p)) return p;
  }
  return null;
}

class InstanceStore {
  constructor(dataDir) {
    this.dir = dataDir;
    this.file = path.join(dataDir, 'instances.json');
    fs.mkdirSync(dataDir, { recursive: true });
    this.list = [];
    try { this.list = JSON.parse(fs.readFileSync(this.file, 'utf8')).instances || []; } catch { this.list = []; }
  }
  save() {
    const tmp = this.file + '.tmp';
    fs.writeFileSync(tmp, JSON.stringify({ version: 1, instances: this.list }, null, 2));
    fs.renameSync(tmp, this.file);
  }
  get(id) { return this.list.find((i) => i.id === id); }
  folder(inst) { return path.join(this.dir, 'instances', inst.name); }
  add(input, image) {
    const inst = {
      id: crypto.randomBytes(6).toString('hex'),
      name: input.name,
      target: input.target,
      port: Number(input.port),
      lan: !!input.lan,
      source: input.source,
      image,
      ssh: input.target === 'ssh' ? { host: input.ssh.host, user: input.ssh.user, port: Number(input.ssh.port || 22) } : null,
      created: new Date().toISOString(),
      updated: null,
    };
    this.list.push(inst);
    this.writeCompose(inst);
    this.save();
    return inst;
  }
  writeCompose(inst) {
    const dir = this.folder(inst);
    fs.mkdirSync(dir, { recursive: true });
    const file = path.join(dir, 'compose.yaml');
    fs.writeFileSync(file, composeYaml(inst));
    return file;
  }
  remove(id) { this.list = this.list.filter((i) => i.id !== id); this.save(); }
  address(inst) {
    const host = inst.target === 'ssh' ? inst.ssh.host : (inst.lan ? lanAddress() || '127.0.0.1' : '127.0.0.1');
    return `http://${host}:${inst.port}`;
  }
}

function lanAddress() {
  const os = require('os');
  for (const list of Object.values(os.networkInterfaces())) for (const a of list || []) if (a.family === 'IPv4' && !a.internal) return a.address;
  return null;
}

module.exports = { LABEL, REGISTRY_IMAGE, FIRST_PORT, project, validate, composeYaml, portFree, suggestPort, InstanceStore, lanAddress };
