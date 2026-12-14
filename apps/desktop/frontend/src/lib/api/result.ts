// The shape every wrapper in src/lib/api returns: Go errors never throw
// into components, and only codes (never messages) come back.
import type { ErrorCode } from '../i18n/en';
import { failure } from './errors';

/** ImportFailure says why a whole CSV file was refused. */
export interface ImportFailure {
  code: string;
  line: number;
  column: string;
}

export interface Failure {
  ok: false;
  code: ErrorCode;
  /** field name → error code, for CodeValidation */
  fields: Record<string, string>;
  importError: ImportFailure | null;
  /** for code "rule": which business rule said no */
  rule: string;
  /** for code "too_many_tries": seconds until the next try */
  wait: number;
}

export type Result<T> = { ok: true; value: T } | Failure;

type LockedListener = () => void;
const lockedListeners = new Set<LockedListener>();

/**
 * onLocked registers a function to run whenever Go answers "locked": the
 * session expired while the screen still showed data. Returns an
 * unsubscribe function.
 */
export function onLocked(fn: LockedListener): () => void {
  lockedListeners.add(fn);
  return () => lockedListeners.delete(fn);
}

/** call runs a binding and turns a rejection into a Failure. */
export async function call<T>(fn: () => Promise<T>): Promise<Result<T>> {
  try {
    return { ok: true, value: await fn() };
  } catch (err) {
    const f = failure(err);
    if (f.code === 'locked') for (const l of lockedListeners) l();
    return f;
  }
}
