import { en, type ErrorCode } from '../i18n/en';

function isErrorCode(v: unknown): v is ErrorCode {
  return typeof v === 'string' && Object.hasOwn(en.errors, v);
}

/**
 * errorCode reads the {code} that Go's services.MarshalError puts in the
 * rejected call's `cause`. Anything else (unknown code, network or runtime
 * failure) is "internal": raw messages are never shown to people.
 */
export function errorCode(err: unknown): ErrorCode {
  if (typeof err === 'object' && err !== null && 'cause' in err) {
    const cause: unknown = err.cause;
    if (typeof cause === 'object' && cause !== null && 'code' in cause && isErrorCode(cause.code)) {
      return cause.code;
    }
  }
  return 'internal';
}

/** errorMessage is the sentence to show for err. */
export function errorMessage(err: unknown): string {
  return en.errors[errorCode(err)];
}
