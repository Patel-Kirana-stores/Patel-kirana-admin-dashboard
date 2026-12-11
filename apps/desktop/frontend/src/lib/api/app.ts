// Typed wrapper over the generated App service bindings. Components import
// this, never ../../../bindings directly (AGENTS.md §11).
import { App } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { AppInfo } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { errorCode } from './errors';
import type { ErrorCode } from '../i18n/en';

export type { AppInfo };

export type Result<T> = { ok: true; value: T } | { ok: false; code: ErrorCode };

/** appInfo asks Go for the version and pending upload count. */
export async function appInfo(): Promise<Result<AppInfo>> {
  try {
    return { ok: true, value: await App.Info() };
  } catch (err) {
    return { ok: false, code: errorCode(err) };
  }
}
