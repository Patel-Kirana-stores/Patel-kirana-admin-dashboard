// The global keyboard map from DESIGN.md §9, as a pure function so it can
// be tested without a DOM.

export type Tab = 'prices' | 'khata' | 'settings';

/** The tabs Alt+1, Alt+2… open, in sidebar order. Settings is owner-only
 * and sits apart in the sidebar. */
export const TABS: readonly Tab[] = ['prices', 'khata'];

export type Shortcut =
  | { kind: 'focusSearch' }
  | { kind: 'switchTab'; tab: Tab }
  | { kind: 'quickEntry' }
  | { kind: 'voice' }
  | { kind: 'lock' }
  | { kind: 'newCustomer' }
  | { kind: 'undoEntry' };

export interface KeyLike {
  key: string;
  altKey: boolean;
  ctrlKey: boolean;
  metaKey: boolean;
  shiftKey: boolean;
  /** true when focus is in a text field, where "/" must type a slash */
  inTextField: boolean;
  /** true when focus is in a field whose own Ctrl+Z (text undo) matters:
   * any text field except a search box */
  nativeUndo: boolean;
}

export function shortcutFor(e: KeyLike): Shortcut | null {
  if (e.key === 'F2' && !e.ctrlKey && !e.altKey && !e.metaKey) {
    return { kind: 'quickEntry' };
  }
  if (e.key === 'F3' && !e.ctrlKey && !e.altKey && !e.metaKey) {
    return { kind: 'voice' };
  }
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'l') {
    return { kind: 'lock' };
  }
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
    return { kind: 'focusSearch' };
  }
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'n') {
    return { kind: 'newCustomer' };
  }
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'z' && !e.nativeUndo) {
    return { kind: 'undoEntry' };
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

/** wantsNativeUndo is true for text fields where Ctrl+Z should undo typing. */
export function wantsNativeUndo(el: Element | null): boolean {
  return isTextField(el) && !(el instanceof HTMLInputElement && el.type === 'search');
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
