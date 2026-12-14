import { en, type ErrorCode } from '../i18n/en';
import type { Failure, ImportFailure } from './result';

function isErrorCode(v: unknown): v is ErrorCode {
  return typeof v === 'string' && Object.hasOwn(en.errors, v);
}

function causeOf(err: unknown): Record<string, unknown> | null {
  if (typeof err === 'object' && err !== null && 'cause' in err) {
    const cause: unknown = err.cause;
    if (typeof cause === 'object' && cause !== null) return cause as Record<string, unknown>;
  }
  return null;
}

/**
 * errorCode reads the {code} that Go's services.MarshalError puts in the
 * rejected call's `cause`. Anything else (unknown code, network or runtime
 * failure) is "internal": raw messages are never shown to people.
 */
export function errorCode(err: unknown): ErrorCode {
  const code = causeOf(err)?.code;
  return isErrorCode(code) ? code : 'internal';
}

/** errorMessage is the sentence to show for err. */
export function errorMessage(err: unknown): string {
  return en.errors[errorCode(err)];
}

/** failureMessage is the sentence for a Failure, naming the rule when
 * a business rule said no. */
export function failureMessage(f: Failure): string {
  if (f.code === 'rule') return en.rules[f.rule] ?? en.errors.rule;
  if (f.code === 'too_many_tries') return en.signIn.tooMany(f.wait);
  return en.errors[f.code];
}

function fieldsOf(raw: unknown): Record<string, string> {
  const out: Record<string, string> = {};
  if (!Array.isArray(raw)) return out;
  for (const item of raw as unknown[]) {
    if (typeof item !== 'object' || item === null) continue;
    const { field, code } = item as Record<string, unknown>;
    if (typeof field === 'string' && typeof code === 'string' && !Object.hasOwn(out, field)) {
      out[field] = code;
    }
  }
  return out;
}

function importOf(cause: Record<string, unknown>): ImportFailure | null {
  if (typeof cause.import !== 'string') return null;
  return {
    code: cause.import,
    line: typeof cause.line === 'number' ? cause.line : 0,
    column: typeof cause.column === 'string' ? cause.column : '',
  };
}

/** failure turns a rejected binding call into a Failure. */
export function failure(err: unknown): Failure {
  const cause = causeOf(err);
  return {
    ok: false,
    code: errorCode(err),
    fields: cause ? fieldsOf(cause.fields) : {},
    importError: cause ? importOf(cause) : null,
    rule: typeof cause?.rule === 'string' ? cause.rule : '',
    wait: typeof cause?.wait === 'number' ? cause.wait : 0,
  };
}
