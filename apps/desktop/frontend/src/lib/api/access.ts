// Typed wrappers over the generated Access service bindings: the owner's
// login, session and account.
import { Access } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type Me = M.Me;
export type AccountView = M.AccountView;
export type AuditRow = M.AuditRow;
export type Welcome = M.Welcome;

export interface AccessState {
  needsSetup: boolean;
  me: Me | null;
  /** the last session ended by age (15 days, or 7 days unused) */
  expired: boolean;
  /** "Forgot the password?" can offer the recovery key form */
  hasRecoveryKey: boolean;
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
    return { needsSetup: s.needsSetup, me: s.me, expired: s.expired, hasRecoveryKey: s.hasRecoveryKey };
  });
}

export function setup(f: SetupForm): Promise<Result<Welcome>> {
  return call(() => Access.Setup(f));
}

export function recover(key: string, password: string, confirm: string): Promise<Result<Welcome>> {
  return call(() => Access.Recover({ key, password, confirm }));
}

export function makeRecoveryKey(current: string): Promise<Result<string>> {
  return call(() => Access.MakeRecoveryKey(current));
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
