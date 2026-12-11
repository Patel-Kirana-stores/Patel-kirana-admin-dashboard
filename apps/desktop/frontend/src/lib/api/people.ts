// Typed wrappers over the generated People service bindings.
import { People } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { Role } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth';
import { call, type Result } from './result';

export type Me = M.Me;
export type PersonPick = M.PersonPick;
export type PersonRow = M.PersonRow;
export type AuditRow = M.AuditRow;
export type RoleName = 'owner' | 'helper';

export interface LockState {
  needsSetup: boolean;
  people: PersonPick[];
  me: Me | null;
  autoLock: number;
}

/** roleName reads a role from Go as the name the UI uses. */
export function roleName(r: Role): RoleName {
  return r === Role.RoleOwner ? 'owner' : 'helper';
}

function role(r: RoleName): Role {
  return r === 'owner' ? Role.RoleOwner : Role.RoleHelper;
}

export function lockState(): Promise<Result<LockState>> {
  return call(async () => {
    const s = await People.State();
    return { needsSetup: s.needsSetup, people: s.people ?? [], me: s.me, autoLock: s.autoLock };
  });
}

export function setup(name: string, pin: string, confirm: string): Promise<Result<Me>> {
  return call(() => People.Setup({ name, pin, confirm }));
}

export function unlock(personId: string, pin: string): Promise<Result<Me>> {
  return call(() => People.Unlock(personId, pin));
}

export function lock(): Promise<Result<void>> {
  return call(() => People.Lock());
}

export function listPeople(): Promise<Result<PersonRow[]>> {
  return call(async () => (await People.List()) ?? []);
}

export function addPerson(name: string, r: RoleName, pin: string, confirm: string): Promise<Result<PersonRow[]>> {
  return call(async () => (await People.Add({ name, role: role(r), pin, confirm })) ?? []);
}

export function updatePerson(id: string, name: string, r: RoleName): Promise<Result<PersonRow[]>> {
  return call(async () => (await People.Update(id, name, role(r))) ?? []);
}

export function setPersonActive(id: string, active: boolean): Promise<Result<PersonRow[]>> {
  return call(async () => (await People.SetActive(id, active)) ?? []);
}

export function changePin(personId: string, current: string, pin: string, confirm: string): Promise<Result<void>> {
  return call(() => People.ChangePIN({ personId, current, pin, confirm }));
}

export function auditLog(): Promise<Result<AuditRow[]>> {
  return call(async () => (await People.Audit()) ?? []);
}
