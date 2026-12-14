// Typed wrapper over the generated App service bindings. Components import
// this, never ../../../bindings directly (AGENTS.md §11).
import { App } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { AppInfo, Me } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type { AppInfo, Me, Result };

/** appInfo asks Go for the version and pending upload count. */
export function appInfo(): Promise<Result<AppInfo>> {
  return call(() => App.Info());
}

/** me asks Go who is signed in. */
export function me(): Promise<Result<Me>> {
  return call(() => App.Me());
}
