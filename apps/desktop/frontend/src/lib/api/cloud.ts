// Typed wrappers over the generated Cloud service bindings. The connection
// string goes to Go once and never comes back.
import { Cloud } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { CloudView } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type { CloudView };
export type CloudState = 'off' | 'ok' | 'failing';

export function cloudStatus(): Promise<Result<CloudView>> {
  return call(() => Cloud.Status());
}

export function connectCloud(url: string): Promise<Result<CloudView>> {
  return call(() => Cloud.Connect(url));
}

export function disconnectCloud(): Promise<Result<CloudView>> {
  return call(() => Cloud.Disconnect());
}
