'use strict';
// The actions behind every button: deploy a new instance, start, stop, update, remove, build from source.
const fs = require('fs');
const path = require('path');
const { validate, REGISTRY_IMAGE } = require('./instances');

const TARGETS = [
  { id: 'local', name: 'This computer', text: 'Docker web app on this machine, on this computer only or on your network.', ready: true },
  { id: 'ssh', name: 'Another computer (SSH)', text: 'Copies the compose file over SSH and starts it there. Needs key sign-in and Docker on that computer.', ready: true },
  { id: 'virtualbox', name: 'VirtualBox', text: 'Imports the x86_64 appliance disk and boots it.', ready: false, reason: 'Waits for the appliance disk images to be published.' },
  { id: 'vmware', name: 'VMware', text: 'Imports the x86_64 appliance disk (VMDK).', ready: false, reason: 'Waits for the appliance disk images to be published.' },
  { id: 'usb', name: 'USB drive', text: 'Writes the x86_64 appliance image to a drive you pick, then reads it back.', ready: false, reason: 'Waits for the appliance images and a tested drive writer.' },
  { id: 'pi', name: 'Raspberry Pi', text: 'Writes the arm64 Pi image to an SD card you pick, then reads it back.', ready: false, reason: 'Waits for the Raspberry Pi image and a tested drive writer.' },
  { id: 'ecs', name: 'AWS load balancer', text: 'ECS Fargate behind an Application Load Balancer, after you confirm the monthly cost.', ready: false, reason: 'Waits for the cost confirmation and clean-up flow to be tested.' },
  { id: 'ami', name: 'AWS appliance', text: 'Imports the appliance image as an AMI and starts one instance, after you confirm the cost.', ready: false, reason: 'Waits for the appliance image and the cost confirmation flow.' },
];

class Deployer {
  constructor({ store, docker, source, jobs, version }) {
    Object.assign(this, { store, docker, source, jobs, version: version || '0.0.0' });
  }

  imageFor(source) { return source === 'bundled' ? this.source.tag() : REGISTRY_IMAGE; }

  async ensureLocalImage(job, stepIndex) {
    const tag = this.source.tag();
    const have = await this.docker.exec('docker', ['image', 'inspect', tag, '--format', '{{.Id}}'], { timeout: 20000 });
    if (have.code === 0) { job.step(stepIndex, 'done', 'Already built'); return tag; }
    await this.buildSteps(job, stepIndex);
    return tag;
  }

  async buildSteps(job, at) {
    job.step(at, 'running');
    const v = await this.source.verify();
    if (!v.ok) throw new Error(`The bundled source failed its check. ${v.reason}`);
    job.log(`Source ${this.source.info.commit.slice(0, 7)}: checksum matches`);
    const dir = await this.docker.extract(this.source.archive(), job);
    try {
      await this.docker.build(dir, this.source.tag(), this.source.info.version || this.version, job);
    } finally {
      fs.rmSync(dir, { recursive: true, force: true });
    }
    job.step(at, 'done', this.source.tag());
  }

  create(input) {
    const errors = validate(input, this.store.list);
    if (input.source === 'bundled' && !this.source.present) errors.source = 'This copy of the app has no bundled source.';
    if (Object.keys(errors).length) return { errors };
    const ssh = input.target === 'ssh';
    const steps = ['Check Docker', input.source === 'bundled' ? 'Build from bundled source' : 'Pull the image', ssh ? 'Copy to the other computer' : 'Write the compose file', 'Start the container', 'Wait until healthy'];
    const inst = this.store.add(input, this.imageFor(input.source));
    const job = this.jobs.start(`Deploy ${inst.name}`, steps, async (j) => {
      const file = this.store.writeCompose(inst);
      j.step(0, 'running');
      if (ssh) {
        const r = await this.docker.exec('ssh', [...require('./docker').sshArgs(inst.ssh), 'docker', 'compose', 'version'], { timeout: 60000 });
        if (r.code !== 0) throw new Error(`Docker Compose was not found on ${inst.ssh.host}, or SSH key sign-in failed.`);
      } else {
        const d = await this.docker.detect();
        if (!d.daemon || !d.compose) throw new Error('Docker is not running on this computer. Start Docker, or install it from Targets.');
      }
      j.step(0, 'done');
      if (input.source === 'bundled') {
        await this.ensureLocalImage(j, 1);
        if (ssh) { j.log('Sending the image over SSH'); await this.docker.sendImage(inst, inst.image, j); }
      } else {
        j.step(1, 'running');
        if (ssh) await this.docker.copyCompose(inst, file, j);
        const p = await this.docker.compose(inst, file, ['pull'], j);
        if (p.code !== 0) throw new Error(`Pulling the image failed. ${p.stderr.trim().split('\n').pop()}`);
        j.step(1, 'done');
      }
      j.step(2, 'running');
      if (ssh) await this.docker.copyCompose(inst, file, j);
      j.step(2, 'done', ssh ? `${inst.ssh.host}: material-aws-nuke/${inst.name}` : file);
      j.step(3, 'running');
      const up = await this.docker.compose(inst, file, ['up', '-d'], j);
      if (up.code !== 0) throw new Error(`Starting the container failed. ${up.stderr.trim().split('\n').pop()}`);
      j.step(3, 'done');
      j.step(4, 'running');
      const address = this.store.address(inst);
      const healthy = await this.docker.waitHealthy(inst, address, j);
      if (!healthy) throw new Error(`The web app did not answer at ${address} within 2 minutes. Open Logs to see why.`);
      j.step(4, 'done', address);
      return { address, id: inst.id };
    });
    return { job: job.view(), instance: inst };
  }

