// Packs the exact committed source into resources/source so the app can build the server image locally.
// Usage: node scripts/bundle-source.mjs [--allow-dirty]
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync, mkdirSync, readdirSync, rmSync, statSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const app = join(here, '..');
const root = execFileSync('git', ['-C', app, 'rev-parse', '--show-toplevel'], { encoding: 'utf8' }).trim();
const dirty = execFileSync('git', ['-C', root, 'status', '--porcelain', '--untracked-files=no'], { encoding: 'utf8' }).trim();
if (dirty && !process.argv.includes('--allow-dirty')) {
  console.error('The source tree has uncommitted changes. Commit them, or pass --allow-dirty to bundle the last commit anyway.');
  process.exit(1);
}
const commit = execFileSync('git', ['-C', root, 'rev-parse', 'HEAD'], { encoding: 'utf8' }).trim();
const version = JSON.parse(readFileSync(join(app, 'package.json'), 'utf8')).version;
const out = join(app, 'resources', 'source');
mkdirSync(out, { recursive: true });
for (const f of readdirSync(out)) if (/^material-aws-nuke-src-.*\.tar\.gz$/.test(f) || f === 'source.json') rmSync(join(out, f));
const file = `material-aws-nuke-src-${commit.slice(0, 7)}.tar.gz`;
// The deployment app itself and the design boards are not needed to build the server image.
execFileSync('git', ['-C', root, 'archive', '--format=tar.gz', '-o', join(out, file), commit, '--', '.', ':(exclude)deploy', ':(exclude)design', ':(exclude)docs/screenshots'], { stdio: 'inherit' });
const buf = readFileSync(join(out, file));
const info = { commit, version, file, sha256: createHash('sha256').update(buf).digest('hex'), size: statSync(join(out, file)).size, created: new Date().toISOString() };
writeFileSync(join(out, 'source.json'), JSON.stringify(info, null, 2) + '\n');
console.log(`Bundled ${file} (${(info.size / 1048576).toFixed(1)} MB) sha256 ${info.sha256}`);
