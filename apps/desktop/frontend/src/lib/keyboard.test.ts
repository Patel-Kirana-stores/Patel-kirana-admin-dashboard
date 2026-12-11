import { describe, expect, it } from 'vitest';
import { isTextField, shortcutFor, type KeyLike } from './keyboard';

const key = (over: Partial<KeyLike>): KeyLike => ({
  key: '',
  altKey: false,
  ctrlKey: false,
  metaKey: false,
  shiftKey: false,
  inTextField: false,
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
  });
});