  action(id, action, opts = {}) {
    const inst = this.store.get(id);
    if (!inst) return { error: 'This instance is not one this app created.' };
    const file = path.join(this.store.folder(inst), 'compose.yaml');
    const plans = {
      start: [['Start the container'], async (j) => { await this.must(inst, file, ['up', '-d'], j, 0); }],
      stop: [['Stop the container'], async (j) => { await this.must(inst, file, ['stop'], j, 0); }],
      restart: [['Restart the container'], async (j) => { await this.must(inst, file, ['restart'], j, 0); }],
      update: [['Get the new image', 'Restart with it', 'Wait until healthy'], async (j) => {
        if (inst.source === 'bundled') { await this.buildSteps(j, 0); if (inst.target === 'ssh') await this.docker.sendImage(inst, inst.image, j); }
        else await this.must(inst, file, ['pull'], j, 0);
        await this.must(inst, file, ['up', '-d'], j, 1);
        j.step(2, 'running');
        if (!(await this.docker.waitHealthy(inst, this.store.address(inst), j))) throw new Error('The web app did not answer within 2 minutes after the update.');
        j.step(2, 'done');
        inst.updated = new Date().toISOString(); this.store.save();
      }],
      remove: [['Stop and remove the container', opts.deleteData ? 'Delete its data' : 'Keep its data', 'Forget the instance'], async (j) => {
        await this.must(inst, file, opts.deleteData ? ['down', '-v'] : ['down'], j, 0);
        j.step(1, 'done', opts.deleteData ? 'Data volume deleted' : 'Data volume kept');
        j.step(2, 'running');
        fs.rmSync(this.store.folder(inst), { recursive: true, force: true });
        this.store.remove(inst.id);
        j.step(2, 'done');
      }],
    };
    const plan = plans[action];
    if (!plan) return { error: 'Unknown action.' };
    const job = this.jobs.start(`${action[0].toUpperCase()}${action.slice(1)} ${inst.name}`, plan[0], plan[1]);
    return { job: job.view() };
  }

  async must(inst, file, args, job, index) {
    job.step(index, 'running');
    const r = await this.docker.compose(inst, file, args, job);
    if (r.code !== 0) throw new Error(`docker compose ${args.join(' ')} failed. ${r.stderr.trim().split('\n').pop()}`);
    job.step(index, 'done');
  }

  async status(inst) {
    const file = path.join(this.store.folder(inst), 'compose.yaml');
    const r = await this.docker.compose(inst, file, ['ps', '--all', '--format', 'json']);
    if (r.code !== 0) return { state: 'unknown', health: null };
    const rows = r.stdout.trim().split('\n').filter(Boolean).flatMap((l) => { try { const v = JSON.parse(l); return Array.isArray(v) ? v : [v]; } catch { return []; } });
    if (!rows.length) return { state: 'missing', health: null };
    return { state: rows[0].State || 'unknown', health: rows[0].Health || null };
  }

  async logs(id) {
    const inst = this.store.get(id);
    if (!inst) return { error: 'This instance is not one this app created.' };
    const r = await this.docker.compose(inst, path.join(this.store.folder(inst), 'compose.yaml'), ['logs', '--no-color', '--tail', '300']);
    return { text: (r.stdout + r.stderr).slice(-60000) };
  }

  buildOnly() {
    if (!this.source.present) return { error: 'This copy of the app has no bundled source.' };
    const job = this.jobs.start('Build from bundled source', ['Check, unpack and build the image'], async (j) => { await this.buildSteps(j, 0); return { tag: this.source.tag() }; });
    return { job: job.view() };
  }
}

module.exports = { Deployer, TARGETS };
