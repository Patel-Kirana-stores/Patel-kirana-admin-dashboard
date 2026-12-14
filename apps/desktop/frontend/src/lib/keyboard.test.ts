import { describe, expect, it } from 'vitest';
import { isTextField, shortcutFor, wantsNativeUndo, type KeyLike } from './keyboard';

const key = (over: Partial<KeyLike>): KeyLike => ({
  key: '',
  altKey: false,
  ctrlKey: false,
  metaKey: false,
  shiftKey: false,
  inTextField: false,
  nativeUndo: false,
  ...over,
});

describe('shortcutFor', () => {
  it.each([
    ['slash focuses search', key({ key: '/' }), { kind: 'focusSearch' }],
    ['Ctrl+K focuses search', key({ key: 'k', ctrlKey: true }), { kind: 'focusSearch' }],
    ['Ctrl+K works with caps lock', key({ key: 'K', ctrlKey: true }), { kind: 'focusSearch' }],
    ['Ctrl+K works inside a field', key({ key: 'k', ctrlKey: true, inTextField: true }), { kind: 'focusSearch' }],
    ['Alt+1 opens Prices', key({ key: '1', altKey: true }), { kind: 'switchTab', tab: 'prices' }],
    ['Alt+2 opens Khata', key({ key: '2', altKey: true }), { kind: 'switchTab', tab: 'khata' }],
    ['Ctrl+N adds a customer', key({ key: 'n', ctrlKey: true, inTextField: true }), { kind: 'newCustomer' }],
    ['Ctrl+Z undoes the last entry', key({ key: 'z', ctrlKey: true }), { kind: 'undoEntry' }],
    ['Ctrl+Z from a search box', key({ key: 'Z', ctrlKey: true, inTextField: true }), { kind: 'undoEntry' }],
    ['F2 opens quick entry', key({ key: 'F2' }), { kind: 'quickEntry' }],
    ['F3 starts or finishes voice entry', key({ key: 'F3' }), { kind: 'voice' }],
    ['Ctrl+L locks', key({ key: 'l', ctrlKey: true }), { kind: 'lock' }],
  ])('%s', (_name, input, want) => {
    expect(shortcutFor(input)).toEqual(want);
  });

  it.each([
    ['slash typed in a field', key({ key: '/', inTextField: true })],
    ['Ctrl+/', key({ key: '/', ctrlKey: true })],
    ['Ctrl+Shift+K', key({ key: 'K', ctrlKey: true, shiftKey: true })],
    ['Alt+3 has no tab yet', key({ key: '3', altKey: true })],
    ['Alt+0', key({ key: '0', altKey: true })],
    ['Ctrl+Alt+1', key({ key: '1', altKey: true, ctrlKey: true })],
    ['plain letter', key({ key: 'u' })],
    ['Ctrl+Z while typing a note or amount is text undo', key({ key: 'z', ctrlKey: true, inTextField: true, nativeUndo: true })],
    ['Ctrl+Shift+Z', key({ key: 'z', ctrlKey: true, shiftKey: true })],
    ['Ctrl+F2', key({ key: 'F2', ctrlKey: true })],
    ['Alt+F3', key({ key: 'F3', altKey: true })],
  ])('ignores %s', (_name, input) => {
    expect(shortcutFor(input)).toBeNull();
  });
});

describe('isTextField', () => {
  it('knows which elements take typing', () => {
    const text = document.createElement('input');
    const search = Object.assign(document.createElement('input'), { type: 'search' });
    const box = Object.assign(document.createElement('input'), { type: 'checkbox' });
    const area = document.createElement('textarea');
    const div = document.createElement('div');
    const editable = document.createElement('div');
    editable.setAttribute('contenteditable', '');
    const notEditable = document.createElement('div');
    notEditable.setAttribute('contenteditable', 'false');
    expect(isTextField(text)).toBe(true);
    expect(isTextField(search)).toBe(true);
    expect(isTextField(area)).toBe(true);
    expect(isTextField(editable)).toBe(true);
    expect(isTextField(box)).toBe(false);
    expect(isTextField(div)).toBe(false);
    expect(isTextField(notEditable)).toBe(false);
    expect(isTextField(null)).toBe(false);
    expect(wantsNativeUndo(text)).toBe(true);
    expect(wantsNativeUndo(search)).toBe(false);
    expect(wantsNativeUndo(div)).toBe(false);
  });
});
