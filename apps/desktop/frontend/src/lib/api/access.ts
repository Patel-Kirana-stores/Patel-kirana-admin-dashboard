// Typed wrappers over the generated Access service bindings: the owner's
// login, session and account.
import { Access } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type Me = M.Me;
export type AccountView = M.AccountView;
export type AuditRow = M.AuditRow;

export interface AccessState {
  needsSetup: boolean;
  me: Me | null;
  /** the last session ended by age (15 days, or 7 days unused) */
  expired: boolean;
}

export interface SetupForm {
  name: string;
  login: string;
  email: string;
  password: string;
  confirm: string;
}

export function accessState(): Promise<Result<AccessState>> {
  return call(async () => {
    const s = await Access.State();
    return { needsSetup: s.needsSetup, me: s.me, expired: s.expired };
  });
}

export function setup(f: SetupForm): Promise<Result<Me>> {
  return call(() => Access.Setup(f));
}

export function signIn(login: string, password: string): Promise<Result<Me>> {
  return call(() => Access.SignIn(login, password));
}

export function signOut(): Promise<Result<void>> {
  return call(() => Access.SignOut());
}

export function account(): Promise<Result<AccountView>> {
  return call(() => Access.Account());
}

export function updateAccount(name: string, login: string, email: string, current: string): Promise<Result<AccountView>> {
  return call(() => Access.UpdateAccount({ name, login, email, current }));
}

export function changePassword(current: string, password: string, confirm: string): Promise<Result<void>> {
  return call(() => Access.ChangePassword({ current, password, confirm }));
}

export function auditLog(): Promise<Result<AuditRow[]>> {
  return call(async () => (await Access.Audit()) ?? []);
}
