// What the shell shows about this laptop: version, changes waiting to
// upload and the state of cloud sync. Loaded from Go at start, after every
// change and every few seconds while signed in.
import { appInfo } from '../api/app';
import { cloudStatus, type CloudState, type CloudView } from '../api/cloud';
import type { ErrorCode } from '../i18n/en';

class Shop {
  version = $state('');
  pendingUploads = $state(0);
  cloud = $state<CloudState>('off');
  refused = $state(0);
  lastSync = $state('');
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
    const c = await cloudStatus();
    if (c.ok) this.setCloud(c.value);
  }

  setCloud(v: CloudView): void {
    this.cloud = v.state as CloudState;
    this.pendingUploads = v.pending;
    this.refused = v.refused;
    this.lastSync = v.lastSync;
  }
}

export const shop = new Shop();
