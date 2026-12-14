// Typed wrappers over the generated Restore service bindings: bring a shop
// back from the cloud copy on a new laptop (ADR 0015).
import { Restore } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type RestoreState = M.RestoreState;
export type CloudShop = M.CloudShopView;
export type RestoreResult = M.RestoreResult;

export function restoreState(): Promise<Result<RestoreState>> {
  return call(() => Restore.State());
}

export function cloudShops(url: string): Promise<Result<CloudShop[]>> {
  return call(async () => (await Restore.Shops(url)) ?? []);
}

export function runRestore(url: string, id: string): Promise<Result<RestoreResult>> {
  return call(() => Restore.Run(url, id));
}

export function restartApp(): Promise<Result<void>> {
  return call(() => Restore.Restart());
}
