// Fails when the built frontend is over the AGENTS.md §6.1 budgets:
// JS loaded at start ≤ 60 KB gzip and all JS ≤ 120 KB gzip; CSS ≤ 13 KB
// gzip in all. "At start" is the entry chunk and everything it imports
// statically, read from Vite's manifest; screens off the first view are
// code-split (§6.3) and load on demand. Run after `npm run build`.
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { gzipSync } from 'node:zlib';

const KB = 1024;
const gz = (path) => gzipSync(readFileSync(path), { level: 9 }).length;

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) walk(path, out);
    else out.push(path);
  }
  return out;
}

const files = walk('dist');
const total = (ext) => files.filter((f) => f.endsWith(ext)).reduce((n, f) => n + gz(f), 0);

const manifest = JSON.parse(readFileSync('dist/.vite/manifest.json', 'utf8'));
const entry = Object.keys(manifest).find((k) => manifest[k].isEntry);
const seen = new Set();
function initial(key) {
  if (seen.has(key)) return;
  seen.add(key);
  for (const dep of manifest[key].imports ?? []) initial(dep);
}
initial(entry);
const startJs = [...seen].reduce((n, k) => n + gz(join('dist', manifest[k].file)), 0);

const checks = [
  ['JS at start', startJs, 60 * KB],
  ['JS in all', total('.js'), 120 * KB],
  ['CSS in all', total('.css'), 13 * KB],
];
let failed = false;
for (const [name, bytes, limit] of checks) {
  const ok = bytes <= limit;
  failed ||= !ok;
  console.log(`${name} gzip: ${(bytes / KB).toFixed(1)} KB (budget ${limit / KB} KB) ${ok ? 'ok' : 'OVER'}`);
}
process.exit(failed ? 1 : 0);
