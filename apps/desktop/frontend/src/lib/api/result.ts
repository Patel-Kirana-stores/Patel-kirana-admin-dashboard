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
}

export type Result<T> = { ok: true; value: T } | Failure;

/** call runs a binding and turns a rejection into a Failure. */
export async function call<T>(fn: () => Promise<T>): Promise<Result<T>> {
  try {
    return { ok: true, value: await fn() };
  } catch (err) {
    return failure(err);
  }
}
