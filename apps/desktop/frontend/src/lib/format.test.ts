import { describe, expect, it } from 'vitest';
import { checkedLabel, formatWhen } from './format';

// 2026-12-11 10:42 IST
const now = new Date('2026-12-11T05:12:00Z');

describe('formatWhen', () => {
  it.each([
    ['earlier today, in IST', '2026-12-11T02:00:00Z', 'Today 07:30'],
    ['just after midnight IST counts as today', '2026-12-10T18:35:00Z', 'Today 00:05'],
    ['yesterday', '2026-12-10T05:12:00Z', 'Yesterday'],
    ['this year', '2026-12-08T05:12:00Z', '8 Dec'],
    ['another year', '2025-12-08T05:12:00Z', '8 Dec 2025'],
    ['not a time', 'soon', ''],
  ])('%s', (_name, iso, want) => {
    expect(formatWhen(iso, now)).toBe(want);
  });
});

describe('checkedLabel', () => {
  it('says today, N days ago, or asks for a check when stale', () => {
    expect(checkedLabel(0, false)).toBe('Checked today');
    expect(checkedLabel(4, false)).toBe('4d ago');
    expect(checkedLabel(41, true)).toBe('Check price · 41d ago');
  });
});
