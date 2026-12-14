import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

// Every var(--name) a component or stylesheet uses must be a token defined
// in tokens.css (or in the same file): an undefined one silently draws
// nothing. A white "मराठी" button on a white dialog was found this way.
const SRC = join(process.cwd(), 'src');

function files(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((d) => {
    const p = join(dir, d.name);
    if (d.isDirectory()) return files(p);
    return /\.(svelte|css)$/.test(d.name) ? [p] : [];
  });
}

const defs = (text: string): Set<string> => new Set([...text.matchAll(/(--[a-z0-9-]+)\s*:/g)].map((m) => m[1] ?? ''));

describe('design tokens', () => {
  it('defines every token the app uses', () => {
    const defined = defs(readFileSync(join(SRC, 'styles', 'tokens.css'), 'utf8'));
    const all = files(SRC);
    const missing: string[] = [];
    for (const file of all) {
      const text = readFileSync(file, 'utf8');
      const local = defs(text);
      for (const m of text.matchAll(/var\((--[a-z0-9-]+)\s*[,)]/g)) {
        const name = m[1] ?? '';
        if (!defined.has(name) && !local.has(name)) missing.push(`${file.slice(SRC.length + 1)}: ${name}`);
      }
    }
    expect(missing).toEqual([]);
    expect(all.length).toBeGreaterThan(40);
  });
});
