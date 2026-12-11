// The global keyboard map from DESIGN.md §9, as a pure function so it can
// be tested without a DOM.

export type Tab = 'prices' | 'khata';

export const TABS: readonly Tab[] = ['prices', 'khata'];

export type Shortcut = { kind: 'focusSearch' } | { kind: 'switchTab'; tab: Tab };

export interface KeyLike {
  key: string;
  altKey: boolean;
  ctrlKey: boolean;
  metaKey: boolean;
  shiftKey: boolean;
  /** true when focus is in a text field, where "/" must type a slash */
  inTextField: boolean;
}

export function shortcutFor(e: KeyLike): Shortcut | null {
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
    return { kind: 'focusSearch' };
  }
  if (e.key === '/' && !e.ctrlKey && !e.altKey && !e.metaKey && !e.inTextField) {
    return { kind: 'focusSearch' };
  }
  if (e.altKey && !e.ctrlKey && !e.metaKey && /^[1-9]$/.test(e.key)) {
    const tab = TABS[Number(e.key) - 1];
    return tab ? { kind: 'switchTab', tab } : null;
  }
  return null;
}

export function isTextField(el: Element | null): boolean {
  if (!el) return false;
  if (el instanceof HTMLTextAreaElement) return true;
  if (el instanceof HTMLInputElement) {
    return !['button', 'checkbox', 'radio', 'submit', 'reset'].includes(el.type);
  }
  // An attribute check rather than isContentEditable, which jsdom lacks.
  return el.matches('[contenteditable]:not([contenteditable="false"])');
}
