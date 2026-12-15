'use strict';
// A job is one long action (deploy, build, update) with named steps and a bounded log.
const crypto = require('crypto');

class Job {
  constructor(title, steps) {
    this.id = crypto.randomBytes(8).toString('hex');
    this.title = title;
    this.steps = steps.map((name) => ({ name, state: 'waiting', started: null, ended: null, note: '' }));
    this.lines = [];
    this.status = 'running';
    this.result = null;
    this.error = null;
    this.started = Date.now();
    this.ended = null;
    this.controller = new AbortController();
  }

  log(line) {
    this.lines.push({ t: Date.now(), line: String(line).slice(0, 2000) });
    if (this.lines.length > 2000) this.lines.splice(0, this.lines.length - 2000);
  }

  step(index, state, note) {
    const s = this.steps[index];
    if (!s) return;
    if (state === 'running' && !s.started) s.started = Date.now();
    if (state === 'done' || state === 'failed' || state === 'skipped') s.ended = Date.now();
    s.state = state;
    if (note !== undefined) s.note = note;
  }

  async run(fn) {
    try {
      this.result = await fn(this);
      this.status = 'done';
    } catch (err) {
      this.error = err.message || String(err);
      this.status = this.controller.signal.aborted ? 'cancelled' : 'failed';
      for (const s of this.steps) if (s.state === 'running') { s.state = 'failed'; s.ended = Date.now(); }
      this.log(this.error);
    }
    this.ended = Date.now();
  }

  view(from = 0) {
    const done = this.steps.filter((s) => s.state === 'done' || s.state === 'skipped').length;
    return { id: this.id, title: this.title, status: this.status, error: this.error, result: this.result, steps: this.steps, pct: Math.round((done / Math.max(1, this.steps.length)) * 100), started: this.started, ended: this.ended, lines: this.lines.slice(from), next: this.lines.length };
  }
}

class Jobs {
  constructor() { this.map = new Map(); }
  start(title, steps, fn) {
    const job = new Job(title, steps);
    this.map.set(job.id, job);
    job.done = job.run(fn);
    if (this.map.size > 50) this.map.delete(this.map.keys().next().value);
    return job;
  }
  get(id) { return this.map.get(id); }
}

module.exports = { Job, Jobs };
