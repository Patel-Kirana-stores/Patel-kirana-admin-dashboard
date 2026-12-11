// Who is signed in, as Go reports it. The UI uses it only to show or hide
// owner controls; Go checks the role on every call regardless.
import { me as fetchMe } from '../api/app';

class MeStore {
  name = $state('');
  role = $state('');

  get isOwner(): boolean {
    return this.role === 'owner';
  }

  async load(): Promise<void> {
    const r = await fetchMe();
    if (r.ok) {
      this.name = r.value.name;
      this.role = r.value.role;
    }
  }
}

export const me = new MeStore();
