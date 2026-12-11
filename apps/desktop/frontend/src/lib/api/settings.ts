// Typed wrappers over the generated Settings service bindings.
import { Settings } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type BackupRow = M.BackupRow;

export interface SettingsView extends Omit<M.SettingsView, 'backups'> {
  backups: BackupRow[];
}

function view(v: M.SettingsView): SettingsView {
  return { ...v, backups: v.backups ?? [] };
}

export function getSettings(): Promise<Result<SettingsView>> {
  return call(async () => view(await Settings.Get()));
}

export function setAutoLock(minutes: number): Promise<Result<SettingsView>> {
  return call(async () => view(await Settings.SetAutoLock(minutes)));
}

export function backupNow(): Promise<Result<SettingsView>> {
  return call(async () => view(await Settings.BackupNow()));
}

export function openBackupFolder(): Promise<Result<void>> {
  return call(() => Settings.OpenBackupFolder());
}
