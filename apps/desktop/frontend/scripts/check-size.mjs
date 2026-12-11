// Fails when the built frontend is over the AGENTS.md §6.1 budgets:
// JS ≤ 60 KB gzip, CSS ≤ 12 KB gzip. Run after `npm run build`.
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { gzipSync } from 'node:zlib';

const budgets = { '.js': 60 * 1024, '.css': 12 * 1024 };
const totals = { '.js': 0, '.css': 0 };

function walk(dir) {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      walk(path);
      continue;
    }
    const ext = Object.keys(budgets).find((e) => name.endsWith(e));
    if (ext) totals[ext] += gzipSync(readFileSync(path), { level: 9 }).length;
  }
}

walk('dist');
let failed = false;
for (const [ext, limit] of Object.entries(budgets)) {
  const kb = (totals[ext] / 1024).toFixed(1);
  const ok = totals[ext] <= limit;
  failed ||= !ok;
  console.log(`${ext.slice(1).toUpperCase()} gzip: ${kb} KB (budget ${limit / 1024} KB) ${ok ? 'ok' : 'OVER'}`);
}
process.exit(failed ? 1 : 0);
