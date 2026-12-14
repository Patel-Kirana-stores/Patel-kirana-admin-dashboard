// Starts and stops the server-mode app for a test: its own data folder,
// its own port, nothing shared with the owner's real data.
import { spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const exe = resolve(import.meta.dirname, '..', '..', 'bin', 'StoreManager-server.exe');

export interface App {
  url: string;
  dataDir: string;
  /** resolves when the process ends by itself (a restart) */
  exited: Promise<void>;
  stop: () => Promise<void>;
}

/** newDataDir returns an empty folder for one laptop's data. */
export function newDataDir(name: string): string {
  return mkdtempSync(join(tmpdir(), `pks-e2e-${name}-`));
}

export async function startApp(dataDir: string, port: number, env: Record<string, string> = {}): Promise<App> {
  const child: ChildProcess = spawn(exe, [], {
    env: { ...process.env, ...env, PKS_DATA_DIR: dataDir, WAILS_SERVER_HOST: '127.0.0.1', WAILS_SERVER_PORT: String(port) },
    stdio: 'ignore',
  });
  const exited = new Promise<void>((done) => child.once('exit', () => { done(); }));
  const url = `http://127.0.0.1:${String(port)}/`;
  await waitUp(url, exited);
  return {
    url,
    dataDir,
    exited,
    stop: async () => {
      if (child.exitCode === null) child.kill();
      await exited;
    },
  };
}

async function waitUp(url: string, exited: Promise<void>): Promise<void> {
  const state = { gone: false };
  void exited.then(() => { state.gone = true; });
  const deadline = Date.now() + 30_000;
  while (Date.now() < deadline) {
    if (state.gone) throw new Error('the app stopped while starting');
    try {
      const r = await fetch(url);
      if (r.ok) return;
    } catch {
      // not listening yet
    }
    await new Promise((done) => setTimeout(done, 200));
  }
  throw new Error(`the app didn't answer at ${url}`);
}
