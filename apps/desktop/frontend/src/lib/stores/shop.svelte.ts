// What the shell shows about this laptop: version and changes waiting to
// upload. Loaded from Go at start and after every change.
import { appInfo } from '../api/app';
import type { ErrorCode } from '../i18n/en';

class Shop {
  version = $state('');
  pendingUploads = $state(0);
  failure = $state<ErrorCode | null>(null);

  async load(): Promise<void> {
    const r = await appInfo();
    if (r.ok) {
      this.version = r.value.version;
      this.pendingUploads = r.value.pendingUploads;
      this.failure = null;
    } else {
      this.failure = r.code;
    }
  }
}

export const shop = new Shop();
