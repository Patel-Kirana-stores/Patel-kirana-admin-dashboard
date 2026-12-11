// Who is signed in, as Go reports it. The UI uses it only to show or hide
// owner controls; Go checks the role on every call regardless.
/** Person is who signed in, as Go names them. */
export interface Person {
  id: string;
  name: string;
  role: string;
}

class MeStore {
  id = $state('');
  name = $state('');
  role = $state('');

  get isOwner(): boolean {
    return this.role === 'owner';
  }

  set(m: Person | null): void {
    this.id = m?.id ?? '';
    this.name = m?.name ?? '';
    this.role = m?.role ?? '';
  }
}

export const me = new MeStore();
