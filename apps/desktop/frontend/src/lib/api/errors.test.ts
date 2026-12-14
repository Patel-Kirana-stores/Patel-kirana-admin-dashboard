import { describe, expect, it } from 'vitest';
import { en } from '../i18n/en';
import { errorCode, errorMessage } from './errors';

describe('errorCode', () => {
  it.each([
    ['known code from Go', Object.assign(new Error('x'), { cause: { code: 'storage_unavailable' } }), 'storage_unavailable'],
    ['unknown code', Object.assign(new Error('x'), { cause: { code: 'drop_tables' } }), 'internal'],
    ['code of wrong type', Object.assign(new Error('x'), { cause: { code: 42 } }), 'internal'],
    ['cause without code', Object.assign(new Error('x'), { cause: {} }), 'internal'],
    ['cause is a string', Object.assign(new Error('x'), { cause: 'boom' }), 'internal'],
    ['prototype key', Object.assign(new Error('x'), { cause: { code: 'toString' } }), 'internal'],
    ['plain error', new Error('SELECT * FROM people'), 'internal'],
    ['not an error', 'oops', 'internal'],
    ['null', null, 'internal'],
  ])('%s', (_name, err, want) => {
    expect(errorCode(err)).toBe(want);
  });

  it('never shows the raw message', () => {
    const msg = errorMessage(new Error('C:\\Users\\x\\store.db is locked'));
    expect(msg).toBe(en.errors.internal);
    expect(msg).not.toContain('store.db');
  });
});
