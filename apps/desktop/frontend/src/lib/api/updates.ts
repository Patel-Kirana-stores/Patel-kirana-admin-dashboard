// Typed wrappers over the generated Updates service bindings (ADR 0016).
import { Updates } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { UpdateView } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type { UpdateView };

export function updateState(): Promise<Result<UpdateView>> {
  return call(() => Updates.State());
}

export function checkForUpdate(): Promise<Result<UpdateView>> {
  return call(() => Updates.CheckNow());
}

export function restartToUpdate(): Promise<Result<void>> {
  return call(() => Updates.RestartNow());
}
